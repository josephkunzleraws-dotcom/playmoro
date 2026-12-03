package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"overlap/internal/store"
)

func TestSoloRun(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "overlap.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	handler := New(st, nil).Handler()

	created := post(t, handler, "/api/runs", `{"name":"Lexi"}`, http.StatusCreated)
	code := created["code"].(string)
	prompts := created["prompts"].([]any)
	if len(prompts) != 7 {
		t.Fatalf("prompts: %d", len(prompts))
	}
	if _, ok := prompts[0].(map[string]any)["answers"]; ok {
		t.Fatal("answer key leaked to the client")
	}

	finished := created
	for i := 0; i < 7; i++ {
		body := `{"answer":""}`
		if i == 0 {
			body = `{"answer":"not a real overlap"}`
		}
		finished = post(t, handler, "/api/runs/"+code+"/answers", body, http.StatusOK)
	}
	if finished["done"] != true {
		t.Fatal("run should be finished")
	}
	answers := finished["answers"].([]any)
	first := answers[0].(map[string]any)
	if first["recognized"] != false || first["points"].(float64) != 0 {
		t.Fatalf("first answer: %+v", first)
	}
	if examples, ok := first["examples"].([]any); !ok || len(examples) == 0 {
		t.Fatalf("miss should include examples: %+v", first)
	}

	renamed := post(t, handler, "/api/runs/"+code+"/name", `{"name":"Ada"}`, http.StatusOK)
	if renamed["name"] != "Ada" {
		t.Fatalf("rename: %+v", renamed["name"])
	}

	today := get(t, handler, "/api/today")
	board := today["board"].([]any)
	if len(board) != 1 || board[0].(map[string]any)["name"] != "Ada" {
		t.Fatalf("board: %+v", today)
	}

	again := post(t, handler, "/api/runs/"+code+"/answers", `{"answer":"Mustang"}`, http.StatusConflict)
	if again["error"] == "" {
		t.Fatal("expected a conflict")
	}
}

func post(t *testing.T, handler http.Handler, path, body string, status int) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != status {
		t.Fatalf("%s: status %d body %s", path, rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func get(t *testing.T, handler http.Handler, path string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d", path, rec.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
