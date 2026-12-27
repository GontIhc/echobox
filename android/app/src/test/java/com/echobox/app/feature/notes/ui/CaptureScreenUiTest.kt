package com.echobox.app.feature.notes.ui

import android.content.Context
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performTextInput
import androidx.test.core.app.ApplicationProvider
import com.echobox.app.R
import com.echobox.app.core.designsystem.EchoBoxTheme
import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.NoteSearchFilter
import com.echobox.app.feature.notes.domain.NoteStatus
import com.echobox.app.feature.notes.domain.SyncStatus
import com.echobox.app.feature.notes.presentation.CaptureUiIntent
import com.echobox.app.feature.notes.presentation.CaptureUiState
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.update
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w411dp-h915dp")
class CaptureScreenUiTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun `offline capture adds note with pending status and clears draft`() {
        val stateFlow = MutableStateFlow(CaptureUiState())

        composeRule.setContent {
            EchoBoxTheme {
                val uiState by stateFlow.collectAsState()
                CaptureScreen(
                    uiState = uiState,
                    onIntent = { intent ->
                        when (intent) {
                            is CaptureUiIntent.DraftChanged -> stateFlow.update { it.copy(draft = intent.text) }
                            CaptureUiIntent.SubmitCapture -> stateFlow.update { current ->
                                val note = Note(
                                    id = "local_1",
                                    content = current.draft,
                                    createdAt = "2026-12-10T08:00:00Z",
                                    updatedAt = "2026-12-10T08:00:00Z",
                                    clientId = "cid_1",
                                    syncStatus = SyncStatus.PENDING_SYNC,
                                )
                                val nextNotes = listOf(note) + current.notes
                                current.copy(
                                    draft = "",
                                    notes = nextNotes,
                                    visibleNotes = NoteSearchFilter.filterAndSortNotes(
                                        notes = nextNotes,
                                        query = current.searchQuery,
                                        status = current.selectedStatus,
                                        tag = current.selectedTag,
                                    ),
                                )
                            }

                            else -> Unit
                        }
                    },
                    onOpenDiagnostics = {},
                )
            }
        }

        composeRule.onNodeWithTag("capture_draft_input").performTextInput("离线灵感测试")
        composeRule.onNodeWithTag("capture_save_button").performClick()
        composeRule.waitForIdle()

        val pendingLabel = ApplicationProvider.getApplicationContext<Context>()
            .getString(R.string.capture_sync_status_pending)
        assertEquals("", stateFlow.value.draft)
        composeRule.onNodeWithText("离线灵感测试").assertIsDisplayed()
        composeRule.onNodeWithText(pendingLabel).assertIsDisplayed()
    }

    @Test
    fun `search, status filter chips, and tag chip filter visible notes`() {
        val inboxNote = Note(
            id = "n1",
            content = "FTS5 收件箱灵感",
            createdAt = "2026-12-10T08:00:00Z",
            updatedAt = "2026-12-10T08:00:00Z",
            status = NoteStatus.INBOX,
            tags = listOf("sqlite", "fts5"),
        )
        val archivedNote = Note(
            id = "n2",
            content = "已归档旧笔记",
            createdAt = "2026-12-10T07:00:00Z",
            updatedAt = "2026-12-10T07:00:00Z",
            status = NoteStatus.ARCHIVED,
            tags = listOf("archive"),
        )
        val notes = listOf(inboxNote, archivedNote)
        val stateFlow = MutableStateFlow(
            CaptureUiState(
                notes = notes,
                selectedStatus = NoteStatus.INBOX,
                visibleNotes = NoteSearchFilter.filterAndSortNotes(notes, "", NoteStatus.INBOX),
            ),
        )

        composeRule.setContent {
            EchoBoxTheme {
                val uiState by stateFlow.collectAsState()
                CaptureScreen(
                    uiState = uiState,
                    onIntent = { intent ->
                        stateFlow.update { current ->
                            val nextQuery = if (intent is CaptureUiIntent.SearchQueryChanged) {
                                intent.query
                            } else {
                                current.searchQuery
                            }
                            val nextStatus = if (intent is CaptureUiIntent.StatusFilterChanged) {
                                intent.status
                            } else {
                                current.selectedStatus
                            }
                            val nextTag = if (intent is CaptureUiIntent.TagFilterChanged) {
                                intent.tag
                            } else {
                                current.selectedTag
                            }
                            current.copy(
                                searchQuery = nextQuery,
                                selectedStatus = nextStatus,
                                selectedTag = nextTag,
                                visibleNotes = NoteSearchFilter.filterAndSortNotes(
                                    notes = current.notes,
                                    query = nextQuery,
                                    status = nextStatus,
                                    tag = nextTag,
                                ),
                            )
                        }
                    },
                    onOpenDiagnostics = {},
                )
            }
        }

        composeRule.onNodeWithText("FTS5 收件箱灵感").assertIsDisplayed()
        composeRule.onNodeWithText("#sqlite").performClick()
        composeRule.waitForIdle()
        composeRule.onNodeWithTag("capture_active_tag_chip").assertIsDisplayed()
        composeRule.onNodeWithTag("capture_active_tag_chip").performClick()
        composeRule.waitForIdle()
        assertEquals(null, stateFlow.value.selectedTag)

        composeRule.onNodeWithTag("capture_search_input").performTextInput("不存在的词")
        composeRule.waitForIdle()
        composeRule.onNodeWithTag("capture_clear_search_button").performClick()
        composeRule.waitForIdle()
        assertEquals("", stateFlow.value.searchQuery)

        composeRule.onNodeWithTag("capture_filter_archived").performClick()
        composeRule.waitForIdle()
        composeRule.onNodeWithText("已归档旧笔记").assertIsDisplayed()
        composeRule.onNodeWithTag("capture_filter_all").performClick()
        composeRule.waitForIdle()
        assertEquals(2, stateFlow.value.visibleNotes.size)
    }

    @Test
    fun `failed note retry button and error banner dismiss trigger intents`() {
        val failedNote = Note(
            id = "local_failed",
            content = "同步失败笔记",
            createdAt = "2026-12-10T08:00:00Z",
            updatedAt = "2026-12-10T08:00:00Z",
            syncStatus = SyncStatus.FAILED,
            lastSyncError = "offline",
        )
        val receivedIntents = mutableListOf<CaptureUiIntent>()
        val stateFlow = MutableStateFlow(
            CaptureUiState(
                notes = listOf(failedNote),
                visibleNotes = listOf(failedNote),
                lastSyncError = "network timeout",
            ),
        )

        composeRule.setContent {
            EchoBoxTheme {
                val uiState by stateFlow.collectAsState()
                CaptureScreen(
                    uiState = uiState,
                    onIntent = { intent ->
                        receivedIntents.add(intent)
                        if (intent is CaptureUiIntent.DismissError) {
                            stateFlow.update { it.copy(lastSyncError = null) }
                        }
                    },
                    onOpenDiagnostics = {},
                )
            }
        }

        composeRule.onNodeWithTag("capture_list")
            .performScrollToNode(hasTestTag("capture_retry_button_local_failed"))
        composeRule.onNodeWithTag("capture_retry_button_local_failed").performClick()
        composeRule.onNodeWithTag("capture_dismiss_error_button").performClick()
        composeRule.waitForIdle()

        assertTrue(receivedIntents.contains(CaptureUiIntent.RetryNote("local_failed")))
        assertTrue(receivedIntents.contains(CaptureUiIntent.DismissError))
        assertEquals(null, stateFlow.value.lastSyncError)
    }
}
