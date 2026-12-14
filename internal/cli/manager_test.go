package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lendradev/agent-terminal/internal/render"
	"github.com/lendradev/agent-terminal/internal/term"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	font, err := render.LoadFont("", 14)
	if err != nil {
		t.Skipf("no monospace font on this machine: %v", err)
	}
	t.Cleanup(func() { font.Close() })
	return NewManager(font, Options{Cols: 40, Rows: 8, Size: 14})
}

func TestManagerCreatesIsolatedSessions(t *testing.T) {
	m := testManager(t)
	defer m.CloseAll()
	first, err := m.Create(SessionSpec{Command: "cat"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	second, err := m.Create(SessionSpec{Command: "sh", Args: []string{"-c", "cat"}})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if first == second {
		t.Fatalf("both sessions got the same id %q", first)
	}
	ids := m.List()
	if len(ids) != 2 || ids[0] != first || ids[1] != second {
		t.Errorf("List = %v, want [%s %s]", ids, first, second)
	}
}

func TestManagerSessionsAreIndependent(t *testing.T) {
	m := testManager(t)
	defer m.CloseAll()
	first, err := m.Create(SessionSpec{Command: "cat"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	second, err := m.Create(SessionSpec{Command: "cat"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	a, _ := m.Get(first)
	b, _ := m.Get(second)
	if err := a.Type("alpha"); err != nil {
		t.Fatalf("Type returned error: %v", err)
	}
	if err := b.Type("beta"); err != nil {
		t.Fatalf("Type returned error: %v", err)
	}
	a.WaitIdle(100*time.Millisecond, 3*time.Second)
	b.WaitIdle(100*time.Millisecond, 3*time.Second)
	if got := a.Snapshot().Text; got[:5] != "alpha" {
		t.Errorf("first session text = %q, want it to start with %q", got, "alpha")
	}
	if got := b.Snapshot().Text; got[:4] != "beta" {
		t.Errorf("second session text = %q, want it to start with %q", got, "beta")
	}
}

func TestManagerCloseRemovesSession(t *testing.T) {
	m := testManager(t)
	defer m.CloseAll()
	id, err := m.Create(SessionSpec{Command: "cat"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if err := m.Close(id); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if _, err := m.Get(id); err == nil {
		t.Error("Get should fail for a closed session")
	}
	if err := m.Close(id); err == nil {
		t.Error("closing twice should report an error")
	}
}

func TestManagerGetUnknownSession(t *testing.T) {
	m := testManager(t)
	defer m.CloseAll()
	if _, err := m.Get("nope"); err == nil {
		t.Error("Get should fail for an unknown session")
	}
}

func TestWaitIdleReturnsWhenProgramExits(t *testing.T) {
	session, err := term.New(term.Config{Command: "true", Cols: 20, Rows: 5})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer session.Close()
	start := time.Now()
	if err := session.WaitIdle(5*time.Second, 10*time.Second); err != nil {
		t.Fatalf("WaitIdle returned error: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("WaitIdle took %v, want it to return as soon as the program exits", elapsed)
	}
}

func TestWaitIdleReturnsWhenProgramIsSilent(t *testing.T) {
	session, err := term.New(term.Config{Command: "sleep", Args: []string{"1"}, Cols: 20, Rows: 5})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer session.Close()
	start := time.Now()
	if err := session.WaitIdle(5*time.Second, 10*time.Second); err != nil {
		t.Fatalf("WaitIdle returned error: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Errorf("WaitIdle took %v, want it to stop when the program exits", elapsed)
	}
}

func TestWriteFileCreatesParentDirs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "deep", "nested", "file.txt")
	if err := writeFile(path, []byte("data")); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(data) != "data" {
		t.Errorf("file content = %q, want %q", data, "data")
	}
}
