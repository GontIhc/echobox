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

func TestCreateNoteIdempotent(t *testing.T) {
	handler := newNotesTestHandler(t, nil)

	body := `{"content":"离线灵感","client_id":"550e8400-e29b-41d4-a716-446655440000"}`
	req1 := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("first POST /notes status = %d, want %d; body=%s", rec1.Code, http.StatusCreated, rec1.Body.String())
	}
	var note1 store.Note
	if err := json.Unmarshal(rec1.Body.Bytes(), &note1); err != nil {
		t.Fatalf("unmarshal note1: %v", err)
	}
	if note1.ClientID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Fatalf("note1.ClientID = %q, want uuid", note1.ClientID)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("replay POST /notes status = %d, want %d; body=%s", rec2.Code, http.StatusOK, rec2.Body.String())
	}
	var note2 store.Note
	if err := json.Unmarshal(rec2.Body.Bytes(), &note2); err != nil {
		t.Fatalf("unmarshal note2: %v", err)
	}
	if !reflect.DeepEqual(note2, note1) {
		t.Fatalf("replay note = %+v, want %+v", note2, note1)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/notes", nil)
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	var listResp httpapi.NotesListResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal listResp: %v", err)
	}
	if len(listResp.Items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(listResp.Items))
	}

	badReq := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":"hi","client_id":" padded "}`))
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid client_id status = %d, want 400; body=%s", badRec.Code, badRec.Body.String())
	}
	errEnv := decodeErrorResponse(t, badRec)
	if errEnv.Code != httpapi.ErrCodeInvalidArgument {
		t.Fatalf("error code = %q, want %q", errEnv.Code, httpapi.ErrCodeInvalidArgument)
	}
}

func TestListNotesUpdatedAfter(t *testing.T) {
	ticks := []time.Time{
		time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 8, 5, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 8, 10, 0, 0, time.UTC),
	}
	idx := 0
	handler := newNotesTestHandler(t, func() time.Time {
		ts := ticks[idx]
		if idx+1 < len(ticks) {
			idx++
		}
		return ts
	})

	for _, c := range []string{"n1", "n2", "n3"} {
		req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":"`+c+`"}`))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("seed POST /notes (%s) status = %d", c, rec.Code)
		}
	}

	// 过滤 updated_after=2026-12-08T08:05:00Z 仅返回 n3
	req := httptest.NewRequest(http.MethodGet, "/notes?updated_after=2026-12-08T08:05:00Z", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /notes?updated_after status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var resp httpapi.NotesListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal resp: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].Content != "n3" {
		t.Fatalf("filtered items = %+v, want [n3]", resp.Items)
	}

	// 非法 RFC3339 返回 400 INVALID_ARGUMENT
	badReq := httptest.NewRequest(http.MethodGet, "/notes?updated_after=not-a-timestamp", nil)
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid updated_after status = %d, want 400; body=%s", badRec.Code, badRec.Body.String())
	}
	errEnv := decodeErrorResponse(t, badRec)
	if errEnv.Code != httpapi.ErrCodeInvalidArgument {
		t.Fatalf("error code = %q, want %q", errEnv.Code, httpapi.ErrCodeInvalidArgument)
	}
}

func TestContractNotesIdempotentFixtureGuard(t *testing.T) {
	reqFixtureBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "fixtures", "note_create_idempotent_request.json"))
	if err != nil {
		t.Fatalf("read note_create_idempotent_request.json: %v", err)
	}
	okFixtureBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "fixtures", "note_idempotent_ok.json"))
	if err != nil {
		t.Fatalf("read note_idempotent_ok.json: %v", err)
	}

	var okFixtureMap map[string]any
	if err := json.Unmarshal(okFixtureBytes, &okFixtureMap); err != nil {
		t.Fatalf("unmarshal note_idempotent_ok.json: %v", err)
	}

	handler := newNotesTestHandler(t, nil)
	req := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewReader(reqFixtureBytes))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /notes status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}

	var respMap map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &respMap); err != nil {
		t.Fatalf("unmarshal POST /notes response: %v", err)
	}
	if !reflect.DeepEqual(sortedKeys(respMap), sortedKeys(okFixtureMap)) {
		t.Fatalf("POST /notes idempotent keys %v != note_idempotent_ok.json keys %v", sortedKeys(respMap), sortedKeys(okFixtureMap))
	}
}

func TestPatchNoteEndpoint(t *testing.T) {
	handler := newNotesTestHandler(t, nil)

	createReq := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":"待归档笔记"}`))
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("seed POST /notes status = %d; body=%s", createRec.Code, createRec.Body.String())
	}
	var created store.Note
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created note: %v", err)
	}

	patchReq := httptest.NewRequest(http.MethodPatch, "/notes/"+created.ID, strings.NewReader(`{"status":"ARCHIVED","pinned":true,"tags":["sqlite","fts5"]}`))
	patchRec := httptest.NewRecorder()
	handler.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH /notes/%s status = %d, want 200; body=%s", created.ID, patchRec.Code, patchRec.Body.String())
	}
	var updated store.Note
	if err := json.Unmarshal(patchRec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("unmarshal updated note: %v", err)
	}
	if updated.Status != store.NoteStatusArchived || !updated.Pinned || len(updated.Tags) != 2 {
		t.Fatalf("unexpected updated note: %+v", updated)
	}

	missingReq := httptest.NewRequest(http.MethodPatch, "/notes/note_missing", strings.NewReader(`{"pinned":true}`))
	missingRec := httptest.NewRecorder()
	handler.ServeHTTP(missingRec, missingReq)
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("missing PATCH status = %d, want 404; body=%s", missingRec.Code, missingRec.Body.String())
	}
	if errEnv := decodeErrorResponse(t, missingRec); errEnv.Code != httpapi.ErrCodeNotFound {
		t.Fatalf("error code = %q, want %q", errEnv.Code, httpapi.ErrCodeNotFound)
	}

	for _, body := range []string{`{}`, `{"status":"INVALID"}`, `{"pinned":true,"extra":1}`} {
		badReq := httptest.NewRequest(http.MethodPatch, "/notes/"+created.ID, strings.NewReader(body))
		badRec := httptest.NewRecorder()
		handler.ServeHTTP(badRec, badReq)
		if badRec.Code != http.StatusBadRequest {
			t.Fatalf("bad PATCH (%s) status = %d, want 400; body=%s", body, badRec.Code, badRec.Body.String())
		}
		if errEnv := decodeErrorResponse(t, badRec); errEnv.Code != httpapi.ErrCodeInvalidArgument {
			t.Fatalf("error code = %q, want %q", errEnv.Code, httpapi.ErrCodeInvalidArgument)
		}
	}
}

func TestSearchNotesEndpoint(t *testing.T) {
	handler := newNotesTestHandler(t, nil)

	seed := []string{
		`{"content":"使用 SQLite FTS5 实现灵匣全文检索","tags":["sqlite","fts5"]}`,
		`{"content":"普通收件箱想法","tags":["daily"]}`,
	}
	var firstID string
	for i, body := range seed {
		req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("seed POST %d status = %d; body=%s", i, rec.Code, rec.Body.String())
		}
		if i == 0 {
			var n store.Note
			_ = json.Unmarshal(rec.Body.Bytes(), &n)
			firstID = n.ID
		}
	}

	// 空查询返回空数组
	emptyReq := httptest.NewRequest(http.MethodGet, "/notes/search?q=", nil)
	emptyRec := httptest.NewRecorder()
	handler.ServeHTTP(emptyRec, emptyReq)
	if emptyRec.Code != http.StatusOK || strings.TrimSpace(emptyRec.Body.String()) != `{"items":[]}` {
		t.Fatalf("empty search = (%d, %s), want 200 {\"items\":[]}", emptyRec.Code, emptyRec.Body.String())
	}

	// 正常中文检索 + tag 过滤
	hitReq := httptest.NewRequest(http.MethodGet, "/notes/search?q=%E7%81%B5%E5%8C%A3&tag=fts5&status=INBOX", nil)
	hitRec := httptest.NewRecorder()
	handler.ServeHTTP(hitRec, hitReq)
	if hitRec.Code != http.StatusOK {
		t.Fatalf("search status = %d; body=%s", hitRec.Code, hitRec.Body.String())
	}
	var resp httpapi.NotesListResponse
	if err := json.Unmarshal(hitRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal search resp: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != firstID {
		t.Fatalf("search items = %+v, want [%s]", resp.Items, firstID)
	}

	// 特殊字符不报 500
	specialReq := httptest.NewRequest(http.MethodGet, "/notes/search?q=foo-bar*%28test%29", nil)
	specialRec := httptest.NewRecorder()
	handler.ServeHTTP(specialRec, specialReq)
	if specialRec.Code != http.StatusOK {
		t.Fatalf("special char search status = %d; body=%s", specialRec.Code, specialRec.Body.String())
	}

	// 超长查询返回 400 INVALID_ARGUMENT
	tooLong := strings.Repeat("a", 513)
	longReq := httptest.NewRequest(http.MethodGet, "/notes/search?q="+tooLong, nil)
	longRec := httptest.NewRecorder()
	handler.ServeHTTP(longRec, longReq)
	if longRec.Code != http.StatusBadRequest {
		t.Fatalf("long query status = %d, want 400; body=%s", longRec.Code, longRec.Body.String())
	}
	if errEnv := decodeErrorResponse(t, longRec); errEnv.Code != httpapi.ErrCodeInvalidArgument {
		t.Fatalf("error code = %q, want %q", errEnv.Code, httpapi.ErrCodeInvalidArgument)
	}
}

func TestContractSearchAndUpdateFixtureGuard(t *testing.T) {
	openapiBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "openapi.yaml"))
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	openapi := string(openapiBytes)
	for _, snippet := range []string{"/notes/search:", "/notes/{id}:", "UpdateNoteRequest:"} {
		if !strings.Contains(openapi, snippet) {
			t.Fatalf("openapi.yaml missing %q", snippet)
		}
	}

	updateReqBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "fixtures", "note_update_request.json"))
	if err != nil {
		t.Fatalf("read note_update_request.json: %v", err)
	}
	searchFixtureBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "contracts", "fixtures", "notes_search_ok.json"))
	if err != nil {
		t.Fatalf("read notes_search_ok.json: %v", err)
	}
	var searchFixtureMap map[string]any
	if err := json.Unmarshal(searchFixtureBytes, &searchFixtureMap); err != nil {
		t.Fatalf("unmarshal notes_search_ok.json: %v", err)
	}
	fixtureItems := searchFixtureMap["items"].([]any)
	fixtureItemMap := fixtureItems[0].(map[string]any)

	handler := newNotesTestHandler(t, nil)
	postReq := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"content":"使用 SQLite FTS5 实现灵匣全文检索"}`))
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)
	var created store.Note
	_ = json.Unmarshal(postRec.Body.Bytes(), &created)

	patchReq := httptest.NewRequest(http.MethodPatch, "/notes/"+created.ID, bytes.NewReader(updateReqBytes))
	patchRec := httptest.NewRecorder()
	handler.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH /notes/%s status = %d; body=%s", created.ID, patchRec.Code, patchRec.Body.String())
	}
	var patchMap map[string]any
	_ = json.Unmarshal(patchRec.Body.Bytes(), &patchMap)
	if !reflect.DeepEqual(sortedKeys(patchMap), sortedKeys(fixtureItemMap)) {
		t.Fatalf("PATCH keys %v != fixture item keys %v", sortedKeys(patchMap), sortedKeys(fixtureItemMap))
	}

	searchReq := httptest.NewRequest(http.MethodGet, "/notes/search?q=FTS5", nil)
	searchRec := httptest.NewRecorder()
	handler.ServeHTTP(searchRec, searchReq)
	if searchRec.Code != http.StatusOK {
		t.Fatalf("GET /notes/search status = %d; body=%s", searchRec.Code, searchRec.Body.String())
	}
	var searchMap map[string]any
	_ = json.Unmarshal(searchRec.Body.Bytes(), &searchMap)
	respItems := searchMap["items"].([]any)
	if len(respItems) != 1 {
		t.Fatalf("expected 1 search hit, got %v", searchMap["items"])
	}
	respItemMap := respItems[0].(map[string]any)
	if !reflect.DeepEqual(sortedKeys(respItemMap), sortedKeys(fixtureItemMap)) {
		t.Fatalf("GET /notes/search item keys %v != fixture item keys %v", sortedKeys(respItemMap), sortedKeys(fixtureItemMap))
	}
}

func TestListAndSearchNotesCombinedQueryParams(t *testing.T) {
	handler := newNotesTestHandler(t, nil)

	post := func(body string) store.Note {
		req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("seed POST status = %d; body=%s", rec.Code, rec.Body.String())
		}
		var n store.Note
		_ = json.Unmarshal(rec.Body.Bytes(), &n)
		return n
	}

	n1 := post(`{"content":"SQLite 置顶收件箱","tags":["sqlite"]}`)
	_ = post(`{"content":"SQLite 未置顶收件箱","tags":["sqlite"]}`)

	patchReq := httptest.NewRequest(http.MethodPatch, "/notes/"+n1.ID, strings.NewReader(`{"pinned":true}`))
	patchRec := httptest.NewRecorder()
	handler.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH pin status = %d; body=%s", patchRec.Code, patchRec.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/notes?status=INBOX&pinned=true&tag=sqlite", nil)
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("combined GET /notes status = %d; body=%s", listRec.Code, listRec.Body.String())
	}
	var listResp httpapi.NotesListResponse
	_ = json.Unmarshal(listRec.Body.Bytes(), &listResp)
	if len(listResp.Items) != 1 || listResp.Items[0].ID != n1.ID {
		t.Fatalf("combined GET /notes = %+v, want [%s]", listResp.Items, n1.ID)
	}

	searchReq := httptest.NewRequest(http.MethodGet, "/notes/search?q=SQLite&pinned=true", nil)
	searchRec := httptest.NewRecorder()
	handler.ServeHTTP(searchRec, searchReq)
	if searchRec.Code != http.StatusOK {
		t.Fatalf("combined GET /notes/search status = %d; body=%s", searchRec.Code, searchRec.Body.String())
	}
	var searchResp httpapi.NotesListResponse
	_ = json.Unmarshal(searchRec.Body.Bytes(), &searchResp)
	if len(searchResp.Items) != 1 || searchResp.Items[0].ID != n1.ID {
		t.Fatalf("combined GET /notes/search = %+v, want [%s]", searchResp.Items, n1.ID)
	}

	badReq := httptest.NewRequest(http.MethodGet, "/notes?pinned=maybe", nil)
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid pinned status = %d, want 400; body=%s", badRec.Code, badRec.Body.String())
	}
	if errEnv := decodeErrorResponse(t, badRec); errEnv.Code != httpapi.ErrCodeInvalidArgument {
		t.Fatalf("error code = %q, want %q", errEnv.Code, httpapi.ErrCodeInvalidArgument)
	}
}
