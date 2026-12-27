package com.echobox.app.feature.notes.domain

/**
 * 灵感笔记纯 Kotlin 领域模型（零平台依赖，便于跨端 1:1 复刻）。
 */
data class Note(
    val id: String,
    val content: String,
    val createdAt: String,
    val updatedAt: String,
    val clientId: String? = null,
    val syncStatus: SyncStatus = SyncStatus.SYNCED,
    val lastSyncError: String? = null,
    val status: NoteStatus = NoteStatus.INBOX,
    val pinned: Boolean = false,
    val tags: List<String> = emptyList(),
)
