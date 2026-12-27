package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const (
	maxClientIDLength    = 128
	maxTagsCount         = 20
	maxTagRunes          = 32
	maxSearchQueryRunes  = 512
)

const initNotesSchemaSQL = `
PRAGMA busy_timeout = 5000;
CREATE TABLE IF NOT EXISTS notes (
	id TEXT PRIMARY KEY,
	client_id TEXT,
	content TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'INBOX',
	pinned INTEGER NOT NULL DEFAULT 0,
	tags_json TEXT NOT NULL DEFAULT '[]',
	tags_text TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes (created_at DESC);
`

const initNotesIndexesSQL = `
CREATE UNIQUE INDEX IF NOT EXISTS idx_notes_client_id ON notes (client_id) WHERE client_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notes_updated_at ON notes (updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_notes_status_pinned ON notes (status, pinned DESC, created_at DESC);
`

const initNotesFTSSQL = `
CREATE VIRTUAL TABLE IF NOT EXISTS notes_fts USING fts5(
	content,
	tags_text,
	content='notes',
	content_rowid='rowid',
	tokenize='unicode61'
);
CREATE TRIGGER IF NOT EXISTS notes_ai AFTER INSERT ON notes BEGIN
	INSERT INTO notes_fts(rowid, content, tags_text) VALUES (new.rowid, new.content, new.tags_text);
END;
CREATE TRIGGER IF NOT EXISTS notes_ad AFTER DELETE ON notes BEGIN
	INSERT INTO notes_fts(notes_fts, rowid, content, tags_text) VALUES ('delete', old.rowid, old.content, old.tags_text);
END;
CREATE TRIGGER IF NOT EXISTS notes_au AFTER UPDATE ON notes BEGIN
	INSERT INTO notes_fts(notes_fts, rowid, content, tags_text) VALUES ('delete', old.rowid, old.content, old.tags_text);
	INSERT INTO notes_fts(rowid, content, tags_text) VALUES (new.rowid, new.content, new.tags_text);
END;
`

// SQLiteStore persists EchoBox notes and maintains an FTS5 full-text index.
type SQLiteStore struct {
	db  *sql.DB
	now func() time.Time
}

// OpenSQLite opens a SQLite database at dsn and runs schema/index/FTS5 migrations.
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
	if err := ensureNotesColumns(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate notes columns: %w", err)
	}
	if _, err := db.Exec(initNotesIndexesSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init notes indexes: %w", err)
	}

	ftsExisted, err := tableExists(db, "notes_fts")
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("check notes_fts table: %w", err)
	}
	if _, err := db.Exec(initNotesFTSSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init notes fts5: %w", err)
	}
	if !ftsExisted {
		if _, err := db.Exec(`INSERT INTO notes_fts(notes_fts) VALUES('rebuild')`); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("rebuild notes fts5: %w", err)
		}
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

// CreateNote validates and persists a new note record without a client_id or tags.
func (s *SQLiteStore) CreateNote(ctx context.Context, content string) (Note, error) {
	note, _, err := s.CreateNoteIdempotentWithTags(ctx, content, "", nil)
	return note, err
}

// CreateNoteIdempotent persists a new note or replays an existing note matching clientID.
func (s *SQLiteStore) CreateNoteIdempotent(ctx context.Context, content, clientID string) (Note, bool, error) {
	return s.CreateNoteIdempotentWithTags(ctx, content, clientID, nil)
}

// CreateNoteIdempotentWithTags persists a new note with optional tags and client_id idempotency.
// The returned boolean is true when a new row was inserted and false on idempotent replay.
func (s *SQLiteStore) CreateNoteIdempotentWithTags(ctx context.Context, content, clientID string, rawTags []string) (Note, bool, error) {
	if strings.TrimSpace(content) == "" {
		return Note{}, false, ErrInvalidContent
	}
	if clientID != "" && (strings.TrimSpace(clientID) != clientID || len(clientID) > maxClientIDLength) {
		return Note{}, false, ErrInvalidClientID
	}
	tags, tagsJSON, tagsText, err := normalizeTags(rawTags)
	if err != nil {
		return Note{}, false, err
	}

	if clientID != "" {
		existing, findErr := s.findNoteByClientID(ctx, clientID)
		if findErr == nil {
			return existing, false, nil
		}
		if !errors.Is(findErr, sql.ErrNoRows) {
			return Note{}, false, findErr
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

	const insertSQL = `INSERT INTO notes (id, client_id, content, status, pinned, tags_json, tags_text, created_at, updated_at)
VALUES (?, ?, ?, ?, 0, ?, ?, ?, ?)`
	if _, err := s.db.ExecContext(ctx, insertSQL, id, nullableClientID, content, NoteStatusInbox, tagsJSON, tagsText, ts, ts); err != nil {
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
		Status:    NoteStatusInbox,
		Pinned:    false,
		Tags:      tags,
		CreatedAt: ts,
		UpdatedAt: ts,
	}, true, nil
}

// UpdateNote updates status, pinned flag, and/or tags for an existing note and refreshes updated_at.
func (s *SQLiteStore) UpdateNote(ctx context.Context, id string, upd NoteUpdate) (Note, error) {
	if upd.Status == nil && upd.Pinned == nil && upd.Tags == nil {
		return Note{}, ErrEmptyUpdate
	}

	setClauses := make([]string, 0, 5)
	args := make([]any, 0, 6)

	if upd.Status != nil {
		if !isValidNoteStatus(*upd.Status) {
			return Note{}, ErrInvalidStatus
		}
		setClauses = append(setClauses, "status = ?")
		args = append(args, *upd.Status)
	}
	if upd.Pinned != nil {
		pinnedInt := 0
		if *upd.Pinned {
			pinnedInt = 1
		}
		setClauses = append(setClauses, "pinned = ?")
		args = append(args, pinnedInt)
	}
	if upd.Tags != nil {
		_, tagsJSON, tagsText, err := normalizeTags(*upd.Tags)
		if err != nil {
			return Note{}, err
		}
		setClauses = append(setClauses, "tags_json = ?", "tags_text = ?")
		args = append(args, tagsJSON, tagsText)
	}

	ts := s.now().UTC().Format(time.RFC3339)
	setClauses = append(setClauses, "updated_at = ?")
	args = append(args, ts, id)

	updateSQL := fmt.Sprintf("UPDATE notes SET %s WHERE id = ?", strings.Join(setClauses, ", "))
	res, err := s.db.ExecContext(ctx, updateSQL, args...)
	if err != nil {
		return Note{}, fmt.Errorf("update note: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return Note{}, fmt.Errorf("update note rows affected: %w", err)
	}
	if affected == 0 {
		return Note{}, ErrNoteNotFound
	}

	return s.findNoteByID(ctx, id)
}

// ListNotes returns all notes ordered pinned-first, then newest first.
func (s *SQLiteStore) ListNotes(ctx context.Context) ([]Note, error) {
	return s.ListNotesFiltered(ctx, NoteFilter{})
}

// ListNotesUpdatedAfter returns notes updated after the given UTC instant.
func (s *SQLiteStore) ListNotesUpdatedAfter(ctx context.Context, updatedAfter time.Time) ([]Note, error) {
	return s.ListNotesFiltered(ctx, NoteFilter{UpdatedAfter: updatedAfter})
}

// ListNotesFiltered returns notes matching optional status, tag, pinned, and updated_after filters.
func (s *SQLiteStore) ListNotesFiltered(ctx context.Context, filter NoteFilter) ([]Note, error) {
	where, args, err := buildFilterClauses("notes.", filter)
	if err != nil {
		return nil, err
	}

	var queryBuilder strings.Builder
	queryBuilder.WriteString(`SELECT notes.id, notes.client_id, notes.content, notes.status, notes.pinned, notes.tags_json, notes.created_at, notes.updated_at FROM notes`)
	if len(where) > 0 {
		queryBuilder.WriteString(" WHERE ")
		queryBuilder.WriteString(strings.Join(where, " AND "))
	}
	queryBuilder.WriteString(" ORDER BY notes.pinned DESC, notes.created_at DESC, notes.rowid DESC")

	rows, err := s.db.QueryContext(ctx, queryBuilder.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("query notes: %w", err)
	}
	defer rows.Close()

	return scanNotes(rows)
}

// SearchNotes queries notes using SQLite FTS5 with safe token quoting, falling back to escaped LIKE
// for CJK substrings or punctuation-heavy terms that unicode61 tokenizers split out.
func (s *SQLiteStore) SearchNotes(ctx context.Context, query string, filter NoteFilter) ([]Note, error) {
	if utf8.RuneCountInString(query) > maxSearchQueryRunes {
		return nil, ErrInvalidSearchQuery
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return make([]Note, 0), nil
	}

	filterWhere, filterArgs, err := buildFilterClauses("notes.", filter)
	if err != nil {
		return nil, err
	}

	ftsExpr := buildFTSQuery(trimmed)
	if ftsExpr != "" {
		where := append([]string{"notes_fts MATCH ?"}, filterWhere...)
		args := append([]any{ftsExpr}, filterArgs...)
		querySQL := `SELECT notes.id, notes.client_id, notes.content, notes.status, notes.pinned, notes.tags_json, notes.created_at, notes.updated_at
FROM notes_fts
JOIN notes ON notes.rowid = notes_fts.rowid
WHERE ` + strings.Join(where, " AND ") + `
ORDER BY notes.pinned DESC, bm25(notes_fts) ASC, notes.created_at DESC, notes.rowid DESC`

		rows, err := s.db.QueryContext(ctx, querySQL, args...)
		if err != nil {
			return nil, fmt.Errorf("fts5 search notes: %w", err)
		}
		notes, scanErr := scanNotes(rows)
		_ = rows.Close()
		if scanErr != nil {
			return nil, scanErr
		}
		if len(notes) > 0 {
			return notes, nil
		}
	}

	// Fallback: escaped LIKE guarantees CJK substrings and symbols like C++ or %_\ match reliably.
	tokens := strings.Fields(trimmed)
	where := make([]string, 0, len(tokens)+len(filterWhere))
	args := make([]any, 0, len(tokens)*2+len(filterArgs))
	for _, token := range tokens {
		pattern := "%" + escapeLike(token) + "%"
		where = append(where, `(notes.content LIKE ? ESCAPE '\' OR notes.tags_text LIKE ? ESCAPE '\')`)
		args = append(args, pattern, pattern)
	}
	where = append(where, filterWhere...)
	args = append(args, filterArgs...)

	likeSQL := `SELECT notes.id, notes.client_id, notes.content, notes.status, notes.pinned, notes.tags_json, notes.created_at, notes.updated_at
FROM notes
WHERE ` + strings.Join(where, " AND ") + `
ORDER BY notes.pinned DESC, notes.created_at DESC, notes.rowid DESC`

	rows, err := s.db.QueryContext(ctx, likeSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("like fallback search notes: %w", err)
	}
	defer rows.Close()

	return scanNotes(rows)
}

func (s *SQLiteStore) findNoteByID(ctx context.Context, id string) (Note, error) {
	const querySQL = `SELECT id, client_id, content, status, pinned, tags_json, created_at, updated_at FROM notes WHERE id = ? LIMIT 1`
	return scanSingleNote(s.db.QueryRowContext(ctx, querySQL, id))
}

func (s *SQLiteStore) findNoteByClientID(ctx context.Context, clientID string) (Note, error) {
	const querySQL = `SELECT id, client_id, content, status, pinned, tags_json, created_at, updated_at FROM notes WHERE client_id = ? LIMIT 1`
	return scanSingleNote(s.db.QueryRowContext(ctx, querySQL, clientID))
}

func scanSingleNote(row *sql.Row) (Note, error) {
	var (
		note     Note
		cid      sql.NullString
		pinned   int
		tagsJSON string
	)
	if err := row.Scan(&note.ID, &cid, &note.Content, &note.Status, &pinned, &tagsJSON, &note.CreatedAt, &note.UpdatedAt); err != nil {
		return Note{}, err
	}
	if cid.Valid {
		note.ClientID = cid.String
	}
	note.Pinned = pinned != 0
	note.Tags = decodeTagsJSON(tagsJSON)
	return note, nil
}

func scanNotes(rows *sql.Rows) ([]Note, error) {
	notes := make([]Note, 0)
	for rows.Next() {
		var (
			note     Note
			cid      sql.NullString
			pinned   int
			tagsJSON string
		)
		if err := rows.Scan(&note.ID, &cid, &note.Content, &note.Status, &pinned, &tagsJSON, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		if cid.Valid {
			note.ClientID = cid.String
		}
		note.Pinned = pinned != 0
		note.Tags = decodeTagsJSON(tagsJSON)
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notes: %w", err)
	}
	return notes, nil
}

func buildFilterClauses(prefix string, filter NoteFilter) ([]string, []any, error) {
	where := make([]string, 0, 4)
	args := make([]any, 0, 4)

	if !filter.UpdatedAfter.IsZero() {
		where = append(where, prefix+"updated_at > ?")
		args = append(args, filter.UpdatedAfter.UTC().Format(time.RFC3339))
	}
	if filter.Status != "" {
		if !isValidNoteStatus(filter.Status) {
			return nil, nil, ErrInvalidStatus
		}
		where = append(where, prefix+"status = ?")
		args = append(args, filter.Status)
	}
	if filter.Pinned != nil {
		pinnedInt := 0
		if *filter.Pinned {
			pinnedInt = 1
		}
		where = append(where, prefix+"pinned = ?")
		args = append(args, pinnedInt)
	}
	if trimmedTag := strings.TrimSpace(filter.Tag); trimmedTag != "" {
		if utf8.RuneCountInString(trimmedTag) > maxTagRunes {
			return nil, nil, ErrInvalidTag
		}
		where = append(where, "EXISTS (SELECT 1 FROM json_each("+prefix+"tags_json) WHERE value = ?)")
		args = append(args, trimmedTag)
	}

	return where, args, nil
}

func isValidNoteStatus(status string) bool {
	return status == NoteStatusInbox || status == NoteStatusArchived
}

func normalizeTags(raw []string) ([]string, string, string, error) {
	if len(raw) == 0 {
		return make([]string, 0), "[]", "", nil
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		tag := strings.TrimSpace(item)
		if tag == "" || utf8.RuneCountInString(tag) > maxTagRunes {
			return nil, "", "", ErrInvalidTag
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
		if len(out) > maxTagsCount {
			return nil, "", "", ErrInvalidTag
		}
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, "", "", fmt.Errorf("marshal tags: %w", err)
	}
	return out, string(encoded), strings.Join(out, " "), nil
}

func decodeTagsJSON(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return make([]string, 0)
	}
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil || tags == nil {
		return make([]string, 0)
	}
	return tags
}

func buildFTSQuery(trimmed string) string {
	tokens := strings.Fields(trimmed)
	if len(tokens) == 0 {
		return ""
	}
	parts := make([]string, 0, len(tokens))
	for _, token := range tokens {
		escaped := strings.ReplaceAll(token, `"`, `""`)
		parts = append(parts, `"`+escaped+`"`)
	}
	return strings.Join(parts, " ")
}

func escapeLike(token string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(token)
}

func tableExists(db *sql.DB, name string) (bool, error) {
	var found string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1`, name).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func ensureNotesColumns(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(notes)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	existing := make(map[string]bool)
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
		existing[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}

	migrations := []struct {
		column string
		ddl    string
	}{
		{column: "client_id", ddl: `ALTER TABLE notes ADD COLUMN client_id TEXT`},
		{column: "status", ddl: `ALTER TABLE notes ADD COLUMN status TEXT NOT NULL DEFAULT 'INBOX'`},
		{column: "pinned", ddl: `ALTER TABLE notes ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0`},
		{column: "tags_json", ddl: `ALTER TABLE notes ADD COLUMN tags_json TEXT NOT NULL DEFAULT '[]'`},
		{column: "tags_text", ddl: `ALTER TABLE notes ADD COLUMN tags_text TEXT NOT NULL DEFAULT ''`},
	}
	for _, m := range migrations {
		if existing[m.column] {
			continue
		}
		if _, err := db.Exec(m.ddl); err != nil {
			return err
		}
	}
	return nil
}

func newNoteID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate note id: %w", err)
	}
	return "note_" + hex.EncodeToString(buf), nil
}
