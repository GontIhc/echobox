package com.echobox.app.feature.notes.data

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.Index
import androidx.room.PrimaryKey
import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.NoteStatus
import com.echobox.app.feature.notes.domain.SyncStatus
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json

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
    @ColumnInfo(name = "status", defaultValue = "INBOX")
    val status: String = NoteStatus.INBOX.name,
    @ColumnInfo(name = "pinned", defaultValue = "0")
    val pinned: Boolean = false,
    @ColumnInfo(name = "tags_json", defaultValue = "[]")
    val tagsJson: String = "[]",
)

private val tagsSerializer = ListSerializer(String.serializer())
private val tagsJsonCodec = Json

fun encodeTagsJson(tags: List<String>): String =
    tagsJsonCodec.encodeToString(tagsSerializer, tags)

fun decodeTagsJson(raw: String): List<String> =
    if (raw.isBlank()) {
        emptyList()
    } else {
        try {
            tagsJsonCodec.decodeFromString(tagsSerializer, raw)
        } catch (_: Exception) {
            emptyList()
        }
    }

fun NoteEntity.toDomain(): Note = Note(
    id = id,
    content = content,
    createdAt = createdAt,
    updatedAt = updatedAt,
    clientId = clientId,
    syncStatus = parseSyncStatus(syncStatus),
    lastSyncError = lastSyncError,
    status = parseNoteStatus(status),
    pinned = pinned,
    tags = decodeTagsJson(tagsJson),
)

fun Note.toEntity(): NoteEntity = NoteEntity(
    id = id,
    content = content,
    createdAt = createdAt,
    updatedAt = updatedAt,
    clientId = clientId,
    syncStatus = syncStatus.name,
    lastSyncError = lastSyncError,
    status = status.name,
    pinned = pinned,
    tagsJson = encodeTagsJson(tags),
)

private fun parseSyncStatus(raw: String): SyncStatus =
    SyncStatus.entries.firstOrNull { it.name == raw } ?: SyncStatus.SYNCED

private fun parseNoteStatus(raw: String): NoteStatus =
    NoteStatus.entries.firstOrNull { it.name == raw } ?: NoteStatus.INBOX
