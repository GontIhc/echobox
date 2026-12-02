package com.echobox.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.lifecycle.viewmodel.compose.viewModel
import com.echobox.app.ui.HealthScreen
import com.echobox.app.ui.HealthViewModel

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            MaterialTheme {
                val healthViewModel: HealthViewModel = viewModel(
                    factory = HealthViewModel.factory(BuildConfig.API_BASE_URL),
                )
                val uiState by healthViewModel.uiState.collectAsState()
                HealthScreen(
                    uiState = uiState,
                    endpointUrl = BuildConfig.API_BASE_URL,
                    onRefresh = healthViewModel::refresh,
                )
            }
        }
    }
}
