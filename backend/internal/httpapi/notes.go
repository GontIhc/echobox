package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/GontIhc/echobox/backend/internal/store"
)

// NoteStore defines the persistence operations required by the /notes HTTP handlers.
type NoteStore interface {
	CreateNoteIdempotentWithTags(ctx context.Context, content, clientID string, tags []string) (store.Note, bool, error)
	UpdateNote(ctx context.Context, id string, upd store.NoteUpdate) (store.Note, error)
	ListNotesFiltered(ctx context.Context, filter store.NoteFilter) ([]store.Note, error)
	SearchNotes(ctx context.Context, query string, filter store.NoteFilter) ([]store.Note, error)
}

// CreateNoteRequest defines the POST /notes JSON payload matching contracts/openapi.yaml.
type CreateNoteRequest struct {
	Content  string   `json:"content"`
	ClientID string   `json:"client_id,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

// UpdateNoteRequest defines the PATCH /notes/{id} JSON payload matching contracts/openapi.yaml.
type UpdateNoteRequest struct {
	Status *string   `json:"status,omitempty"`
	Pinned *bool     `json:"pinned,omitempty"`
	Tags   *[]string `json:"tags,omitempty"`
}

// NotesListResponse defines the GET /notes and GET /notes/search JSON payload matching contracts/openapi.yaml.
type NotesListResponse struct {
	Items []store.Note `json:"items"`
}

func registerNotesRoutes(mux *http.ServeMux, notes NoteStore) {
	mux.HandleFunc("POST /notes", handleCreateNote(notes))
	mux.HandleFunc("GET /notes", handleListNotes(notes))
	mux.HandleFunc("GET /notes/search", handleSearchNotes(notes))
	mux.HandleFunc("PATCH /notes/{id}", handlePatchNote(notes))
}

func handleCreateNote(notes NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if notes == nil {
			writeError(w, r, http.StatusServiceUnavailable, ErrCodeServiceUnavailable, "note store unavailable")
			return
		}

		req, err := decodeStrictJSON[CreateNoteRequest](r.Body)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, "invalid request body")
			return
		}
		if strings.TrimSpace(req.Content) == "" {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, "content must not be empty")
			return
		}

		note, created, err := notes.CreateNoteIdempotentWithTags(r.Context(), req.Content, req.ClientID, req.Tags)
		if err != nil {
			if errors.Is(err, store.ErrInvalidContent) || errors.Is(err, store.ErrInvalidClientID) || errors.Is(err, store.ErrInvalidTag) {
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

		filter, err := parseNoteFilter(r, true)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, err.Error())
			return
		}

		items, err := notes.ListNotesFiltered(r.Context(), filter)
		if err != nil {
			if errors.Is(err, store.ErrInvalidStatus) || errors.Is(err, store.ErrInvalidTag) {
				writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, err.Error())
				return
			}
			writeError(w, r, http.StatusInternalServerError, ErrCodeInternal, "failed to list notes")
			return
		}
		if items == nil {
			items = make([]store.Note, 0)
		}

		writeJSON(w, http.StatusOK, NotesListResponse{Items: items})
	}
}

func handleSearchNotes(notes NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if notes == nil {
			writeError(w, r, http.StatusServiceUnavailable, ErrCodeServiceUnavailable, "note store unavailable")
			return
		}

		filter, err := parseNoteFilter(r, false)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, err.Error())
			return
		}

		query := r.URL.Query().Get("q")
		items, err := notes.SearchNotes(r.Context(), query, filter)
		if err != nil {
			if errors.Is(err, store.ErrInvalidSearchQuery) || errors.Is(err, store.ErrInvalidStatus) || errors.Is(err, store.ErrInvalidTag) {
				writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, err.Error())
				return
			}
			writeError(w, r, http.StatusInternalServerError, ErrCodeInternal, "failed to search notes")
			return
		}
		if items == nil {
			items = make([]store.Note, 0)
		}

		writeJSON(w, http.StatusOK, NotesListResponse{Items: items})
	}
}

func handlePatchNote(notes NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if notes == nil {
			writeError(w, r, http.StatusServiceUnavailable, ErrCodeServiceUnavailable, "note store unavailable")
			return
		}

		id := strings.TrimSpace(r.PathValue("id"))
		if id == "" {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, "note id must not be empty")
			return
		}

		req, err := decodeStrictJSON[UpdateNoteRequest](r.Body)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, "invalid request body")
			return
		}

		updated, err := notes.UpdateNote(r.Context(), id, store.NoteUpdate{
			Status: req.Status,
			Pinned: req.Pinned,
			Tags:   req.Tags,
		})
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNoteNotFound):
				writeError(w, r, http.StatusNotFound, ErrCodeNotFound, err.Error())
			case errors.Is(err, store.ErrEmptyUpdate), errors.Is(err, store.ErrInvalidStatus), errors.Is(err, store.ErrInvalidTag):
				writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, err.Error())
			default:
				writeError(w, r, http.StatusInternalServerError, ErrCodeInternal, "failed to update note")
			}
			return
		}

		writeJSON(w, http.StatusOK, updated)
	}
}

func parseNoteFilter(r *http.Request, allowUpdatedAfter bool) (store.NoteFilter, error) {
	q := r.URL.Query()
	var filter store.NoteFilter

	if allowUpdatedAfter {
		if raw := strings.TrimSpace(q.Get("updated_after")); raw != "" {
			parsed, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				return store.NoteFilter{}, errors.New("updated_after must be a valid RFC3339 timestamp")
			}
			filter.UpdatedAfter = parsed
		}
	}
	if rawStatus := strings.TrimSpace(q.Get("status")); rawStatus != "" {
		if rawStatus != store.NoteStatusInbox && rawStatus != store.NoteStatusArchived {
			return store.NoteFilter{}, store.ErrInvalidStatus
		}
		filter.Status = rawStatus
	}
	if rawTag := strings.TrimSpace(q.Get("tag")); rawTag != "" {
		filter.Tag = rawTag
	}
	if rawPinned := strings.TrimSpace(q.Get("pinned")); rawPinned != "" {
		parsed, err := strconv.ParseBool(rawPinned)
		if err != nil {
			return store.NoteFilter{}, errors.New("pinned must be a boolean")
		}
		filter.Pinned = &parsed
	}

	return filter, nil
}

func decodeStrictJSON[T any](body io.Reader) (T, error) {
	var req T
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var zero T
		return zero, err
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		var zero T
		return zero, errors.New("unexpected trailing JSON content")
	}
	return req, nil
}
