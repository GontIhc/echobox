package com.echobox.app.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import com.echobox.app.data.HealthDataSource
import com.echobox.app.data.HealthRepository
import com.echobox.app.data.HealthResponse
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed interface HealthUiState {
    data object Loading : HealthUiState
    data class Online(val health: HealthResponse) : HealthUiState
    data class Error(val message: String) : HealthUiState
}

class HealthViewModel(
    private val repository: HealthDataSource,
    autoRefresh: Boolean = true,
) : ViewModel() {
    private val _uiState = MutableStateFlow<HealthUiState>(HealthUiState.Loading)
    val uiState: StateFlow<HealthUiState> = _uiState.asStateFlow()

    private var refreshJob: Job? = null

    init {
        if (autoRefresh) {
            refresh()
        }
    }

    fun refresh() {
        refreshJob?.cancel()
        _uiState.value = HealthUiState.Loading
        refreshJob = viewModelScope.launch {
            _uiState.value = repository.fetchHealth().fold(
                onSuccess = { HealthUiState.Online(it) },
                onFailure = { HealthUiState.Error(it.message ?: it::class.java.simpleName) },
            )
        }
    }

    companion object {
        fun factory(baseUrl: String): ViewModelProvider.Factory =
            object : ViewModelProvider.Factory {
                @Suppress("UNCHECKED_CAST")
                override fun <T : ViewModel> create(modelClass: Class<T>): T {
                    return HealthViewModel(HealthRepository(baseUrl = baseUrl)) as T
                }
            }
    }
}
