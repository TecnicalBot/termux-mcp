package exec

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunSuccess(t *testing.T) {
	res, err := Run(context.Background(), "sh", []string{"-c", "echo hi"}, Config{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("exit = %d", res.ExitCode)
	}
	if strings.TrimSpace(res.Stdout) != "hi" {
		t.Fatalf("stdout = %q", res.Stdout)
	}
}

func TestRunExitCode(t *testing.T) {
	res, err := Run(context.Background(), "sh", []string{"-c", "exit 3"}, Config{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.ExitCode != 3 {
		t.Fatalf("exit = %d, want 3", res.ExitCode)
	}
}

func TestRunTimeout(t *testing.T) {
	res, err := Run(context.Background(), "sh", []string{"-c", "sleep 5"}, Config{Timeout: 100 * time.Millisecond})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !res.TimedOut {
		t.Fatal("TimedOut flag not set")
	}
}

func TestRunOutputCap(t *testing.T) {
	res, err := Run(context.Background(), "sh", []string{"-c", "seq 1 100000"}, Config{Timeout: 10 * time.Second, MaxOutput: 100})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.Stdout) != 100+len(TruncatedMarker) {
		t.Fatalf("stdout len = %d, want %d", len(res.Stdout), 100+len(TruncatedMarker))
	}
	if !strings.Contains(res.Stdout, TruncatedMarker) {
		t.Fatal("missing truncation marker")
	}
}

func TestRunNotFound(t *testing.T) {
	_, err := Run(context.Background(), "definitely-not-a-command-xyz", nil, Config{Timeout: time.Second})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestRunJSONValid(t *testing.T) {
	raw, res, err := RunJSON(context.Background(), "sh", []string{"-c", `echo '{"a":1}'`},
		Config{Timeout: 5 * time.Second}, false)
	if err != nil {
		t.Fatalf("runjson: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("exit = %d", res.ExitCode)
	}
	if string(raw) != `{"a":1}` {
		t.Fatalf("raw = %s", raw)
	}
}

func TestRunJSONInvalid(t *testing.T) {
	_, _, err := RunJSON(context.Background(), "sh", []string{"-c", "echo not-json"},
		Config{Timeout: 5 * time.Second}, false)
	if err == nil {
		t.Fatal("expected invalid JSON error")
	}
}

func TestRunJSONEmpty(t *testing.T) {
	_, _, err := RunJSON(context.Background(), "sh", []string{"-c", "true"},
		Config{Timeout: 5 * time.Second}, false)
	if err == nil {
		t.Fatal("expected empty output error")
	}
}

// A timed-out call must not be retried: the second attempt would push the
// total call duration past the client's deadline.
func TestRunJSONDoesNotRetryAfterTimeout(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "attempts")
	script := fmt.Sprintf("echo x >> %q; sleep 5", marker)
	_, _, err := RunJSON(context.Background(), "sh", []string{"-c", script},
		Config{Timeout: 100 * time.Millisecond}, true)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	data, readErr := os.ReadFile(marker)
	if readErr != nil {
		t.Fatalf("read marker: %v", readErr)
	}
	if got := strings.Count(string(data), "x"); got != 1 {
		t.Fatalf("attempts = %d, want 1 (timeout must not be retried)", got)
	}
}

// Killing the shell on timeout must also kill its children; an orphaned
// termux-api child otherwise keeps running after the tool call returned.
func TestRunTimeoutKillsChildProcesses(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "child-alive")
	script := fmt.Sprintf("(sleep 1; echo alive > %q) & sleep 5", marker)
	_, err := Run(context.Background(), "sh", []string{"-c", script},
		Config{Timeout: 100 * time.Millisecond})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	time.Sleep(1500 * time.Millisecond)
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("child survived timeout and wrote marker")
	}
}
