package com.echobox.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.lifecycle.viewmodel.compose.viewModel
import com.echobox.app.core.database.EchoBoxDatabase
import com.echobox.app.core.designsystem.EchoBoxTheme
import com.echobox.app.feature.notes.data.HttpNotesRemoteDataSource
import com.echobox.app.feature.notes.data.NotesSyncWorker
import com.echobox.app.feature.notes.data.OfflineFirstNotesRepository
import com.echobox.app.feature.notes.presentation.CaptureViewModel
import com.echobox.app.feature.notes.ui.CaptureScreen
import com.echobox.app.ui.HealthScreen
import com.echobox.app.ui.HealthViewModel

/**
 * 应用唯一入口 Activity：默认挂载极速捕捉流首页，并保留服务健康检查诊断入口。
 */
class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val appContext = applicationContext
        setContent {
            EchoBoxTheme {
                var showDiagnostics by rememberSaveable { mutableStateOf(false) }

                val notesRepository = remember(appContext) {
                    val db = EchoBoxDatabase.getInstance(appContext)
                    OfflineFirstNotesRepository(
                        noteDao = db.noteDao(),
                        outboxDao = db.outboxDao(),
                        remote = HttpNotesRemoteDataSource(baseUrl = BuildConfig.API_BASE_URL),
                        onOutboxEnqueued = { NotesSyncWorker.enqueue(appContext) },
                    )
                }
                val captureViewModel: CaptureViewModel = viewModel(
                    factory = CaptureViewModel.factory(notesRepository, autoSync = true),
                )

                if (showDiagnostics) {
                    val healthViewModel: HealthViewModel = viewModel(
                        factory = HealthViewModel.factory(BuildConfig.API_BASE_URL),
                    )
                    val healthState by healthViewModel.uiState.collectAsState()
                    HealthScreen(
                        uiState = healthState,
                        endpointUrl = BuildConfig.API_BASE_URL,
                        onRefresh = healthViewModel::refresh,
                        onBack = { showDiagnostics = false },
                    )
                } else {
                    val captureState by captureViewModel.uiState.collectAsState()
                    CaptureScreen(
                        uiState = captureState,
                        onIntent = captureViewModel::onIntent,
                        onOpenDiagnostics = { showDiagnostics = true },
                    )
                }
            }
        }
    }
}
