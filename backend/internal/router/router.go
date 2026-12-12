package router

import (
	"log/slog"
	"net/http"

	"github.com/mmaglione1/geekit/backend/internal/controller"
	"github.com/mmaglione1/geekit/backend/internal/httpapi"
)

// Dependencies agrupa las dependencias que necesita el router para registrar rutas y middlewares.
type Dependencies struct {
	Logger        *slog.Logger
	Pinger        controller.Pinger
	AllowedOrigin string
	Auth          controller.AuthUseCase
	Users         controller.UserUseCase
	ParseToken    httpapi.TokenParserFunc
}

// New configura las rutas HTTP, conecta los controllers y aplica la cadena global de middlewares.
func New(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	health := controller.NewHealthController(deps.Pinger)
	authCtrl := controller.NewAuthController(deps.Auth)
	userCtrl := controller.NewUserController(deps.Users)

	requireAuth := httpapi.Authenticate(deps.ParseToken)

	// Rutas públicas
	mux.HandleFunc("GET /health", health.Check)
	mux.HandleFunc("POST /auth/register", authCtrl.Register)
	mux.HandleFunc("POST /auth/login", authCtrl.Login)

	// Rutas autenticadas (permitidas incluso antes de completar el onboarding)
	mux.Handle("GET /auth/me", requireAuth(http.HandlerFunc(authCtrl.Me)))
	mux.Handle("PATCH /users/me/onboarding", requireAuth(http.HandlerFunc(userCtrl.CompleteOnboarding)))

	return httpapi.Chain(
		mux,
		httpapi.Recover(deps.Logger),
		httpapi.Logger(deps.Logger),
		httpapi.CORS(deps.AllowedOrigin),
	)
}
