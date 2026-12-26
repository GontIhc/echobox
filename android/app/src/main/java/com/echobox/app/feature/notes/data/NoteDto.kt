package com.echobox.app.feature.notes.data

import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.SyncStatus
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CreateNoteRequestDto(
    val content: String,
    @SerialName("client_id") val clientId: String? = null,
)

@Serializable
data class NoteDto(
    val id: String,
    @SerialName("client_id") val clientId: String? = null,
    val content: String,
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
)
