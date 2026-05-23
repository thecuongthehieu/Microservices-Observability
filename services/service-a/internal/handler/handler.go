package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Handler struct {
	logger        *slog.Logger
	client        *http.Client
	downstreamURL string
}

func New(logger *slog.Logger, client *http.Client, downstreamURL string) *Handler {
	return &Handler{logger: logger, client: client, downstreamURL: downstreamURL}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /chain", h.chain)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) chain(w http.ResponseWriter, r *http.Request) {
	if h.downstreamURL != "" {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, h.downstreamURL+"/chain", nil)
		if err != nil {
			h.logger.ErrorContext(r.Context(), "build downstream request failed", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		resp, err := h.client.Do(req)
		if err != nil {
			h.logger.ErrorContext(r.Context(), "downstream call failed", "error", err)
			http.Error(w, "downstream error", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, "downstream error", resp.StatusCode)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
