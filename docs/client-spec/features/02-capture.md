# Feature Spec 02: Capture（极速捕捉流与离线 Outbox 同步）

- **状态**：已实现（L1 Day 4–10）
- **关联契约**：[contracts/openapi.yaml](../../../contracts/openapi.yaml)（`POST /notes`、`GET /notes`、`GET /notes/search`、`PATCH /notes/{id}`）、[note_create_idempotent_request.json](../../../contracts/fixtures/note_create_idempotent_request.json)、[note_idempotent_ok.json](../../../contracts/fixtures/note_idempotent_ok.json)、[note_update_request.json](../../../contracts/fixtures/note_update_request.json)、[notes_search_ok.json](../../../contracts/fixtures/notes_search_ok.json)
- **关联视觉 Token**：[contracts/client/design-tokens.json](../../../contracts/client/design-tokens.json)
- **Android 参考实现**：
  - `domain/`：[Note.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/domain/Note.kt)、[SyncStatus.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/domain/SyncStatus.kt)、[NotesRepository.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/domain/NotesRepository.kt)
  - `data/`：[NoteDto.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/NoteDto.kt)、[NoteEntity.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/NoteEntity.kt)、[NoteDao.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/NoteDao.kt)、[OutboxEntity.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/OutboxEntity.kt)、[OutboxDao.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/OutboxDao.kt)、[NotesRemoteDataSource.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/NotesRemoteDataSource.kt)、[OfflineFirstNotesRepository.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/OfflineFirstNotesRepository.kt)、[NotesSyncWorker.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/data/NotesSyncWorker.kt)
  - `presentation/`：[CaptureUiState.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/presentation/CaptureUiState.kt)、[CaptureViewModel.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/presentation/CaptureViewModel.kt)
  - `ui/`：[CaptureScreen.kt](../../../android/app/src/main/java/com/echobox/app/feature/notes/ui/CaptureScreen.kt)

---

## 1. 路由与入口（Routes & Entry）

- **页面名称**：`CaptureScreen`（iOS 对应：`CaptureView`）
- **入口**：应用冷启动默认首页；右上角提供「服务状态 / Status」按钮切换至诊断视图 `HealthScreen`（并支持「返回灵感流 / Back to Capture」切回）。
- **初始化行为**：`CaptureViewModel` 订阅 `NotesRepository.observeNotes()` 实时渲染本地 Room 数据；`MainActivity` 开启 `autoSync = true`，冷启动触发一次 Outbox 推送与增量拉取。

---

## 2. 状态模型（UiState）

`CaptureUiState` 为不可变数据类：

| 字段 | 类型 | 初始值 | 说明 |
| :--- | :--- | :--- | :--- |
| `draft` | `String` | `""` | 输入框当前草稿文本 |
| `notes` | `List<Note>` | `emptyList()` | 按创建时间倒序排列的本地灵感列表（含 `syncStatus`、`clientId`、`lastSyncError`） |
| `isSyncing` | `Boolean` | `false` | 正在执行 Outbox 推送或增量拉取 |
| `lastSyncError` | `String?` | `null` | 最近一次同步或提交失败错误摘要 |
| `lastSyncSummary` | `SyncSummary?` | `null` | 最近一次同步计数（`pushedCount`、`failedCount`、`pulledCount`） |

`SyncStatus` 枚举：`PENDING_SYNC` | `SYNCED` | `FAILED`。

---

## 3. 用户意图与动作（UiIntent / Actions）

- **`DraftChanged(text)`**：更新草稿文本。
- **`SubmitCapture`**：若草稿非空白，立即写入本地 `notes`（`PENDING_SYNC`）与 `outbox_notes`（生成 UUID `client_id`），调度后台 WorkManager（`ExistingWorkPolicy.KEEP` + `NetworkType.CONNECTED`），成功后清空草稿并触发前台同步。
- **`RetryNote(noteId)`**：将对应 Outbox 记录与本地笔记状态重置为 `PENDING_SYNC` 并清空 `lastSyncError`，重新调度同步。
- **`SyncNow`**：取消上一个进行中的 `syncJob`，按 `created_at ASC` 幂等推送所有 `PENDING_SYNC` / `FAILED` 条目，再以本地最大已同步 `updated_at` 作为 `updated_after` 参数增量拉取。
- **`DismissError`**：清除顶部错误横幅。

---

## 4. 业务与视觉规则（Rules & Edge Cases）

- **幂等保证**：客户端在入队时生成唯一 `client_id`（UUID），服务端对重复 `client_id` 返回 `200 OK` 与既有 `Note`；客户端收到服务端响应后删除本地占位行 `local_<client_id>`、写入服务端行并清理对应 Outbox 记录。
- **失败隔离**：单条 Outbox 推送失败时将其状态置为 `FAILED`、`retry_count + 1` 并记录错误详情，不阻塞后续条目与增量拉取。
- **严格 JSON 解析**：`HttpNotesRemoteDataSource` 使用 `ignoreUnknownKeys = false` 与 `explicitNulls = false`；非 2xx 优先解析为 `ApiException(ErrorResponse)`。
- **视觉语义映射**：
  - `PENDING_SYNC` -> `warningContainer` / `onWarningContainer`
  - `SYNCED` -> `successContainer` / `onSuccessContainer`
  - `FAILED` -> `errorContainer` / `onErrorContainer`（卡片底部展示错误详情与「重试」按钮）
- **双语文案 Key**：`capture_title`、`capture_subtitle`、`capture_input_placeholder`、`capture_action_save`、`capture_action_sync`、`capture_action_syncing`、`capture_action_diagnostics`、`capture_action_retry`、`capture_action_dismiss`、`capture_empty_state`、`capture_sync_status_pending`、`capture_sync_status_synced`、`capture_sync_status_failed`、`capture_sync_error_prefix`、`capture_sync_summary`、`action_back_to_capture`。

---

## 5. 行为验证用例（Given-When-Then）

1. **离线即时捕捉**
   - **Given**：网络不可用，用户输入非空灵感草稿
   - **When**：点击「捕捉保存」
   - **Then**：`notes` 立即写入 `PENDING_SYNC` 占位记录，`outbox_notes` 写入含 UUID `client_id` 的待发送项，草稿清空。
2. **推送失败标记与计数**
   - **Given**：Outbox 中存在待同步项且远端返回 `IOException`
   - **When**：执行 `syncPendingAndPull()`
   - **Then**：该笔记状态转为 `FAILED` 并记录错误文案，Outbox `retry_count` 自增，条目保留在队列中。
3. **幂等重试成功并清理占位行**
   - **Given**：某条笔记处于 `FAILED`
   - **When**：触发 `RetryNote` 并在网络恢复后再次同步
   - **Then**：复用同一 `client_id` 提交，成功后删除本地 `local_<client_id>` 占位行与 Outbox 记录，写入服务端 `Note`（`SYNCED`）。
4. **增量拉取游标**
   - **Given**：本地已存在最新 `updated_at = T` 的 `SYNCED` 笔记
   - **When**：执行 `syncPendingAndPull()`
   - **Then**：调用 `GET /notes?updated_after=T`，并将返回的远端新记录合并至本地 `notes`。
