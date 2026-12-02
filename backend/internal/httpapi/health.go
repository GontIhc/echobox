package httpapi

import "time"

const defaultServiceName = "echobox-backend"
const defaultVersion = "0.1.0-dev"

// Config configures the HTTP API handler.
type Config struct {
	Service string
	Version string
	Now     func() time.Time
}

// HealthResponse defines the GET /health JSON payload matching contracts/openapi.yaml.
type HealthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp"`
}
