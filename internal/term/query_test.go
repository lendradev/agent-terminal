package term

import (
	"testing"
	"time"
)

// TestSessionAnswersTerminalColorQuery reproduces the deadlock that happened
// when a program asks the terminal for its foreground or background color.
//
// The emulator replies to that query by writing to an internal pipe. When
// nothing reads that pipe the write blocks forever, the emulator call never
// returns, and the session stops updating while holding the emulator lock.
func TestSessionAnswersTerminalColorQuery(t *testing.T) {
	s, err := New(Config{
		Command: "sh",
		Args:    []string{"-c", "printf '\\033]10;rgb:ffff/ffff/ffff\\007\\033]11;rgb:0000/0000/0000\\007'"},
		Cols:    30,
		Rows:    5,
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.WaitIdle(200*time.Millisecond, 10*time.Second)
	}()

	select {
	case <-done:
	case <-time.After(12 * time.Second):
		t.Fatal("WaitIdle did not return; the emulator is blocked writing its reply")
	}
}

// TestSessionAnswersDeviceAttributesQuery covers the same deadlock for the
// primary device attributes query.
func TestSessionAnswersDeviceAttributesQuery(t *testing.T) {
	s, err := New(Config{
		Command: "sh",
		Args:    []string{"-c", "printf '\\033[c'"},
		Cols:    30,
		Rows:    5,
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.WaitIdle(200*time.Millisecond, 10*time.Second)
	}()

	select {
	case <-done:
	case <-time.After(12 * time.Second):
		t.Fatal("WaitIdle did not return; the emulator is blocked writing its reply")
	}
}

// TestSnapshotWhileProgramQueries checks that a snapshot does not block while
// the program is asking the terminal a question.
func TestSnapshotWhileProgramQueries(t *testing.T) {
	s, err := New(Config{
		Command: "sh",
		Args:    []string{"-c", "printf '\\033]10;?\\007'; sleep 1"},
		Cols:    30,
		Rows:    5,
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer s.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.WaitIdle(100*time.Millisecond, 5*time.Second)
	}()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		t.Fatal("the session stayed blocked on the color query")
	}
	grid := s.Snapshot()
	if grid.Rows != 5 || grid.Cols != 30 {
		t.Errorf("snapshot size = %dx%d, want 30x5", grid.Cols, grid.Rows)
	}
}
