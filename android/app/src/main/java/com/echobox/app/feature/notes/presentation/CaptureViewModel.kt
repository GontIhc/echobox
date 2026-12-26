package com.echobox.app.feature.notes.presentation

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import com.echobox.app.feature.notes.domain.NotesRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/**
 * 极速捕捉流 ViewModel：只依赖纯领域层 NotesRepository，不直接接触网络或数据库实现。
 */
class CaptureViewModel(
    private val repository: NotesRepository,
    autoSync: Boolean = false,
) : ViewModel() {
    private val _uiState = MutableStateFlow(CaptureUiState())
    val uiState: StateFlow<CaptureUiState> = _uiState.asStateFlow()

    private var syncJob: Job? = null

    init {
        viewModelScope.launch {
            repository.observeNotes().collect { items ->
                _uiState.update { it.copy(notes = items) }
            }
        }
        if (autoSync) {
            triggerSync()
        }
    }

    fun onIntent(intent: CaptureUiIntent) {
        when (intent) {
            is CaptureUiIntent.DraftChanged -> {
                _uiState.update { it.copy(draft = intent.text) }
            }

            CaptureUiIntent.SubmitCapture -> submitCapture()
            is CaptureUiIntent.RetryNote -> retryNote(intent.noteId)
            CaptureUiIntent.SyncNow -> triggerSync()
            CaptureUiIntent.DismissError -> {
                _uiState.update { it.copy(lastSyncError = null) }
            }
        }
    }

    private fun submitCapture() {
        val text = _uiState.value.draft
        if (text.isBlank()) return

        viewModelScope.launch {
            val result = try {
                repository.captureNote(text)
            } catch (e: CancellationException) {
                throw e
            }
            result.onSuccess {
                _uiState.update { it.copy(draft = "", lastSyncError = null) }
                triggerSync()
            }.onFailure { err ->
                _uiState.update {
                    it.copy(lastSyncError = err.message ?: err::class.simpleName ?: "capture failed")
                }
            }
        }
    }

    private fun retryNote(noteId: String) {
        viewModelScope.launch {
            val result = try {
                repository.retryNote(noteId)
            } catch (e: CancellationException) {
                throw e
            }
            result.onSuccess {
                _uiState.update { it.copy(lastSyncError = null) }
                triggerSync()
            }.onFailure { err ->
                _uiState.update {
                    it.copy(lastSyncError = err.message ?: err::class.simpleName ?: "retry failed")
                }
            }
        }
    }

    private fun triggerSync() {
        syncJob?.cancel()
        syncJob = viewModelScope.launch {
            _uiState.update { it.copy(isSyncing = true, lastSyncError = null) }
            val result = try {
                repository.syncPendingAndPull()
            } catch (e: CancellationException) {
                throw e
            }
            result.onSuccess { summary ->
                _uiState.update {
                    it.copy(
                        isSyncing = false,
                        lastSyncSummary = summary,
                        lastSyncError = null,
                    )
                }
            }.onFailure { err ->
                _uiState.update {
                    it.copy(
                        isSyncing = false,
                        lastSyncError = err.message ?: err::class.simpleName ?: "sync failed",
                    )
                }
            }
        }
    }

    companion object {
        fun factory(
            repository: NotesRepository,
            autoSync: Boolean = false,
        ): ViewModelProvider.Factory = object : ViewModelProvider.Factory {
            @Suppress("UNCHECKED_CAST")
            override fun <T : ViewModel> create(modelClass: Class<T>): T {
                if (modelClass.isAssignableFrom(CaptureViewModel::class.java)) {
                    return CaptureViewModel(repository = repository, autoSync = autoSync) as T
                }
                throw IllegalArgumentException("Unknown ViewModel class: ${modelClass.name}")
            }
        }
    }
}
