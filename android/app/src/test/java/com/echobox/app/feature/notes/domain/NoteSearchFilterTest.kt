package com.echobox.app.feature.notes.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class NoteSearchFilterTest {
    private val sampleNotes = listOf(
        Note(
            id = "n1",
            content = "SQLite FTS5 全文检索方案",
            createdAt = "2026-12-08T08:00:00Z",
            updatedAt = "2026-12-08T08:00:00Z",
            status = NoteStatus.INBOX,
            pinned = false,
            tags = listOf("sqlite", "fts5"),
        ),
        Note(
            id = "n2",
            content = "置顶的 C++ 与 %_\\ 边界笔记",
            createdAt = "2026-12-08T07:00:00Z",
            updatedAt = "2026-12-08T07:00:00Z",
            status = NoteStatus.INBOX,
            pinned = true,
            tags = listOf("cpp"),
        ),
        Note(
            id = "n3",
            content = "已归档灵感 " + "填充".repeat(10000) + " tail_marker",
            createdAt = "2026-12-08T09:00:00Z",
            updatedAt = "2026-12-08T09:00:00Z",
            status = NoteStatus.ARCHIVED,
            pinned = false,
            tags = listOf("archive"),
        ),
    )

    @Test
    fun `empty and whitespace queries pass and match all`() {
        assertEquals("", NoteSearchFilter.sanitizeSearchQuery("   \t\n").getOrThrow())
        val inbox = NoteSearchFilter.filterAndSortNotes(sampleNotes, "  ", NoteStatus.INBOX)
        assertEquals(listOf("n2", "n1"), inbox.map { it.id })
    }

    @Test
    fun `special characters and very long text match safely`() {
        assertTrue(NoteSearchFilter.matchesSearch(sampleNotes[1], "C++ %_\\"))
        assertTrue(NoteSearchFilter.matchesSearch(sampleNotes[2], "tail_marker"))
        assertFalse(NoteSearchFilter.matchesSearch(sampleNotes[0], "nonexistent_token"))
    }

    @Test
    fun `query longer than 512 chars fails sanitization and returns empty filter result`() {
        val longQuery = "字".repeat(NoteSearchFilter.MAX_SEARCH_QUERY_LENGTH + 1)
        assertTrue(NoteSearchFilter.sanitizeSearchQuery(longQuery).isFailure)
        assertTrue(NoteSearchFilter.filterAndSortNotes(sampleNotes, longQuery, null).isEmpty())
    }

    @Test
    fun `normalizeTags trims deduplicates and enforces limits`() {
        val normalized = NoteSearchFilter.normalizeTags(listOf(" sqlite ", "fts5", "sqlite")).getOrThrow()
        assertEquals(listOf("sqlite", "fts5"), normalized)

        assertTrue(NoteSearchFilter.normalizeTags(listOf("   ")).isFailure)
        assertTrue(NoteSearchFilter.normalizeTags(listOf("a".repeat(33))).isFailure)
        assertTrue(NoteSearchFilter.normalizeTags((1..21).map { "t$it" }).isFailure)
    }

    @Test
    fun `filterAndSortNotes orders pinned first and supports status and tag filters`() {
        val all = NoteSearchFilter.filterAndSortNotes(sampleNotes, "", status = null)
        assertEquals(listOf("n2", "n3", "n1"), all.map { it.id })

        val tagged = NoteSearchFilter.filterAndSortNotes(sampleNotes, "全文检索", status = NoteStatus.INBOX, tag = "fts5")
        assertEquals(listOf("n1"), tagged.map { it.id })
    }
}
