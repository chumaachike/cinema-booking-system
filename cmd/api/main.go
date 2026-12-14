package main

import (
	"github.com/chumaachike/cinema-booking-system/internal/config"
	"github.com/chumaachike/cinema-booking-system/internal/env"
)

func main() {
	cfg := config.Config{
		Addr: env.GetString("ADDR", ":8080"),
	}

	app := &application{
		config: cfg,
	}
	app.run()
}
