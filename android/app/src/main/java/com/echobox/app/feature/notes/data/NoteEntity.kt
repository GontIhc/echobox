package com.echobox.app.feature.notes.data

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.Index
import androidx.room.PrimaryKey
import com.echobox.app.feature.notes.domain.Note

@Entity(
    tableName = "notes",
    indices = [Index(value = ["created_at"])],
)
data class NoteEntity(
    @PrimaryKey val id: String,
    val content: String,
    @ColumnInfo(name = "created_at") val createdAt: String,
    @ColumnInfo(name = "updated_at") val updatedAt: String,
)

fun NoteEntity.toDomain(): Note = Note(
    id = id,
    content = content,
    createdAt = createdAt,
    updatedAt = updatedAt,
)

fun Note.toEntity(): NoteEntity = NoteEntity(
    id = id,
    content = content,
    createdAt = createdAt,
    updatedAt = updatedAt,
)
