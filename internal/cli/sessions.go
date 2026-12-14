package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// handleSessions lists open sessions or starts a new one.
func (s *server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, response{OK: true, Sessions: s.manager.List()})
		return
	}
	var spec SessionSpec
	if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
		writeJSON(w, response{OK: false, Error: fmt.Sprintf("parse body: %v", err)})
		return
	}
	if spec.Command == "" {
		writeJSON(w, response{OK: false, Error: "command is required"})
		return
	}
	id, err := s.manager.Create(spec)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Session: id})
}

// handleClose stops a session and removes it.
func (s *server) handleClose(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("session")
	if id == "" {
		writeJSON(w, response{OK: false, Error: "session is required"})
		return
	}
	if err := s.manager.Close(id); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Session: id})
}
