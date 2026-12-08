package com.echobox.app

import com.echobox.app.data.HealthDataSource
import com.echobox.app.data.HealthResponse
import com.echobox.app.ui.HealthUiState
import com.echobox.app.ui.HealthViewModel
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

/**
 * HealthViewModel 单元测试：使用 StandardTestDispatcher 控制协程调度，
 * 并通过 FakeHealthDataSource 验证 Loading -> Online / Error 及刷新恢复的状态流转。
 */
@OptIn(ExperimentalCoroutinesApi::class)
class HealthViewModelTest {
    // 使用虚拟时间调度器替代 Android 主线程 Dispatchers.Main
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
    fun `init transitions from Loading to Online when fetch succeeds`() = runTest(testDispatcher) {
        val expected = HealthResponse(
            status = "ok",
            service = "echobox-backend",
            version = "0.1.0-dev",
            timestamp = "2026-12-02T00:00:00Z",
        )
        val viewModel = HealthViewModel(
            repository = FakeHealthDataSource(ArrayDeque(listOf(Result.success(expected)))),
        )

        assertEquals(HealthUiState.Loading, viewModel.uiState.value)
        advanceUntilIdle()
        assertEquals(HealthUiState.Online(expected), viewModel.uiState.value)
    }

    @Test
    fun `init transitions from Loading to Error when fetch fails`() = runTest(testDispatcher) {
        val viewModel = HealthViewModel(
            repository = FakeHealthDataSource(
                ArrayDeque(listOf(Result.failure(IllegalStateException("connection refused")))),
            ),
        )

        advanceUntilIdle()
        val state = viewModel.uiState.value
        assertTrue("expected Error state, got $state", state is HealthUiState.Error)
        assertTrue((state as HealthUiState.Error).message.contains("connection refused"))
    }

    @Test
    fun `refresh recovers from Error to Online`() = runTest(testDispatcher) {
        val recovered = HealthResponse(
            status = "ok",
            service = "echobox-backend",
            version = "0.1.0-dev",
            timestamp = "2026-12-02T01:00:00Z",
        )
        val fake = FakeHealthDataSource(
            ArrayDeque(
                listOf(
                    Result.failure(RuntimeException("timeout")),
                    Result.success(recovered),
                ),
            ),
        )
        val viewModel = HealthViewModel(repository = fake)

        advanceUntilIdle()
        assertTrue(viewModel.uiState.value is HealthUiState.Error)

        viewModel.refresh()
        assertEquals(HealthUiState.Loading, viewModel.uiState.value)
        advanceUntilIdle()
        assertEquals(HealthUiState.Online(recovered), viewModel.uiState.value)
    }

    private class FakeHealthDataSource(
        private val responses: ArrayDeque<Result<HealthResponse>>,
    ) : HealthDataSource {
        override suspend fun fetchHealth(): Result<HealthResponse> {
            return responses.removeFirst()
        }
    }
}
