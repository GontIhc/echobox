package com.echobox.app.feature.notes.domain

import kotlinx.coroutines.flow.Flow

/**
 * 一次 Outbox 推送与增量拉取的结果汇总。
 */
data class SyncSummary(
    val pushedCount: Int,
    val failedCount: Int,
    val pulledCount: Int,
)

/**
 * 灵感笔记离线优先仓库抽象（纯 Kotlin 领域边界，零平台依赖）。
 */
interface NotesRepository {
    fun observeNotes(): Flow<List<Note>>

    suspend fun captureNote(content: String): Result<Note>

    suspend fun retryNote(noteId: String): Result<Unit>

    suspend fun updateNote(
        noteId: String,
        status: NoteStatus? = null,
        pinned: Boolean? = null,
        tags: List<String>? = null,
    ): Result<Note>

    suspend fun searchNotes(
        query: String,
        status: NoteStatus? = null,
        tag: String? = null,
    ): Result<List<Note>>

    suspend fun syncPendingAndPull(): Result<SyncSummary>
}
