// Package term drives a program inside a pseudo terminal and keeps a
// terminal emulator grid in sync with what the program draws.
package term

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/charmbracelet/x/vt"
	"github.com/creack/pty"
)

// Config describes the program to run and the size of its terminal.
type Config struct {
	Command string
	Args    []string
	Cols    int
	Rows    int
	Dir     string
	Env     []string
}

// Session is one running program plus the emulator that mirrors its output.
type Session struct {
	mu       sync.Mutex
	cmd      *exec.Cmd
	ptmx     *os.File
	emu      *vt.Emulator
	mouse    *mouseTracker
	cols     int
	rows     int
	closed   bool
	lastOut  time.Time
	produced bool
	done     chan struct{}
	onOutput func([]byte)
}

// New starts the program in a pty of the requested size.
func New(cfg Config) (*Session, error) {
	if cfg.Cols <= 0 {
		cfg.Cols = 80
	}
	if cfg.Rows <= 0 {
		cfg.Rows = 24
	}
	cmd := exec.Command(cfg.Command, cfg.Args...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	cmd.Env = append(cmd.Env, cfg.Env...)
	if cfg.Dir != "" {
		cmd.Dir = cfg.Dir
	}
	size := &pty.Winsize{Cols: uint16(cfg.Cols), Rows: uint16(cfg.Rows)}
	ptmx, err := pty.StartWithSize(cmd, size)
	if err != nil {
		return nil, fmt.Errorf("start %q: %w", cfg.Command, err)
	}
	s := &Session{
		cmd:     cmd,
		ptmx:    ptmx,
		emu:     vt.NewEmulator(cfg.Cols, cfg.Rows),
		mouse:   newMouseTracker(),
		cols:    cfg.Cols,
		rows:    cfg.Rows,
		done:    make(chan struct{}),
		lastOut: time.Now(),
	}
	go s.pump()
	return s, nil
}

// OnOutput registers a callback that receives raw bytes from the program.
func (s *Session) OnOutput(fn func([]byte)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onOutput = fn
}

func (s *Session) pump() {
	defer close(s.done)
	buf := make([]byte, 16<<10)
	for {
		n, err := s.ptmx.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			s.mu.Lock()
			s.emu.Write(chunk)
			s.mouse.observe(chunk)
			s.lastOut = time.Now()
			s.produced = true
			fn := s.onOutput
			s.mu.Unlock()
			if fn != nil {
				fn(chunk)
			}
		}
		if err != nil {
			return
		}
	}
}

// Send writes raw bytes to the program's input.
func (s *Session) Send(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("session is closed")
	}
	_, err := s.ptmx.Write(data)
	return err
}

// Type sends literal text to the program.
func (s *Session) Type(text string) error {
	return s.Send([]byte(text))
}

// Press sends a sequence of key specs such as "ctrl+c" or "Enter".
func (s *Session) Press(specs ...string) error {
	seq, err := EncodeKeys(specs)
	if err != nil {
		return err
	}
	return s.Send([]byte(seq))
}

// Click sends a mouse press and release at a cell coordinate.
func (s *Session) Click(row, col, button int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("session is closed")
	}
	seq, ok := s.mouse.click(row, col, button)
	if !ok {
		return fmt.Errorf("the program did not enable mouse reporting")
	}
	_, err := s.ptmx.Write([]byte(seq))
	return err
}

// Resize changes the terminal size and notifies the program.
func (s *Session) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 {
		return fmt.Errorf("size must be positive, got %dx%d", cols, rows)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cols, s.rows = cols, rows
	s.emu.Resize(cols, rows)
	return pty.Setsize(s.ptmx, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
}

// Size returns the current terminal size in cells.
func (s *Session) Size() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cols, s.rows
}
