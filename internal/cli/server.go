package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/lendradev/agent-terminal/internal/render"
	"github.com/lendradev/agent-terminal/internal/term"
)

type server struct {
	session *term.Session
	font    *render.Font
	opts    Options
}

func newServer(session *term.Session, font *render.Font, opts Options) *server {
	return &server{session: session, font: font, opts: opts}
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
	OK     bool        `json:"ok"`
	Error  string      `json:"error,omitempty"`
	Rows   int         `json:"rows,omitempty"`
	Cols   int         `json:"cols,omitempty"`
	Text   string      `json:"text,omitempty"`
	Cells  []term.Cell `json:"cells,omitempty"`
	PNG    string      `json:"png,omitempty"`
}

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/text", s.handleText)
	mux.HandleFunc("/cells", s.handleCells)
	mux.HandleFunc("/png", s.handlePNG)
	mux.HandleFunc("/type", s.handleType)
	mux.HandleFunc("/keys", s.handleKeys)
	mux.HandleFunc("/click", s.handleClick)
	mux.HandleFunc("/resize", s.handleResize)
	mux.HandleFunc("/state", s.handleState)
	return mux
}

// ListenAndServe starts the HTTP API on addr.
func (s *server) ListenAndServe(addr string) error {
	srv := &http.Server{Addr: addr, Handler: s.routes()}
	return srv.ListenAndServe()
}

// Close stops the HTTP server.
func (s *server) Close() error { return nil }

func (s *server) handleText(w http.ResponseWriter, r *http.Request) {
	grid := s.session.Snapshot()
	writeJSON(w, response{OK: true, Rows: grid.Rows, Cols: grid.Cols, Text: grid.Text})
}

func (s *server) handleCells(w http.ResponseWriter, r *http.Request) {
	grid := s.session.Snapshot()
	writeJSON(w, response{OK: true, Rows: grid.Rows, Cols: grid.Cols, Cells: grid.Cells})
}

func (s *server) handlePNG(w http.ResponseWriter, r *http.Request) {
	out := r.URL.Query().Get("out")
	if out == "" {
		out = filepath.Join(os.TempDir(), "agent-terminal-snapshot.png")
	}
	if err := writeSnapshot(s.session, s.font, out, s.opts); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, PNG: out})
}

func (s *server) handleType(w http.ResponseWriter, r *http.Request) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if err := s.session.Type(body.Text); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true})
}

func (s *server) handleKeys(w http.ResponseWriter, r *http.Request) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if err := s.session.Press(splitKeys(body.Keys)...); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true})
}

func (s *server) handleClick(w http.ResponseWriter, r *http.Request) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if err := s.session.Click(body.Row, body.Col, body.Button); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true})
}

func (s *server) handleResize(w http.ResponseWriter, r *http.Request) {
	body, ok := decode(w, r)
	if !ok {
		return
	}
	cols, rows := body.Cols, body.Rows
	if cols <= 0 || rows <= 0 {
		writeJSON(w, response{OK: false, Error: "cols and rows are required"})
		return
	}
	if err := s.session.Resize(cols, rows); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Rows: rows, Cols: cols})
}

func (s *server) handleState(w http.ResponseWriter, r *http.Request) {
	cols, rows := s.session.Size()
	writeJSON(w, response{OK: true, Rows: rows, Cols: cols})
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
	var keys []string
	for _, part := range splitFields(raw) {
		keys = append(keys, part)
	}
	return keys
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
