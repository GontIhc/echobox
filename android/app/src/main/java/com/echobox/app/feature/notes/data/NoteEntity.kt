package com.echobox.app.feature.notes.data

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.Index
import androidx.room.PrimaryKey
import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.SyncStatus

@Entity(
    tableName = "notes",
    indices = [
        Index(value = ["created_at"]),
        Index(value = ["client_id"]),
    ],
)
data class NoteEntity(
    @PrimaryKey val id: String,
    val content: String,
    @ColumnInfo(name = "created_at") val createdAt: String,
    @ColumnInfo(name = "updated_at") val updatedAt: String,
    @ColumnInfo(name = "client_id") val clientId: String? = null,
    @ColumnInfo(name = "sync_status", defaultValue = "SYNCED")
    val syncStatus: String = SyncStatus.SYNCED.name,
    @ColumnInfo(name = "last_sync_error") val lastSyncError: String? = null,
)

fun NoteEntity.toDomain(): Note = Note(
    id = id,
    content = content,
    createdAt = createdAt,
    updatedAt = updatedAt,
    clientId = clientId,
    syncStatus = parseSyncStatus(syncStatus),
    lastSyncError = lastSyncError,
)

fun Note.toEntity(): NoteEntity = NoteEntity(
    id = id,
    content = content,
    createdAt = createdAt,
    updatedAt = updatedAt,
    clientId = clientId,
    syncStatus = syncStatus.name,
    lastSyncError = lastSyncError,
)

private fun parseSyncStatus(raw: String): SyncStatus =
    SyncStatus.entries.firstOrNull { it.name == raw } ?: SyncStatus.SYNCED
