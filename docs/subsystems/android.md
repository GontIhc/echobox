# 子系统架构：Android（Kotlin + Jetpack Compose）

## 职责定位

`android/` 是 EchoBox 面向个人的移动端载体，强调快速灵感捕捉、离线优先与流式 AI 知识问答体验。

## 当前状态（L0 Day 3 已完成）

- **包名与 SDK 基线**：`com.echobox.app`，`minSdk = 26`、`compileSdk = 34`、`targetSdk = 34`，JDK 17，Gradle 8.11.1 + AGP 8.7.3 + Kotlin 2.0.21 + KSP `2.0.21-1.0.28` + Room `2.6.1`。`versionName` 支持通过 `-PechoboxVersionName=<version>` 由发布流水线覆盖（默认 `"0.1.0"`）。
- **网络基址**：通过 `BuildConfig.API_BASE_URL` 注入，当前在 `defaultConfig` 中统一配置为 Android 模拟器宿主环回地址 `http://10.0.2.2:8080`，主 `AndroidManifest.xml` 暂未区分变体启用 `usesCleartextTraffic="true"`（后续随发布变体收紧）。
- **核心模块**（源码根目录 `android/app/src/main/java/com/echobox/app/`）：
  - `core/designsystem/`：`EchoBoxTokens.kt` & `EchoBoxTheme.kt`（基于 Apple HIG 语义色板与 `contracts/client/design-tokens.json` 对齐）。
  - `core/network/ErrorResponse.kt`：统一错误信封 DTO（`code`、`message`、`request_id`）、`ApiException` 与严格 JSON 解析器 `ErrorEnvelopeParser`（`ignoreUnknownKeys = false`）。
  - `core/database/EchoBoxDatabase.kt`：Room 数据库基座（`version = 1`），提供 `createInMemory` 与 `create` 构造入口并暴露 `noteDao()`。
  - `feature/notes/domain/Note.kt`：Day 2 起按 Feature-First 4 层架构建立的纯 Kotlin 领域模型（零 `android.*`/`androidx.*` 依赖）。
  - `feature/notes/data/`：`NoteDto.kt`（`@Serializable` DTO 与 `toDomain()`）、`NoteEntity.kt`（`notes` 表实体、`created_at` 索引及双向映射）、`NoteDao.kt`（`upsert`、`listAll`、`observeAll`、`findById`、`deleteById`）。
  - `data/HealthRepository.kt`：Day 1 过渡模块，定义 `HealthDataSource` 接口与基于 OkHttp 请求 `/health` 的实现，通过 `kotlinx.serialization`（`Json { ignoreUnknownKeys = false }`）反序列化 `HealthResponse`；非 2xx 响应优先解析为 `ApiException(httpStatus, ErrorResponse)`，否则回退为通用 `IOException`。
  - `ui/HealthViewModel.kt`：以 `StateFlow<HealthUiState>` 驱动 `Loading` / `Online` / `Error` 状态并支持手动刷新（Day 1 暂置于 `ui/`，后续按 Feature-First 迁入 `presentation/`）。
  - `ui/HealthScreen.kt`：基于 `EchoBoxTheme` 展示服务状态、服务名、版本、时间戳与后端地址，全部 UI 文案托管于 `res/values/strings.xml` 与 `res/values-en/strings.xml`。
  - `MainActivity.kt`（顶层包 `com.echobox.app`）：应用入口 Activity，负责挂载根视图并注入 `HealthViewModel`。
- **跨端对齐规格**：新增 Feature 需同步遵循 [客户端架构规范与 iOS 1:1 复刻指南](../client-spec/README.md)，按 `feature/<name>/{domain,data,presentation,ui}` 分层并沉淀对应 Feature Spec。
- **发布流水线**：[.github/workflows/release.yml](../../.github/workflows/release.yml) 在推送 `v*` Tag 时运行单测并构建 `debug` 与 `release-unsigned` APK，写入 GitHub Release（待配置签名 Secret 后切换为正式签名包）。
- **测试体系**（`android/app/src/test/java/com/echobox/app/`）：
  - `HealthRepositoryTest`（MockWebServer，含 `ErrorResponse` 异常解析用例）、`HealthViewModelTest`（Coroutines Test）
  - [NoteDaoTest.kt](../../android/app/src/test/java/com/echobox/app/feature/notes/data/NoteDaoTest.kt)：基于 Robolectric `4.13`（`sdk = [34]`）运行内存 Room 数据库测试（空库、倒序排序含同秒、`findById`、`upsert` 更新、`deleteById`、领域映射）。
  - [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt)：i18n 对称性、`health_ok.json` / `note_*.json` / `error_bad_request.json` 共享契约反序列化、Design Tokens 一致性与分层 import 边界校验。

## 演进规划（L1 -> L3）

- **L1**：实现离线捕捉与 WorkManager / Outbox 自动同步机制，接入 Robolectric 与 Compose UI Test。
- **L2**：通过 OkHttp SSE 客户端消费后端流式问答响应，支持打字机流式渲染与引用来源卡片。
- **L3**：接入 APK 体积预算守卫、扩展分层架构边界检查与端到端冒烟验证（详见 [ROADMAP.md](../../ROADMAP.md)）。
