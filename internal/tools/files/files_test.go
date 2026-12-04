package files

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"termux-mcp/internal/config"
	"termux-mcp/internal/tools/kit"
)

// TestReadFileReportsFullSizeWhenTruncated guards the bug where read_file
// returned the truncated content length in "size" instead of the real file
// size, making clients believe the file was smaller than it is.
func TestReadFileReportsFullSizeWhenTruncated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	full := strings.Repeat("a", 200)
	if err := os.WriteFile(path, []byte(full), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	k := &kit.Kit{Cfg: &config.Config{Tools: config.ToolsConfig{FileRoots: []string{dir}}}}
	res, err := readFile(k)(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "read_file",
			Arguments: map[string]any{"path": path, "max_chars": float64(100)},
		},
	})
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected tool error: %+v", res.Content)
	}
	if len(res.Content) == 0 {
		t.Fatal("empty content")
	}
	text, ok := res.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("content is %T, want mcp.TextContent", res.Content[0])
	}

	var out struct {
		Path      string `json:"path"`
		Size      int64  `json:"size"`
		Truncated bool   `json:"truncated"`
		Content   string `json:"content"`
	}
	if err := json.Unmarshal([]byte(text.Text), &out); err != nil {
		t.Fatalf("decode result %q: %v", text.Text, err)
	}
	if out.Size != int64(len(full)) {
		t.Errorf("size = %d, want full size %d", out.Size, len(full))
	}
	if !out.Truncated {
		t.Error("truncated = false, want true")
	}
	if len(out.Content) != 100 {
		t.Errorf("content length = %d, want 100", len(out.Content))
	}
}
