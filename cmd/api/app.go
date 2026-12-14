package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/chumaachike/cinema-booking-system/internal/config"
)

type application struct {
	config config.Config
}

func (app *application) run(ctx context.Context, srv *http.Server) error {
	serverErrors := make(chan error, 1)

	go func() {
		fmt.Println("Server starting...")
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
