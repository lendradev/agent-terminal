package term

import (
	"encoding/json"
	"image/color"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

// Cell is one terminal cell with its absolute position on screen.
type Cell struct {
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Text   string `json:"text"`
	Fg     string `json:"fg,omitempty"`
	Bg     string `json:"bg,omitempty"`
	Bold   bool   `json:"bold,omitempty"`
	Italic bool   `json:"italic,omitempty"`
	Under  bool   `json:"underline,omitempty"`
	Rev    bool   `json:"reverse,omitempty"`
}

// Grid is a full snapshot of the visible terminal screen.
type Grid struct {
	Rows  int    `json:"rows"`
	Cols  int    `json:"cols"`
	Text  string `json:"text"`
	Cells []Cell `json:"cells"`
}

// Snapshot reads the emulator screen and returns cells and plain text.
func (s *Session) Snapshot() Grid {
	cols, rows := s.Size()
	s.mu.Lock()
	defer s.mu.Unlock()
	return snapshotOf(s.emu, cols, rows)
}

// SnapshotJSON returns the grid as indented JSON.
func (s *Session) SnapshotJSON() ([]byte, error) {
	return json.MarshalIndent(s.Snapshot(), "", "  ")
}

func snapshotOf(emu *vt.Emulator, cols, rows int) Grid {
	g := Grid{Rows: rows, Cols: cols, Cells: []Cell{}}
	lines := make([]string, 0, rows)
	for y := 0; y < rows; y++ {
		var b strings.Builder
		for x := 0; x < cols; x++ {
			c := emu.CellAt(x, y)
			if c == nil {
				b.WriteRune(' ')
				continue
			}
			text := c.Content
			if text == "" {
				text = " "
			}
			b.WriteString(text)
			if strings.TrimSpace(text) == "" {
				continue
			}
			g.Cells = append(g.Cells, cellOf(x, y, text, c.Style))
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	g.Text = strings.Join(lines, "\n")
	return g
}

func cellOf(x, y int, text string, style uv.Style) Cell {
	c := Cell{Row: y, Col: x, Text: text}
	c.Fg = colorHex(style.Fg)
	c.Bg = colorHex(style.Bg)
	c.Bold = style.Attrs&uv.AttrBold != 0
	c.Italic = style.Attrs&uv.AttrItalic != 0
	c.Under = style.Underline != ansi.UnderlineNone
	c.Rev = style.Attrs&uv.AttrReverse != 0
	return c
}

func colorHex(c color.Color) string {
	if c == nil {
		return ""
	}
	r, g, b, _ := c.RGBA()
	return "#" + hex2(r>>8) + hex2(g>>8) + hex2(b>>8)
}

func hex2(v uint32) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[(v>>4)&0xf], digits[v&0xf]})
}
