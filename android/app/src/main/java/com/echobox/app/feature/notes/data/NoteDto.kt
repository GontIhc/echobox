package com.echobox.app.feature.notes.data

import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.NoteStatus
import com.echobox.app.feature.notes.domain.SyncStatus
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CreateNoteRequestDto(
    val content: String,
    @SerialName("client_id") val clientId: String? = null,
    val tags: List<String>? = null,
)

@Serializable
data class UpdateNoteRequestDto(
    val status: String? = null,
    val pinned: Boolean? = null,
    val tags: List<String>? = null,
)

@Serializable
data class NoteDto(
    val id: String,
    @SerialName("client_id") val clientId: String? = null,
    val content: String,
    val status: String = NoteStatus.INBOX.name,
    val pinned: Boolean = false,
    val tags: List<String> = emptyList(),
    @SerialName("created_at") val createdAt: String,
    @SerialName("updated_at") val updatedAt: String,
)

@Serializable
data class NotesListResponseDto(
    val items: List<NoteDto>,
)

fun NoteDto.toDomain(): Note = Note(
    id = id,
    content = content,
    createdAt = createdAt,
    updatedAt = updatedAt,
    clientId = clientId,
    syncStatus = SyncStatus.SYNCED,
    lastSyncError = null,
    status = NoteStatus.entries.firstOrNull { it.name == status } ?: NoteStatus.INBOX,
    pinned = pinned,
    tags = tags,
)
