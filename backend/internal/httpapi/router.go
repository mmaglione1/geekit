package httpapi

import (
	"log/slog"
	"net/http"
)

// NewRouter configura las rutas HTTP y aplica la cadena global de middlewares.
func NewRouter(logger *slog.Logger, pinger Pinger, allowedOrigin string) http.Handler {
	mux := http.NewServeMux()
	health := NewHealthHandler(pinger)

	mux.HandleFunc("GET /health", health.Check)

	return Chain(
		mux,
		Recover(logger),
		Logger(logger),
		CORS(allowedOrigin),
	)
}
