package store_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GontIhc/echobox/backend/internal/store"
)

func TestSQLiteStoreCreateAndList(t *testing.T) {
	ctx := context.Background()
	timestamps := []time.Time{
		time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 8, 5, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 8, 5, 0, 0, time.UTC), // 相同时间戳验证 rowid 倒序兜底
	}
	idx := 0
	s, err := store.OpenSQLite(":memory:", func() time.Time {
		ts := timestamps[idx]
		if idx+1 < len(timestamps) {
			idx++
		}
		return ts
	})
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:) failed: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close() failed: %v", err)
		}
	})

	initial, err := s.ListNotes(ctx)
	if err != nil {
		t.Fatalf("initial ListNotes() failed: %v", err)
	}
	if initial == nil || len(initial) != 0 {
		t.Fatalf("initial ListNotes() = %#v, want non-nil empty slice", initial)
	}

	first, err := s.CreateNote(ctx, "第一条灵感")
	if err != nil {
		t.Fatalf("CreateNote(first) failed: %v", err)
	}
	second, err := s.CreateNote(ctx, "第二条灵感")
	if err != nil {
		t.Fatalf("CreateNote(second) failed: %v", err)
	}
	third, err := s.CreateNote(ctx, "第三条同秒灵感")
	if err != nil {
		t.Fatalf("CreateNote(third) failed: %v", err)
	}

	if first.ID == "" || second.ID == "" || third.ID == "" {
		t.Fatalf("expected non-empty IDs, got %q, %q, %q", first.ID, second.ID, third.ID)
	}
	if first.ID == second.ID || second.ID == third.ID || first.ID == third.ID {
		t.Fatalf("expected unique IDs, got %q, %q, %q", first.ID, second.ID, third.ID)
	}
	if first.CreatedAt != "2026-12-08T08:00:00Z" || first.UpdatedAt != "2026-12-08T08:00:00Z" {
		t.Fatalf("unexpected first timestamps: created_at=%q updated_at=%q", first.CreatedAt, first.UpdatedAt)
	}

	got, err := s.ListNotes(ctx)
	if err != nil {
		t.Fatalf("ListNotes() failed: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len(ListNotes) = %d, want 3", len(got))
	}
	if got[0].ID != third.ID || got[1].ID != second.ID || got[2].ID != first.ID {
		t.Fatalf("unexpected note ordering: got IDs [%s, %s, %s], want [%s, %s, %s]",
			got[0].ID, got[1].ID, got[2].ID, third.ID, second.ID, first.ID)
	}
}

func TestSQLiteStoreRejectsEmptyContent(t *testing.T) {
	ctx := context.Background()
	s, err := store.OpenSQLite(":memory:", time.Now)
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:) failed: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	cases := []struct {
		name    string
		content string
	}{
		{name: "empty", content: ""},
		{name: "whitespace", content: "   \t\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.CreateNote(ctx, tc.content)
			if !errors.Is(err, store.ErrInvalidContent) {
				t.Fatalf("CreateNote(%q) err = %v, want ErrInvalidContent", tc.content, err)
			}
		})
	}
}

func TestSQLiteStoreConcurrentCreates(t *testing.T) {
	ctx := context.Background()
	s, err := store.OpenSQLite(":memory:", time.Now)
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:) failed: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if _, err := s.CreateNote(ctx, fmt.Sprintf("并发灵感 #%d", idx)); err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent CreateNote failed: %v", err)
	}

	notes, err := s.ListNotes(ctx)
	if err != nil {
		t.Fatalf("ListNotes() failed: %v", err)
	}
	if len(notes) != workers {
		t.Fatalf("len(ListNotes) = %d, want %d", len(notes), workers)
	}
}

func TestSQLiteStoreCreateNoteIdempotent(t *testing.T) {
	ctx := context.Background()
	s, err := store.OpenSQLite(":memory:", func() time.Time {
		return time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:) failed: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	const cid = "550e8400-e29b-41d4-a716-446655440000"
	first, created, err := s.CreateNoteIdempotent(ctx, "幂等灵感", cid)
	if err != nil {
		t.Fatalf("first CreateNoteIdempotent failed: %v", err)
	}
	if !created {
		t.Fatalf("first created = false, want true")
	}
	if first.ClientID != cid {
		t.Fatalf("first ClientID = %q, want %q", first.ClientID, cid)
	}

	replay, created2, err := s.CreateNoteIdempotent(ctx, "不同内容也应幂等返回首条", cid)
	if err != nil {
		t.Fatalf("replay CreateNoteIdempotent failed: %v", err)
	}
	if created2 {
		t.Fatalf("replay created = true, want false")
	}
	if !reflect.DeepEqual(replay, first) {
		t.Fatalf("replay note = %+v, want %+v", replay, first)
	}

	// 并发写入相同 client_id 仅应落盘一条记录
	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, _, err := s.CreateNoteIdempotent(ctx, "并发幂等", "cid_concurrent_01")
			if err != nil {
				errCh <- err
				return
			}
			if got.ClientID != "cid_concurrent_01" {
				errCh <- fmt.Errorf("unexpected client_id %q", got.ClientID)
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent idempotent create failed: %v", err)
	}

	all, err := s.ListNotes(ctx)
	if err != nil {
		t.Fatalf("ListNotes failed: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("len(ListNotes) = %d, want 2", len(all))
	}

	// 非法 client_id（含首尾空白或超长）应被拒绝
	for _, bad := range []string{" padded ", "a" + strings.Repeat("b", 128)} {
		if _, _, err := s.CreateNoteIdempotent(ctx, "valid", bad); !errors.Is(err, store.ErrInvalidClientID) {
			t.Fatalf("CreateNoteIdempotent(clientID=%q) err = %v, want ErrInvalidClientID", bad, err)
		}
	}
}

func TestSQLiteStoreListNotesUpdatedAfter(t *testing.T) {
	ctx := context.Background()
	ticks := []time.Time{
		time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 8, 5, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 8, 10, 0, 0, time.UTC),
	}
	idx := 0
	s, err := store.OpenSQLite(":memory:", func() time.Time {
		ts := ticks[idx]
		if idx+1 < len(ticks) {
			idx++
		}
		return ts
	})
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:) failed: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	_, _ = s.CreateNote(ctx, "n1")
	_, _ = s.CreateNote(ctx, "n2")
	n3, err := s.CreateNote(ctx, "n3")
	if err != nil {
		t.Fatalf("CreateNote(n3) failed: %v", err)
	}

	// 使用非 UTC 时区输入（+08:00 等价于 08:05:00Z）
	cutoff := time.Date(2026, 12, 8, 16, 5, 0, 0, time.FixedZone("CST", 8*3600))
	got, err := s.ListNotesUpdatedAfter(ctx, cutoff)
	if err != nil {
		t.Fatalf("ListNotesUpdatedAfter failed: %v", err)
	}
	if len(got) != 1 || got[0].ID != n3.ID {
		t.Fatalf("ListNotesUpdatedAfter = %+v, want [%s]", got, n3.ID)
	}
}

func TestSQLiteStoreUpdateNoteStatusPinAndTags(t *testing.T) {
	ctx := context.Background()
	ticks := []time.Time{
		time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 8, 10, 0, 0, time.UTC),
	}
	idx := 0
	s, err := store.OpenSQLite(":memory:", func() time.Time {
		ts := ticks[idx]
		if idx+1 < len(ticks) {
			idx++
		}
		return ts
	})
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:) failed: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	note, err := s.CreateNote(ctx, "需要归档的灵感")
	if err != nil {
		t.Fatalf("CreateNote failed: %v", err)
	}
	if note.Status != store.NoteStatusInbox || note.Pinned || note.Tags == nil || len(note.Tags) != 0 {
		t.Fatalf("unexpected default note metadata: %+v", note)
	}

	archived := store.NoteStatusArchived
	pinned := true
	tags := []string{"sqlite", " fts5 ", "sqlite"}
	updated, err := s.UpdateNote(ctx, note.ID, store.NoteUpdate{
		Status: &archived,
		Pinned: &pinned,
		Tags:   &tags,
	})
	if err != nil {
		t.Fatalf("UpdateNote failed: %v", err)
	}
	if updated.Status != store.NoteStatusArchived || !updated.Pinned {
		t.Fatalf("unexpected updated status/pin: %+v", updated)
	}
	if len(updated.Tags) != 2 || updated.Tags[0] != "sqlite" || updated.Tags[1] != "fts5" {
		t.Fatalf("unexpected normalized tags: %+v", updated.Tags)
	}
	if updated.UpdatedAt != "2026-12-08T08:10:00Z" {
		t.Fatalf("updated_at = %q, want 2026-12-08T08:10:00Z", updated.UpdatedAt)
	}

	// 缺失 ID / 空更新 / 非法状态 / 非法标签
	if _, err := s.UpdateNote(ctx, "missing", store.NoteUpdate{Pinned: &pinned}); !errors.Is(err, store.ErrNoteNotFound) {
		t.Fatalf("missing ID err = %v, want ErrNoteNotFound", err)
	}
	if _, err := s.UpdateNote(ctx, note.ID, store.NoteUpdate{}); !errors.Is(err, store.ErrEmptyUpdate) {
		t.Fatalf("empty update err = %v, want ErrEmptyUpdate", err)
	}
	badStatus := "DELETED"
	if _, err := s.UpdateNote(ctx, note.ID, store.NoteUpdate{Status: &badStatus}); !errors.Is(err, store.ErrInvalidStatus) {
		t.Fatalf("invalid status err = %v, want ErrInvalidStatus", err)
	}
	badTags := []string{"   "}
	if _, err := s.UpdateNote(ctx, note.ID, store.NoteUpdate{Tags: &badTags}); !errors.Is(err, store.ErrInvalidTag) {
		t.Fatalf("invalid tag err = %v, want ErrInvalidTag", err)
	}
}

func TestSQLiteStoreSearchNotesFTS5AndBoundaries(t *testing.T) {
	ctx := context.Background()
	s, err := store.OpenSQLite(":memory:", func() time.Time {
		return time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:) failed: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	longPrefix := strings.Repeat("长文本填充 ", 3000)
	n1, _, err := s.CreateNoteIdempotentWithTags(ctx, "使用 SQLite FTS5 实现灵匣全文检索", "", []string{"sqlite", "old-tag"})
	if err != nil {
		t.Fatalf("create n1 failed: %v", err)
	}
	if _, _, err := s.CreateNoteIdempotentWithTags(ctx, "C++ 模板与 %_\\ 边界测试", "", []string{"cpp"}); err != nil {
		t.Fatalf("create n2 failed: %v", err)
	}
	if _, _, err := s.CreateNoteIdempotentWithTags(ctx, longPrefix+"needle_tail_token", "", []string{"long"}); err != nil {
		t.Fatalf("create long note failed: %v", err)
	}

	// 英文、中文与标签检索
	for _, q := range []string{"SQLite", "灵匣", "全文检索", "old-tag"} {
		res, err := s.SearchNotes(ctx, q, store.NoteFilter{})
		if err != nil {
			t.Fatalf("SearchNotes(%q) failed: %v", q, err)
		}
		if len(res) != 1 || res[0].ID != n1.ID {
			t.Fatalf("SearchNotes(%q) = %+v, want [%s]", q, res, n1.ID)
		}
	}

	// 更新标签后触发器应实时同步 FTS5 索引
	newTags := []string{"sqlite", "archived-tag"}
	if _, err := s.UpdateNote(ctx, n1.ID, store.NoteUpdate{Tags: &newTags}); err != nil {
		t.Fatalf("UpdateNote tags failed: %v", err)
	}
	if res, err := s.SearchNotes(ctx, "old-tag", store.NoteFilter{}); err != nil {
		t.Fatalf("SearchNotes(old tag) failed: %v", err)
	} else if len(res) != 0 {
		t.Fatalf("expected old tag old-tag removed from index, got %+v", res)
	}
	if res, err := s.SearchNotes(ctx, "archived-tag", store.NoteFilter{}); err != nil {
		t.Fatalf("SearchNotes(new tag) failed: %v", err)
	} else if len(res) != 1 || res[0].ID != n1.ID {
		t.Fatalf("expected new tag archived-tag matched, got %+v", res)
	}

	// 空查询 / 特殊字符 / 超长文本 / 超长查询边界
	for _, emptyQ := range []string{"", "   \t\n"} {
		res, err := s.SearchNotes(ctx, emptyQ, store.NoteFilter{})
		if err != nil || res == nil || len(res) != 0 {
			t.Fatalf("SearchNotes(%q) = (%#v, %v), want non-nil empty slice", emptyQ, res, err)
		}
	}
	for _, specialQ := range []string{`"hello"`, `a*b`, `foo-bar`, `(test)`, `col:val`, `AND OR NOT`, `C++`, `%_\`} {
		if _, err := s.SearchNotes(ctx, specialQ, store.NoteFilter{}); err != nil {
			t.Fatalf("SearchNotes(%q) returned unexpected error: %v", specialQ, err)
		}
	}
	if res, err := s.SearchNotes(ctx, "C++", store.NoteFilter{}); err != nil || len(res) != 1 {
		t.Fatalf("SearchNotes(C++) = (%+v, %v), want 1 match", res, err)
	}
	if res, err := s.SearchNotes(ctx, "%_\\", store.NoteFilter{}); err != nil || len(res) != 1 {
		t.Fatalf("SearchNotes(%%_\\) = (%+v, %v), want 1 match", res, err)
	}
	if res, err := s.SearchNotes(ctx, "needle_tail_token", store.NoteFilter{}); err != nil || len(res) != 1 {
		t.Fatalf("SearchNotes(needle_tail_token) = (%+v, %v), want 1 match", res, err)
	}
	tooLong := strings.Repeat("字", 513)
	if _, err := s.SearchNotes(ctx, tooLong, store.NoteFilter{}); !errors.Is(err, store.ErrInvalidSearchQuery) {
		t.Fatalf("SearchNotes(513 runes) err = %v, want ErrInvalidSearchQuery", err)
	}

	// 并发写入与并发检索（-race）
	var wg sync.WaitGroup
	errCh := make(chan error, 18)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if _, _, err := s.CreateNoteIdempotentWithTags(ctx, fmt.Sprintf("并发检索样本 #%d", idx), "", []string{"race"}); err != nil {
				errCh <- err
			}
		}(i)
	}
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.SearchNotes(ctx, "并发检索样本", store.NoteFilter{}); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent write/search failed: %v", err)
	}
}

func TestSQLiteStoreMigratesLegacyV1SchemaAndRebuildsFTS(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "legacy_v1.db")

	legacyDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open legacy sqlite db: %v", err)
	}
	legacyDDL := `
	CREATE TABLE notes (
		id TEXT PRIMARY KEY,
		content TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	INSERT INTO notes (id, content, created_at, updated_at) VALUES
		('legacy_1', '旧版 SQLite 灵感记录', '2026-12-01T08:00:00Z', '2026-12-01T08:00:00Z'),
		('legacy_2', '迁移后仍需支持全文检索', '2026-12-02T08:00:00Z', '2026-12-02T08:00:00Z');
	`
	if _, err := legacyDB.Exec(legacyDDL); err != nil {
		_ = legacyDB.Close()
		t.Fatalf("seed legacy db: %v", err)
	}
	if err := legacyDB.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}

	migrated, err := store.OpenSQLite(dbPath, func() time.Time {
		return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatalf("OpenSQLite migration failed: %v", err)
	}
	t.Cleanup(func() { _ = migrated.Close() })

	all, err := migrated.ListNotes(ctx)
	if err != nil {
		t.Fatalf("ListNotes after migration failed: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("len(ListNotes) = %d, want 2", len(all))
	}
	if all[0].ID != "legacy_2" || all[0].Status != store.NoteStatusInbox || all[0].Pinned || len(all[0].Tags) != 0 {
		t.Fatalf("unexpected migrated note defaults: %+v", all[0])
	}

	// 验证首次创建 notes_fts 时自动 rebuild 了旧数据
	hits, err := migrated.SearchNotes(ctx, "全文检索", store.NoteFilter{})
	if err != nil {
		t.Fatalf("SearchNotes after migration failed: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != "legacy_2" {
		t.Fatalf("SearchNotes after migration = %+v, want [legacy_2]", hits)
	}

	pinned := true
	updated, err := migrated.UpdateNote(ctx, "legacy_1", store.NoteUpdate{Pinned: &pinned})
	if err != nil {
		t.Fatalf("UpdateNote migrated row failed: %v", err)
	}
	if !updated.Pinned {
		t.Fatalf("expected legacy_1 pinned=true")
	}
}

func TestSQLiteStoreCombinedFilters(t *testing.T) {
	ctx := context.Background()
	ticks := []time.Time{
		time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC),
	}
	idx := 0
	s, err := store.OpenSQLite(":memory:", func() time.Time {
		ts := ticks[idx]
		if idx+1 < len(ticks) {
			idx++
		}
		return ts
	})
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	n1, _, _ := s.CreateNoteIdempotentWithTags(ctx, "SQLite 置顶收件箱", "", []string{"sqlite"})
	n2, _, _ := s.CreateNoteIdempotentWithTags(ctx, "SQLite 普通收件箱", "", []string{"sqlite"})
	n3, _, _ := s.CreateNoteIdempotentWithTags(ctx, "SQLite 置顶归档", "", []string{"sqlite"})

	pinned := true
	archived := store.NoteStatusArchived
	if _, err := s.UpdateNote(ctx, n1.ID, store.NoteUpdate{Pinned: &pinned}); err != nil {
		t.Fatalf("pin n1: %v", err)
	}
	if _, err := s.UpdateNote(ctx, n3.ID, store.NoteUpdate{Pinned: &pinned, Status: &archived}); err != nil {
		t.Fatalf("pin+archive n3: %v", err)
	}
	_ = n2

	filter := store.NoteFilter{
		Status:       store.NoteStatusInbox,
		Tag:          "sqlite",
		Pinned:       &pinned,
		UpdatedAfter: time.Date(2026, 12, 8, 8, 30, 0, 0, time.UTC),
	}
	listed, err := s.ListNotesFiltered(ctx, filter)
	if err != nil {
		t.Fatalf("ListNotesFiltered failed: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != n1.ID {
		t.Fatalf("ListNotesFiltered = %+v, want [%s]", listed, n1.ID)
	}

	searched, err := s.SearchNotes(ctx, "SQLite", filter)
	if err != nil {
		t.Fatalf("SearchNotes combined filter failed: %v", err)
	}
	if len(searched) != 1 || searched[0].ID != n1.ID {
		t.Fatalf("SearchNotes combined filter = %+v, want [%s]", searched, n1.ID)
	}
}
