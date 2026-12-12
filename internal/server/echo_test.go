package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ad-manager/internal/ad"
	"ad-manager/internal/store"
)

// TestBackupDownloadAgentFails: an agent that drops the connection before the first byte of the archive makes the
// download a 5xx, never an empty 200 the browser saves as the backup; an empty file and a whole archive pass.
func TestBackupDownloadAgentFails(t *testing.T) {
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="b.tar.zst"`)
		w.Header().Set("X-Backup-SHA256", "abc")
		switch r.URL.Path {
		case "/api/backups/20261212T000000Z-dc-0000000b/download":
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			conn, _, _ := http.NewResponseController(w).Hijack()
			conn.Close()
		case "/api/backups/20261212T000000Z-dc-0000000c/download": // empty by its own framing
			w.Header().Set("Content-Length", "0")
		default:
			fmt.Fprint(w, "archive")
		}
	}))
	defer agent.Close()
	s, h := newTestStore(t)
	a := &store.Agent{Name: "fs1", URL: agent.URL, Token: "t"}
	if err := s.store.SaveAgent(a); err != nil {
		t.Fatal(err)
	}
	s.dial = func(_ *ad.Config, _, pass string) (directory, error) {
		if pass != goodPassword {
			return nil, ad.ErrBadLogin
		}
		return &fakeDir{admin: true}, nil
	}
	c := login(t, h)
	get := func(id string) *httptest.ResponseRecorder {
		return do(h, http.MethodGet, fmt.Sprintf("/api/agents/%d/backups/%s/download", a.ID, id), "", c)
	}
	if rec := get("20261212T000000Z-dc-0000000b"); rec.Code < 500 || rec.Header().Get("Content-Disposition") != "" {
		t.Fatalf("broken download: %d %v", rec.Code, rec.Header())
	}
	if rec := get("20261212T000000Z-dc-0000000c"); rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("empty download: %d %q", rec.Code, rec.Body)
	}
	rec := get("20261212T000000Z-dc-0000000a")
	if rec.Code != http.StatusOK || rec.Body.String() != "archive" || rec.Header().Get("X-Backup-SHA256") != "abc" {
		t.Fatalf("whole download: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
}

// TestLoginMediaTypeCase: the JSON media type is case-insensitive (Echo v5.5.0's binder).
func TestLoginMediaTypeCase(t *testing.T) {
	_, h := newTest(t, true)
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"user":"admin","password":"`+goodPassword+`"}`))
	req.Header.Set("Content-Type", "Application/JSON")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login with Application/JSON: %d %s", rec.Code, rec.Body)
	}
}
