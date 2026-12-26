package com.echobox.app.feature.notes.domain

/**
 * 灵感笔记的离线同步状态（纯 Kotlin 枚举，零平台依赖）。
 */
enum class SyncStatus {
    PENDING_SYNC,
    SYNCED,
    FAILED,
}
