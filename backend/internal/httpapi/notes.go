package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/GontIhc/echobox/backend/internal/store"
)

// NoteStore defines the persistence operations required by the /notes HTTP handlers.
type NoteStore interface {
	CreateNote(ctx context.Context, content string) (store.Note, error)
	ListNotes(ctx context.Context) ([]store.Note, error)
}

// CreateNoteRequest defines the POST /notes JSON payload matching contracts/openapi.yaml.
type CreateNoteRequest struct {
	Content string `json:"content"`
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

		note, err := notes.CreateNote(r.Context(), req.Content)
		if err != nil {
			if errors.Is(err, store.ErrInvalidContent) {
				writeError(w, r, http.StatusBadRequest, ErrCodeInvalidArgument, err.Error())
				return
			}
			writeError(w, r, http.StatusInternalServerError, ErrCodeInternal, "failed to create note")
			return
		}

		writeJSON(w, http.StatusCreated, note)
	}
}

func handleListNotes(notes NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if notes == nil {
			writeError(w, r, http.StatusServiceUnavailable, ErrCodeServiceUnavailable, "note store unavailable")
			return
		}

		items, err := notes.ListNotes(r.Context())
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
