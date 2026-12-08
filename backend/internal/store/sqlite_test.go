package store_test

import (
	"context"
	"errors"
	"fmt"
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
