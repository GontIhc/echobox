# 子系统架构：Backend（Go）

## 职责定位

`backend/` 承担 EchoBox 的核心持久化存储、全文检索、API 服务以及后续的轻量 LLM Gateway。

## Day 1 当前状态（L0 骨架）

- **语言与模块**：Go 1.24+，模块路径 `github.com/GontIhc/echobox/backend`。
- **入口**：`cmd/echobox-server/main.go`
  - 配置环境变量：`ECHOBOX_ADDR`（默认 `:8080`）、`ECHOBOX_VERSION`（默认 `0.1.0-dev`）。
  - 支持 `SIGINT` / `SIGTERM` 优雅关闭 `http.Server`。
- **HTTP 层**：`internal/httpapi/`
  - `GET /health`：返回符合 `contracts/openapi.yaml` 的 `HealthResponse` JSON。
  - 非 `GET` 请求返回 `405 Method Not Allowed`。

## 演进规划（L0 Day 2 -> L2）

- **L0 Day 2**：引入纯 Go SQLite 驱动 `modernc.org/sqlite`，新增 `internal/store/` 管理建表迁移与灵感笔记 CRUD。
- **L1**：接入 SQLite FTS5 虚拟表支持中文分词/全文检索与标签过滤、增量同步接口（支持移动端离线 Outbox 幂等重放）。
- **L2**：新增 `internal/llm/` 轻量网关，封装 OpenAI 兼容 `/chat/completions`、SSE 流式透传与 Tool Calling（检索本地笔记并引用回溯）。
