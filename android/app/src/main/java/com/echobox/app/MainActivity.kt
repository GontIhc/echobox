package com.echobox.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.lifecycle.viewmodel.compose.viewModel
import com.echobox.app.core.designsystem.EchoBoxTheme
import com.echobox.app.ui.HealthScreen
import com.echobox.app.ui.HealthViewModel

/**
 * 应用唯一入口 Activity，负责挂载 Jetpack Compose 根视图并注入 ViewModel。
 */
class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // 开启全面屏沉浸式布局（内容可延伸至状态栏与导航栏下方，由 Scaffold 的 innerPadding 避让）
        enableEdgeToEdge()
        setContent {
            EchoBoxTheme {
                // 通过自定义 Factory 将 BuildConfig.API_BASE_URL 注入 ViewModel，保证跨配置重建时状态保留
                val healthViewModel: HealthViewModel = viewModel(
                    factory = HealthViewModel.factory(BuildConfig.API_BASE_URL),
                )
                // 将 StateFlow 转为 Compose 可观察的 State；状态变化时自动触发界面重组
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
