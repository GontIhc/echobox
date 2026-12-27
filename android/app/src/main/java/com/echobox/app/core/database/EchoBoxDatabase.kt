package com.echobox.app.core.database

import android.content.Context
import androidx.room.Database
import androidx.room.Room
import androidx.room.RoomDatabase
import androidx.room.migration.Migration
import androidx.sqlite.db.SupportSQLiteDatabase
import com.echobox.app.feature.notes.data.NoteDao
import com.echobox.app.feature.notes.data.NoteEntity
import com.echobox.app.feature.notes.data.OutboxDao
import com.echobox.app.feature.notes.data.OutboxEntity

@Database(
    entities = [NoteEntity::class, OutboxEntity::class],
    version = 3,
    exportSchema = false,
)
abstract class EchoBoxDatabase : RoomDatabase() {
    abstract fun noteDao(): NoteDao

    abstract fun outboxDao(): OutboxDao

    companion object {
        val MIGRATION_1_2: Migration = object : Migration(1, 2) {
            override fun migrate(db: SupportSQLiteDatabase) {
                db.execSQL("ALTER TABLE notes ADD COLUMN client_id TEXT")
                db.execSQL("ALTER TABLE notes ADD COLUMN sync_status TEXT NOT NULL DEFAULT 'SYNCED'")
                db.execSQL("ALTER TABLE notes ADD COLUMN last_sync_error TEXT")
                db.execSQL("CREATE INDEX IF NOT EXISTS index_notes_client_id ON notes (client_id)")
                db.execSQL(
                    """
                    CREATE TABLE IF NOT EXISTS outbox_notes (
                        client_id TEXT NOT NULL PRIMARY KEY,
                        local_note_id TEXT NOT NULL,
                        content TEXT NOT NULL,
                        status TEXT NOT NULL,
                        retry_count INTEGER NOT NULL,
                        last_error TEXT,
                        created_at TEXT NOT NULL,
                        updated_at TEXT NOT NULL
                    )
                    """.trimIndent(),
                )
                db.execSQL("CREATE INDEX IF NOT EXISTS index_outbox_notes_local_note_id ON outbox_notes (local_note_id)")
                db.execSQL("CREATE INDEX IF NOT EXISTS index_outbox_notes_status ON outbox_notes (status)")
            }
        }

        fun createInMemory(context: Context): EchoBoxDatabase =
            Room.inMemoryDatabaseBuilder(context, EchoBoxDatabase::class.java)
                .allowMainThreadQueries()
                .build()

        val MIGRATION_2_3: Migration = object : Migration(2, 3) {
            override fun migrate(db: SupportSQLiteDatabase) {
                db.execSQL("ALTER TABLE notes ADD COLUMN status TEXT NOT NULL DEFAULT 'INBOX'")
                db.execSQL("ALTER TABLE notes ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0")
                db.execSQL("ALTER TABLE notes ADD COLUMN tags_json TEXT NOT NULL DEFAULT '[]'")
            }
        }

        @Volatile
        private var instance: EchoBoxDatabase? = null

        fun getInstance(context: Context, dbName: String = "echobox.db"): EchoBoxDatabase =
            instance ?: synchronized(this) {
                instance ?: create(context, dbName).also { instance = it }
            }

        fun create(context: Context, dbName: String = "echobox.db"): EchoBoxDatabase =
            Room.databaseBuilder(context.applicationContext, EchoBoxDatabase::class.java, dbName)
                .addMigrations(MIGRATION_1_2, MIGRATION_2_3)
                .build()
    }
}
