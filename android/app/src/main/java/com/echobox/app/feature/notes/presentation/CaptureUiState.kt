package com.echobox.app.feature.notes.presentation

import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.SyncSummary

/**
 * 极速捕捉流页面不可变状态（UDF）。
 */
data class CaptureUiState(
    val draft: String = "",
    val notes: List<Note> = emptyList(),
    val isSyncing: Boolean = false,
    val lastSyncError: String? = null,
    val lastSyncSummary: SyncSummary? = null,
)

/**
 * 极速捕捉流页面用户意图（UDF）。
 */
sealed interface CaptureUiIntent {
    data class DraftChanged(val text: String) : CaptureUiIntent
    data object SubmitCapture : CaptureUiIntent
    data class RetryNote(val noteId: String) : CaptureUiIntent
    data object SyncNow : CaptureUiIntent
    data object DismissError : CaptureUiIntent
}
