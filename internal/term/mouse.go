package term

import (
	"bytes"
	"strconv"
)

// mouseTracker watches the program's output for mouse reporting modes so a
// click can be encoded the way the program expects.
type mouseTracker struct {
	tracking bool
	sgr      bool
}

func newMouseTracker() *mouseTracker {
	return &mouseTracker{}
}

// observe scans a chunk of program output for DEC private mode changes.
func (m *mouseTracker) observe(chunk []byte) {
	for _, seq := range []string{
		"\x1b[?1000h", "\x1b[?1002h", "\x1b[?1003h", "\x1b[?1015h", "\x1b[?1016h",
	} {
		if bytes.Contains(chunk, []byte(seq)) {
			m.tracking = true
		}
	}
	for _, seq := range []string{
		"\x1b[?1000l", "\x1b[?1002l", "\x1b[?1003l", "\x1b[?1015l", "\x1b[?1016l",
	} {
		if bytes.Contains(chunk, []byte(seq)) {
			m.tracking = false
		}
	}
	if bytes.Contains(chunk, []byte("\x1b[?1006h")) {
		m.sgr = true
	}
	if bytes.Contains(chunk, []byte("\x1b[?1006l")) {
		m.sgr = false
	}
}

// click encodes a press and release at a zero based cell coordinate.
func (m *mouseTracker) click(row, col, button int) (string, bool) {
	if !m.tracking {
		return "", false
	}
	if row < 0 || col < 0 {
		return "", false
	}
	code := mouseCode(button)
	if m.sgr {
		return "\x1b[<" + strconv.Itoa(code) + ";" + strconv.Itoa(col+1) +
			";" + strconv.Itoa(row+1) + "M" +
			"\x1b[<" + strconv.Itoa(code+3) + ";" + strconv.Itoa(col+1) +
			";" + strconv.Itoa(row+1) + "m", true
	}
	if col > 222 || row > 223 {
		return "", false
	}
	base := "\x1b[M" + string(rune(32+code+32)) + string(rune(32+col+32)) + string(rune(32+row+32))
	return base + base, true
}

// mouseCode maps a button index to the X10 and SGR button code.
func mouseCode(button int) int {
	switch button {
	case 0:
		return 0
	case 1:
		return 1
	case 2:
		return 2
	case 3:
		return 64
	case 4:
		return 65
	default:
		return 0
	}
}
