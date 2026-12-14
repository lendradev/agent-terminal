package cli

import (
	"fmt"
	"sort"
	"sync"

	"github.com/lendradev/agent-terminal/internal/render"
	"github.com/lendradev/agent-terminal/internal/term"
)

// SessionSpec describes a terminal session to create.
type SessionSpec struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	Env     []string `json:"env,omitempty"`
	Cols    int      `json:"cols,omitempty"`
	Rows    int      `json:"rows,omitempty"`
}

// Manager holds many terminal sessions at once, each with its own id.
//
// Every session runs its own program in its own pty, so several TUI
// applications can be driven at the same time without blocking each other.
type Manager struct {
	mu       sync.Mutex
	sessions map[string]*term.Session
	font     *render.Font
	opts     Options
	counter  int
}

// NewManager creates a manager that renders with the given font.
func NewManager(font *render.Font, opts Options) *Manager {
	return &Manager{sessions: map[string]*term.Session{}, font: font, opts: opts}
}

// Create starts a new session and returns its id.
func (m *Manager) Create(spec SessionSpec) (string, error) {
	cols, rows := spec.Cols, spec.Rows
	if cols <= 0 {
		cols = m.opts.Cols
	}
	if rows <= 0 {
		rows = m.opts.Rows
	}
	session, err := term.New(term.Config{
		Command: spec.Command,
		Args:    spec.Args,
		Cols:    cols,
		Rows:    rows,
		Dir:     spec.Dir,
		Env:     spec.Env,
	})
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counter++
	id := fmt.Sprintf("s%d", m.counter)
	m.sessions[id] = session
	return id, nil
}

// Get returns a session by id.
func (m *Manager) Get(id string) (*term.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, ok := m.sessions[id]
	if !ok {
		return nil, fmt.Errorf("unknown session %q", id)
	}
	return session, nil
}

// List returns the ids of all open sessions.
func (m *Manager) List() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Close stops a session and removes it.
func (m *Manager) Close(id string) error {
	m.mu.Lock()
	session, ok := m.sessions[id]
	if ok {
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("unknown session %q", id)
	}
	return session.Close()
}

// CloseAll stops every session.
func (m *Manager) CloseAll() {
	m.mu.Lock()
	sessions := m.sessions
	m.sessions = map[string]*term.Session{}
	m.mu.Unlock()
	for _, session := range sessions {
		_ = session.Close()
	}
}
