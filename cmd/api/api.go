package main

import (
	"github.com/chumaachike/cinema-booking-system/internal/config"
)

type application struct {
	config config.Config
}

func (app *application) run() error {
	return nil
}
