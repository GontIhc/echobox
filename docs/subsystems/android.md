# 子系统架构：Android（Kotlin + Jetpack Compose）

## 职责定位

`android/` 是 EchoBox 面向个人的移动端载体，强调快速灵感捕捉、离线优先与流式 AI 知识问答体验。

## Day 1 当前状态（L0 骨架）

- **包名与 SDK 基线**：`com.echobox.app`，`minSdk = 26`、`compileSdk = 34`、`targetSdk = 34`，JDK 17，Gradle 8.11.1 + AGP 8.7.3 + Kotlin 2.0.21。
- **网络基址**：通过 `BuildConfig.API_BASE_URL` 注入，当前 L0 Day 1 在 `defaultConfig` 中统一配置为 Android 模拟器宿主环回地址 `http://10.0.2.2:8080`，主 `AndroidManifest.xml` 暂未区分变体启用 `usesCleartextTraffic="true"`（后续随发布变体收紧）。
- **核心模块**（源码根目录 `android/app/src/main/java/com/echobox/app/`）：
  - `core/designsystem/`：`EchoBoxTokens.kt` & `EchoBoxTheme.kt`（基于 Apple HIG 语义色板与 `contracts/client/design-tokens.json` 对齐）。
  - `data/HealthRepository.kt`：定义 `HealthDataSource` 接口与基于 OkHttp 请求 `/health` 的实现，通过 `kotlinx.serialization`（`Json { ignoreUnknownKeys = false }`）反序列化 `HealthResponse`。
  - `ui/HealthViewModel.kt`：以 `StateFlow<HealthUiState>` 驱动 `Loading` / `Online` / `Error` 状态并支持手动刷新（Day 1 暂置于 `ui/`，后续按 Feature-First 迁入 `presentation/`）。
  - `ui/HealthScreen.kt`：基于 `EchoBoxTheme` 展示服务状态、服务名、版本、时间戳与后端地址，全部 UI 文案托管于 `res/values/strings.xml` 与 `res/values-en/strings.xml`。
  - `MainActivity.kt`（顶层包 `com.echobox.app`）：应用入口 Activity，负责挂载根视图并注入 `HealthViewModel`。
- **跨端对齐规格**：新增 Feature 需同步遵循 [客户端架构规范与 iOS 1:1 复刻指南](../client-spec/README.md)，按 `feature/<name>/{domain,data,presentation,ui}` 分层并沉淀对应 Feature Spec。
- **测试体系**（`android/app/src/test/java/com/echobox/app/`）：`HealthRepositoryTest`（MockWebServer）、`HealthViewModelTest`（Coroutines Test）、[GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt)（i18n 对称性、共享契约、Design Tokens 一致性与分层 import 边界校验）。

## 演进规划（L0 Day 2 -> L3）

- **L0 Day 2**：接入 Room 本地数据库建立灵感实体与 DAO。
- **L1**：实现离线捕捉与 WorkManager / Outbox 自动同步机制，接入 Robolectric 与 Compose UI Test。
- **L2**：通过 OkHttp SSE 客户端消费后端流式问答响应，支持打字机流式渲染与引用来源卡片。
- **L3**：接入 APK 体积预算守卫、扩展分层架构边界检查与端到端冒烟验证（详见 [ROADMAP.md](../../ROADMAP.md)）。
