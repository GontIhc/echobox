package com.echobox.app.feature.notes.data

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import com.echobox.app.core.database.EchoBoxDatabase
import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.NoteStatus
import com.echobox.app.feature.notes.domain.SyncStatus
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
    private lateinit var outboxDao: OutboxDao

    @Before
    fun setUp() {
        val context = ApplicationProvider.getApplicationContext<Context>()
        database = EchoBoxDatabase.createInMemory(context)
        dao = database.noteDao()
        outboxDao = database.outboxDao()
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
            clientId = "cid_01",
            syncStatus = SyncStatus.FAILED,
            lastSyncError = "timeout",
            status = NoteStatus.ARCHIVED,
            pinned = true,
            tags = listOf("sqlite", "fts5"),
        )

        val entity = domain.toEntity()
        assertEquals(domain.id, entity.id)
        assertEquals(domain.content, entity.content)
        assertEquals(domain.createdAt, entity.createdAt)
        assertEquals(domain.updatedAt, entity.updatedAt)
        assertEquals(domain.clientId, entity.clientId)
        assertEquals(domain.syncStatus.name, entity.syncStatus)
        assertEquals(domain.lastSyncError, entity.lastSyncError)
        assertEquals(domain.status.name, entity.status)
        assertEquals(domain.pinned, entity.pinned)
        assertEquals(encodeTagsJson(domain.tags), entity.tagsJson)
        assertEquals(domain, entity.toDomain())
    }

    @Test
    fun `noteDao orders pinned notes first and updates metadata`() = runBlocking {
        val olderPinned = NoteEntity(
            id = "note_pinned",
            content = "置顶旧笔记",
            createdAt = "2026-12-08T07:00:00Z",
            updatedAt = "2026-12-08T07:00:00Z",
            pinned = true,
        )
        val newerNormal = NoteEntity(
            id = "note_normal",
            content = "普通新笔记",
            createdAt = "2026-12-08T09:00:00Z",
            updatedAt = "2026-12-08T09:00:00Z",
            pinned = false,
        )
        dao.upsert(newerNormal)
        dao.upsert(olderPinned)

        assertEquals(listOf("note_pinned", "note_normal"), dao.listAll().map { it.id })

        assertEquals(
            1,
            dao.updateMetadata(
                id = "note_normal",
                status = NoteStatus.ARCHIVED.name,
                pinned = true,
                tagsJson = encodeTagsJson(listOf("archive")),
                updatedAt = "2026-12-08T10:00:00Z",
            ),
        )
        val updated = dao.findById("note_normal")?.toDomain()
        assertEquals(NoteStatus.ARCHIVED, updated?.status)
        assertEquals(true, updated?.pinned)
        assertEquals(listOf("archive"), updated?.tags)
        assertEquals(listOf("note_normal", "note_pinned"), dao.listAll().map { it.id })
    }

    @Test
    fun `noteDao supports clientId lookup, sync status update, and latest synced cursor`() = runBlocking {
        val synced = NoteEntity(
            id = "note_01",
            content = "已同步",
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:05:00Z",
            clientId = "cid_01",
            syncStatus = SyncStatus.SYNCED.name,
        )
        val pending = NoteEntity(
            id = "local_cid_02",
            content = "待同步",
            createdAt = "2026-12-08T09:00:00Z",
            updatedAt = "2026-12-08T09:00:00Z",
            clientId = "cid_02",
            syncStatus = SyncStatus.PENDING_SYNC.name,
        )
        dao.upsert(synced)
        dao.upsert(pending)

        assertEquals(synced, dao.findByClientId("cid_01"))
        assertEquals("2026-12-08T08:05:00Z", dao.findLatestSyncedUpdatedAt())

        assertEquals(1, dao.updateSyncStatus("local_cid_02", SyncStatus.FAILED.name, "offline"))
        val updated = dao.findById("local_cid_02")
        assertEquals(SyncStatus.FAILED.name, updated?.syncStatus)
        assertEquals("offline", updated?.lastSyncError)
    }

    @Test
    fun `outboxDao lists actionable entries oldest first and deletes by clientId`() = runBlocking {
        val older = OutboxEntity(
            clientId = "cid_1",
            localNoteId = "local_cid_1",
            content = "older",
            status = SyncStatus.PENDING_SYNC.name,
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:00:00Z",
        )
        val failed = OutboxEntity(
            clientId = "cid_2",
            localNoteId = "local_cid_2",
            content = "failed",
            status = SyncStatus.FAILED.name,
            retryCount = 1,
            lastError = "network",
            createdAt = "2026-12-08T08:01:00Z",
            updatedAt = "2026-12-08T08:02:00Z",
        )
        val synced = OutboxEntity(
            clientId = "cid_3",
            localNoteId = "local_cid_3",
            content = "done",
            status = SyncStatus.SYNCED.name,
            createdAt = "2026-12-08T08:03:00Z",
            updatedAt = "2026-12-08T08:03:00Z",
        )

        outboxDao.upsert(failed)
        outboxDao.upsert(older)
        outboxDao.upsert(synced)

        assertEquals(listOf("cid_1", "cid_2"), outboxDao.listActionable().map { it.clientId })
        assertEquals(failed, outboxDao.findByLocalNoteId("local_cid_2"))
        assertEquals(1, outboxDao.deleteByClientId("cid_1"))
        assertNull(outboxDao.findByClientId("cid_1"))
    }
}
