package middleware

import (
	"context"
	"net/http"
	"strings"
)

type contextKey uint8

const userIDKey contextKey = iota

type TokenValidator interface {
	ValidateAccessToken(token string) (string, error)
}

func Authenticate(validator TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				header := r.Header.Get("Authorization")
				parts := strings.Fields(header)

				if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
					unauthorized(w)
					return
				}

				userID, err := validator.ValidateAccessToken(parts[1])

				if err != nil || userID == "" {
					unauthorized(w)
					return
				}
				ctx := context.WithValue(r.Context(), userIDKey, userID)

				next.ServeHTTP(w, r.WithContext(ctx))
			},
		)
	}
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey).(string)
	return userID, ok && userID != ""
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.WriteHeader(http.StatusUnauthorized)

	_, _ = w.Write([]byte(
		`{"error":"authentication required"}`,
	))
}
