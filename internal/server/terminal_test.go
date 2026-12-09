package server

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"termux-mcp/internal/tasks"
)

// TestTerminalStreamRejectsTraversalTaskID guards the HTTP boundary where a
// query-supplied task ID was joined into a log path; a traversal ID must be
// rejected with 400 instead of being streamed back to the caller.
func TestTerminalStreamRejectsTraversalTaskID(t *testing.T) {
	base := t.TempDir()
	taskDir := filepath.Join(base, "tasks")
	outside := filepath.Join(base, "outside")
	if err := os.Mkdir(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	meta, err := json.Marshal(map[string]any{
		"id": "outside", "state": tasks.StateFinished, "command": "secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "meta.json"), meta, 0o600); err != nil {
		t.Fatal(err)
	}
	secret := []byte("SECRET-OUTPUT")
	if err := os.WriteFile(filepath.Join(outside, "stdout.log"), secret, 0o600); err != nil {
		t.Fatal(err)
	}

	mgr := tasks.New(taskDir, 4, 1<<20)
	h := TerminalStreamHandler(mgr, taskDir)
	r := httptest.NewRequest(http.MethodGet, "/terminal/stream?task_id=../outside", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d (body: %s)", w.Code, http.StatusBadRequest, w.Body.String())
	}
	encoded := base64.StdEncoding.EncodeToString(secret)
	if strings.Contains(w.Body.String(), encoded) {
		t.Errorf("response leaked the outside task's log: %s", w.Body.String())
	}
}
