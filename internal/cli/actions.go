package cli

import "net/http"

// handleType sends literal text to the session.
func (s *server) handleType(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if err := session.Type(body.Text); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Session: id})
}

// handleKeys sends key presses to the session.
func (s *server) handleKeys(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if err := session.Press(splitKeys(body.Keys)...); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Session: id})
}

// handleClick sends a mouse click at a cell to the session.
func (s *server) handleClick(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if err := session.Click(body.Row, body.Col, body.Button); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Session: id})
}

// handleResize changes the terminal size of the session.
func (s *server) handleResize(w http.ResponseWriter, r *http.Request) {
	session, id, err := s.sessionFor(r)
	if err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	body, ok := decode(w, r)
	if !ok {
		return
	}
	if body.Cols <= 0 || body.Rows <= 0 {
		writeJSON(w, response{OK: false, Error: "cols and rows are required"})
		return
	}
	if err := session.Resize(body.Cols, body.Rows); err != nil {
		writeJSON(w, response{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, response{OK: true, Session: id, Rows: body.Rows, Cols: body.Cols})
}
