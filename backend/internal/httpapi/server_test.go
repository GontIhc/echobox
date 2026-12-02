package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/GontIhc/echobox/backend/internal/httpapi"
)

func TestHealthEndpoint(t *testing.T) {
	fixedTime := time.Date(2026, 12, 2, 8, 30, 0, 0, time.UTC)
	handler := httpapi.NewHandler(httpapi.Config{
		Version: "0.1.0-test",
		Now:     func() time.Time { return fixedTime },
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	contentType := rec.Header().Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}

	var got httpapi.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response failed: %v; body=%s", err, rec.Body.String())
	}

	if got.Status != "ok" {
		t.Errorf("status = %q, want %q", got.Status, "ok")
	}
	if got.Service != "echobox-backend" {
		t.Errorf("service = %q, want %q", got.Service, "echobox-backend")
	}
	if got.Version != "0.1.0-test" {
		t.Errorf("version = %q, want %q", got.Version, "0.1.0-test")
	}
	if _, err := time.Parse(time.RFC3339, got.Timestamp); err != nil {
		t.Errorf("timestamp %q is not valid RFC3339: %v", got.Timestamp, err)
	}
	if got.Timestamp != "2026-12-02T08:30:00Z" {
		t.Errorf("timestamp = %q, want %q", got.Timestamp, "2026-12-02T08:30:00Z")
	}
}

func TestHealthMethodNotAllowed(t *testing.T) {
	handler := httpapi.NewHandler(httpapi.Config{})

	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/health", nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s /health status = %d, want %d", method, rec.Code, http.StatusMethodNotAllowed)
			}
		})
	}
}

func TestContractHealthFixtureGuard(t *testing.T) {
	fixturePath := filepath.Join("..", "..", "..", "contracts", "fixtures", "health_ok.json")
	fixtureBytes, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read shared fixture %s: %v", fixturePath, err)
	}

	var fixtureMap map[string]any
	if err := json.Unmarshal(fixtureBytes, &fixtureMap); err != nil {
		t.Fatalf("unmarshal shared fixture: %v", err)
	}

	openapiPath := filepath.Join("..", "..", "..", "contracts", "openapi.yaml")
	openapiBytes, err := os.ReadFile(openapiPath)
	if err != nil {
		t.Fatalf("read openapi spec %s: %v", openapiPath, err)
	}
	if !strings.Contains(string(openapiBytes), "/health:") {
		t.Fatalf("openapi.yaml does not define /health path")
	}

	handler := httpapi.NewHandler(httpapi.Config{})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", rec.Code, http.StatusOK)
	}

	var responseMap map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &responseMap); err != nil {
		t.Fatalf("unmarshal response map: %v", err)
	}

	fixtureKeys := sortedKeys(fixtureMap)
	responseKeys := sortedKeys(responseMap)
	if !reflect.DeepEqual(responseKeys, fixtureKeys) {
		t.Fatalf("response JSON keys %v != contract fixture keys %v", responseKeys, fixtureKeys)
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
