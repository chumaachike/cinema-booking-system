package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/chumaachike/cinema-booking-system/internal/config"
)

type application struct {
	config config.Config
	logger *slog.Logger
}

func (app *application) run(ctx context.Context, srv *http.Server) error {
	serverErrors := make(chan error, 1)

	go func() {
		app.logger.Info("server started", "address", app.config.Addr)
		serverErrors <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatal("shutdown failed")
			return errors.Join(err, srv.Close())
		}

		fmt.Println("server shutdown")
		return nil

	}

}
