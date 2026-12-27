package store

import (
	"errors"
	"time"
)

// Note lifecycle status constants matching contracts/openapi.yaml.
const (
	NoteStatusInbox    = "INBOX"
	NoteStatusArchived = "ARCHIVED"
)

// Sentinel errors returned by SQLiteStore operations.
var (
	ErrInvalidContent     = errors.New("note content must not be empty")
	ErrInvalidClientID    = errors.New("client_id must be 1..128 trimmed characters")
	ErrInvalidStatus      = errors.New("status must be INBOX or ARCHIVED")
	ErrInvalidTag         = errors.New("tags must contain 0..20 non-empty items of at most 32 characters")
	ErrInvalidSearchQuery = errors.New("search query must be at most 512 characters")
	ErrNoteNotFound       = errors.New("note not found")
	ErrEmptyUpdate        = errors.New("at least one field must be provided for update")
)

// Note represents a persisted note record matching contracts/openapi.yaml.
// 结构体字段与 JSON tag 必须与跨端契约 Note 模型保持一致。
type Note struct {
	ID        string   `json:"id"`
	ClientID  string   `json:"client_id,omitempty"`
	Content   string   `json:"content"`
	Status    string   `json:"status"`
	Pinned    bool     `json:"pinned"`
	Tags      []string `json:"tags"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// NoteUpdate captures partial updates applied by PATCH /notes/{id}.
type NoteUpdate struct {
	Status *string
	Pinned *bool
	Tags   *[]string
}

// NoteFilter captures optional filtering options for list and search queries.
type NoteFilter struct {
	UpdatedAfter time.Time
	Status       string
	Tag          string
	Pinned       *bool
}
