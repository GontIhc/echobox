package store_test

import (
	"context"
	"errors"
	"fmt"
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
	if replay != first {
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
