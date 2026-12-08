# EchoBox 代码与工程规范

## 1. Go 后端规范（`backend/`）

- **标准库优先**：HTTP 服务使用 Go 1.24+ 标准库 `net/http`（支持方法路由如 `GET /health`），避免引入重型 Web 框架。
- **包边界清晰**：
  - `cmd/echobox-server/` 仅负责读取配置、组装依赖与优雅启停（`SIGINT`/`SIGTERM`）。
  - `internal/httpapi/` 负责路由注册、请求参数校验、响应序列化与错误映射，不直接依赖环境变量。
- **可测试性与并发安全**：
  - 核心测试采用 table-driven tests。
  - 每次提交前必须通过 `go vet ./...` 与 `go test -race -v ./...`。
- **JSON 响应**：统一显式设置 `Content-Type: application/json; charset=utf-8`，禁止隐式忽略编码错误。

## 2. Android 客户端规范（`android/`）

- **架构与状态流**：
  - 完整移动客户端规范见 [docs/client-spec/README.md](client-spec/README.md)。Day 1 最小骨架采用 `UI -> ViewModel -> Repository` 单向数据流（`StateFlow<UiState>`）；自 L0 Day 2 起，所有新增业务模块须遵循 `Feature-First + 4 层架构`（`feature/<name>/{domain,data,presentation,ui}`）与 `UiState` / `UiIntent` / `UiEffect` 约定。
  - UI 组件只接收不可变状态与回调，不直接持有 `OkHttpClient`、`Room` 或网络/数据库细节。
- **GuardStandardsTest 自动化守卫**（见 [GuardStandardsTest.kt](../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt)）：
  - **双语文案对称性**：所有用户可见文本必须声明在 `res/values/strings.xml` 与 `res/values-en/strings.xml`，由 `GuardStandardsTest` 校验键集合完全一致；`.kt` 代码中禁止硬编码文案由 Code Review 配合把关。
  - **契约样本对齐**：使用 `health_ok.json` 校验 DTO 反序列化，禁止漂移。
  - **Design Tokens 对齐**：校验 `EchoBoxTokenSpec`（[EchoBoxTokens.kt](../android/app/src/main/java/com/echobox/app/core/designsystem/EchoBoxTokens.kt)）与 `contracts/client/design-tokens.json` 逐项一致。
  - **分层 import 边界**：禁止 `domain/` 导入 `android.`/`androidx.`/`okhttp3.`，禁止 `ui/` 导入 `okhttp3.`/`androidx.room.`/`retrofit2.`，禁止 `core/designsystem/` 导入 `okhttp3.`/`androidx.room.`。
- **JSON 与网络**：
  - 使用 `kotlinx.serialization`（显式配置 `ignoreUnknownKeys = false`）建模契约 DTO，与 `contracts/fixtures/` 保持字段对齐。
  - 单元测试使用 `MockWebServer` 注入基础 URL，禁止单测访问外网。
- **基础配置**：`minSdk = 26`、`compileSdk = 34`、`targetSdk = 34`、`Java 17`。

## 3. 跨端契约规范（`contracts/`）

- **单一事实源**：所有 HTTP/SSE 接口与客户端视觉规范须先更新 `contracts/openapi.yaml`、`contracts/fixtures/*.json` / `*.sse` 或 `contracts/client/design-tokens.json`，再各自修改 Go 与客户端实现。
- **双端消费同一 Fixture**：Go 单测与 Android 单测均通过相对路径直接读取 `contracts/fixtures/`，保证字段增删或类型漂移可立即在任一端单测阶段暴露。

## 4. Git 提交与反幻觉规范

- **Conventional Commits**：`<type>(<scope>): <subject>`，常用 `<type>` 包括 `feat`、`fix`、`docs`、`test`、`refactor`、`ci`、`chore`（如 `feat(health): initialize monorepo and day 1 health loop`、`docs(roadmap): update l1 tasks`）。
- **Commit Body 必填三段**：`Red-Before-Green`、`Verification`、`Uncovered / Risks`（详见 [AGENTS.md](../AGENTS.md)）。
