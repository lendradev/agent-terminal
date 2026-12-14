package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lendradev/agent-terminal/internal/render"
	"github.com/lendradev/agent-terminal/internal/term"
)

// Options are the settings shared by every subcommand.
type Options struct {
	Cols   int
	Rows   int
	Font   string
	Size   int
	Out    string
	JSON   string
	Text   string
	Wait   string
	Quiet  bool
	Dir    string
	Env    []string
	Addr   string
}

// Step is one action in a script.
type Step struct {
	Action string `json:"action"`
	Text   string `json:"text,omitempty"`
	Keys   string `json:"keys,omitempty"`
	Row    int    `json:"row,omitempty"`
	Col    int    `json:"col,omitempty"`
	Button int    `json:"button,omitempty"`
	Cols   int    `json:"cols,omitempty"`
	Rows   int    `json:"rows,omitempty"`
	Out    string `json:"out,omitempty"`
	Idle   string `json:"idle,omitempty"`
}

// Script is a list of steps to run against one program.
type Script struct {
	Command string `json:"command"`
	Args    []string `json:"args,omitempty"`
	Dir     string `json:"dir,omitempty"`
	Env     []string `json:"env,omitempty"`
	Steps   []Step `json:"steps"`
}

// RunScript executes a script and writes the snapshots it asks for.
func RunScript(path string, opts Options) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read script: %w", err)
	}
	var script Script
	if err := json.Unmarshal(data, &script); err != nil {
		return fmt.Errorf("parse script: %w", err)
	}
	font, err := render.LoadFont(opts.Font, opts.Size)
	if err != nil {
		return err
	}
	defer font.Close()
	session, err := term.New(term.Config{
		Command: script.Command,
		Args:    script.Args,
		Cols:    opts.Cols,
		Rows:    opts.Rows,
		Dir:    firstNonEmpty(script.Dir, opts.Dir),
		Env:    append(opts.Env, script.Env...),
	})
	if err != nil {
		return err
	}
	defer session.Close()
	for i, step := range script.Steps {
		if err := applyStep(session, step, font, opts); err != nil {
			return fmt.Errorf("step %d (%s): %w", i+1, step.Action, err)
		}
	}
	return nil
}

func applyStep(session *term.Session, step Step, font *render.Font, opts Options) error {
	switch strings.ToLower(step.Action) {
	case "wait":
		idle := parseDuration(step.Idle, "300ms")
		session.WaitIdle(idle, parseDuration("10s", "10s"))
		return nil
	case "type":
		return session.Type(step.Text)
	case "key", "press":
		return session.Press(strings.Fields(step.Keys)...)
	case "click":
		return session.Click(step.Row, step.Col, step.Button)
	case "resize":
		cols, rows := step.Cols, step.Rows
		if cols <= 0 {
			cols = opts.Cols
		}
		if rows <= 0 {
			rows = opts.Rows
		}
		return session.Resize(cols, rows)
	case "snapshot", "shot":
		out := firstNonEmpty(step.Out, opts.Out)
		if out == "" {
			out = "shot.png"
		}
		if err := writeSnapshot(session, font, out, opts); err != nil {
			return err
		}
		return nil
	case "text":
		grid := session.Snapshot()
		fmt.Print(grid.Text)
		return nil
	default:
		return fmt.Errorf("unknown action %q", step.Action)
	}
}

func parseDuration(raw, fallback string) time.Duration {
	if raw == "" {
		raw = fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		d, _ = time.ParseDuration(fallback)
	}
	return d
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func parseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}
