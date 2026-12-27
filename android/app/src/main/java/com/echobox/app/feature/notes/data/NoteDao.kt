package com.echobox.app.feature.notes.data

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert
import kotlinx.coroutines.flow.Flow

@Dao
interface NoteDao {
    @Upsert
    suspend fun upsert(note: NoteEntity)

    @Query("SELECT * FROM notes ORDER BY pinned DESC, created_at DESC, rowid DESC")
    suspend fun listAll(): List<NoteEntity>

    @Query("SELECT * FROM notes ORDER BY pinned DESC, created_at DESC, rowid DESC")
    fun observeAll(): Flow<List<NoteEntity>>

    @Query("SELECT * FROM notes WHERE id = :id LIMIT 1")
    suspend fun findById(id: String): NoteEntity?

    @Query("SELECT * FROM notes WHERE client_id = :clientId LIMIT 1")
    suspend fun findByClientId(clientId: String): NoteEntity?

    @Query("SELECT MAX(updated_at) FROM notes WHERE sync_status = 'SYNCED'")
    suspend fun findLatestSyncedUpdatedAt(): String?

    @Query("UPDATE notes SET sync_status = :status, last_sync_error = :lastError WHERE id = :id")
    suspend fun updateSyncStatus(id: String, status: String, lastError: String?): Int

    @Query(
        "UPDATE notes SET status = :status, pinned = :pinned, tags_json = :tagsJson, updated_at = :updatedAt WHERE id = :id",
    )
    suspend fun updateMetadata(
        id: String,
        status: String,
        pinned: Boolean,
        tagsJson: String,
        updatedAt: String,
    ): Int

    @Query("DELETE FROM notes WHERE id = :id")
    suspend fun deleteById(id: String): Int
}
