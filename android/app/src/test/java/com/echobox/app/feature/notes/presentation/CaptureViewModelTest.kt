package com.echobox.app.feature.notes.presentation

import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.NotesRepository
import com.echobox.app.feature.notes.domain.SyncStatus
import com.echobox.app.feature.notes.domain.SyncSummary
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class CaptureViewModelTest {
    private val testDispatcher = StandardTestDispatcher()

    @Before
    fun setUp() {
        Dispatchers.setMain(testDispatcher)
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    @Test
    fun `draft update and submit capture clears draft and triggers sync`() = runTest(testDispatcher) {
        val repo = FakeNotesRepository()
        val viewModel = CaptureViewModel(repository = repo, autoSync = false)

        viewModel.onIntent(CaptureUiIntent.DraftChanged("新的灵感草稿"))
        assertEquals("新的灵感草稿", viewModel.uiState.value.draft)

        viewModel.onIntent(CaptureUiIntent.SubmitCapture)
        advanceUntilIdle()

        val state = viewModel.uiState.value
        assertEquals("", state.draft)
        assertFalse(state.isSyncing)
        assertEquals(listOf("新的灵感草稿"), repo.capturedContents)
        assertEquals(1, repo.syncCalls)
        assertEquals(1, state.notes.size)
        assertEquals(SyncSummary(pushedCount = 1, failedCount = 0, pulledCount = 0), state.lastSyncSummary)
    }

    @Test
    fun `sync failure surfaces error message and dismiss clears it`() = runTest(testDispatcher) {
        val repo = FakeNotesRepository(
            nextSyncResult = Result.failure(IllegalStateException("network unreachable")),
        )
        val viewModel = CaptureViewModel(repository = repo, autoSync = false)

        viewModel.onIntent(CaptureUiIntent.SyncNow)
        advanceUntilIdle()

        assertTrue(viewModel.uiState.value.lastSyncError.orEmpty().contains("network unreachable"))

        viewModel.onIntent(CaptureUiIntent.DismissError)
        assertNull(viewModel.uiState.value.lastSyncError)
    }

    @Test
    fun `retryNote delegates to repository and triggers sync`() = runTest(testDispatcher) {
        val repo = FakeNotesRepository()
        val viewModel = CaptureViewModel(repository = repo, autoSync = false)

        viewModel.onIntent(CaptureUiIntent.RetryNote("local_uuid-1"))
        advanceUntilIdle()

        assertEquals(listOf("local_uuid-1"), repo.retriedNoteIds)
        assertEquals(1, repo.syncCalls)
    }

    private class FakeNotesRepository(
        var nextSyncResult: Result<SyncSummary> = Result.success(
            SyncSummary(pushedCount = 1, failedCount = 0, pulledCount = 0),
        ),
    ) : NotesRepository {
        private val notesFlow = MutableStateFlow<List<Note>>(emptyList())
        val capturedContents = mutableListOf<String>()
        val retriedNoteIds = mutableListOf<String>()
        var syncCalls = 0

        override fun observeNotes(): Flow<List<Note>> = notesFlow

        override suspend fun captureNote(content: String): Result<Note> {
            capturedContents.add(content)
            val note = Note(
                id = "local_${capturedContents.size}",
                content = content,
                createdAt = "2026-12-09T08:00:00Z",
                updatedAt = "2026-12-09T08:00:00Z",
                clientId = "cid_${capturedContents.size}",
                syncStatus = SyncStatus.PENDING_SYNC,
            )
            notesFlow.value = listOf(note) + notesFlow.value
            return Result.success(note)
        }

        override suspend fun retryNote(noteId: String): Result<Unit> {
            retriedNoteIds.add(noteId)
            return Result.success(Unit)
        }

        override suspend fun syncPendingAndPull(): Result<SyncSummary> {
            syncCalls++
            return nextSyncResult
        }
    }
}
