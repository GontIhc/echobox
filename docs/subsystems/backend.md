# 子系统架构：Backend（Go）

## 职责定位

`backend/` 承担 EchoBox 的核心持久化存储、全文检索、API 服务以及后续的轻量 LLM Gateway。

## 当前状态（L1 Day 4–5 已完成）

- **语言与模块**：Go `1.24.0`（与 CI Go 1.24 基线对齐），模块路径 `github.com/GontIhc/echobox/backend`，纯 Go SQLite 驱动锁定为 `modernc.org/sqlite v1.44.3`（零 CGO，便于后续跨平台构建）。
- **入口**：`cmd/echobox-server/main.go`
  - 声明包级 `buildVersion`（默认 `0.1.0-dev`，供发布流水线通过 `-ldflags "-X main.buildVersion=<version>"` 注入）。
  - 配置环境变量：`ECHOBOX_ADDR`（默认 `:8080`）、`ECHOBOX_VERSION`（默认 `buildVersion`）、`ECHOBOX_DB_PATH`（默认 `echobox.db`）。
  - 启动时调用 `store.OpenSQLite(dbPath, nil)` 完成建表迁移并在进程退出时优雅关闭连接。
  - `http.Server` 默认设置 `ReadHeaderTimeout: 5 * time.Second`，监听 `SIGINT` / `SIGTERM` 后以 `5 * time.Second` 超时优雅关闭。
- **存储层**：`internal/store/`（`note.go`、`sqlite.go`）
  - 定义 `Note` 模型（含可选 `ClientID`）、`ErrInvalidContent` 与 `ErrInvalidClientID`；`OpenSQLite` 设置 `SetMaxOpenConns(1)` 与 `PRAGMA busy_timeout = 5000`，初始化 `notes` 表、兼容旧库自动 `ALTER TABLE` 补齐 `client_id` 列，并建立 `idx_notes_created_at`、`idx_notes_updated_at` 与 `UNIQUE` 部分索引 `idx_notes_client_id`（`WHERE client_id IS NOT NULL`）。
  - 提供 `CreateNoteIdempotent`（校验内容与 `client_id` 合法性，支持幂等重放与并发唯一冲突回查）、`CreateNote`、`ListNotesUpdatedAfter`（按 UTC RFC3339 过滤 `updated_at > updatedAfter`）与 `ListNotes`（按 `created_at DESC, rowid DESC` 倒序返回，空表返回非 nil 空切片）。
- **HTTP 层**：`internal/httpapi/`（`server.go`、`health.go`、`notes.go`、`errors.go`）
  - 暴露 `NewHandler(cfg Config)` 与 `Config{Service, Version, Now, Notes}`（未传 `Service` 时默认 `"echobox-backend"`，未传 `Now` 时使用 `time.Now`）。
  - 中间件链：`withRequestID(withJSONErrorEnvelope(mux))`：
    - `withRequestID` 校验并透传合法的 `X-Request-Id` 请求头（拒绝 `\r`/`\n` 与超长值），缺失或非法时用 `crypto/rand` 生成 `req_<hex>` 并回写响应头与上下文。
    - `withJSONErrorEnvelope` 将非 JSON 错误响应（如 `http.ServeMux` 默认 `text/plain` 404/405）统一转换为 `ErrorResponse` JSON，并保留 `Allow`、`X-Request-Id` 等响应头。
  - 统一错误信封 `ErrorResponse`（`code`、`message`、`request_id`），错误码常量：`INVALID_ARGUMENT`、`NOT_FOUND`、`METHOD_NOT_ALLOWED`、`SERVICE_UNAVAILABLE`、`INTERNAL_ERROR`。
  - `GET /health`：返回符合 [contracts/openapi.yaml](../../contracts/openapi.yaml) 的 `HealthResponse` JSON，统一显式设置 `Content-Type: application/json; charset=utf-8`。
  - `POST /notes`：使用 `DisallowUnknownFields()` 与尾随 token 检查严格解析 `CreateNoteRequest`（含可选 `client_id`），新建返回 `201 Created`、幂等重放返回 `200 OK`；非法输入返回 `400 Bad Request`（`ErrorResponse`）。
  - `GET /notes`：支持可选 `updated_after`（RFC3339）增量拉取过滤，返回 `200 OK` 与 `NotesListResponse`（`{"items": [...]}`）；非法时间戳返回 `400 INVALID_ARGUMENT`。
  - 未匹配路径返回 `404 Not Found`，非支持方法返回 `405 Method Not Allowed`，均返回 `ErrorResponse` JSON。
- **发布流水线**：[.github/workflows/release.yml](../../.github/workflows/release.yml) 在推送 `v*` Tag 时自动执行 `go vet` / `go test -race` 并交叉编译 `CGO_ENABLED=0` 静态二进制（`linux/amd64`、`linux/arm64`、`darwin/amd64`、`darwin/arm64`、`windows/amd64`），附带 `SHA256SUMS.txt` 与中英双语 Release Notes（含 `-` 后缀走 Latest 预发布通道，其余走 Stable 正式通道）。
- **测试体系**：
  - [internal/store/sqlite_test.go](../../backend/internal/store/sqlite_test.go)：覆盖建表读写倒序、空/空白内容拒绝、12 协程并发写入、`client_id` 幂等与并发防重、`updated_after` 时区增量过滤。
  - [internal/httpapi/server_test.go](../../backend/internal/httpapi/server_test.go)、[internal/httpapi/notes_test.go](../../backend/internal/httpapi/notes_test.go) 与 [internal/httpapi/errors_test.go](../../backend/internal/httpapi/errors_test.go)：覆盖 `/health` 与 `/notes` 端到端测试、幂等重放（201/200）、增量拉取与 400 校验、统一错误信封（400/404/405/503）、`X-Request-Id` 透传与非法值过滤，以及双端共享契约守卫 `TestContractHealthFixtureGuard`、`TestContractNotesFixtureGuard`、`TestContractNotesIdempotentFixtureGuard`、`TestContractErrorFixtureGuard`。
  - 提交前统一执行 `go vet ./...` 与 `go test -race -v ./...`。

## 演进规划（L1 Day 6+ -> L3）

- **L1 Day 6–7**：接入 SQLite FTS5 虚拟表支持全文检索、收件箱/置顶/归档状态流转与标签管理。
- **L2**：新增 `internal/llm/` 轻量网关，封装 OpenAI 兼容 `/v1/chat/completions`、SSE 流式透传与 Tool Calling（检索本地笔记并引用回溯）。
- **L3**：接入后端静态二进制体积阈值守卫、核心同步/检索变异测试演练、Docker / Systemd 自托管说明与完整发布演练（详见 [ROADMAP.md](../../ROADMAP.md)）。
