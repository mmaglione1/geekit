package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/mmaglione1/geekit/backend/internal/httpapi"
)

// Pinger abstrae la verificación de conectividad con la base de datos.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthController expone el endpoint de salud del servicio.
type HealthController struct {
	db Pinger
}

// NewHealthController construye un HealthController con la dependencia de base de datos inyectada.
func NewHealthController(db Pinger) *HealthController {
	return &HealthController{db: db}
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Check responde con el estado del servidor y de la conexión a PostgreSQL.
func (h *HealthController) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		_ = httpapi.WriteJSON(w, http.StatusServiceUnavailable, healthResponse{
			Status:   "degraded",
			Database: "down",
		})
		return
	}

	_ = httpapi.WriteJSON(w, http.StatusOK, healthResponse{
		Status:   "ok",
		Database: "up",
	})
}
