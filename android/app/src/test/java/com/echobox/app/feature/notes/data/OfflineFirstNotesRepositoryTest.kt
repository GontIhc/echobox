package com.echobox.app.feature.notes.data

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import com.echobox.app.core.database.EchoBoxDatabase
import com.echobox.app.feature.notes.domain.NoteStatus
import com.echobox.app.feature.notes.domain.SyncStatus
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import java.io.IOException

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class OfflineFirstNotesRepositoryTest {
    private lateinit var database: EchoBoxDatabase
    private lateinit var noteDao: NoteDao
    private lateinit var outboxDao: OutboxDao

    @Before
    fun setUp() {
        val context = ApplicationProvider.getApplicationContext<Context>()
        database = EchoBoxDatabase.createInMemory(context)
        noteDao = database.noteDao()
        outboxDao = database.outboxDao()
    }

    @After
    fun tearDown() {
        if (::database.isInitialized) {
            database.close()
        }
    }

    @Test
    fun `captureNote persists PENDING_SYNC note and outbox entry immediately`() = runBlocking {
        var enqueuedCount = 0
        val repo = OfflineFirstNotesRepository(
            noteDao = noteDao,
            outboxDao = outboxDao,
            remote = FakeRemote(),
            idGenerator = { "uuid-1" },
            clock = { "2026-12-09T08:00:00Z" },
            onOutboxEnqueued = { enqueuedCount++ },
            ioDispatcher = Dispatchers.Unconfined,
        )

        val result = repo.captureNote("离线记录的灵感")
        assertTrue(result.isSuccess)
        val note = result.getOrThrow()
        assertEquals("local_uuid-1", note.id)
        assertEquals("uuid-1", note.clientId)
        assertEquals(SyncStatus.PENDING_SYNC, note.syncStatus)
        assertEquals(1, enqueuedCount)

        val outbox = outboxDao.findByClientId("uuid-1")
        assertEquals("local_uuid-1", outbox?.localNoteId)
        assertEquals(SyncStatus.PENDING_SYNC.name, outbox?.status)
    }

    @Test
    fun `sync failure marks note FAILED and retry replays idempotently via clientId`() = runBlocking {
        val fakeRemote = FakeRemote(
            createResults = ArrayDeque(
                listOf(
                    Result.failure(IOException("offline")),
                    Result.success(
                        NoteDto(
                            id = "note_server_01",
                            clientId = "uuid-1",
                            content = "离线记录的灵感",
                            createdAt = "2026-12-09T08:00:00Z",
                            updatedAt = "2026-12-09T08:01:00Z",
                        ),
                    ),
                ),
            ),
        )
        val repo = OfflineFirstNotesRepository(
            noteDao = noteDao,
            outboxDao = outboxDao,
            remote = fakeRemote,
            idGenerator = { "uuid-1" },
            clock = { "2026-12-09T08:00:00Z" },
            ioDispatcher = Dispatchers.Unconfined,
        )

        val captured = repo.captureNote("离线记录的灵感").getOrThrow()

        val firstSync = repo.syncPendingAndPull().getOrThrow()
        assertEquals(0, firstSync.pushedCount)
        assertEquals(1, firstSync.failedCount)

        val failedNote = noteDao.findById(captured.id)
        assertEquals(SyncStatus.FAILED.name, failedNote?.syncStatus)
        assertEquals("offline", failedNote?.lastSyncError)
        assertEquals(1, outboxDao.findByClientId("uuid-1")?.retryCount)

        assertTrue(repo.retryNote(captured.id).isSuccess)
        assertEquals(SyncStatus.PENDING_SYNC.name, noteDao.findById(captured.id)?.syncStatus)

        val secondSync = repo.syncPendingAndPull().getOrThrow()
        assertEquals(1, secondSync.pushedCount)
        assertEquals(0, secondSync.failedCount)
        assertEquals(listOf("uuid-1", "uuid-1"), fakeRemote.pushedClientIds)
        assertNull(noteDao.findById(captured.id))
        assertNull(outboxDao.findByClientId("uuid-1"))

        val synced = noteDao.findById("note_server_01")
        assertEquals(SyncStatus.SYNCED.name, synced?.syncStatus)
        assertEquals("uuid-1", synced?.clientId)
    }

    @Test
    fun `syncPendingAndPull passes latest synced updatedAt cursor`() = runBlocking {
        noteDao.upsert(
            NoteEntity(
                id = "note_existing",
                content = "旧笔记",
                createdAt = "2026-12-09T07:00:00Z",
                updatedAt = "2026-12-09T07:30:00Z",
                syncStatus = SyncStatus.SYNCED.name,
            ),
        )
        val fakeRemote = FakeRemote(
            pulledNotes = listOf(
                NoteDto(
                    id = "note_remote_02",
                    content = "远端新笔记",
                    createdAt = "2026-12-09T08:00:00Z",
                    updatedAt = "2026-12-09T08:00:00Z",
                ),
            ),
        )
        val repo = OfflineFirstNotesRepository(
            noteDao = noteDao,
            outboxDao = outboxDao,
            remote = fakeRemote,
            ioDispatcher = Dispatchers.Unconfined,
        )

        val summary = repo.syncPendingAndPull().getOrThrow()
        assertEquals(1, summary.pulledCount)
        assertEquals(listOf<String?>("2026-12-09T07:30:00Z"), fakeRemote.requestedCursors)
        assertEquals(listOf("note_remote_02", "note_existing"), noteDao.listAll().map { it.id })
    }

    @Test
    fun `updateNote persists metadata locally and forwards patch for synced notes`() = runBlocking {
        noteDao.upsert(
            NoteEntity(
                id = "note_srv",
                content = "待置顶",
                createdAt = "2026-12-09T08:00:00Z",
                updatedAt = "2026-12-09T08:00:00Z",
                syncStatus = SyncStatus.SYNCED.name,
            ),
        )
        val fakeRemote = FakeRemote()
        val repo = OfflineFirstNotesRepository(
            noteDao = noteDao,
            outboxDao = outboxDao,
            remote = fakeRemote,
            clock = { "2026-12-09T08:10:00Z" },
            ioDispatcher = Dispatchers.Unconfined,
        )

        val updated = repo.updateNote(
            noteId = "note_srv",
            status = NoteStatus.ARCHIVED,
            pinned = true,
            tags = listOf(" sqlite ", "fts5"),
        ).getOrThrow()

        assertEquals(NoteStatus.ARCHIVED, updated.status)
        assertTrue(updated.pinned)
        assertEquals(listOf("sqlite", "fts5"), updated.tags)
        assertEquals(listOf("note_srv"), fakeRemote.patchedIds)
    }

    @Test
    fun `searchNotes falls back locally when remote search fails and rejects overlong query`() = runBlocking {
        noteDao.upsert(
            NoteEntity(
                id = "note_local",
                content = "灵匣本地全文检索兜底",
                createdAt = "2026-12-09T08:00:00Z",
                updatedAt = "2026-12-09T08:00:00Z",
                tagsJson = encodeTagsJson(listOf("fts5")),
            ),
        )
        val repo = OfflineFirstNotesRepository(
            noteDao = noteDao,
            outboxDao = outboxDao,
            remote = FakeRemote(searchResult = Result.failure(IOException("offline"))),
            ioDispatcher = Dispatchers.Unconfined,
        )

        val hits = repo.searchNotes("灵匣").getOrThrow()
        assertEquals(listOf("note_local"), hits.map { it.id })
        assertTrue(repo.searchNotes("a".repeat(513)).isFailure)
    }

    private class FakeRemote(
        private val createResults: ArrayDeque<Result<NoteDto>> = ArrayDeque(),
        private val pulledNotes: List<NoteDto> = emptyList(),
        private val searchResult: Result<List<NoteDto>> = Result.success(emptyList()),
    ) : NotesRemoteDataSource {
        val pushedClientIds = mutableListOf<String?>()
        val requestedCursors = mutableListOf<String?>()
        val patchedIds = mutableListOf<String>()

        override suspend fun createNote(content: String, clientId: String?): Result<NoteDto> {
            pushedClientIds.add(clientId)
            return if (createResults.isNotEmpty()) {
                createResults.removeFirst()
            } else {
                Result.success(
                    NoteDto(
                        id = "note_default",
                        clientId = clientId,
                        content = content,
                        createdAt = "2026-12-09T08:00:00Z",
                        updatedAt = "2026-12-09T08:00:00Z",
                    ),
                )
            }
        }

        override suspend fun listNotes(updatedAfter: String?): Result<List<NoteDto>> {
            requestedCursors.add(updatedAfter)
            return Result.success(pulledNotes)
        }

        override suspend fun updateNote(id: String, request: UpdateNoteRequestDto): Result<NoteDto> {
            patchedIds.add(id)
            return Result.success(
                NoteDto(
                    id = id,
                    content = "待置顶",
                    status = request.status ?: NoteStatus.INBOX.name,
                    pinned = request.pinned ?: false,
                    tags = request.tags ?: emptyList(),
                    createdAt = "2026-12-09T08:00:00Z",
                    updatedAt = "2026-12-09T08:10:00Z",
                ),
            )
        }

        override suspend fun searchNotes(query: String, status: String?, tag: String?): Result<List<NoteDto>> {
            return searchResult
        }
    }
}
