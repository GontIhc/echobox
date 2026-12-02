package httpapi

import (
	"encoding/json"
	"net/http"
	"time"
)

// NewHandler creates the HTTP handler for the EchoBox backend API.
func NewHandler(cfg Config) http.Handler {
	service := cfg.Service
	if service == "" {
		service = defaultServiceName
	}
	version := cfg.Version
	if version == "" {
		version = defaultVersion
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		payload := HealthResponse{
			Status:    "ok",
			Service:   service,
			Version:   version,
			Timestamp: now().UTC().Format(time.RFC3339),
		}
		writeJSON(w, http.StatusOK, payload)
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}
