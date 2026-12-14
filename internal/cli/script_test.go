package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunOnceWritesOutputs(t *testing.T) {
	dir := t.TempDir()
	opts := Options{Cols: 40, Rows: 8, Size: 16, Out: filepath.Join(dir, "shot.png"),
		Text: filepath.Join(dir, "shot.txt"), JSON: filepath.Join(dir, "shot.json"), Wait: "300ms"}
	if err := RunOnce("printf", []string{"hello"}, opts); err != nil {
		t.Fatalf("RunOnce returned error: %v", err)
	}
	for _, path := range []string{opts.Out, opts.Text, opts.JSON} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("missing output %s: %v", filepath.Base(path), err)
		}
	}
	data, err := os.ReadFile(opts.JSON)
	if err != nil {
		t.Fatalf("read json: %v", err)
	}
	var grid map[string]any
	if err := json.Unmarshal(data, &grid); err != nil {
		t.Fatalf("parse json: %v", err)
	}
	text, _ := grid["text"].(string)
	if !strings.HasPrefix(text, "hello") {
		t.Errorf("json text = %q, want it to start with %q", text, "hello")
	}
}

func TestRunScriptSteps(t *testing.T) {
	dir := t.TempDir()
	script := map[string]any{
		"command": "sh",
		"args":    []string{"-c", "cat"},
		"steps": []map[string]any{
			{"action": "wait", "idle": "200ms"},
			{"action": "type", "text": "ping"},
			{"action": "key", "keys": "enter"},
			{"action": "wait", "idle": "200ms"},
			{"action": "text"},
			{"action": "snapshot", "out": filepath.Join(dir, "script.png")},
		},
	}
	data, err := json.Marshal(script)
	if err != nil {
		t.Fatalf("marshal script: %v", err)
	}
	path := filepath.Join(dir, "script.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	opts := Options{Cols: 30, Rows: 6, Size: 16, Quiet: true}
	if err := RunScript(path, opts); err != nil {
		t.Fatalf("RunScript returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "script.png")); err != nil {
		t.Errorf("script did not write a snapshot: %v", err)
	}
}

func TestRunScriptUnknownAction(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`{"command":"sh","steps":[{"action":"fly"}]}`)
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	if err := RunScript(path, Options{Cols: 20, Rows: 5, Size: 16, Quiet: true}); err == nil {
		t.Error("RunScript should reject an unknown action")
	}
}

func TestParseDurationFallback(t *testing.T) {
	if d := parseDuration("", "250ms"); d.Milliseconds() != 250 {
		t.Errorf("parseDuration default = %v, want 250ms", d)
	}
	if d := parseDuration("nonsense", "250ms"); d.Milliseconds() != 250 {
		t.Errorf("parseDuration invalid = %v, want 250ms", d)
	}
}

func TestSplitKeys(t *testing.T) {
	got := splitKeys("ctrl+c enter")
	if len(got) != 2 || got[0] != "ctrl+c" || got[1] != "enter" {
		t.Errorf("splitKeys = %v, want [ctrl+c enter]", got)
	}
}
