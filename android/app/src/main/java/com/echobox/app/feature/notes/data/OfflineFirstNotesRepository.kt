package com.echobox.app.feature.notes.data

import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.NoteSearchFilter
import com.echobox.app.feature.notes.domain.NoteStatus
import com.echobox.app.feature.notes.domain.NotesRepository
import com.echobox.app.feature.notes.domain.SyncStatus
import com.echobox.app.feature.notes.domain.SyncSummary
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext
import java.time.Instant
import java.time.temporal.ChronoUnit
import java.util.UUID

/**
 * 离线优先笔记仓库：
 * 1) captureNote 立即落盘 notes（PENDING_SYNC）与 outbox_notes（UUID client_id）；
 * 2) updateNote 更新状态/置顶/标签并同步已落盘远端的记录；
 * 3) searchNotes 优先走远端 FTS5 检索，离线或异常时回退本地过滤；
 * 4) syncPendingAndPull 幂等推送待同步/失败记录，再按 updated_after 增量拉取服务端最新数据。
 */
class OfflineFirstNotesRepository(
    private val noteDao: NoteDao,
    private val outboxDao: OutboxDao,
    private val remote: NotesRemoteDataSource,
    private val idGenerator: () -> String = { UUID.randomUUID().toString() },
    private val clock: () -> String = { Instant.now().truncatedTo(ChronoUnit.SECONDS).toString() },
    private val onOutboxEnqueued: () -> Unit = {},
    private val ioDispatcher: CoroutineDispatcher = Dispatchers.IO,
) : NotesRepository {
    override fun observeNotes(): Flow<List<Note>> =
        noteDao.observeAll().map { entities -> entities.map { it.toDomain() } }

    override suspend fun captureNote(content: String): Result<Note> = withContext(ioDispatcher) {
        if (content.isBlank()) {
            return@withContext Result.failure(IllegalArgumentException("Note content must not be empty"))
        }

        val clientId = idGenerator()
        val localNoteId = "local_$clientId"
        val now = clock()

        val noteEntity = NoteEntity(
            id = localNoteId,
            content = content,
            createdAt = now,
            updatedAt = now,
            clientId = clientId,
            syncStatus = SyncStatus.PENDING_SYNC.name,
            lastSyncError = null,
            status = NoteStatus.INBOX.name,
            pinned = false,
            tagsJson = "[]",
        )
        val outboxEntity = OutboxEntity(
            clientId = clientId,
            localNoteId = localNoteId,
            content = content,
            status = SyncStatus.PENDING_SYNC.name,
            retryCount = 0,
            lastError = null,
            createdAt = now,
            updatedAt = now,
        )

        noteDao.upsert(noteEntity)
        outboxDao.upsert(outboxEntity)
        onOutboxEnqueued()

        Result.success(noteEntity.toDomain())
    }

    override suspend fun retryNote(noteId: String): Result<Unit> = withContext(ioDispatcher) {
        val note = noteDao.findById(noteId)
            ?: return@withContext Result.failure(IllegalArgumentException("Note not found: $noteId"))
        val outbox = note.clientId?.let { outboxDao.findByClientId(it) }
            ?: outboxDao.findByLocalNoteId(noteId)
            ?: return@withContext Result.failure(IllegalStateException("Outbox entry not found for note: $noteId"))

        outboxDao.upsert(
            outbox.copy(
                status = SyncStatus.PENDING_SYNC.name,
                lastError = null,
                updatedAt = clock(),
            ),
        )
        noteDao.updateSyncStatus(note.id, SyncStatus.PENDING_SYNC.name, null)
        onOutboxEnqueued()

        Result.success(Unit)
    }

    override suspend fun updateNote(
        noteId: String,
        status: NoteStatus?,
        pinned: Boolean?,
        tags: List<String>?,
    ): Result<Note> = withContext(ioDispatcher) {
        if (status == null && pinned == null && tags == null) {
            return@withContext Result.failure(IllegalArgumentException("At least one field must be updated"))
        }

        val normalizedTags = if (tags != null) {
            NoteSearchFilter.normalizeTags(tags).getOrElse {
                return@withContext Result.failure(it)
            }
        } else {
            null
        }

        val existing = noteDao.findById(noteId)?.toDomain()
            ?: return@withContext Result.failure(IllegalArgumentException("Note not found: $noteId"))

        val updatedLocal = existing.copy(
            status = status ?: existing.status,
            pinned = pinned ?: existing.pinned,
            tags = normalizedTags ?: existing.tags,
            updatedAt = clock(),
        )
        noteDao.updateMetadata(
            id = updatedLocal.id,
            status = updatedLocal.status.name,
            pinned = updatedLocal.pinned,
            tagsJson = encodeTagsJson(updatedLocal.tags),
            updatedAt = updatedLocal.updatedAt,
        )

        if (noteId.startsWith("local_")) {
            return@withContext Result.success(updatedLocal)
        }

        val remoteResult = remote.updateNote(
            id = noteId,
            request = UpdateNoteRequestDto(
                status = status?.name,
                pinned = pinned,
                tags = normalizedTags,
            ),
        )
        if (remoteResult.isSuccess) {
            val serverNote = remoteResult.getOrThrow().toDomain()
            noteDao.upsert(serverNote.toEntity())
            return@withContext Result.success(serverNote)
        }

        val error = remoteResult.exceptionOrNull()
        if (error is CancellationException) {
            throw error
        }
        Result.failure(error ?: IllegalStateException("Failed to update remote note"))
    }

    override suspend fun searchNotes(
        query: String,
        status: NoteStatus?,
        tag: String?,
    ): Result<List<Note>> = withContext(ioDispatcher) {
        val sanitized = NoteSearchFilter.sanitizeSearchQuery(query).getOrElse {
            return@withContext Result.failure(it)
        }
        if (sanitized.isEmpty()) {
            return@withContext Result.success(emptyList())
        }

        val remoteResult = remote.searchNotes(
            query = sanitized,
            status = status?.name,
            tag = tag,
        )
        if (remoteResult.isSuccess) {
            return@withContext Result.success(remoteResult.getOrThrow().map { it.toDomain() })
        }

        val error = remoteResult.exceptionOrNull()
        if (error is CancellationException) {
            throw error
        }
        val localItems = noteDao.listAll().map { it.toDomain() }
        Result.success(NoteSearchFilter.filterAndSortNotes(localItems, sanitized, status, tag))
    }

    override suspend fun syncPendingAndPull(): Result<SyncSummary> = withContext(ioDispatcher) {
        var pushedCount = 0
        var failedCount = 0

        val actionable = outboxDao.listActionable()
        for (entry in actionable) {
            val pushResult = remote.createNote(content = entry.content, clientId = entry.clientId)
            if (pushResult.isSuccess) {
                val dto = pushResult.getOrThrow()
                if (entry.localNoteId != dto.id) {
                    noteDao.deleteById(entry.localNoteId)
                }
                val syncedEntity = dto.toDomain()
                    .copy(clientId = dto.clientId ?: entry.clientId)
                    .toEntity()
                noteDao.upsert(syncedEntity)
                outboxDao.deleteByClientId(entry.clientId)
                pushedCount++
            } else {
                val error = pushResult.exceptionOrNull()
                if (error is CancellationException) {
                    throw error
                }
                val message = error?.message?.takeIf { it.isNotBlank() }
                    ?: error?.javaClass?.simpleName
                    ?: "Sync failed"
                outboxDao.upsert(
                    entry.copy(
                        status = SyncStatus.FAILED.name,
                        retryCount = entry.retryCount + 1,
                        lastError = message,
                        updatedAt = clock(),
                    ),
                )
                noteDao.updateSyncStatus(entry.localNoteId, SyncStatus.FAILED.name, message)
                failedCount++
            }
        }

        val cursor = noteDao.findLatestSyncedUpdatedAt()
        val pullResult = remote.listNotes(updatedAfter = cursor)
        if (pullResult.isFailure) {
            val error = pullResult.exceptionOrNull()
            if (error is CancellationException) {
                throw error
            }
            return@withContext Result.failure(error ?: IllegalStateException("Failed to pull notes"))
        }

        val pulledItems = pullResult.getOrThrow()
        for (dto in pulledItems) {
            val cid = dto.clientId
            if (!cid.isNullOrBlank()) {
                val existingLocal = noteDao.findByClientId(cid)
                if (existingLocal != null && existingLocal.id != dto.id) {
                    noteDao.deleteById(existingLocal.id)
                }
                outboxDao.deleteByClientId(cid)
            }
            noteDao.upsert(dto.toDomain().toEntity())
        }

        Result.success(
            SyncSummary(
                pushedCount = pushedCount,
                failedCount = failedCount,
                pulledCount = pulledItems.size,
            ),
        )
    }
}
