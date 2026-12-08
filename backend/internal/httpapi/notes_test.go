package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/GontIhc/echobox/backend/internal/httpapi"
	"github.com/GontIhc/echobox/backend/internal/store"
)

func newNotesTestHandler(t *testing.T, now func() time.Time) http.Handler {
	t.Helper()
	if now == nil {
		fixed := time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)
		now = func() time.Time { return fixed }
	}
	noteStore, err := store.OpenSQLite(":memory:", now)
	if err != nil {
		t.Fatalf("open sqlite store: %v", err)
	}
	t.Cleanup(func() { _ = noteStore.Close() })
	return httpapi.NewHandler(httpapi.Config{
		Now:   now,
		Notes: noteStore,
	})
}

func TestNotesEndpoints(t *testing.T) {
	tick := 0
	base := time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)
	handler := newNotesTestHandler(t, func() time.Time {
		ts := base.Add(time.Duration(tick) * time.Minute)
		tick++
		return ts
	})

	// 初始列表应返回 200 且 items 为空数组（不能为 null）
	getReq := httptest.NewRequest(http.MethodGet, "/notes", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("initial GET /notes status = %d, want %d; body=%s", getRec.Code, http.StatusOK, getRec.Body.String())
	}
	if strings.TrimSpace(getRec.Body.String()) != `{"items":[]}` {
		t.Fatalf("initial GET /notes body = %s, want {\"items\":[]}", getRec.Body.String())
	}

	// 创建第一条灵感
	post1Req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":"第一条笔记"}`))
	post1Rec := httptest.NewRecorder()
	handler.ServeHTTP(post1Rec, post1Req)
	if post1Rec.Code != http.StatusCreated {
		t.Fatalf("first POST /notes status = %d, want %d; body=%s", post1Rec.Code, http.StatusCreated, post1Rec.Body.String())
	}
	if ct := post1Rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("POST /notes Content-Type = %q, want application/json", ct)
	}
	var note1 store.Note
	if err := json.Unmarshal(post1Rec.Body.Bytes(), &note1); err != nil {
		t.Fatalf("unmarshal note1 failed: %v", err)
	}
	if note1.ID == "" || note1.Content != "第一条笔记" {
		t.Fatalf("unexpected note1: %+v", note1)
	}

	// 创建第二条灵感
	post2Req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":"第二条笔记"}`))
	post2Rec := httptest.NewRecorder()
	handler.ServeHTTP(post2Rec, post2Req)
	if post2Rec.Code != http.StatusCreated {
		t.Fatalf("second POST /notes status = %d, want %d; body=%s", post2Rec.Code, http.StatusCreated, post2Rec.Body.String())
	}
	var note2 store.Note
	if err := json.Unmarshal(post2Rec.Body.Bytes(), &note2); err != nil {
		t.Fatalf("unmarshal note2 failed: %v", err)
	}

	// 获取列表应按创建时间倒序返回
	listReq := httptest.NewRequest(http.MethodGet, "/notes", nil)
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /notes status = %d, want %d; body=%s", listRec.Code, http.StatusOK, listRec.Body.String())
	}
	var listResp httpapi.NotesListResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal listResp failed: %v", err)
	}
	if len(listResp.Items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(listResp.Items))
	}
	if listResp.Items[0].ID != note2.ID || listResp.Items[1].ID != note1.ID {
		t.Fatalf("items order = [%s, %s], want [%s, %s]",
			listResp.Items[0].ID, listResp.Items[1].ID, note2.ID, note1.ID)
	}
}

func TestCreateNoteBadRequest(t *testing.T) {
	handler := newNotesTestHandler(t, nil)

	cases := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ""},
		{name: "malformed json", body: `{"content":`},
		{name: "unknown field", body: `{"content":"hi","extra":1}`},
		{name: "trailing json", body: `{"content":"hi"}{"content":"extra"}`},
		{name: "empty content", body: `{"content":""}`},
		{name: "whitespace content", body: `{"content":"   \n\t"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("POST /notes (%s) status = %d, want %d; body=%s",
					tc.name, rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
				t.Fatalf("error Content-Type = %q, want application/json", ct)
			}
		})
	}
}

func TestNotesMethodNotAllowed(t *testing.T) {
	handler := httpapi.NewHandler(httpapi.Config{})

	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/notes", nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s /notes status = %d, want %d", method, rec.Code, http.StatusMethodNotAllowed)
			}
		})
	}
}

// TestContractNotesFixtureGuard 验证 POST /notes 与 GET /notes 的 JSON 键集合与共享契约样本完全一致。
func TestContractNotesFixtureGuard(t *testing.T) {
	openapiBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "openapi.yaml"))
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	if !strings.Contains(string(openapiBytes), "/notes:") {
		t.Fatalf("openapi.yaml does not define /notes path")
	}

	reqFixtureBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "fixtures", "note_create_request.json"))
	if err != nil {
		t.Fatalf("read note_create_request.json: %v", err)
	}
	noteFixtureBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "fixtures", "note_ok.json"))
	if err != nil {
		t.Fatalf("read note_ok.json: %v", err)
	}
	listFixtureBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "fixtures", "notes_list_ok.json"))
	if err != nil {
		t.Fatalf("read notes_list_ok.json: %v", err)
	}

	var noteFixtureMap map[string]any
	if err := json.Unmarshal(noteFixtureBytes, &noteFixtureMap); err != nil {
		t.Fatalf("unmarshal note_ok.json: %v", err)
	}
	var listFixtureMap map[string]any
	if err := json.Unmarshal(listFixtureBytes, &listFixtureMap); err != nil {
		t.Fatalf("unmarshal notes_list_ok.json: %v", err)
	}
	fixtureItems, ok := listFixtureMap["items"].([]any)
	if !ok || len(fixtureItems) == 0 {
		t.Fatalf("notes_list_ok.json missing sample items")
	}
	fixtureItemMap, ok := fixtureItems[0].(map[string]any)
	if !ok {
		t.Fatalf("notes_list_ok.json item is not an object")
	}

	handler := newNotesTestHandler(t, nil)

	postReq := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewReader(reqFixtureBytes))
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST /notes status = %d, want %d; body=%s", postRec.Code, http.StatusCreated, postRec.Body.String())
	}

	var postRespMap map[string]any
	if err := json.Unmarshal(postRec.Body.Bytes(), &postRespMap); err != nil {
		t.Fatalf("unmarshal POST /notes response: %v", err)
	}
	if !reflect.DeepEqual(sortedKeys(postRespMap), sortedKeys(noteFixtureMap)) {
		t.Fatalf("POST /notes keys %v != note_ok.json keys %v", sortedKeys(postRespMap), sortedKeys(noteFixtureMap))
	}

	getReq := httptest.NewRequest(http.MethodGet, "/notes", nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /notes status = %d, want %d; body=%s", getRec.Code, http.StatusOK, getRec.Body.String())
	}

	var getRespMap map[string]any
	if err := json.Unmarshal(getRec.Body.Bytes(), &getRespMap); err != nil {
		t.Fatalf("unmarshal GET /notes response: %v", err)
	}
	if !reflect.DeepEqual(sortedKeys(getRespMap), sortedKeys(listFixtureMap)) {
		t.Fatalf("GET /notes top-level keys %v != notes_list_ok.json keys %v", sortedKeys(getRespMap), sortedKeys(listFixtureMap))
	}

	respItems, ok := getRespMap["items"].([]any)
	if !ok || len(respItems) != 1 {
		t.Fatalf("GET /notes items = %#v, want 1 item", getRespMap["items"])
	}
	respItemMap, ok := respItems[0].(map[string]any)
	if !ok {
		t.Fatalf("GET /notes item[0] is not an object")
	}
	if !reflect.DeepEqual(sortedKeys(respItemMap), sortedKeys(fixtureItemMap)) {
		t.Fatalf("GET /notes item keys %v != fixture item keys %v", sortedKeys(respItemMap), sortedKeys(fixtureItemMap))
	}
}
