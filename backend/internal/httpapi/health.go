package httpapi

import "time"

// 默认服务名与版本号，当调用方未在 Config 中显式指定时使用
const defaultServiceName = "echobox-backend"
const defaultVersion = "0.1.0-dev"

// Config configures the HTTP API handler.
// 用于在初始化路由时注入服务名、版本号、时间函数及笔记存储（方便单元测试注入）。
type Config struct {
	Service string
	Version string
	Now     func() time.Time
	Notes   NoteStore
}

// HealthResponse defines the GET /health JSON payload matching contracts/openapi.yaml.
// 结构体字段与 JSON tag 必须与跨端契约 contracts/openapi.yaml 保持严格一致。
type HealthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp"`
}
