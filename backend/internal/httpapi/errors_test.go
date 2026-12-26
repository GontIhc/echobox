package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/GontIhc/echobox/backend/internal/httpapi"
)

func decodeErrorResponse(t *testing.T, rec *httptest.ResponseRecorder) httpapi.ErrorResponse {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json; body=%s", ct, rec.Body.String())
	}
	var got httpapi.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal ErrorResponse failed: %v; body=%s", err, rec.Body.String())
	}
	return got
}

func TestErrorEnvelopeOnBadRequest(t *testing.T) {
	handler := newNotesTestHandler(t, nil)

	cases := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ""},
		{name: "malformed json", body: `{"content":`},
		{name: "unknown field", body: `{"content":"hi","extra":1}`},
		{name: "trailing json", body: `{"content":"hi"}{"content":"extra"}`},
		{name: "empty content", body: `{"content":""}`},
		{name: "whitespace content", body: `{"content":"   \n\t"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("POST /notes (%s) status = %d, want %d; body=%s",
					tc.name, rec.Code, http.StatusBadRequest, rec.Body.String())
			}

			got := decodeErrorResponse(t, rec)
			if got.Code != httpapi.ErrCodeInvalidArgument {
				t.Errorf("code = %q, want %q", got.Code, httpapi.ErrCodeInvalidArgument)
			}
			if strings.TrimSpace(got.Message) == "" {
				t.Errorf("message must not be empty")
			}
			if strings.TrimSpace(got.RequestID) == "" {
				t.Errorf("request_id must not be empty")
			}
			if headerID := rec.Header().Get(httpapi.RequestIDHeader); headerID != got.RequestID {
				t.Errorf("%s header = %q, want %q", httpapi.RequestIDHeader, headerID, got.RequestID)
			}
		})
	}
}

func TestErrorEnvelopePropagatesClientRequestID(t *testing.T) {
	handler := newNotesTestHandler(t, nil)

	// 正常请求应透传合法的 X-Request-Id
	okReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	okReq.Header.Set(httpapi.RequestIDHeader, "req_client_123")
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)

	if okRec.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", okRec.Code, http.StatusOK)
	}
	if headerID := okRec.Header().Get(httpapi.RequestIDHeader); headerID != "req_client_123" {
		t.Fatalf("GET /health %s = %q, want %q", httpapi.RequestIDHeader, headerID, "req_client_123")
	}

	// 错误响应应同时在 Header 与 ErrorResponse.RequestID 中透传
	errReq := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":""}`))
	errReq.Header.Set(httpapi.RequestIDHeader, "req_client_123")
	errRec := httptest.NewRecorder()
	handler.ServeHTTP(errRec, errReq)

	if errRec.Code != http.StatusBadRequest {
		t.Fatalf("POST /notes status = %d, want %d", errRec.Code, http.StatusBadRequest)
	}
	got := decodeErrorResponse(t, errRec)
	if got.RequestID != "req_client_123" {
		t.Errorf("ErrorResponse.RequestID = %q, want %q", got.RequestID, "req_client_123")
	}
	if headerID := errRec.Header().Get(httpapi.RequestIDHeader); headerID != "req_client_123" {
		t.Errorf("error %s = %q, want %q", httpapi.RequestIDHeader, headerID, "req_client_123")
	}

	// 含换行或回车的非法 X-Request-Id 应被忽略并重新生成新 ID
	for _, badID := range []string{"bad\r\ninjected", "bad\nvalue", "bad\rvalue"} {
		badReq := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":""}`))
		badReq.Header[httpapi.RequestIDHeader] = []string{badID}
		badRec := httptest.NewRecorder()
		handler.ServeHTTP(badRec, badReq)

		badGot := decodeErrorResponse(t, badRec)
		if badGot.RequestID == "" || badGot.RequestID == badID || strings.ContainsAny(badGot.RequestID, "\r\n") {
			t.Errorf("unsafe request_id %q was not replaced; got %q", badID, badGot.RequestID)
		}
		if headerID := badRec.Header().Get(httpapi.RequestIDHeader); headerID != badGot.RequestID {
			t.Errorf("%s header = %q, want %q", httpapi.RequestIDHeader, headerID, badGot.RequestID)
		}
	}
}

func TestErrorEnvelopeOnNotFoundAndMethodNotAllowed(t *testing.T) {
	handler := httpapi.NewHandler(httpapi.Config{})

	t.Run("404 not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /does-not-exist status = %d, want %d; body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
		got := decodeErrorResponse(t, rec)
		if got.Code != httpapi.ErrCodeNotFound {
			t.Errorf("code = %q, want %q", got.Code, httpapi.ErrCodeNotFound)
		}
		if got.RequestID == "" || rec.Header().Get(httpapi.RequestIDHeader) != got.RequestID {
			t.Errorf("request_id mismatch: body=%q header=%q", got.RequestID, rec.Header().Get(httpapi.RequestIDHeader))
		}
	})

	for _, tc := range []struct {
		name   string
		method string
		path   string
	}{
		{name: "POST /health", method: http.MethodPost, path: "/health"},
		{name: "DELETE /notes", method: http.MethodDelete, path: "/notes"},
	} {
		t.Run("405 "+tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s status = %d, want %d; body=%s", tc.method, tc.path, rec.Code, http.StatusMethodNotAllowed, rec.Body.String())
			}
			if allow := rec.Header().Get("Allow"); allow == "" {
				t.Errorf("%s %s missing Allow header", tc.method, tc.path)
			}
			got := decodeErrorResponse(t, rec)
			if got.Code != httpapi.ErrCodeMethodNotAllowed {
				t.Errorf("code = %q, want %q", got.Code, httpapi.ErrCodeMethodNotAllowed)
			}
			if got.RequestID == "" || rec.Header().Get(httpapi.RequestIDHeader) != got.RequestID {
				t.Errorf("request_id mismatch: body=%q header=%q", got.RequestID, rec.Header().Get(httpapi.RequestIDHeader))
			}
		})
	}
}

func TestErrorEnvelopeOnStoreUnavailable(t *testing.T) {
	handler := httpapi.NewHandler(httpapi.Config{Notes: nil})

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/notes", body: ""},
		{method: http.MethodPost, path: "/notes", body: `{"content":"hello"}`},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("%s %s status = %d, want %d; body=%s", tc.method, tc.path, rec.Code, http.StatusServiceUnavailable, rec.Body.String())
			}
			got := decodeErrorResponse(t, rec)
			if got.Code != httpapi.ErrCodeServiceUnavailable {
				t.Errorf("code = %q, want %q", got.Code, httpapi.ErrCodeServiceUnavailable)
			}
			if got.RequestID == "" || rec.Header().Get(httpapi.RequestIDHeader) != got.RequestID {
				t.Errorf("request_id mismatch: body=%q header=%q", got.RequestID, rec.Header().Get(httpapi.RequestIDHeader))
			}
		})
	}
}

func TestContractErrorFixtureGuard(t *testing.T) {
	fixturePath := filepath.Join("..", "..", "..", "contracts", "fixtures", "error_bad_request.json")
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
	if !strings.Contains(string(openapiBytes), "ErrorResponse:") {
		t.Fatalf("openapi.yaml does not define ErrorResponse schema")
	}

	handler := newNotesTestHandler(t, nil)
	req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":""}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /notes status = %d, want %d; body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}

	var respMap map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &respMap); err != nil {
		t.Fatalf("unmarshal response map: %v", err)
	}

	fixtureKeys := sortedKeys(fixtureMap)
	respKeys := sortedKeys(respMap)
	if !reflect.DeepEqual(respKeys, fixtureKeys) {
		t.Fatalf("error response JSON keys %v != contract fixture keys %v", respKeys, fixtureKeys)
	}
}
