package controller

import (
	"context"
	"net/http"

	"github.com/mmaglione1/geekit/backend/internal/domain"
	"github.com/mmaglione1/geekit/backend/internal/httpapi"
	"github.com/mmaglione1/geekit/backend/internal/service"
)

// AuthUseCase define las operaciones de autenticación que consume AuthController.
type AuthUseCase interface {
	Register(ctx context.Context, in service.RegisterInput) (service.AuthResult, error)
	Login(ctx context.Context, in service.LoginInput) (service.AuthResult, error)
	Me(ctx context.Context, userID string) (domain.User, error)
}

// AuthController expone los endpoints HTTP de registro, login y usuario actual.
type AuthController struct {
	auth AuthUseCase
}

// NewAuthController construye un AuthController con su servicio inyectado.
func NewAuthController(auth AuthUseCase) *AuthController {
	return &AuthController{auth: auth}
}

type registerRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register maneja POST /auth/register.
func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	res, err := c.auth.Register(r.Context(), service.RegisterInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	_ = httpapi.WriteJSON(w, http.StatusCreated, res)
}

// Login maneja POST /auth/login.
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	res, err := c.auth.Login(r.Context(), service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	_ = httpapi.WriteJSON(w, http.StatusOK, res)
}

// Me maneja GET /auth/me (requiere JWT válido).
func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	info, ok := httpapi.AuthInfoFromContext(r.Context())
	if !ok {
		httpapi.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	user, err := c.auth.Me(r.Context(), info.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	_ = httpapi.WriteJSON(w, http.StatusOK, user)
}
