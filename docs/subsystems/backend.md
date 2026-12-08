# 子系统架构：Backend（Go）

## 职责定位

`backend/` 承担 EchoBox 的核心持久化存储、全文检索、API 服务以及后续的轻量 LLM Gateway。

## 当前状态（L0 Day 2 已完成）

- **语言与模块**：Go `1.24.0`（与 CI Go 1.24 基线对齐），模块路径 `github.com/GontIhc/echobox/backend`，纯 Go SQLite 驱动锁定为 `modernc.org/sqlite v1.44.3`（零 CGO，便于后续跨平台构建）。
- **入口**：`cmd/echobox-server/main.go`
  - 配置环境变量：`ECHOBOX_ADDR`（默认 `:8080`）、`ECHOBOX_VERSION`（默认 `0.1.0-dev`）、`ECHOBOX_DB_PATH`（默认 `echobox.db`）。
  - 启动时调用 `store.OpenSQLite(dbPath, nil)` 完成建表迁移并在进程退出时优雅关闭连接。
  - `http.Server` 默认设置 `ReadHeaderTimeout: 5 * time.Second`，监听 `SIGINT` / `SIGTERM` 后以 `5 * time.Second` 超时优雅关闭。
- **存储层**：`internal/store/`（`note.go`、`sqlite.go`）
  - 定义 `Note` 模型与 `ErrInvalidContent`；`OpenSQLite` 设置 `SetMaxOpenConns(1)` 与 `PRAGMA busy_timeout = 5000`，自动初始化 `notes` 表及 `idx_notes_created_at` 索引。
  - 提供 `CreateNote`（校验非空内容、`crypto/rand` 生成 `note_<hex>` ID、UTC RFC3339 时间戳）与 `ListNotes`（按 `created_at DESC, rowid DESC` 倒序返回，空表返回非 nil 空切片）。
- **HTTP 层**：`internal/httpapi/`（`server.go`、`health.go`、`notes.go`）
  - 暴露 `NewHandler(cfg Config)` 与 `Config{Service, Version, Now, Notes}`（未传 `Service` 时默认 `"echobox-backend"`，未传 `Now` 时使用 `time.Now`）。
  - `GET /health`：返回符合 [contracts/openapi.yaml](../../contracts/openapi.yaml) 的 `HealthResponse` JSON，统一显式设置 `Content-Type: application/json; charset=utf-8`。
  - `POST /notes`：使用 `DisallowUnknownFields()` 与尾随 token 检查严格解析 `CreateNoteRequest`，校验非空 `content`，成功写入后返回 `201 Created` 与 `Note` JSON；非法输入返回 `400 Bad Request`。
  - `GET /notes`：返回 `200 OK` 与 `NotesListResponse`（`{"items": [...]}`）。
  - 非支持方法返回 `405 Method Not Allowed`。
- **测试体系**：
  - [internal/store/sqlite_test.go](../../backend/internal/store/sqlite_test.go)：覆盖建表读写倒序、空/空白内容拒绝与 12 协程并发写入测试。
  - [internal/httpapi/server_test.go](../../backend/internal/httpapi/server_test.go) & [internal/httpapi/notes_test.go](../../backend/internal/httpapi/notes_test.go)：覆盖 `/health` 与 `/notes` 端到端测试、非法请求 400、405 方法限制及双端共享契约守卫 `TestContractHealthFixtureGuard`、`TestContractNotesFixtureGuard`。
  - 提交前统一执行 `go vet ./...` 与 `go test -race -v ./...`。

## 演进规划（L0 Day 3 -> L3）

- **L0 Day 3**：接入统一错误信封 `ErrorResponse`（`code`、`message`、`request_id`）与 Tag 自动发布流水线。
- **L1**：接入 SQLite FTS5 虚拟表支持中文分词/全文检索与标签过滤、增量同步接口（支持移动端离线 Outbox 幂等重放）。
- **L2**：新增 `internal/llm/` 轻量网关，封装 OpenAI 兼容 `/v1/chat/completions`、SSE 流式透传与 Tool Calling（检索本地笔记并引用回溯）。
- **L3**：接入后端静态二进制体积阈值守卫、核心同步/检索变异测试演练、Docker / Systemd 自托管说明与 Tag 自动发布流水线（详见 [ROADMAP.md](../../ROADMAP.md)）。
