package com.echobox.app.feature.notes.data

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.Index
import androidx.room.PrimaryKey
import com.echobox.app.feature.notes.domain.SyncStatus

/**
 * 离线 Outbox 待同步队列表：客户端生成 UUID client_id 保证幂等重放。
 */
@Entity(
    tableName = "outbox_notes",
    indices = [
        Index(value = ["local_note_id"]),
        Index(value = ["status"]),
    ],
)
data class OutboxEntity(
    @PrimaryKey
    @ColumnInfo(name = "client_id")
    val clientId: String,
    @ColumnInfo(name = "local_note_id")
    val localNoteId: String,
    val content: String,
    val status: String = SyncStatus.PENDING_SYNC.name,
    @ColumnInfo(name = "retry_count")
    val retryCount: Int = 0,
    @ColumnInfo(name = "last_error")
    val lastError: String? = null,
    @ColumnInfo(name = "created_at")
    val createdAt: String,
    @ColumnInfo(name = "updated_at")
    val updatedAt: String,
)
