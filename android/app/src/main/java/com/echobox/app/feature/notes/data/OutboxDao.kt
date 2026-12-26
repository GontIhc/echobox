package com.echobox.app.feature.notes.data

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert

@Dao
interface OutboxDao {
    @Upsert
    suspend fun upsert(entry: OutboxEntity)

    @Query(
        "SELECT * FROM outbox_notes " +
            "WHERE status IN ('PENDING_SYNC', 'FAILED') " +
            "ORDER BY created_at ASC, rowid ASC",
    )
    suspend fun listActionable(): List<OutboxEntity>

    @Query("SELECT * FROM outbox_notes WHERE client_id = :clientId LIMIT 1")
    suspend fun findByClientId(clientId: String): OutboxEntity?

    @Query("SELECT * FROM outbox_notes WHERE local_note_id = :localNoteId LIMIT 1")
    suspend fun findByLocalNoteId(localNoteId: String): OutboxEntity?

    @Query("DELETE FROM outbox_notes WHERE client_id = :clientId")
    suspend fun deleteByClientId(clientId: String): Int
}
