package com.echobox.app.feature.notes.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.echobox.app.R
import com.echobox.app.core.designsystem.EchoBoxSpacing
import com.echobox.app.core.designsystem.EchoBoxTheme
import com.echobox.app.feature.notes.domain.Note
import com.echobox.app.feature.notes.domain.NoteStatus
import com.echobox.app.feature.notes.domain.SyncStatus
import com.echobox.app.feature.notes.presentation.CaptureUiIntent
import com.echobox.app.feature.notes.presentation.CaptureUiState

/**
 * 极速捕捉流主页面（无状态 Composable）：
 * 使用单一根 LazyColumn 保证小屏或键盘弹起时所有内容均可流畅滚动。
 */
@Composable
fun CaptureScreen(
    uiState: CaptureUiState,
    onIntent: (CaptureUiIntent) -> Unit,
    onOpenDiagnostics: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val colors = EchoBoxTheme.colors
    Scaffold(
        modifier = modifier.fillMaxSize(),
        containerColor = colors.background,
    ) { innerPadding ->
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding)
                .testTag("capture_list"),
            contentPadding = PaddingValues(EchoBoxSpacing.xl),
            verticalArrangement = Arrangement.spacedBy(EchoBoxSpacing.md),
        ) {
            item(key = "header") {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text(
                            text = stringResource(R.string.capture_title),
                            style = MaterialTheme.typography.headlineMedium,
                            color = colors.labelPrimary,
                            fontWeight = FontWeight.Bold,
                        )
                        Text(
                            text = stringResource(R.string.capture_subtitle),
                            style = MaterialTheme.typography.bodySmall,
                            color = colors.labelSecondary,
                        )
                    }
                    TextButton(onClick = onOpenDiagnostics) {
                        Text(text = stringResource(R.string.capture_action_diagnostics))
                    }
                }
            }

            item(key = "composer") {
                ElevatedCard(
                    modifier = Modifier.fillMaxWidth(),
                    shape = MaterialTheme.shapes.large,
                    colors = CardDefaults.elevatedCardColors(containerColor = colors.surface),
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(EchoBoxSpacing.lg),
                        verticalArrangement = Arrangement.spacedBy(EchoBoxSpacing.sm),
                    ) {
                        OutlinedTextField(
                            value = uiState.draft,
                            onValueChange = { onIntent(CaptureUiIntent.DraftChanged(it)) },
                            modifier = Modifier
                                .fillMaxWidth()
                                .testTag("capture_draft_input"),
                            placeholder = {
                                Text(text = stringResource(R.string.capture_input_placeholder))
                            },
                            minLines = 2,
                            maxLines = 5,
                        )
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(EchoBoxSpacing.sm),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Button(
                                onClick = { onIntent(CaptureUiIntent.SubmitCapture) },
                                enabled = uiState.draft.isNotBlank(),
                                shape = MaterialTheme.shapes.medium,
                                modifier = Modifier
                                    .weight(1f)
                                    .testTag("capture_save_button"),
                            ) {
                                Text(text = stringResource(R.string.capture_action_save))
                            }
                            OutlinedButton(
                                onClick = { onIntent(CaptureUiIntent.SyncNow) },
                                enabled = !uiState.isSyncing,
                                shape = MaterialTheme.shapes.medium,
                                modifier = Modifier.testTag("capture_sync_button"),
                            ) {
                                if (uiState.isSyncing) {
                                    CircularProgressIndicator(
                                        modifier = Modifier
                                            .size(16.dp)
                                            .padding(end = EchoBoxSpacing.xs),
                                        strokeWidth = 2.dp,
                                    )
                                    Text(text = stringResource(R.string.capture_action_syncing))
                                } else {
                                    Text(text = stringResource(R.string.capture_action_sync))
                                }
                            }
                        }
                    }
                }
            }

            item(key = "search") {
                OutlinedTextField(
                    value = uiState.searchQuery,
                    onValueChange = { onIntent(CaptureUiIntent.SearchQueryChanged(it)) },
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("capture_search_input"),
                    singleLine = true,
                    placeholder = {
                        Text(text = stringResource(R.string.capture_search_placeholder))
                    },
                    trailingIcon = {
                        if (uiState.searchQuery.isNotEmpty()) {
                            TextButton(
                                onClick = { onIntent(CaptureUiIntent.SearchQueryChanged("")) },
                                modifier = Modifier.testTag("capture_clear_search_button"),
                            ) {
                                Text(text = stringResource(R.string.capture_action_clear_search))
                            }
                        }
                    },
                )
            }

            item(key = "filters") {
                LazyRow(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(EchoBoxSpacing.sm),
                ) {
                    item {
                        FilterChip(
                            selected = uiState.selectedStatus == NoteStatus.INBOX,
                            onClick = { onIntent(CaptureUiIntent.StatusFilterChanged(NoteStatus.INBOX)) },
                            label = { Text(text = stringResource(R.string.capture_filter_inbox)) },
                            modifier = Modifier.testTag("capture_filter_inbox"),
                        )
                    }
                    item {
                        FilterChip(
                            selected = uiState.selectedStatus == NoteStatus.ARCHIVED,
                            onClick = { onIntent(CaptureUiIntent.StatusFilterChanged(NoteStatus.ARCHIVED)) },
                            label = { Text(text = stringResource(R.string.capture_filter_archived)) },
                            modifier = Modifier.testTag("capture_filter_archived"),
                        )
                    }
                    item {
                        FilterChip(
                            selected = uiState.selectedStatus == null,
                            onClick = { onIntent(CaptureUiIntent.StatusFilterChanged(null)) },
                            label = { Text(text = stringResource(R.string.capture_filter_all)) },
                            modifier = Modifier.testTag("capture_filter_all"),
                        )
                    }
                    uiState.selectedTag?.let { activeTag ->
                        item {
                            FilterChip(
                                selected = true,
                                onClick = { onIntent(CaptureUiIntent.TagFilterChanged(null)) },
                                label = {
                                    Text(text = stringResource(R.string.capture_filter_active_tag, activeTag))
                                },
                                modifier = Modifier.testTag("capture_active_tag_chip"),
                            )
                        }
                    }
                }
            }

            uiState.lastSyncError?.let { errorMessage ->
                item(key = "error") {
                    Surface(
                        color = colors.errorContainer,
                        contentColor = colors.onErrorContainer,
                        shape = MaterialTheme.shapes.small,
                    ) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(horizontal = EchoBoxSpacing.md, vertical = EchoBoxSpacing.sm),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                text = stringResource(R.string.capture_sync_error_prefix, errorMessage),
                                style = MaterialTheme.typography.bodySmall,
                                modifier = Modifier.weight(1f),
                            )
                            TextButton(
                                onClick = { onIntent(CaptureUiIntent.DismissError) },
                                modifier = Modifier.testTag("capture_dismiss_error_button"),
                            ) {
                                Text(text = stringResource(R.string.capture_action_dismiss))
                            }
                        }
                    }
                }
            }

            uiState.lastSyncSummary?.let { summary ->
                item(key = "summary") {
                    Text(
                        text = stringResource(
                            R.string.capture_sync_summary,
                            summary.pushedCount,
                            summary.failedCount,
                            summary.pulledCount,
                        ),
                        style = MaterialTheme.typography.bodySmall,
                        color = colors.labelSecondary,
                    )
                }
            }

            if (uiState.visibleNotes.isEmpty()) {
                item(key = "empty") {
                    Text(
                        text = stringResource(R.string.capture_empty_state),
                        style = MaterialTheme.typography.bodyMedium,
                        color = colors.labelSecondary,
                        modifier = Modifier.padding(vertical = EchoBoxSpacing.lg),
                    )
                }
            } else {
                items(items = uiState.visibleNotes, key = { it.id }) { note ->
                    NoteCard(
                        note = note,
                        onTagClick = { tag -> onIntent(CaptureUiIntent.TagFilterChanged(tag)) },
                        onRetry = { onIntent(CaptureUiIntent.RetryNote(note.id)) },
                        onTogglePin = { onIntent(CaptureUiIntent.TogglePin(note)) },
                        onToggleArchive = { onIntent(CaptureUiIntent.ToggleArchive(note)) },
                    )
                }
            }
        }
    }
}

@Composable
private fun NoteCard(
    note: Note,
    onTagClick: (String) -> Unit,
    onRetry: () -> Unit,
    onTogglePin: () -> Unit,
    onToggleArchive: () -> Unit,
) {
    val colors = EchoBoxTheme.colors
    ElevatedCard(
        modifier = Modifier.fillMaxWidth(),
        shape = MaterialTheme.shapes.large,
        colors = CardDefaults.elevatedCardColors(containerColor = colors.surface),
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(EchoBoxSpacing.lg),
            verticalArrangement = Arrangement.spacedBy(EchoBoxSpacing.sm),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                SyncStatusBadge(status = note.syncStatus)
                Text(
                    text = note.createdAt,
                    style = MaterialTheme.typography.bodySmall,
                    color = colors.labelSecondary,
                )
            }
            Text(
                text = note.content,
                style = MaterialTheme.typography.bodyMedium,
                color = colors.labelPrimary,
            )
            if (note.tags.isNotEmpty()) {
                LazyRow(horizontalArrangement = Arrangement.spacedBy(EchoBoxSpacing.xs)) {
                    items(items = note.tags, key = { it }) { tag ->
                        Surface(
                            onClick = { onTagClick(tag) },
                            color = colors.background,
                            contentColor = colors.labelSecondary,
                            shape = MaterialTheme.shapes.small,
                        ) {
                            Text(
                                text = "#$tag",
                                style = MaterialTheme.typography.bodySmall,
                                modifier = Modifier.padding(
                                    horizontal = EchoBoxSpacing.sm,
                                    vertical = EchoBoxSpacing.xs,
                                ),
                            )
                        }
                    }
                }
            }
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.End,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                TextButton(onClick = onTogglePin) {
                    Text(
                        text = stringResource(
                            if (note.pinned) R.string.capture_action_unpin else R.string.capture_action_pin,
                        ),
                    )
                }
                TextButton(onClick = onToggleArchive) {
                    Text(
                        text = stringResource(
                            if (note.status == NoteStatus.ARCHIVED) {
                                R.string.capture_action_restore
                            } else {
                                R.string.capture_action_archive
                            },
                        ),
                    )
                }
            }
            if (note.syncStatus == SyncStatus.FAILED) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text(
                        text = note.lastSyncError.orEmpty(),
                        style = MaterialTheme.typography.bodySmall,
                        color = colors.onErrorContainer,
                        modifier = Modifier.weight(1f),
                    )
                    TextButton(
                        onClick = onRetry,
                        modifier = Modifier.testTag("capture_retry_button_${note.id}"),
                    ) {
                        Text(text = stringResource(R.string.capture_action_retry))
                    }
                }
            }
        }
    }
}

@Composable
private fun SyncStatusBadge(status: SyncStatus) {
    val colors = EchoBoxTheme.colors
    val (container, content, labelRes) = when (status) {
        SyncStatus.PENDING_SYNC -> Triple(
            colors.warningContainer,
            colors.onWarningContainer,
            R.string.capture_sync_status_pending,
        )

        SyncStatus.SYNCED -> Triple(
            colors.successContainer,
            colors.onSuccessContainer,
            R.string.capture_sync_status_synced,
        )

        SyncStatus.FAILED -> Triple(
            colors.errorContainer,
            colors.onErrorContainer,
            R.string.capture_sync_status_failed,
        )
    }

    Surface(
        color = container,
        contentColor = content,
        shape = MaterialTheme.shapes.small,
    ) {
        Text(
            text = stringResource(labelRes),
            style = MaterialTheme.typography.labelLarge,
            fontWeight = FontWeight.Medium,
            modifier = Modifier.padding(
                horizontal = EchoBoxSpacing.sm,
                vertical = EchoBoxSpacing.xs,
            ),
        )
    }
}
