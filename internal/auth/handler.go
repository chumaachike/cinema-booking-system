package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/chumaachike/cinema-booking-system/internal/utils"
	"github.com/go-playground/validator/v10"
)

type Service interface {
	Register(ctx context.Context, payload RegisterRequest) (*user.User, error)
	Login(ctx context.Context, payload LoginRequest) (*LoginResponse, error)
}

type Handler struct {
	svc      Service
	validate *validator.Validate
	logger   *slog.Logger
}

func NewHandler(svc Service, validate *validator.Validate, logger *slog.Logger) *Handler {
	return &Handler{
		svc:      svc,
		validate: validate,
		logger:   logger.With("component", "user_handler"),
	}
}
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var payload RegisterRequest

	if err := utils.ReadJSON(w, r, &payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.validate.Struct(payload); err != nil {
		utils.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	u, err := h.svc.Register(r.Context(), payload)
	if err != nil {
		if errors.Is(err, user.ErrEmailAlreadyExists) {
			utils.WriteError(w, http.StatusConflict, "email already exists")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := utils.WriteJson(w, http.StatusCreated, u); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var payload LoginRequest
	w.Header().Set("Cache-Control", "no-store")

	if err := utils.ReadJSON(w, r, &payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	payload.Email = strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	if err := h.validate.Struct(payload); err != nil {
		utils.WriteError(
			w,
			http.StatusUnprocessableEntity,
			err.Error(),
		)
		return
	}

	if len(payload.Password) > 72 {
		utils.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"invalid password length",
		)
		return
	}

	response, err := h.svc.Login(r.Context(), payload)

	switch {
	case errors.Is(err, user.ErrInvalidCredentials):
		utils.WriteError(w, http.StatusUnauthorized, "invalid email or password")
		return

	case errors.Is(err, user.ErrInActiveUser):
		utils.WriteError(w, http.StatusUnauthorized, "account is inactive")
		return

	case err != nil:
		h.logger.ErrorContext(r.Context(), "login failed", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := utils.WriteJson(w, http.StatusOK, response); err != nil {
		h.logger.ErrorContext(r.Context(), "failed to write login response", "error", err)
		return
	}
}
