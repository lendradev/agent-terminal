package term

import (
	"strings"
	"testing"
	"time"
)

func TestSessionCapturesOutput(t *testing.T) {
	s, err := New(Config{Command: "printf", Args: []string{"hello world"}, Cols: 40, Rows: 6})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()
	s.WaitIdle(100*time.Millisecond, 5*time.Second)
	grid := s.Snapshot()
	if !strings.Contains(grid.Text, "hello world") {
		t.Errorf("snapshot text = %q, want it to contain %q", grid.Text, "hello world")
	}
	if grid.Rows != 6 || grid.Cols != 40 {
		t.Errorf("snapshot size = %dx%d, want 40x6", grid.Cols, grid.Rows)
	}
}

func TestSnapshotCellPositions(t *testing.T) {
	s, err := New(Config{Command: "printf", Args: []string{"ab"}, Cols: 10, Rows: 3})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()
	s.WaitIdle(100*time.Millisecond, 5*time.Second)
	grid := s.Snapshot()
	if len(grid.Cells) < 2 {
		t.Fatalf("snapshot has %d cells, want at least 2", len(grid.Cells))
	}
	first := grid.Cells[0]
	if first.Row != 0 || first.Col != 0 {
		t.Errorf("first cell at row %d col %d, want 0,0", first.Row, first.Col)
	}
	if first.Text != "a" {
		t.Errorf("first cell text = %q, want %q", first.Text, "a")
	}
	second := grid.Cells[1]
	if second.Col != 1 {
		t.Errorf("second cell at col %d, want 1", second.Col)
	}
}

func TestResizeChangesSize(t *testing.T) {
	s, err := New(Config{Command: "sleep", Args: []string{"5"}, Cols: 20, Rows: 5})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()
	if err := s.Resize(50, 12); err != nil {
		t.Fatalf("Resize returned error: %v", err)
	}
	cols, rows := s.Size()
	if cols != 50 || rows != 12 {
		t.Errorf("size after resize = %dx%d, want 50x12", cols, rows)
	}
}

func TestResizeRejectsBadSize(t *testing.T) {
	s, err := New(Config{Command: "sleep", Args: []string{"5"}, Cols: 20, Rows: 5})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()
	if err := s.Resize(0, 10); err == nil {
		t.Error("Resize should reject a zero width")
	}
}

func TestSendAndPress(t *testing.T) {
	s, err := New(Config{Command: "cat", Cols: 20, Rows: 5})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()
	if err := s.Type("ping"); err != nil {
		t.Fatalf("Type returned error: %v", err)
	}
	if err := s.Press("enter"); err != nil {
		t.Fatalf("Press returned error: %v", err)
	}
	s.WaitIdle(100*time.Millisecond, 3*time.Second)
	grid := s.Snapshot()
	if !strings.Contains(grid.Text, "ping") {
		t.Errorf("snapshot text = %q, want it to contain %q", grid.Text, "ping")
	}
}
