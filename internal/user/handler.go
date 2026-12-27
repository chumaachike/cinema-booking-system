package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/chumaachike/cinema-booking-system/internal/utils"
	"github.com/go-playground/validator/v10"
)

type Service interface {
	Register(ctx context.Context, payload RegisterRequest) (*User, error)
}

type Handler struct {
	svc      Service
	validate *validator.Validate
}

func NewHandler(svc Service, validate *validator.Validate) *Handler {
	return &Handler{
		svc:      svc,
		validate: validate,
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

	user, err := h.svc.Register(r.Context(), payload)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			utils.WriteError(w, http.StatusConflict, "email already exists")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	userResponse := ToUserResponse(*user)

	if err := utils.WriteJson(w, http.StatusCreated, userResponse); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
}
