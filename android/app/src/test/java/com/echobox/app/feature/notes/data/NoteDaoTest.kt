package com.echobox.app.feature.notes.data

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import com.echobox.app.core.database.EchoBoxDatabase
import com.echobox.app.feature.notes.domain.Note
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class NoteDaoTest {
    private lateinit var database: EchoBoxDatabase
    private lateinit var dao: NoteDao

    @Before
    fun setUp() {
        val context = ApplicationProvider.getApplicationContext<Context>()
        database = EchoBoxDatabase.createInMemory(context)
        dao = database.noteDao()
    }

    @After
    fun tearDown() {
        if (::database.isInitialized) {
            database.close()
        }
    }

    @Test
    fun `empty database returns empty list`() = runBlocking {
        assertEquals(emptyList<NoteEntity>(), dao.listAll())
        assertEquals(emptyList<NoteEntity>(), dao.observeAll().first())
    }

    @Test
    fun `upsert and listAll order notes newest first including same timestamp`() = runBlocking {
        val first = NoteEntity(
            id = "note_01",
            content = "第一条灵感",
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:00:00Z",
        )
        val second = NoteEntity(
            id = "note_02",
            content = "第二条灵感",
            createdAt = "2026-12-08T08:05:00Z",
            updatedAt = "2026-12-08T08:05:00Z",
        )
        val third = NoteEntity(
            id = "note_03",
            content = "第三条同秒灵感",
            createdAt = "2026-12-08T08:05:00Z",
            updatedAt = "2026-12-08T08:05:00Z",
        )

        dao.upsert(first)
        dao.upsert(second)
        dao.upsert(third)

        val expectedIds = listOf("note_03", "note_02", "note_01")
        assertEquals(expectedIds, dao.listAll().map { it.id })
        assertEquals(expectedIds, dao.observeAll().first().map { it.id })
    }

    @Test
    fun `findById returns matching note or null`() = runBlocking {
        val note = NoteEntity(
            id = "note_01",
            content = "可查找的灵感",
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:00:00Z",
        )
        dao.upsert(note)

        assertEquals(note, dao.findById("note_01"))
        assertNull(dao.findById("missing_note"))
    }

    @Test
    fun `upsert updates existing note content and updatedAt`() = runBlocking {
        val original = NoteEntity(
            id = "note_01",
            content = "初版内容",
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:00:00Z",
        )
        val updated = original.copy(
            content = "修订后内容",
            updatedAt = "2026-12-08T08:10:00Z",
        )

        dao.upsert(original)
        dao.upsert(updated)

        assertEquals(listOf(updated), dao.listAll())
        assertEquals(updated, dao.findById("note_01"))
    }

    @Test
    fun `deleteById removes only target note`() = runBlocking {
        val note1 = NoteEntity(
            id = "note_01",
            content = "保留项",
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:00:00Z",
        )
        val note2 = NoteEntity(
            id = "note_02",
            content = "待删除项",
            createdAt = "2026-12-08T08:05:00Z",
            updatedAt = "2026-12-08T08:05:00Z",
        )
        dao.upsert(note1)
        dao.upsert(note2)

        assertEquals(1, dao.deleteById("note_02"))
        assertEquals(0, dao.deleteById("note_02"))
        assertEquals(listOf(note1), dao.listAll())
        assertNull(dao.findById("note_02"))
    }

    @Test
    fun `entity and domain mapping is lossless`() {
        val domain = Note(
            id = "note_01",
            content = "双向映射验证",
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:01:00Z",
        )

        val entity = domain.toEntity()
        assertEquals(domain.id, entity.id)
        assertEquals(domain.content, entity.content)
        assertEquals(domain.createdAt, entity.createdAt)
        assertEquals(domain.updatedAt, entity.updatedAt)
        assertEquals(domain, entity.toDomain())
    }
}
