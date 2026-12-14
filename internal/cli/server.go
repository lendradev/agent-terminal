package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/lendradev/agent-terminal/internal/render"
	"github.com/lendradev/agent-terminal/internal/term"
)

type server struct {
	manager *Manager
	font    *render.Font
	opts    Options
	http    *http.Server
}

func newServer(manager *Manager, font *render.Font, opts Options) *server {
	return &server{manager: manager, font: font, opts: opts}
}

// request is the body accepted by the action endpoints.
type request struct {
	Text   string `json:"text,omitempty"`
	Keys   string `json:"keys,omitempty"`
	Row    int    `json:"row,omitempty"`
	Col    int    `json:"col,omitempty"`
	Button int    `json:"button,omitempty"`
	Cols   int    `json:"cols,omitempty"`
	Rows   int    `json:"rows,omitempty"`
	Wait   string `json:"wait,omitempty"`
}

// response is the JSON body returned by every endpoint.
type response struct {
	OK       bool        `json:"ok"`
	Error    string      `json:"error,omitempty"`
	Session  string      `json:"session,omitempty"`
	Sessions []string    `json:"sessions,omitempty"`
	Rows     int         `json:"rows,omitempty"`
	Cols     int         `json:"cols,omitempty"`
	Text     string      `json:"text,omitempty"`
	Cells    []term.Cell `json:"cells,omitempty"`
	PNG      string      `json:"png,omitempty"`
}

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/sessions", s.handleSessions)
	mux.HandleFunc("/text", s.handleText)
	mux.HandleFunc("/cells", s.handleCells)
	mux.HandleFunc("/png", s.handlePNG)
	mux.HandleFunc("/type", s.handleType)
	mux.HandleFunc("/keys", s.handleKeys)
	mux.HandleFunc("/click", s.handleClick)
	mux.HandleFunc("/resize", s.handleResize)
	mux.HandleFunc("/state", s.handleState)
	mux.HandleFunc("/close", s.handleClose)
	return mux
}

// ListenAndServe starts the HTTP API on addr.
func (s *server) ListenAndServe(addr string) error {
	s.http = &http.Server{Addr: addr, Handler: s.routes()}
	err := s.http.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Close stops the HTTP server and every session.
func (s *server) Close() error {
	s.manager.CloseAll()
	if s.http != nil {
		return s.http.Close()
	}
	return nil
}

// sessionFor resolves the session a request targets. Requests without a
// session id use the first session that was created.
func (s *server) sessionFor(r *http.Request) (*term.Session, string, error) {
	id := r.URL.Query().Get("session")
	if id != "" {
		session, err := s.manager.Get(id)
		return session, id, err
	}
	ids := s.manager.List()
	if len(ids) == 0 {
		return nil, "", fmt.Errorf("no session is open; create one with POST /sessions")
	}
	session, err := s.manager.Get(ids[0])
	return session, ids[0], err
}

func (s *server) handleText(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	grid := session.Snapshot()
	writeJSON(w, response{OK: true, Session: id, Rows: grid.Rows, Cols: grid.Cols, Text: grid.Text})
}

func (s *server) handleCells(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	grid := session.Snapshot()
	writeJSON(w, response{OK: true, Session: id, Rows: grid.Rows, Cols: grid.Cols, Cells: grid.Cells})
}

func (s *server) handlePNG(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	out := r.URL.Query().Get("out")
	if out == "" {
		out = filepath.Join(os.TempDir(), "agent-terminal-"+id+".png")
	}
	if err := writeSnapshot(session, s.font, out, s.opts); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Session: id, PNG: out})
}

func (s *server) handleState(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	cols, rows := session.Size()
	writeJSON(w, response{OK: true, Session: id, Rows: rows, Cols: cols})
}

func decode(w http.ResponseWriter, r *http.Request) (request, bool) {
	var body request
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err.Error() != "EOF" {
		writeJSON(w, response{OK: false, Error: fmt.Sprintf("parse body: %v", err)})
		return body, false
	}
	return body, true
}

func writeJSON(w http.ResponseWriter, resp response) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// splitKeys turns "ctrl+c enter" into separate key specs.
func splitKeys(raw string) []string {
	return splitFields(raw)
}

func splitFields(raw string) []string {
	var out []string
	cur := ""
	for _, r := range raw {
		if r == ' ' || r == '\t' || r == '\n' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
