# EchoBox 代码与工程规范

## 1. Go 后端规范（`backend/`）

- **标准库优先**：HTTP 服务使用 Go 1.24+ 标准库 `net/http`（支持方法路由如 `GET /health`），避免引入重型 Web 框架。
- **包边界清晰**：
  - `cmd/echobox-server/` 仅负责读取配置、组装依赖与优雅启停（`SIGINT`/`SIGTERM`）。
  - `internal/httpapi/` 负责路由注册、请求参数校验、响应序列化与错误映射，不直接依赖环境变量。
- **可测试性与并发安全**：
  - 核心测试采用 table-driven tests；
  - 每次提交前必须通过 `go vet ./...` 与 `go test -race -v ./...`。
- **JSON 响应**：统一显式设置 `Content-Type: application/json; charset=utf-8`，禁止隐式忽略编码错误。

## 2. Android 客户端规范（`android/`）

- **架构与状态流**：
  - 采用单向数据流（UI -> ViewModel -> Repository），界面状态统一通过 `StateFlow<UiState>` 暴露。
  - UI 组件只接收不可变状态与回调，不直接持有 `OkHttpClient` 或网络细节。
- **禁止硬编码文案**：
  - 所有用户可见文本（标题、按钮、状态提示、错误前缀）必须声明在 `res/values/strings.xml` 与 `res/values-en/strings.xml`，由 `GuardStandardsTest` 强制校验双语键集合完全一致。
- **JSON 与网络**：
  - 使用 `kotlinx.serialization` 显式建模契约 DTO，与 `contracts/fixtures/` 保持字段对齐。
  - 单元测试使用 `MockWebServer` 注入基础 URL，禁止单测访问外网。
- **基础配置**：`minSdk = 26`、`compileSdk = 34`、`targetSdk = 34`、`Java 17`。

## 3. 跨端契约规范（`contracts/`）

- **单一事实源**：所有 HTTP/SSE 接口须先更新 `contracts/openapi.yaml` 及 `contracts/fixtures/*.json`，再各自修改 Go 与 Kotlin 实现。
- **双端消费同一 Fixture**：Go 单测与 Android 单测均通过相对路径直接读取 `contracts/fixtures/`，保证字段增删或类型漂移可立即在任一端单测阶段暴露。

## 4. Git 提交与反幻觉规范

- **Conventional Commits**：`<type>(<scope>): <subject>`（如 `feat(health): initialize monorepo and day 1 health loop`、`docs(roadmap): update l1 tasks`）。
- **Commit Body 必填三段**：`Red-Before-Green`、`Verification`、`Uncovered / Risks`（详见 [AGENTS.md](../AGENTS.md)）。
