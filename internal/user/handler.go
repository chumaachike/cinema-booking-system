package user

import (
	"errors"
	"net/http"

	"github.com/chumaachike/cinema-booking-system/internal/utils"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	svc      *UserService
	validate *validator.Validate
}

func NewHandler(svc *UserService, validate *validator.Validate) *Handler {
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
			utils.WriteError(w, http.StatusConflict, err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
	}
	userResponse := ToUserResponse(*user)

	if err := utils.WriteJson(w, http.StatusCreated, userResponse); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
}
