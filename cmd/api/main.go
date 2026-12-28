package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chumaachike/cinema-booking-system/internal/auth"
	"github.com/chumaachike/cinema-booking-system/internal/config"
	"github.com/chumaachike/cinema-booking-system/internal/database"
	"github.com/chumaachike/cinema-booking-system/internal/env"
	"github.com/chumaachike/cinema-booking-system/internal/server"
	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/go-playground/validator/v10"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}

}

func run() error {
	cfg := config.Config{
		Addr:     env.GetString("ADDR", ":8080"),
		Env:      env.GetString("APP_ENV", "development"),
		LogLevel: env.GetString("LOG_LEVEL", "info"),
		JWT: config.JWTConfig{
			Secret:         env.GetString("JWT_SECRET", ""),
			Issuer:         env.GetString("JWT_ISSUER", ""),
			Audience:       env.GetString("JWT_AUDIENCE", ""),
			AccessTokenTTL: env.GetDuration("JWT_ACCESS_TOKEN_TTL", 10*time.Minute),
		},

		Database: config.DatabaseConfig{
			URL:               env.GetString("DATABASE_URL", ""),
			MaxConns:          20,
			MinConns:          5,
			MaxConnLifetime:   env.GetDuration("DATABASE_MAX_CONN_LIFETIME", time.Hour),
			MaxConnIdleTime:   env.GetDuration("DATABASE_MAX_CONN_IDLETIME", 5*time.Minute),
			HealthCheckPeriod: env.GetDuration("DATABASE_HEALTH_CHECK_PERIOD", time.Minute),
			ConnectTimeout:    env.GetDuration("DATABASE_CONNECT_TIMEOUT", 5*time.Second),
			QueryTimeout:      env.GetDuration("DATABASE_QUERY_TIMEOUT", 3*time.Second),
		},

		Redis: config.RedisConfig{
			Addr:     env.GetString("REDIS_ADDR", "localhost"),
			Password: env.GetString("REDIS_PASSWORD", ""),
			DB:       env.GetInt("REDIS_db", 0),
		},
	}
	// Create signal aware context
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	// Initializa logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	slog.SetDefault(logger)

	// Initialize the database
	pool, err := database.NewPostgres(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}

	defer pool.Close()

	logger.Info("database connection pool initialized")

	app := &application{
		config: cfg,
		logger: logger,
	}

	validate := validator.New(validator.WithRequiredStructEnabled())
	bcryptHasher := auth.NewBcryptHasher(12)

	logger.Info(
		"JWT configuration",
		"secret_length", len(cfg.JWT.Secret),
		"issuer", cfg.JWT.Issuer,
		"audience", cfg.JWT.Audience,
	)

	tokenManager, err := auth.NewTokenManager(
		cfg.JWT.Secret,
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		cfg.JWT.AccessTokenTTL,
	)

	if err != nil {
		return fmt.Errorf("initialize token manager: %w", err)
	}

	userRepo := user.NewUserRepository(pool)
	userService := user.NewUserService(userRepo, bcryptHasher, tokenManager)
	userHandler := user.NewHandler(userService, validate, logger)

	router := server.NewRouter(logger, pool, userHandler)
	srv := server.New(app.config.Addr, router)

	if err := app.run(ctx, srv); err != nil {
		return fmt.Errorf("run server error %w", err)
	}

	return nil

}
