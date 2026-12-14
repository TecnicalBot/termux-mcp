package files

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"termux-mcp/internal/config"
	"termux-mcp/internal/tools/kit"
)

// fakeCommandArgs puts a tiny recording script named name first on PATH and
// returns the file it writes its arguments to. Only the external binary is
// replaced; the handler and its path resolution stay real.
func fakeCommandArgs(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	shell := "/bin/sh"
	if p := os.Getenv("PREFIX"); p != "" {
		shell = filepath.Join(p, "bin", "sh")
	}
	script := "#!" + shell + "\nprintf '%s\\n' \"$@\" > \"$ARGS_FILE\"\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatalf("write fake %s: %v", name, err)
	}
	argsFile := filepath.Join(dir, "args")
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("ARGS_FILE", argsFile)
	return argsFile
}

func recordedArgs(t *testing.T, argsFile string) []string {
	t.Helper()
	b, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("read recorded args: %v", err)
	}
	s := strings.TrimSuffix(string(b), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// TestDownloadFilePassesPathWithP guards the bug where the output path was
// passed as -o; termux-download only accepts -p and rejected the call.
func TestDownloadFilePassesPathWithP(t *testing.T) {
	root := t.TempDir()
	argsFile := fakeCommandArgs(t, "termux-download")
	out := filepath.Join(root, "file.bin")

	k := &kit.Kit{Cfg: &config.Config{Tools: config.ToolsConfig{FileRoots: []string{root}}}}
	res, err := downloadFile(k)(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "download_file",
			Arguments: map[string]any{
				"url":         "https://example.com/file.bin",
				"output":      out,
				"title":       "Title",
				"description": "Desc",
			},
		},
	})
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected tool error: %+v", res.Content)
	}

	// Resolve symlinks independently so this expectation does not depend on
	// the implementation under test; on most hosts out is already resolved.
	wantPath := out
	if resolved, err := filepath.EvalSymlinks(out); err == nil {
		wantPath = resolved
	}
	want := []string{"-p", wantPath, "-t", "Title", "-d", "Desc", "https://example.com/file.bin"}
	if got := recordedArgs(t, argsFile); !reflect.DeepEqual(got, want) {
		t.Errorf("termux-download args = %q, want %q", got, want)
	}
}
