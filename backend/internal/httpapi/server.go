package httpapi

import (
	"encoding/json"
	"net/http"
	"time"
)

// NewHandler creates the HTTP handler for the EchoBox backend API.
// 统一注册所有 HTTP 路由；未传入的配置项会自动填充默认值。
func NewHandler(cfg Config) http.Handler {
	service := cfg.Service
	if service == "" {
		service = defaultServiceName
	}
	version := cfg.Version
	if version == "" {
		version = defaultVersion
	}
	// 默认使用系统当前时间；测试时可注入固定时间函数以保证断言稳定
	now := cfg.Now
	if now == nil {
		now = time.Now
	}

	mux := http.NewServeMux()
	// Go 1.22+ 支持在路由模式中直接写 HTTP 方法，非 GET 请求会自动返回 405 Method Not Allowed
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		payload := HealthResponse{
			Status:    "ok",
			Service:   service,
			Version:   version,
			Timestamp: now().UTC().Format(time.RFC3339), // 统一输出 UTC 的 RFC3339 时间格式
		}
		writeJSON(w, http.StatusOK, payload)
	})

	registerNotesRoutes(mux, cfg.Notes)

	return withRequestID(withJSONErrorEnvelope(mux))
}

// writeJSON 将任意数据结构序列化为 JSON 并写入 HTTP 响应，同时附带标准 Content-Type 头。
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
