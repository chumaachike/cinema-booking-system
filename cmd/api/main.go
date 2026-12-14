package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/chumaachike/cinema-booking-system/internal/config"
	"github.com/chumaachike/cinema-booking-system/internal/env"
	"github.com/chumaachike/cinema-booking-system/internal/server"
)

func main() {
	if err := run(); err != nil {
		log.Printf("application failed %v", err)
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

	app := &application{
		config: cfg,
	}

	router := server.NewRouter()
	server := server.New(app.config.Addr, router)

	if err := app.run(ctx, server); err != nil {
		return fmt.Errorf("run server error %w", err)
	}

	return nil

}
