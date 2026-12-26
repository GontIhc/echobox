# 子系统架构：Android（Kotlin + Jetpack Compose）

## 职责定位

`android/` 是 EchoBox 面向个人的移动端载体，强调快速灵感捕捉、离线优先与流式 AI 知识问答体验。

## 当前状态（L1 Day 4–5 已完成）

- **包名与 SDK 基线**：`com.echobox.app`，`minSdk = 26`、`compileSdk = 34`、`targetSdk = 34`，JDK 17，Gradle 8.11.1 + AGP 8.7.3 + Kotlin 2.0.21 + KSP `2.0.21-1.0.28` + Room `2.6.1` + WorkManager `2.9.1`。`versionName` 支持通过 `-PechoboxVersionName=<version>` 由发布流水线覆盖（默认 `"0.1.0"`）。
- **网络基址**：通过 `BuildConfig.API_BASE_URL` 注入，当前在 `defaultConfig` 中统一配置为 Android 模拟器宿主环回地址 `http://10.0.2.2:8080`，主 `AndroidManifest.xml` 暂未区分变体启用 `usesCleartextTraffic="true"`（后续随发布变体收紧）。
- **核心模块**（源码根目录 `android/app/src/main/java/com/echobox/app/`）：
  - `core/designsystem/`：`EchoBoxTokens.kt` & `EchoBoxTheme.kt`（基于 Apple HIG 语义色板与 `contracts/client/design-tokens.json` 对齐）。
  - `core/network/ErrorResponse.kt`：统一错误信封 DTO（`code`、`message`、`request_id`）、`ApiException` 与严格 JSON 解析器 `ErrorEnvelopeParser`（`ignoreUnknownKeys = false`）。
  - `core/database/EchoBoxDatabase.kt`：Room 数据库基座（`version = 2`，含 `MIGRATION_1_2` 与单例 `getInstance`），注册 `NoteEntity` 与 `OutboxEntity` 并暴露 `noteDao()`、`outboxDao()`。
  - `feature/notes/domain/`：纯 Kotlin 领域层（`Note.kt`、`SyncStatus.kt`、`NotesRepository.kt`、`SyncSummary`，零 `android.*`/`androidx.*`/`okhttp3.*` 依赖）。
  - `feature/notes/data/`：`NoteDto.kt`（含可选 `client_id`）、`NoteEntity.kt`（含 `client_id`、`sync_status`、`last_sync_error`）、`NoteDao.kt`、`OutboxEntity.kt`（`outbox_notes` 表）、`OutboxDao.kt`、`NotesRemoteDataSource.kt`（OkHttp + `HttpUrl` `updated_after` + `ApiException`）、`OfflineFirstNotesRepository.kt`、`NotesSyncWorker.kt`（WorkManager `ExistingWorkPolicy.KEEP`）。
  - `feature/notes/presentation/`：`CaptureUiState.kt`（`CaptureUiState` / `CaptureUiIntent`）与 `CaptureViewModel.kt`（UDF 状态流）。
  - `feature/notes/ui/CaptureScreen.kt`：默认首页“极速捕捉流”，支持快速录入、`PENDING_SYNC`/`SYNCED`/`FAILED` 徽章、失败重试、手动同步与诊断视图入口。
  - `data/HealthRepository.kt`、`ui/HealthViewModel.kt`、`ui/HealthScreen.kt`：保留的后端诊断面板（支持 `onBack` 切回捕捉流）。
  - `MainActivity.kt`（顶层包 `com.echobox.app`）：应用入口 Activity，默认挂载 `CaptureScreen`，并可切换至 `HealthScreen`。
- **跨端对齐规格**：新增 Feature 需同步遵循 [客户端架构规范与 iOS 1:1 复刻指南](../client-spec/README.md)，已沉淀 [01-health.md](../client-spec/features/01-health.md) 与 [02-capture.md](../client-spec/features/02-capture.md)。
- **发布流水线**：[.github/workflows/release.yml](../../.github/workflows/release.yml) 在推送 `v*` Tag 时运行单测并构建 `debug` 与 `release-unsigned` APK，写入 GitHub Release（待配置签名 Secret 后切换为正式签名包）。
- **测试体系**（`android/app/src/test/java/com/echobox/app/`）：
  - `HealthRepositoryTest`（MockWebServer，含 `ErrorResponse` 异常解析用例）、`HealthViewModelTest`、`CaptureViewModelTest`（Coroutines Test）
  - [NoteDaoTest.kt](../../android/app/src/test/java/com/echobox/app/feature/notes/data/NoteDaoTest.kt) & [OfflineFirstNotesRepositoryTest.kt](../../android/app/src/test/java/com/echobox/app/feature/notes/data/OfflineFirstNotesRepositoryTest.kt)：基于 Robolectric `4.13`（`sdk = [34]`）覆盖 Room `notes` / `outbox_notes`、离线写入、失败计数、幂等重试与 `updated_after` 增量拉取。
  - [GuardStandardsTest.kt](../../android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt)：i18n 对称性、`health_ok.json` / `note_*.json` / `error_bad_request.json` 共享契约反序列化、Design Tokens 一致性与分层 import 边界校验。

## 演进规划（L1 Day 6+ -> L3）

- **L1 Day 6–10**：接入 Robolectric + Compose UI Test，补充搜索/过滤/归档 UI 与多 `git worktree` 并发、变异测试演练。
- **L2**：通过 OkHttp SSE 客户端消费后端流式问答响应，支持打字机流式渲染与引用来源卡片。
- **L3**：接入 APK 体积预算守卫、扩展分层架构边界检查与端到端冒烟验证（详见 [ROADMAP.md](../../ROADMAP.md)）。
