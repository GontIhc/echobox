package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/GontIhc/echobox/backend/internal/store"
)

// NoteStore defines the persistence operations required by the /notes HTTP handlers.
type NoteStore interface {
	CreateNoteIdempotent(ctx context.Context, content, clientID string) (store.Note, bool, error)
	ListNotesUpdatedAfter(ctx context.Context, updatedAfter time.Time) ([]store.Note, error)
}

// CreateNoteRequest defines the POST /notes JSON payload matching contracts/openapi.yaml.
type CreateNoteRequest struct {
	Content  string `json:"content"`
	ClientID string `json:"client_id,omitempty"`
}

// NotesListResponse defines the GET /notes JSON payload matching contracts/openapi.yaml.
type NotesListResponse struct {
	Items []store.Note `json:"items"`
}

func registerNotesRoutes(mux *http.ServeMux, notes NoteStore) {
	mux.HandleFunc("POST /notes", handleCreateNote(notes))
	mux.HandleFunc("GET /notes", handleListNotes(notes))
}

func handleCreateNote(notes NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if notes == nil {
			writeError(w, r, http.StatusServiceUnavailable, ErrCodeServiceUnavailable, "note store unavailable")
			return
		}

		req, err := decodeCreateNoteRequest(r.Body)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, "invalid request body")
			return
		}
		if strings.TrimSpace(req.Content) == "" {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, "content must not be empty")
			return
		}

		note, created, err := notes.CreateNoteIdempotent(r.Context(), req.Content, req.ClientID)
		if err != nil {
			if errors.Is(err, store.ErrInvalidContent) || errors.Is(err, store.ErrInvalidClientID) {
				writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, err.Error())
				return
			}
			writeError(w, r, http.StatusInternalServerError, ErrCodeInternal, "failed to create note")
			return
		}

		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		writeJSON(w, status, note)
	}
}

func handleListNotes(notes NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if notes == nil {
			writeError(w, r, http.StatusServiceUnavailable, ErrCodeServiceUnavailable, "note store unavailable")
			return
		}

		var updatedAfter time.Time
		if raw := strings.TrimSpace(r.URL.Query().Get("updated_after")); raw != "" {
			parsed, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, "updated_after must be a valid RFC3339 timestamp")
				return
			}
			updatedAfter = parsed
		}

		items, err := notes.ListNotesUpdatedAfter(r.Context(), updatedAfter)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, ErrCodeInternal, "failed to list notes")
			return
		}
		if items == nil {
			items = make([]store.Note, 0)
		}

		writeJSON(w, http.StatusOK, NotesListResponse{Items: items})
	}
}

func decodeCreateNoteRequest(body io.Reader) (CreateNoteRequest, error) {
	var req CreateNoteRequest
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return CreateNoteRequest{}, err
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return CreateNoteRequest{}, errors.New("unexpected trailing JSON content")
	}
	return req, nil
}
