package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/chumaachike/cinema-booking-system/internal/config"
	"github.com/chumaachike/cinema-booking-system/internal/env"
	"github.com/chumaachike/cinema-booking-system/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}

}

func run() error {
	cfg := config.Config{
		Addr: env.GetString("ADDR", ":8080"),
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

	app := &application{
		config: cfg,
	}

	router := server.NewRouter()
	srv := server.New(app.config.Addr, router)

	if err := app.run(ctx, srv); err != nil {
		return fmt.Errorf("run server error %w", err)
	}

	return nil

}
