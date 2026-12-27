package com.echobox.app.feature.notes.domain

/**
 * 灵感笔记生命周期状态（纯 Kotlin 枚举，与 contracts/openapi.yaml NoteStatus 对齐）。
 */
enum class NoteStatus {
    INBOX,
    ARCHIVED,
}
