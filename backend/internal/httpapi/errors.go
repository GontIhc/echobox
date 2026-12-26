package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// RequestIDHeader is the HTTP header used to carry or echo a request correlation ID.
const RequestIDHeader = "X-Request-Id"

// Unified error codes returned in ErrorResponse.Code matching contracts/openapi.yaml.
const (
	ErrCodeInvalidArgument    = "INVALID_ARGUMENT"
	ErrCodeNotFound           = "NOT_FOUND"
	ErrCodeMethodNotAllowed   = "METHOD_NOT_ALLOWED"
	ErrCodeServiceUnavailable = "SERVICE_UNAVAILABLE"
	ErrCodeInternal           = "INTERNAL_ERROR"
)

const maxRequestIDLength = 128

// ErrorResponse defines the unified JSON error envelope matching contracts/openapi.yaml.
type ErrorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

type requestIDContextKey struct{}

// withRequestID validates and propagates an incoming X-Request-Id header or generates a new one.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := resolveRequestID(r.Header.Get(RequestIDHeader))
		w.Header().Set(RequestIDHeader, reqID)
		ctx := context.WithValue(r.Context(), requestIDContextKey{}, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func resolveRequestID(raw string) string {
	if !strings.ContainsAny(raw, "\r\n") {
		trimmed := strings.TrimSpace(raw)
		if len(trimmed) > 0 && len(trimmed) <= maxRequestIDLength {
			return trimmed
		}
	}
	return generateRequestID()
}

func generateRequestID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("req_%d", time.Now().UTC().UnixNano())
	}
	return "req_" + hex.EncodeToString(buf[:])
}

func requestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDContextKey{}).(string); ok && id != "" {
		return id
	}
	return generateRequestID()
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	reqID := requestIDFromContext(r.Context())
	w.Header().Set(RequestIDHeader, reqID)
	writeJSON(w, status, ErrorResponse{
		Code:      code,
		Message:   message,
		RequestID: reqID,
	})
}

// withJSONErrorEnvelope converts non-JSON error responses (such as http.ServeMux default 404/405)
// into the unified ErrorResponse JSON format while preserving response headers like Allow.
func withJSONErrorEnvelope(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped := &errorEnvelopeWriter{
			ResponseWriter: w,
			req:            r,
		}
		next.ServeHTTP(wrapped, r)
	})
}

type errorEnvelopeWriter struct {
	http.ResponseWriter
	req         *http.Request
	wroteHeader bool
	intercepted bool
}

func (w *errorEnvelopeWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true

	contentType := strings.ToLower(w.Header().Get("Content-Type"))
	if status >= 400 && !strings.HasPrefix(contentType, "application/json") {
		w.intercepted = true
		code, message := mapStatusToError(status)
		reqID := requestIDFromContext(w.req.Context())
		body, err := json.Marshal(ErrorResponse{
			Code:      code,
			Message:   message,
			RequestID: reqID,
		})
		if err != nil {
			body = []byte(`{"code":"INTERNAL_ERROR","message":"internal server error","request_id":"` + reqID + `"}`)
		}
		w.Header().Del("Content-Length")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set(RequestIDHeader, reqID)
		w.ResponseWriter.WriteHeader(status)
		_, _ = w.ResponseWriter.Write(append(body, '\n'))
		return
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *errorEnvelopeWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if w.intercepted {
		return len(p), nil
	}
	return w.ResponseWriter.Write(p)
}

func mapStatusToError(status int) (string, string) {
	switch status {
	case http.StatusBadRequest:
		return ErrCodeInvalidArgument, http.StatusText(status)
	case http.StatusNotFound:
		return ErrCodeNotFound, "resource not found"
	case http.StatusMethodNotAllowed:
		return ErrCodeMethodNotAllowed, "method not allowed"
	case http.StatusServiceUnavailable:
		return ErrCodeServiceUnavailable, http.StatusText(status)
	default:
		msg := http.StatusText(status)
		if msg == "" {
			msg = "internal server error"
		}
		return ErrCodeInternal, msg
	}
}
