package domain

import "errors"

var (
	// ErrNotFound indica que el recurso solicitado no existe.
	ErrNotFound = errors.New("resource not found")
	// ErrEmailAlreadyExists indica que el correo ya está registrado.
	ErrEmailAlreadyExists = errors.New("email already exists")
	// ErrUsernameAlreadyExists indica que el username ya está en uso.
	ErrUsernameAlreadyExists = errors.New("username already exists")
	// ErrInvalidCredentials indica email o contraseña incorrectos.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidInput indica un error de validación en los datos de entrada.
	ErrInvalidInput = errors.New("invalid input")
	// ErrOnboardingAlreadyDone indica que el usuario ya completó su onboarding.
	ErrOnboardingAlreadyDone = errors.New("onboarding already completed")
	// ErrOnboardingRequired indica que el usuario debe elegir username antes de operar.
	ErrOnboardingRequired = errors.New("onboarding required")
)
