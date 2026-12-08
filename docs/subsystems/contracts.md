# 子系统架构：Contracts（跨端契约）

## 职责定位

`contracts/` 是 Go 后端与移动端（当前 Android 及未来 iOS）之间唯一的 API 数据结构、状态流转与视觉 Design Tokens 单一事实源，用于从源头消灭联调及跨端复刻时的字段拼写、类型、空值与视觉样式歧义。

## Day 1 当前状态（L0 骨架）

- **目录结构**：
  - [contracts/openapi.yaml](../../contracts/openapi.yaml)：OpenAPI 3.1.0 规范定义。
  - [contracts/fixtures/](../../contracts/fixtures/)：前后端单测直接引用的共享测试样本（当前含 `health_ok.json`；`.sse` 流式样本规划于 L2）。
  - [contracts/client/design-tokens.json](../../contracts/client/design-tokens.json)：采用 W3C DTCG（Design Tokens Community Group）标准格式的跨端视觉规范（Apple HIG 语义色板 Light/Dark、间距、圆角、字体阶梯），兼容 Style Dictionary 生成未来 iOS Swift 代码。
- **Day 1 契约清单**：
  - `GET /health` -> `HealthResponse`
    - Fixture：[contracts/fixtures/health_ok.json](../../contracts/fixtures/health_ok.json)
    - 必填字段：`status`（`"ok"`）、`service`（`minLength: 1`）、`version`（`minLength: 1`）、`timestamp`（RFC3339 date-time），且 `additionalProperties: false`（Android 侧配置 `ignoreUnknownKeys = false`）。
  - 客户端视觉 Token 基线：[contracts/client/design-tokens.json](../../contracts/client/design-tokens.json)
    - Android 侧由 [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt) 校验 `EchoBoxTokenSpec`（[EchoBoxTokens.kt](../../android/app/src/main/java/com/echobox/app/core/designsystem/EchoBoxTokens.kt)）与 JSON 逐键逐值一致。

## 消费与守卫约束

1. 任何新增或变更的 API 接口，必须先修改 [openapi.yaml](../../contracts/openapi.yaml) 并补充对应的 `fixtures/*.json` 或 `*.sse` 文件；任何颜色、间距、圆角或字号调整须先修改 [design-tokens.json](../../contracts/client/design-tokens.json) 并同步更新 `EchoBoxTokenSpec`。
2. Go 单测（位于 `backend/internal/<pkg>/` 三级子目录下，如 [server_test.go](../../backend/internal/httpapi/server_test.go)）通过相对路径 `../../../contracts/fixtures/...` 与 `../../../contracts/openapi.yaml` 直接加载验证序列化键集合及 `/health` 定义。
3. Android 单测（[HealthRepositoryTest.kt](../../android/app/src/test/java/com/echobox/app/HealthRepositoryTest.kt) `findContractFile` 与 [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt) `locateFile`）从当前工作目录向上遍历父目录，依次探测 `contracts/...`、`../contracts/...`、`../../contracts/...` 加载验证反序列化模型与 `design-tokens.json`。

## 演进规划（L0 Day 2 -> L3）

- **L0 Day 2–3**：新增 `Note` 契约（`POST /notes`、`GET /notes`）与统一错误信封 `ErrorResponse`。
- **L2**：新增 `POST /ask/stream` 与 `contracts/fixtures/*.sse` 流式响应样本。
- **L3**：升级契约守卫以支持跨端字段与 `openapi.yaml` 的双向 schema 自动化比对。
