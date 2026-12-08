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

// TestHealthEndpoint 验证 GET /health 能正确返回 200 状态码、JSON 头及预期字段值。
func TestHealthEndpoint(t *testing.T) {
	// 注入固定时间，避免测试受当前系统时钟影响
	fixedTime := time.Date(2026, 12, 2, 8, 30, 0, 0, time.UTC)
	handler := httpapi.NewHandler(httpapi.Config{
		Version: "0.1.0-test",
		Now:     func() time.Time { return fixedTime },
	})

	// 使用 httptest 构造内存中的请求与响应记录器，无需真正监听端口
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

// TestHealthMethodNotAllowed 验证非 GET 请求访问 /health 时会返回 405 Method Not Allowed。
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

// TestContractHealthFixtureGuard 是跨端契约守卫测试：
// 确保 Go 后端实际输出的 JSON 字段集合，与 contracts/fixtures/health_ok.json 及 openapi.yaml 完全一致，防止前后端字段漂移。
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

	// 比对排序后的 JSON key 列表，确保没有漏字段或多出未约定字段
	fixtureKeys := sortedKeys(fixtureMap)
	responseKeys := sortedKeys(responseMap)
	if !reflect.DeepEqual(responseKeys, fixtureKeys) {
		t.Fatalf("response JSON keys %v != contract fixture keys %v", responseKeys, fixtureKeys)
	}
}

// sortedKeys 提取 map 的所有键并按字典序排序，便于稳定比对。
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
