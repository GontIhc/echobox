# 子系统架构：Contracts（跨端契约）

## 职责定位

`contracts/` 是 Go 后端与移动端（当前 Android 及未来 iOS）之间唯一的 API 数据结构、状态流转与视觉 Design Tokens 单一事实源，用于从源头消灭联调及跨端复刻时的字段拼写、类型、空值与视觉样式歧义。

## 当前状态（L1 Day 6–7 已完成）

- **目录结构**：
  - [contracts/openapi.yaml](../../contracts/openapi.yaml)：OpenAPI 3.1.0 规范定义。
  - [contracts/fixtures/](../../contracts/fixtures/)：前后端单测直接引用的共享测试样本（当前含 `health_ok.json`、`note_create_request.json`、`note_create_idempotent_request.json`、`note_update_request.json`、`note_ok.json`、`note_idempotent_ok.json`、`notes_list_ok.json`、`notes_search_ok.json`、`error_bad_request.json`；`.sse` 流式样本规划于 L2）。
  - [contracts/client/design-tokens.json](../../contracts/client/design-tokens.json)：采用 W3C DTCG（Design Tokens Community Group）标准格式的跨端视觉规范（Apple HIG 语义色板 Light/Dark、间距、圆角、字体阶梯），兼容 Style Dictionary 生成未来 iOS Swift 代码。
- **已落盘契约清单**：
  - `GET /health` -> `HealthResponse`（错误响应引用 `ErrorResponse`：`405`/`500`）
    - Fixture：[contracts/fixtures/health_ok.json](../../contracts/fixtures/health_ok.json)
    - 必填字段：`status`（`"ok"`）、`service`（`minLength: 1`）、`version`（`minLength: 1`）、`timestamp`（RFC3339 date-time），且 `additionalProperties: false`（Android 侧配置 `ignoreUnknownKeys = false`）。
  - `POST /notes` / `GET /notes` / `GET /notes/search` / `PATCH /notes/{id}` -> `CreateNoteRequest`、`UpdateNoteRequest`、`Note`、`NoteStatus`、`NotesListResponse`
    - Fixtures：[note_create_request.json](../../contracts/fixtures/note_create_request.json)、[note_create_idempotent_request.json](../../contracts/fixtures/note_create_idempotent_request.json)、[note_update_request.json](../../contracts/fixtures/note_update_request.json)、[note_ok.json](../../contracts/fixtures/note_ok.json)、[note_idempotent_ok.json](../../contracts/fixtures/note_idempotent_ok.json)、[notes_list_ok.json](../../contracts/fixtures/notes_list_ok.json)、[notes_search_ok.json](../../contracts/fixtures/notes_search_ok.json)
    - `CreateNoteRequest`：必填 `content`（`minLength: 1`），可选 `client_id`（`1..128`）、`tags`（最多 20 项，每项 `1..32` 字符），`additionalProperties: false`。
    - `UpdateNoteRequest`：可选 `status`（`INBOX`/`ARCHIVED`）、`pinned`（boolean）、`tags`，`additionalProperties: false`。
    - `POST /notes` 响应：新建返回 `201 Created`，相同 `client_id` 幂等重放返回 `200 OK` 与既有 `Note`。
    - `GET /notes` 查询参数：可选 `updated_after`、`status`、`tag`、`pinned`，非法格式返回 `400 ErrorResponse`。
    - `GET /notes/search` 查询参数：可选 `q`（最长 512 字符）、`status`、`tag`、`pinned`，空查询返回 `{"items":[]}`。
    - `PATCH /notes/{id}`：局部更新状态、置顶或标签；不存在返回 `404 ErrorResponse`。
    - `Note`：必填 `id`、`content`、`status`、`pinned`、`tags`、`created_at`、`updated_at`，可选 `client_id`，`additionalProperties: false`。
    - `NotesListResponse`：必填 `items`（`Note[]`），按置顶优先、创建时间倒序，且 `additionalProperties: false`。
  - 统一错误信封 -> `ErrorResponse`
    - Fixture：[error_bad_request.json](../../contracts/fixtures/error_bad_request.json)
    - 必填字段：`code`（`minLength: 1`）、`message`（`minLength: 1`）、`request_id`（`minLength: 1`），`additionalProperties: false`。
  - 客户端视觉 Token 基线：[contracts/client/design-tokens.json](../../contracts/client/design-tokens.json)
    - Android 侧由 [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt) 校验 `EchoBoxTokenSpec`（[EchoBoxTokens.kt](../../android/app/src/main/java/com/echobox/app/core/designsystem/EchoBoxTokens.kt)）与 JSON 逐键逐值一致。

## 消费与守卫约束

1. 任何新增或变更的 API 接口，必须先修改 [openapi.yaml](../../contracts/openapi.yaml) 并补充对应的 `fixtures/*.json` 或 `*.sse` 文件；任何颜色、间距、圆角或字号调整须先修改 [design-tokens.json](../../contracts/client/design-tokens.json) 并同步更新 `EchoBoxTokenSpec`。
2. Go 单测（位于 `backend/internal/<pkg>/` 三级子目录下，如 [server_test.go](../../backend/internal/httpapi/server_test.go) 与 [notes_test.go](../../backend/internal/httpapi/notes_test.go)）通过相对路径 `../../../contracts/fixtures/...` 与 `../../../contracts/openapi.yaml` 直接加载验证序列化键集合及路径定义。
3. Android 单测（[HealthRepositoryTest.kt](../../android/app/src/test/java/com/echobox/app/HealthRepositoryTest.kt) `findContractFile` 与 [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt) `locateFile`）从当前工作目录向上遍历父目录，依次探测 `contracts/...`、`../contracts/...`、`../../contracts/...` 加载验证反序列化模型与 `design-tokens.json`。

## 演进规划（L1 -> L3）

- **L2**：新增 `POST /ask/stream` 与 `contracts/fixtures/*.sse` 流式响应样本。
- **L3**：升级契约守卫以支持跨端字段与 `openapi.yaml` 的双向 schema 自动化比对。
