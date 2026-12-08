# EchoBox 客户端架构规范与 iOS 1:1 复刻指南

本文档定义 EchoBox 移动端的**平台无关架构规范、分层边界、单向数据流约定及 Android ↔ iOS 对照映射**。
目标：让当前持续演进的 Android 客户端成为可验证的参考实现，未来构建原生 iOS（Swift + SwiftUI）客户端时能够以最低成本做到 **行为、状态、视觉 1:1 复刻**，杜绝跨端逻辑漂移。

---

## 1. 客户端唯一事实源矩阵

任何移动端功能开发必须先对齐三份事实源，再写平台代码：

| 事实源类别 | 仓库路径 | 用途与双端消费方式 |
| :--- | :--- | :--- |
| **API 契约与样本** | [contracts/openapi.yaml](../../contracts/openapi.yaml)、[contracts/fixtures/](../../contracts/fixtures/) | 定义请求/响应 JSON 与 SSE（L2 规划）结构；Android 单测与未来 iOS XCTest 直接读取同一份 fixture |
| **视觉 Design Tokens** | [contracts/client/design-tokens.json](../../contracts/client/design-tokens.json) | 采用 W3C DTCG（Design Tokens Community Group）格式定义 Apple HIG 风格语义色板、间距、圆角与字号；Android `EchoBoxTokenSpec`（[EchoBoxTokens.kt](../../android/app/src/main/java/com/echobox/app/core/designsystem/EchoBoxTokens.kt)）由单测守卫对齐，iOS 可通过 Style Dictionary 直接生成 Swift 代码 |
| **功能行为规格** | `docs/client-spec/features/*.md`（Day 1 示例见 [01-health.md](features/01-health.md)） | 记录每个页面的路由、状态机、用户意图、边界规则与 Given-When-Then 测试场景 |

---

## 2. 标准目录分层（Feature-First + 4 层架构）

从 L0 Day 2 起，所有新增业务模块必须在 `com.echobox.app` 下遵循以下对称目录结构（未来 iOS Swift Package / Group 采用完全同名的目录树）：

```text
com.echobox.app/
├── core/
│   ├── designsystem/   # (L0 Day 1 已建) EchoBoxTokens / EchoBoxTheme；通用基础组件待后续抽离
│   ├── network/        # (L0 Day 2+ 规划) OkHttp / BaseURL / ErrorEnvelope / SSE 解析器
│   ├── database/       # (L0 Day 2+ 规划) Room Database / TypeConverters / Migrations
│   └── i18n/           # (L0 Day 2+ 规划) 日期/文本格式化等非 XML 字符串辅助（文本资源仍托管于 res/values*/strings.xml）
└── feature/            # (L0 Day 2+ 规划) 按业务拆分
    └── <feature>/      # 例如 notes / search / ask
        ├── domain/     # 纯 Kotlin：领域模型、状态机、校验规则、用例（严禁 import android.* / androidx.* / okhttp3.*）
        ├── data/       # Repository 实现、DTO <-> Domain 映射、Local/Remote 数据源
        ├── presentation/ # ViewModel、UiState、UiIntent、UiEffect
        └── ui/         # 纯 Compose 页面与无状态组件（严禁 import okhttp3.* / androidx.room.*）
```

> 注：Day 1 骨架中（见 [features/01-health.md](features/01-health.md)），顶层 `data/` 与 `ui/`（含暂置于 `ui/` 下的 `HealthViewModel` 与 `HealthUiState`）保持有效，后续按功能迭代逐步迁入 `feature/health/{data,presentation,ui}`，期间同样受 [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt) 分层边界约束。

### 架构边界与硬性规则（由 [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt) 自动守卫）

1. **`domain/` 零平台依赖**：不得 `import android.`、`import androidx.`、`import okhttp3.`。所有业务校验、排序、重试策略、状态流转尽量写成纯 Kotlin 函数，保证未来可直接 1:1 逐行翻译为 Swift（或按需抽取为 KMP 共享模块）。
2. **`ui/` 与 `presentation/` 分层隔离**：Compose 页面只接收不可变 `UiState` 与 `(UiIntent) -> Unit`（或具名动作回调），不得直接 `import okhttp3.`、`androidx.room.`、`retrofit2.`（预防性禁用）。自 L0 Day 2 起的 `feature/` 模块中，`presentation/` 不得直接 `import okhttp3.` 或 `androidx.room.`，且 `ui/` 不得直接依赖 `data/` 层实现与网络/数据库 DTO（Day 1 `HealthScreen` 直接渲染 `HealthResponse` 为过渡期例外）。
3. **`core/designsystem/` 纯视觉层**：严禁 `import okhttp3.` 或 `androidx.room.`，所有颜色、间距、圆角、字号均来源于 `EchoBoxTokenSpec`。
4. **禁止硬编码文案**：所有用户可见字符串必须同时写入 `res/values/strings.xml` 与 `res/values-en/strings.xml`，由 `GuardStandardsTest` 校验 key 集合完全对称；`.kt` 代码中禁止硬编码文案由 Code Review 守卫。

---

## 3. 单向数据流约定（UDF）

所有页面统一使用 `UiState` + `UiIntent` + `UiEffect` 模式：

- **`UiState`**（`sealed interface` 或不可变 `data class`）：完整描述屏幕任意时刻的渲染数据，禁止依赖可变的 View 内部状态决定业务结果。
- **`UiIntent`**（`sealed interface` 或具名方法）：用户与系统触发的所有动作（如 `Refresh`、`SubmitNote`、`RetrySync`）。
- **`UiEffect`**（可选一次性事件，如提示、导航）：通过 `Channel`/`SharedFlow` 发送，不在 `UiState` 中残留消费标志。

状态流转（纯函数归约或基于可注入 Fake 数据源的 ViewModel / Store 协程流）必须支持确定性单测，确保 Android `ViewModelTest` 与 iOS `StoreTests` 可复用同一组 Given-When-Then 输入/输出断言。

---

## 4. Android ↔ iOS 1:1 概念映射表

未来在 `ios/` 下搭建 SwiftUI 客户端时，严格按以下对照表进行逐层复刻：

| 层次 / 能力 | Android（Kotlin + Jetpack Compose） | iOS（Swift + SwiftUI）1:1 映射 |
| :--- | :--- | :--- |
| **视觉 Token** | `EchoBoxTokens.kt`（`EchoBoxTokenSpec`）+ `EchoBoxTheme` | `EchoBoxTokens.swift`（Style Dictionary 从 `design-tokens.json` 生成） |
| **页面状态驱动** | `ViewModel` + `StateFlow<XxxUiState>` | `@Observable final class XxxStore` + `var state: XxxUiState` |
| **视图渲染** | `@Composable fun XxxScreen(uiState, onAction)` | `struct XxxView: View { let state; let send }` |
| **异步与流式事件** | `Coroutines` / `Flow` | `async/await` / `AsyncThrowingStream` |
| **网络与序列化** | `OkHttp` + `kotlinx.serialization`（`ignoreUnknownKeys = false`） | `URLSession` + `Codable`（需显式校验/拒绝未知字段，对齐 `ignoreUnknownKeys = false`） |
| **SSE 流式问答（L2）** | OkHttp EventSource / 行级 SSE 解析器 | `URLSession.bytes` + 同构行级 SSE 解析器 |
| **本地持久化（L0 Day 2+）** | `Room`（`Entity` / `Dao`；FTS5 按需本地检索扩展） | `GRDB.swift` 或 `SwiftData`（同构表名、字段与索引） |
| **离线同步队列（L1）** | `WorkManager` + Outbox 表（`client_id` UUID 幂等） | `BGTaskScheduler` / 前台触发 + 同构 Outbox 表与 `client_id` |
| **双语文案** | `res/values*/strings.xml` | `Localizable.xcstrings`（保持相同 Key 命名） |

---

## 5. Feature Spec 标准模板（5 段式）

每次在 `docs/client-spec/features/` 新增或更新功能规格（文件命名采用 `NN-<feature>.md`，例如 [01-health.md](features/01-health.md)），顶部应标注**状态、关联契约、关联视觉 Token 与 Android 参考实现**元信息，正文必须包含以下 5 个固定小节：

1. **路由与入口（Routes & Entry）**：页面标识、入口方式、入参、导航去向。
2. **状态模型（UiState）**：精确列出状态枚举/结构体、字段名、类型与初始态。
3. **用户意图与动作（UiIntent / Actions）**：触发控件、防抖/禁用条件与并发取消策略。
4. **业务与视觉规则（Rules & Edge Cases）**：关联 API/Fixture、Design Token 语义、错误映射、空态/加载态/错态规则、国际化 Key。
5. **行为验证用例（Given-When-Then）**：列出必须在 Android 单测和未来 iOS 单测中 1:1 覆盖的核心场景。
