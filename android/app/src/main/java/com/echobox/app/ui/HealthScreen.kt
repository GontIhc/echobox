package com.echobox.app.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Button
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.echobox.app.R
import com.echobox.app.core.designsystem.EchoBoxSpacing
import com.echobox.app.core.designsystem.EchoBoxTheme

/**
 * 首页健康检查界面（无状态 Composable）：只负责根据传入的 `uiState` 渲染 UI，
 * 并将用户点击事件通过 `onRefresh` 回调给 ViewModel 处理。
 */
@Composable
fun HealthScreen(
    uiState: HealthUiState,
    endpointUrl: String,
    onRefresh: () -> Unit,
    modifier: Modifier = Modifier,
    onBack: (() -> Unit)? = null,
) {
    val colors = EchoBoxTheme.colors
    Scaffold(
        modifier = modifier.fillMaxSize(),
        containerColor = colors.background,
    ) { innerPadding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding) // 避让系统状态栏与底部手势条区域
                .padding(EchoBoxSpacing.xl),
            verticalArrangement = Arrangement.spacedBy(EchoBoxSpacing.lg),
        ) {
            if (onBack != null) {
                TextButton(onClick = onBack) {
                    Text(text = stringResource(R.string.action_back_to_capture))
                }
            }
            Text(
                text = stringResource(R.string.home_title),
                style = MaterialTheme.typography.headlineMedium,
                color = colors.labelPrimary,
                fontWeight = FontWeight.Bold,
            )
            Text(
                text = stringResource(R.string.home_subtitle),
                style = MaterialTheme.typography.bodyMedium,
                color = colors.labelSecondary,
            )

            // 后端服务状态卡片
            ElevatedCard(
                modifier = Modifier.fillMaxWidth(),
                shape = MaterialTheme.shapes.large,
                colors = CardDefaults.elevatedCardColors(
                    containerColor = colors.surface,
                ),
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(EchoBoxSpacing.lg),
                    verticalArrangement = Arrangement.spacedBy(EchoBoxSpacing.md),
                ) {
                    Text(
                        text = stringResource(R.string.server_status_card_title),
                        style = MaterialTheme.typography.titleMedium,
                        color = colors.labelPrimary,
                        fontWeight = FontWeight.SemiBold,
                    )

                    StatusBanner(uiState = uiState)

                    KeyValueRow(
                        label = stringResource(R.string.label_endpoint),
                        value = endpointUrl,
                    )

                    // 根据当前状态机分支展示不同详情
                    when (uiState) {
                        HealthUiState.Loading -> Unit
                        is HealthUiState.Online -> {
                            KeyValueRow(
                                label = stringResource(R.string.label_service),
                                value = uiState.health.service,
                            )
                            KeyValueRow(
                                label = stringResource(R.string.label_version),
                                value = uiState.health.version,
                            )
                            KeyValueRow(
                                label = stringResource(R.string.label_timestamp),
                                value = uiState.health.timestamp,
                            )
                        }

                        is HealthUiState.Error -> {
                            KeyValueRow(
                                label = stringResource(R.string.label_error_detail),
                                value = uiState.message,
                            )
                        }
                    }

                    Spacer(modifier = Modifier.height(EchoBoxSpacing.xs))
                    Button(
                        onClick = onRefresh,
                        // 加载期间禁用按钮，避免重复触发刷新
                        enabled = uiState !is HealthUiState.Loading,
                        shape = MaterialTheme.shapes.medium,
                        modifier = Modifier.fillMaxWidth(),
                    ) {
                        Text(text = stringResource(R.string.action_refresh))
                    }
                }
            }

            Text(
                text = stringResource(R.string.roadmap_hint),
                style = MaterialTheme.typography.bodySmall,
                color = colors.labelSecondary,
            )
        }
    }
}

/**
 * 顶部状态横幅：根据 Loading / Online / Error 自动切换语义背景色、文字色与加载转圈指示器。
 */
@Composable
private fun StatusBanner(uiState: HealthUiState) {
    val colors = EchoBoxTheme.colors
    val (containerColor, contentColor, label) = when (uiState) {
        HealthUiState.Loading -> Triple(
            colors.warningContainer,
            colors.onWarningContainer,
            stringResource(R.string.status_loading),
        )

        is HealthUiState.Online -> Triple(
            colors.successContainer,
            colors.onSuccessContainer,
            stringResource(R.string.status_online),
        )

        is HealthUiState.Error -> Triple(
            colors.errorContainer,
            colors.onErrorContainer,
            stringResource(R.string.status_offline),
        )
    }

    Surface(
        color = containerColor,
        contentColor = contentColor,
        shape = MaterialTheme.shapes.small,
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = EchoBoxSpacing.md, vertical = EchoBoxSpacing.sm),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(EchoBoxSpacing.sm),
        ) {
            if (uiState is HealthUiState.Loading) {
                CircularProgressIndicator(
                    modifier = Modifier.size(16.dp),
                    strokeWidth = 2.dp,
                    color = contentColor,
                )
            }
            Text(
                text = label,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = FontWeight.Medium,
            )
        }
    }
}

@Composable
private fun KeyValueRow(label: String, value: String) {
    val colors = EchoBoxTheme.colors
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.Top,
    ) {
        Text(
            text = label,
            style = MaterialTheme.typography.bodySmall,
            color = colors.labelSecondary,
            modifier = Modifier.padding(end = EchoBoxSpacing.md),
        )
        Text(
            text = value,
            style = MaterialTheme.typography.bodySmall,
            color = colors.labelPrimary,
            fontWeight = FontWeight.Medium,
        )
    }
}
