# Feature Spec 01: Health（服务健康检查面板）

- **状态**：已实现（L0 Day 1）
- **关联契约**：[contracts/openapi.yaml](../../../contracts/openapi.yaml)（`GET /health`）、[contracts/fixtures/health_ok.json](../../../contracts/fixtures/health_ok.json)
- **关联视觉 Token**：[contracts/client/design-tokens.json](../../../contracts/client/design-tokens.json)
- **Android 参考实现**：
  - [HealthRepository.kt](../../../android/app/src/main/java/com/echobox/app/data/HealthRepository.kt)
  - [HealthViewModel.kt](../../../android/app/src/main/java/com/echobox/app/ui/HealthViewModel.kt)
  - [HealthScreen.kt](../../../android/app/src/main/java/com/echobox/app/ui/HealthScreen.kt)

---

## 1. 路由与入口（Routes & Entry）

- **页面名称**：`HealthScreen`（iOS 对应：`HealthView`）
- **入口**：应用冷启动首屏（Day 1 阶段）；后续版本作为「设置 / 诊断」二级入口保留。
- **入参**：`endpointUrl: String`（Android Debug 默认 `http://10.0.2.2:8080`，iOS 模拟器 Debug 默认 `http://127.0.0.1:8080`）。
- **初始化行为**：创建 ViewModel/Store 时默认自动触发一次 `refresh()`（可通过构造参数 `autoRefresh` 在测试中关闭）。

---

## 2. 状态模型（UiState）

`HealthUiState` 为互斥三态，Android 与 iOS 字段保持 1:1 对齐：

| 状态 | 字段 | 说明 |
| :--- | :--- | :--- |
| `Loading` | 无附加字段 | 初始状态及刷新请求进行中 |
| `Online` | `health: HealthResponse`（`status`, `service`, `version`, `timestamp`） | `GET /health` 返回 HTTP 2xx 且 JSON 严格匹配契约 |
| `Error` | `message: String` | 网络异常、非 2xx HTTP 状态码或 JSON 解析失败 |

---

## 3. 用户意图与动作（UiIntent / Actions）

- **`refresh()`**：
  - 点击「刷新状态 / Refresh Status」按钮触发。
  - **并发控制**：若前一次请求仍在执行，立即取消旧任务（`refreshJob?.cancel()` / iOS `task?.cancel()`），立刻将状态置回 `Loading` 并发起新请求。
  - **按钮禁用规则**：处于 `Loading` 状态时按钮 `enabled = false`，防止连续重复点击。

---

## 4. 业务与视觉规则（Rules & Edge Cases）

- **JSON 严格解析**：客户端解析 `HealthResponse` 时禁止忽略未知字段（`ignoreUnknownKeys = false`），任何字段增删必须先走 `contracts/` 变更。
- **HTTP 非 2xx 处理**：返回 `IOException("HTTP <code> <message>")`，进入 `Error` 状态并展示具体错误详情。
- **协程取消透传**：捕获异常时不得吞掉 `CancellationException`（iOS 对应 `CancellationError`）。
- **Apple HIG 视觉语义映射**（来源 `design-tokens.json`）：
  - 页面背景：`color.<mode>.background`（`#F2F2F7` / `#000000`）
  - 卡片容器：`color.<mode>.surface`（`#FFFFFF` / `#1C1C1E`），圆角 `radius.lg`（`16dp`），内边距 `spacing.lg`（`16dp`）
  - 屏幕水平边距：`spacing.xl`（`20dp`）
  - 状态横幅（`StatusBanner`）：
    - `Loading` -> `warningContainer` / `onWarningContainer`，左侧显示 `16dp` 加载指示器
    - `Online` -> `successContainer` / `onSuccessContainer`
    - `Error` -> `errorContainer` / `onErrorContainer`
- **双语文案 Key**：
  - `home_title`、`home_subtitle`、`server_status_card_title`
  - `status_loading`、`status_online`、`status_offline`
  - `label_endpoint`、`label_service`、`label_version`、`label_timestamp`、`label_error_detail`
  - `action_refresh`、`roadmap_hint`

---

## 5. 行为验证用例（Given-When-Then）

1. **健康检查成功**
   - **Given**：服务端返回 HTTP 200 及合法 `health_ok.json`
   - **When**：初始化加载或点击刷新
   - **Then**：状态先置为 `Loading`，随后转为 `Online(health)`，页面展示 `service`、`version`、`timestamp` 与 `status_online` 横幅。
2. **服务端返回错误状态码**
   - **Given**：服务端返回 HTTP 503
   - **When**：执行 `refresh()`
   - **Then**：状态转为 `Error`，`message` 包含 `"HTTP 503"`，页面展示 `status_offline` 横幅与 `label_error_detail` 行。
3. **契约字段漂移拦截**
   - **Given**：服务端返回缺少必填字段或包含未知字段的 JSON
   - **When**：反序列化 `HealthResponse`
   - **Then**：解析失败并进入 `Error` 状态（不得静默兜底）。
4. **重复触发并发安全**
   - **Given**：前一次 `refresh()` 尚未完成
   - **When**：再次调用 `refresh()`
   - **Then**：旧请求被取消，最终状态只反映最新一次请求结果。
