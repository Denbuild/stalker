package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func call(t *testing.T, s *Server, method, path, token, body string, status int) map[string]any {
	t.Helper()
	r := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s: %d %s, want %d", path, w.Code, w.Body.String(), status)
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func TestGuestPersistsAndIsPrivate(t *testing.T) {
	dir := t.TempDir()
	s := &Server{dir: dir, now: time.Now, unit: time.Second}
	g := call(t, s, "POST", "guests", "", "", 201)
	token := g["token"].(string)
	s = &Server{dir: dir, now: time.Now, unit: time.Second}
	p := call(t, s, "GET", "base", token, "", 200)
	if p["health"] != float64(100) {
		t.Fatal(p)
	}
	call(t, s, "GET", "base", "not-a-token", "", 401)
}
