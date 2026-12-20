package handler

import (
	"context"
	"net/http"
	"time"

	"library-api/pkg/response"
)

type DBPinger func(ctx context.Context) error

type HealthHandler struct {
	pingDB DBPinger
}

func NewHealthHandler(ping ...DBPinger) *HealthHandler {
	var fn DBPinger
	if len(ping) > 0 {
		fn = ping[0]
	}
	return &HealthHandler{pingDB: fn}
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC().Format(time.RFC3339)

	if h.pingDB != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := h.pingDB(ctx); err != nil {
			response.JSON(w, http.StatusServiceUnavailable, response.Envelope{
				Success: false,
				Message: "database tidak tersedia",
				Data: map[string]any{
					"status":   "degraded",
					"database": "down",
					"waktu":    now,
				},
			})
			return
		}

		response.Success(w, http.StatusOK, "server berjalan normal", map[string]any{
			"status":   "ok",
			"database": "ok",
			"waktu":    now,
		})
		return
	}

	response.Success(w, http.StatusOK, "server berjalan normal", map[string]any{
		"status": "ok",
		"waktu":  now,
	})
}
