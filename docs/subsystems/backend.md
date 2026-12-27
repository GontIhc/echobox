# 子系统架构：Backend（Go）

## 职责定位

`backend/` 承担 EchoBox 的核心持久化存储、全文检索、API 服务以及后续的轻量 LLM Gateway。

## 当前状态（L1 Day 6–7 已完成）

- **语言与模块**：Go `1.24.0`（与 CI Go 1.24 基线对齐），模块路径 `github.com/GontIhc/echobox/backend`，纯 Go SQLite 驱动锁定为 `modernc.org/sqlite v1.44.3`（零 CGO，内置 FTS5 与 `json_each`）。
- **入口**：`cmd/echobox-server/main.go`
  - 声明包级 `buildVersion`（默认 `0.1.0-dev`，供发布流水线通过 `-ldflags "-X main.buildVersion=<version>"` 注入）。
  - 配置环境变量：`ECHOBOX_ADDR`（默认 `:8080`）、`ECHOBOX_VERSION`（默认 `buildVersion`）、`ECHOBOX_DB_PATH`（默认 `echobox.db`）。
  - 启动时调用 `store.OpenSQLite(dbPath, nil)` 完成建表、列迁移、FTS5 虚表与触发器初始化，并在进程退出时优雅关闭连接。
  - `http.Server` 默认设置 `ReadHeaderTimeout: 5 * time.Second`，监听 `SIGINT` / `SIGTERM` 后以 `5 * time.Second` 超时优雅关闭。
- **存储层**：`internal/store/`（`note.go`、`sqlite.go`）
  - 定义 `Note` 模型（含可选 `ClientID` 及 `Status`、`Pinned`、`Tags`）、`NoteUpdate`、`NoteFilter` 与哨兵错误（`ErrInvalidContent`、`ErrInvalidClientID`、`ErrInvalidStatus`、`ErrInvalidTag`、`ErrInvalidSearchQuery`、`ErrNoteNotFound`、`ErrEmptyUpdate`）。
  - `OpenSQLite` 自动迁移旧库列（`client_id`、`status`、`pinned`、`tags_json`、`tags_text`），建立 `notes_fts`（`fts5` + `unicode61` 外部内容表）与 `AFTER INSERT/DELETE/UPDATE` 触发器，首次建表自动 `rebuild`。
  - 提供 `CreateNoteIdempotentWithTags`、`UpdateNote`、`ListNotesFiltered`（置顶优先、创建时间倒序）与 `SearchNotes`（双引号安全转义 FTS5 + `bm25` 排序，未命中时回退参数化 `LIKE ... ESCAPE '\'` 覆盖中文子串与特殊符号）。
- **HTTP 层**：`internal/httpapi/`（`server.go`、`health.go`、`notes.go`、`errors.go`）
  - 中间件链：`withRequestID(withJSONErrorEnvelope(mux))`，统一输出 `ErrorResponse` JSON。
  - `GET /health`：返回 `HealthResponse` JSON。
  - `POST /notes`：支持 `client_id` 幂等写入（新建 `201`，重放 `200`）与可选 `tags`。
  - `GET /notes`：支持 `updated_after`、`status`、`tag`、`pinned` 过滤。
  - `GET /notes/search`：FTS5 全文检索（空查询返回 `{"items":[]}`，超 512 字符返回 `400 INVALID_ARGUMENT`）。
  - `PATCH /notes/{id}`：更新 `status`/`pinned`/`tags`（不存在返回 `404 NOT_FOUND`）。
- **发布流水线**：[.github/workflows/release.yml](../../.github/workflows/release.yml) 在推送 `v*` Tag 时自动执行 `go vet` / `go test -race` 并交叉编译 5 平台 `CGO_ENABLED=0` 静态二进制。
- **测试体系**：
  - [internal/store/sqlite_test.go](../../backend/internal/store/sqlite_test.go)：覆盖 CRUD、幂等并发、`updated_after`、状态/置顶/标签更新、FTS5 触发器同步、中文/特殊字符/20KB 长文本/513 字符边界与 12 写 6 读 `-race` 并发。
  - [internal/httpapi/server_test.go](../../backend/internal/httpapi/server_test.go)、[internal/httpapi/notes_test.go](../../backend/internal/httpapi/notes_test.go) 与 [internal/httpapi/errors_test.go](../../backend/internal/httpapi/errors_test.go)：覆盖全部路由与共享契约守卫（含 `TestContractSearchAndUpdateFixtureGuard`）。
  - 提交前统一执行 `go vet ./...` 与 `go test -race -v ./...`。

## 演进规划（L1 Day 8+ -> L3）

- **L1 Day 8–10**：多 `git worktree` 并发演练与首次独立 Review Agent 变异验证。
- **L2**：新增 `internal/llm/` 轻量网关，封装 OpenAI 兼容 `/v1/chat/completions`、SSE 流式透传与 Tool Calling（检索本地笔记并引用回溯）。
- **L3**：接入后端静态二进制体积阈值守卫、核心同步/检索变异测试演练、Docker / Systemd 自托管说明与完整发布演练（详见 [ROADMAP.md](../../ROADMAP.md)）。
