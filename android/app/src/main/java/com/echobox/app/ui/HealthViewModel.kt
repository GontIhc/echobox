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

/**
 * 首页健康状态界面的 UI 状态机：
 * 使用 sealed interface 限定仅存在 Loading、Online、Error 三种互斥状态。
 */
sealed interface HealthUiState {
    data object Loading : HealthUiState
    data class Online(val health: HealthResponse) : HealthUiState
    data class Error(val message: String) : HealthUiState
}

/**
 * 管理健康检查的数据拉取与状态流转，对 UI 暴露只读的 `StateFlow`。
 */
class HealthViewModel(
    private val repository: HealthDataSource,
    autoRefresh: Boolean = true,
) : ViewModel() {
    // 内部可变的 StateFlow（仅 ViewModel 内部可修改）
    private val _uiState = MutableStateFlow<HealthUiState>(HealthUiState.Loading)

    // 对外暴露的只读 StateFlow，防止 UI 层直接篡改状态
    val uiState: StateFlow<HealthUiState> = _uiState.asStateFlow()

    // 记录当前正在执行的请求协程，便于用户连续点击刷新时取消旧请求
    private var refreshJob: Job? = null

    init {
        if (autoRefresh) {
            refresh()
        }
    }

    /**
     * 触发一次健康检查请求：先取消未完成的旧请求，切回 Loading，再更新最终结果。
     */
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
        /**
         * 用于向带构造函数参数的 HealthViewModel 注入 baseUrl。
         */
        fun factory(baseUrl: String): ViewModelProvider.Factory =
            object : ViewModelProvider.Factory {
                @Suppress("UNCHECKED_CAST")
                override fun <T : ViewModel> create(modelClass: Class<T>): T {
                    return HealthViewModel(HealthRepository(baseUrl = baseUrl)) as T
                }
            }
    }
}
