package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const initNotesSchemaSQL = `
PRAGMA busy_timeout = 5000;
CREATE TABLE IF NOT EXISTS notes (
	id TEXT PRIMARY KEY,
	content TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes (created_at DESC);
`

// SQLiteStore persists EchoBox notes in a SQLite database.
type SQLiteStore struct {
	db  *sql.DB
	now func() time.Time
}

// OpenSQLite opens a SQLite database at dsn and runs initial schema migrations.
func OpenSQLite(dsn string, now func() time.Time) (*SQLiteStore, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("sqlite dsn must not be empty")
	}
	if now == nil {
		now = time.Now
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dsn, err)
	}
	// 单连接池确保 :memory: 共用同一数据库实例，并避免并发写入触发 SQLITE_BUSY
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(initNotesSchemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init notes schema: %w", err)
	}

	return &SQLiteStore{
		db:  db,
		now: now,
	}, nil
}

// Close closes the underlying SQLite database connection.
func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// CreateNote validates and persists a new note record.
func (s *SQLiteStore) CreateNote(ctx context.Context, content string) (Note, error) {
	if strings.TrimSpace(content) == "" {
		return Note{}, ErrInvalidContent
	}

	id, err := newNoteID()
	if err != nil {
		return Note{}, err
	}

	ts := s.now().UTC().Format(time.RFC3339)
	const insertSQL = `INSERT INTO notes (id, content, created_at, updated_at) VALUES (?, ?, ?, ?)`
	if _, err := s.db.ExecContext(ctx, insertSQL, id, content, ts, ts); err != nil {
		return Note{}, fmt.Errorf("insert note: %w", err)
	}

	return Note{
		ID:        id,
		Content:   content,
		CreatedAt: ts,
		UpdatedAt: ts,
	}, nil
}

// ListNotes returns all notes ordered newest first.
func (s *SQLiteStore) ListNotes(ctx context.Context) ([]Note, error) {
	const querySQL = `SELECT id, content, created_at, updated_at FROM notes ORDER BY created_at DESC, rowid DESC`
	rows, err := s.db.QueryContext(ctx, querySQL)
	if err != nil {
		return nil, fmt.Errorf("query notes: %w", err)
	}
	defer rows.Close()

	notes := make([]Note, 0)
	for rows.Next() {
		var note Note
		if err := rows.Scan(&note.ID, &note.Content, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notes: %w", err)
	}

	return notes, nil
}

func newNoteID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate note id: %w", err)
	}
	return "note_" + hex.EncodeToString(buf), nil
}
