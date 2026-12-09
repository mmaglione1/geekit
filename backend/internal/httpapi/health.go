package httpapi

import (
	"context"
	"net/http"
	"time"
)

// Pinger abstrae la verificación de conectividad con la base de datos.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler expone el endpoint de salud del servicio.
type HealthHandler struct {
	db Pinger
}

// NewHealthHandler construye un HealthHandler con la dependencia de base de datos inyectada.
func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{db: db}
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Check responde con el estado del servidor y de la conexión a PostgreSQL.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		_ = WriteJSON(w, http.StatusServiceUnavailable, healthResponse{
			Status:   "degraded",
			Database: "down",
		})
		return
	}

	_ = WriteJSON(w, http.StatusOK, healthResponse{
		Status:   "ok",
		Database: "up",
	})
}
