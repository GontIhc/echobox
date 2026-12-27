package com.echobox.app.feature.notes.domain

/**
 * 纯 Kotlin 检索与标签校验/过滤逻辑（零平台依赖，便于跨端 1:1 复刻与边界单测）。
 */
object NoteSearchFilter {
    const val MAX_SEARCH_QUERY_LENGTH = 512
    const val MAX_TAGS_COUNT = 20
    const val MAX_TAG_LENGTH = 32

    private val whitespaceRegex = Regex("\\s+")

    fun sanitizeSearchQuery(raw: String): Result<String> {
        val codePoints = raw.codePointCount(0, raw.length)
        if (codePoints > MAX_SEARCH_QUERY_LENGTH) {
            return Result.failure(
                IllegalArgumentException("Search query must be at most $MAX_SEARCH_QUERY_LENGTH characters"),
            )
        }
        return Result.success(raw.trim())
    }

    fun normalizeTags(raw: List<String>): Result<List<String>> {
        val seen = linkedSetOf<String>()
        for (item in raw) {
            val tag = item.trim()
            val len = tag.codePointCount(0, tag.length)
            if (tag.isEmpty() || len > MAX_TAG_LENGTH) {
                return Result.failure(
                    IllegalArgumentException("Each tag must be 1..$MAX_TAG_LENGTH characters"),
                )
            }
            seen.add(tag)
            if (seen.size > MAX_TAGS_COUNT) {
                return Result.failure(
                    IllegalArgumentException("At most $MAX_TAGS_COUNT tags are allowed"),
                )
            }
        }
        return Result.success(seen.toList())
    }

    fun matchesSearch(note: Note, query: String): Boolean {
        val trimmed = query.trim()
        if (trimmed.isEmpty()) return true
        val tokens = trimmed.split(whitespaceRegex).filter { it.isNotEmpty() }
        return tokens.all { token ->
            note.content.contains(token, ignoreCase = true) ||
                note.tags.any { tag -> tag.contains(token, ignoreCase = true) }
        }
    }

    fun filterAndSortNotes(
        notes: List<Note>,
        query: String,
        status: NoteStatus?,
        tag: String? = null,
    ): List<Note> {
        if (sanitizeSearchQuery(query).isFailure) {
            return emptyList()
        }
        val normalizedTag = tag?.trim()?.takeIf { it.isNotEmpty() }
        return notes
            .filter { note -> status == null || note.status == status }
            .filter { note -> normalizedTag == null || note.tags.contains(normalizedTag) }
            .filter { note -> matchesSearch(note, query) }
            .sortedWith(compareByDescending<Note> { it.pinned }.thenByDescending { it.createdAt })
    }
}
