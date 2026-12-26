package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const maxClientIDLength = 128

const initNotesSchemaSQL = `
PRAGMA busy_timeout = 5000;
CREATE TABLE IF NOT EXISTS notes (
	id TEXT PRIMARY KEY,
	client_id TEXT,
	content TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes (created_at DESC);
`

const initNotesIndexesSQL = `
CREATE UNIQUE INDEX IF NOT EXISTS idx_notes_client_id ON notes (client_id) WHERE client_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notes_updated_at ON notes (updated_at DESC);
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
	if err := ensureClientIDColumn(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate notes client_id column: %w", err)
	}
	if _, err := db.Exec(initNotesIndexesSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init notes indexes: %w", err)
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

// CreateNote validates and persists a new note record without a client_id.
func (s *SQLiteStore) CreateNote(ctx context.Context, content string) (Note, error) {
	note, _, err := s.CreateNoteIdempotent(ctx, content, "")
	return note, err
}

// CreateNoteIdempotent persists a new note, or returns the existing note when clientID already exists.
// The returned boolean is true when a new row was inserted and false on idempotent replay.
func (s *SQLiteStore) CreateNoteIdempotent(ctx context.Context, content, clientID string) (Note, bool, error) {
	if strings.TrimSpace(content) == "" {
		return Note{}, false, ErrInvalidContent
	}
	if clientID != "" && (strings.TrimSpace(clientID) != clientID || len(clientID) > maxClientIDLength) {
		return Note{}, false, ErrInvalidClientID
	}

	if clientID != "" {
		existing, err := s.findNoteByClientID(ctx, clientID)
		if err == nil {
			return existing, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Note{}, false, err
		}
	}

	id, err := newNoteID()
	if err != nil {
		return Note{}, false, err
	}

	ts := s.now().UTC().Format(time.RFC3339)
	var nullableClientID sql.NullString
	if clientID != "" {
		nullableClientID = sql.NullString{String: clientID, Valid: true}
	}

	const insertSQL = `INSERT INTO notes (id, client_id, content, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	if _, err := s.db.ExecContext(ctx, insertSQL, id, nullableClientID, content, ts, ts); err != nil {
		if clientID != "" && strings.Contains(strings.ToUpper(err.Error()), "UNIQUE CONSTRAINT FAILED") {
			existing, findErr := s.findNoteByClientID(ctx, clientID)
			if findErr == nil {
				return existing, false, nil
			}
			return Note{}, false, findErr
		}
		return Note{}, false, fmt.Errorf("insert note: %w", err)
	}

	return Note{
		ID:        id,
		ClientID:  clientID,
		Content:   content,
		CreatedAt: ts,
		UpdatedAt: ts,
	}, true, nil
}

// ListNotes returns all notes ordered newest first.
func (s *SQLiteStore) ListNotes(ctx context.Context) ([]Note, error) {
	return s.ListNotesUpdatedAfter(ctx, time.Time{})
}

// ListNotesUpdatedAfter returns notes ordered newest first, optionally filtered to updated_at > updatedAfter (UTC).
func (s *SQLiteStore) ListNotesUpdatedAfter(ctx context.Context, updatedAfter time.Time) ([]Note, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if updatedAfter.IsZero() {
		const querySQL = `SELECT id, client_id, content, created_at, updated_at FROM notes ORDER BY created_at DESC, rowid DESC`
		rows, err = s.db.QueryContext(ctx, querySQL)
	} else {
		cutoff := updatedAfter.UTC().Format(time.RFC3339)
		const querySQL = `SELECT id, client_id, content, created_at, updated_at FROM notes WHERE updated_at > ? ORDER BY created_at DESC, rowid DESC`
		rows, err = s.db.QueryContext(ctx, querySQL, cutoff)
	}
	if err != nil {
		return nil, fmt.Errorf("query notes: %w", err)
	}
	defer rows.Close()

	notes := make([]Note, 0)
	for rows.Next() {
		var (
			note     Note
			clientID sql.NullString
		)
		if err := rows.Scan(&note.ID, &clientID, &note.Content, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		if clientID.Valid {
			note.ClientID = clientID.String
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notes: %w", err)
	}

	return notes, nil
}

func (s *SQLiteStore) findNoteByClientID(ctx context.Context, clientID string) (Note, error) {
	const querySQL = `SELECT id, client_id, content, created_at, updated_at FROM notes WHERE client_id = ? LIMIT 1`
	var (
		note Note
		cid  sql.NullString
	)
	err := s.db.QueryRowContext(ctx, querySQL, clientID).Scan(&note.ID, &cid, &note.Content, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		return Note{}, err
	}
	if cid.Valid {
		note.ClientID = cid.String
	}
	return note, nil
}

func ensureClientIDColumn(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(notes)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid        int
			name       string
			colType    string
			notNull    int
			defaultVal sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultVal, &pk); err != nil {
			return err
		}
		if name == "client_id" {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = db.Exec(`ALTER TABLE notes ADD COLUMN client_id TEXT`)
	return err
}

func newNoteID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate note id: %w", err)
	}
	return "note_" + hex.EncodeToString(buf), nil
}
