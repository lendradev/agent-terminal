package term

import "testing"

func TestEncodeKeys(t *testing.T) {
	cases := []struct {
		spec string
		want string
	}{
		{"a", "a"},
		{"A", "A"},
		{"enter", "\r"},
		{"tab", "\t"},
		{"escape", "\x1b"},
		{"space", " "},
		{"backspace", "\x7f"},
		{"up", "\x1b[A"},
		{"down", "\x1b[B"},
		{"right", "\x1b[C"},
		{"left", "\x1b[D"},
		{"delete", "\x1b[3~"},
		{"ctrl+c", "\x03"},
		{"ctrl+d", "\x04"},
		{"ctrl+a", "\x01"},
		{"alt+x", "\x1bx"},
		{"shift+a", "A"},
	}
	for _, c := range cases {
		got, err := EncodeKeys([]string{c.spec})
		if err != nil {
			t.Errorf("EncodeKeys(%q) returned error: %v", c.spec, err)
			continue
		}
		if got != c.want {
			t.Errorf("EncodeKeys(%q) = %q, want %q", c.spec, got, c.want)
		}
	}
}

func TestEncodeKeysSequence(t *testing.T) {
	got, err := EncodeKeys([]string{"ctrl+c", "enter"})
	if err != nil {
		t.Fatalf("EncodeKeys returned error: %v", err)
	}
	if got != "\x03\r" {
		t.Errorf("EncodeKeys sequence = %q, want %q", got, "\x03\r")
	}
}

func TestEncodeKeysErrors(t *testing.T) {
	for _, spec := range []string{"", "ctrl+", "nonsense", "ctrl+enter"} {
		if _, err := EncodeKeys([]string{spec}); err == nil {
			t.Errorf("EncodeKeys(%q) should have failed", spec)
		}
	}
}

func TestMouseTrackerNeedsTracking(t *testing.T) {
	m := newMouseTracker()
	if _, ok := m.click(1, 1, 0); ok {
		t.Error("click should fail when the program did not enable mouse reporting")
	}
}

func TestMouseTrackerSGR(t *testing.T) {
	m := newMouseTracker()
	m.observe([]byte("\x1b[?1000h\x1b[?1006h"))
	seq, ok := m.click(3, 5, 0)
	if !ok {
		t.Fatal("click should succeed once mouse reporting is on")
	}
	want := "\x1b[<0;6;4M\x1b[<3;6;4m"
	if seq != want {
		t.Errorf("click sequence = %q, want %q", seq, want)
	}
}

func TestMouseTrackerDisable(t *testing.T) {
	m := newMouseTracker()
	m.observe([]byte("\x1b[?1000h"))
	m.observe([]byte("\x1b[?1000l"))
	if _, ok := m.click(1, 1, 0); ok {
		t.Error("click should fail after mouse reporting is turned off")
	}
}
