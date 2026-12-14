package media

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

// fakeMediaCommandArgs puts a tiny recording script named name first on PATH
// and returns the file it writes its arguments to. Only the external termux-api
// binary is replaced; the handler and its argument building stay real.
func fakeMediaCommandArgs(t *testing.T, name string) string {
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

func recordedMediaArgs(t *testing.T, argsFile string) []string {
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

func testKit() *kit.Kit {
	return &kit.Kit{Cfg: &config.Config{Exec: config.ExecConfig{
		DefaultTimeoutSeconds: 30,
		MaxOutputBytes:        1 << 20,
	}}}
}

func callTool(t *testing.T, h func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := h(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Name: name, Arguments: args},
	})
	if err != nil {
		t.Fatalf("%s handler error: %v", name, err)
	}
	if res.IsError {
		t.Fatalf("%s unexpected tool error: %+v", name, res.Content)
	}
	return res
}

// TestSpeechToTextPassesNoOptions guards the bug where lang/duration were
// forwarded as -l/-d although termux-speech-to-text accepts no options and
// rejects any extra arguments.
func TestSpeechToTextPassesNoOptions(t *testing.T) {
	argsFile := fakeMediaCommandArgs(t, "termux-speech-to-text")
	callTool(t, speechToText(testKit()), "speech_to_text", map[string]any{
		"lang": "th-TH", "duration": float64(5),
	})
	if got := recordedMediaArgs(t, argsFile); len(got) != 0 {
		t.Errorf("termux-speech-to-text args = %q, want none", got)
	}
}

// TestSpeechToTextDoesNotAdvertiseUnsupportedOptions guards the API contract:
// the tool must not offer lang/duration, since the binary cannot accept them.
func TestSpeechToTextDoesNotAdvertiseUnsupportedOptions(t *testing.T) {
	for _, tool := range All(testKit()) {
		if tool.Def.Name != "speech_to_text" {
			continue
		}
		for _, key := range []string{"lang", "duration"} {
			if _, ok := tool.Def.InputSchema.Properties[key]; ok {
				t.Errorf("speech_to_text still advertises unsupported option %q", key)
			}
		}
		return
	}
	t.Fatal("speech_to_text tool not found")
}

// TestMediaPlayerRejectsUnsupportedAction guards the bug where previous/next
// were advertised and forwarded even though termux-media-player only supports
// info, play, pause and stop.
func TestMediaPlayerRejectsUnsupportedAction(t *testing.T) {
	argsFile := fakeMediaCommandArgs(t, "termux-media-player")
	res, err := mediaPlayer(testKit())(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "media_player_control",
			Arguments: map[string]any{"action": "next"},
		},
	})
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if !res.IsError {
		t.Fatal("want a tool error for action=next, got success")
	}
	if _, err := os.Stat(argsFile); !os.IsNotExist(err) {
		t.Errorf("termux-media-player must not be called for an unsupported action (stat err: %v)", err)
	}
}

// TestMediaPlayerDoesNotAdvertiseUnsupportedActions guards the schema contract:
// previous/next must not be offered because the binary rejects them.
func TestMediaPlayerDoesNotAdvertiseUnsupportedActions(t *testing.T) {
	for _, tool := range All(testKit()) {
		if tool.Def.Name != "media_player_control" {
			continue
		}
		prop, ok := tool.Def.InputSchema.Properties["action"].(map[string]any)
		if !ok {
			t.Fatalf("action property = %T, want map", tool.Def.InputSchema.Properties["action"])
		}
		enum, ok := prop["enum"].([]string)
		if !ok {
			t.Fatalf("action enum = %T, want []string", prop["enum"])
		}
		for _, bad := range []string{"previous", "next"} {
			for _, v := range enum {
				if v == bad {
					t.Errorf("media_player_control still advertises %q", bad)
				}
			}
		}
		return
	}
	t.Fatal("media_player_control tool not found")
}

// TestTextToSpeechUsesShortRateAndPitchFlags guards the bug where --rate and
// --pitch were passed although termux-tts-speak only accepts -r and -p.
func TestTextToSpeechUsesShortRateAndPitchFlags(t *testing.T) {
	argsFile := fakeMediaCommandArgs(t, "termux-tts-speak")
	callTool(t, textToSpeech(testKit()), "text_to_speech", map[string]any{
		"text": "hello", "rate": 1.5, "pitch": 0.8,
	})
	want := []string{"-r", "1.5", "-p", "0.8", "hello"}
	if got := recordedMediaArgs(t, argsFile); !reflect.DeepEqual(got, want) {
		t.Errorf("termux-tts-speak args = %q, want %q", got, want)
	}
}
