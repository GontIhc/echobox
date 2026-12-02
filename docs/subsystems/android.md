# 子系统架构：Android（Kotlin + Jetpack Compose）

## 职责定位

`android/` 是 EchoBox 面向个人的移动端载体，强调快速灵感捕捉、离线优先与流式 AI 知识问答体验。

## Day 1 当前状态（L0 骨架）

- **包名与 SDK 基线**：`com.echobox.app`，`minSdk = 26`、`compileSdk = 34`、`targetSdk = 34`，JDK 17，Gradle 8.11.1 + AGP 8.7.3 + Kotlin 2.0.21。
- **网络基址**：通过 `BuildConfig.API_BASE_URL` 注入，Debug 默认指向 Android 模拟器宿主环回地址 `http://10.0.2.2:8080`（`AndroidManifest.xml` 在开发阶段启用 `usesCleartextTraffic="true"`）。
- **核心模块**：
  - `data/HealthRepository.kt`：基于 OkHttp 请求 `/health` 并通过 `kotlinx.serialization` 反序列化 `HealthResponse`。
  - `ui/HealthViewModel.kt`：以 `StateFlow<HealthUiState>` 驱动 `Loading` / `Online` / `Error` 状态并支持手动刷新。
  - `ui/HealthScreen.kt` & `MainActivity.kt`：Material 3 页面展示服务状态、服务名、版本、时间戳与后端地址，全部文案托管于 `strings.xml`（中英双语）。
- **测试体系**：`HealthRepositoryTest`（MockWebServer）、`HealthViewModelTest`（Coroutines Test）、`GuardStandardsTest`（i18n 对称性与共享契约校验）。

## 演进规划（L0 Day 2 -> L2）

- **L0 Day 2**：接入 Room 本地数据库建立灵感实体与 DAO。
- **L1**：实现离线捕捉与 WorkManager / Outbox 自动同步机制，接入 Robolectric 与 Compose UI Test。
- **L2**：通过 OkHttp SSE 客户端消费后端流式问答响应，支持打字机流式渲染与引用来源卡片。
