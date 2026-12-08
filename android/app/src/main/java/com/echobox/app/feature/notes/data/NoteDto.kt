package com.echobox.app.feature.notes.data

import com.echobox.app.feature.notes.domain.Note
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CreateNoteRequestDto(
    val content: String,
)

@Serializable
data class NoteDto(
    val id: String,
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
)
