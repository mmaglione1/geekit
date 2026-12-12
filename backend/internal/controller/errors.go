package controller

import (
	"errors"
	"net/http"

	"github.com/mmaglione1/geekit/backend/internal/domain"
	"github.com/mmaglione1/geekit/backend/internal/httpapi"
)

// writeDomainError traduce errores del dominio a códigos HTTP y códigos de error JSON uniformes.
func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials):
		httpapi.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
	case errors.Is(err, domain.ErrOnboardingRequired):
		httpapi.WriteError(w, http.StatusForbidden, "onboarding_required", err.Error())
	case errors.Is(err, domain.ErrNotFound):
		httpapi.WriteError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		httpapi.WriteError(w, http.StatusConflict, "email_already_exists", "email is already registered")
	case errors.Is(err, domain.ErrUsernameAlreadyExists):
		httpapi.WriteError(w, http.StatusConflict, "username_already_exists", "username is already taken")
	case errors.Is(err, domain.ErrOnboardingAlreadyDone):
		httpapi.WriteError(w, http.StatusConflict, "onboarding_already_completed", "onboarding has already been completed")
	default:
		httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "unexpected internal server error")
	}
}
