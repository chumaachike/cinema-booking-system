package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func gethealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Get("/health", gethealth)
	return r
}
