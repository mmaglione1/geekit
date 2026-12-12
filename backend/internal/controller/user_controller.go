package controller

import (
	"context"
	"net/http"

	"github.com/mmaglione1/geekit/backend/internal/httpapi"
	"github.com/mmaglione1/geekit/backend/internal/service"
)

// UserUseCase define las operaciones de usuario que consume UserController.
type UserUseCase interface {
	CompleteOnboarding(ctx context.Context, userID, rawUsername string) (service.AuthResult, error)
}

// UserController expone los endpoints HTTP del usuario autenticado.
type UserController struct {
	users UserUseCase
}

// NewUserController construye un UserController con su servicio inyectado.
func NewUserController(users UserUseCase) *UserController {
	return &UserController{users: users}
}

type onboardingRequest struct {
	Username string `json:"username"`
}

// CompleteOnboarding maneja PATCH /users/me/onboarding para asignar el username inicial.
func (c *UserController) CompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	info, ok := httpapi.AuthInfoFromContext(r.Context())
	if !ok {
		httpapi.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	var req onboardingRequest
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	res, err := c.users.CompleteOnboarding(r.Context(), info.UserID, req.Username)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	_ = httpapi.WriteJSON(w, http.StatusOK, res)
}
