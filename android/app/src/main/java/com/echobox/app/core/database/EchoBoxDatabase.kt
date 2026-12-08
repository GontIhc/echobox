package com.echobox.app.core.database

import android.content.Context
import androidx.room.Database
import androidx.room.Room
import androidx.room.RoomDatabase
import com.echobox.app.feature.notes.data.NoteDao
import com.echobox.app.feature.notes.data.NoteEntity

@Database(
    entities = [NoteEntity::class],
    version = 1,
    exportSchema = false,
)
abstract class EchoBoxDatabase : RoomDatabase() {
    abstract fun noteDao(): NoteDao

    companion object {
        fun createInMemory(context: Context): EchoBoxDatabase =
            Room.inMemoryDatabaseBuilder(context, EchoBoxDatabase::class.java)
                .allowMainThreadQueries()
                .build()

        fun create(context: Context, dbName: String = "echobox.db"): EchoBoxDatabase =
            Room.databaseBuilder(context.applicationContext, EchoBoxDatabase::class.java, dbName)
                .build()
    }
}
