package term

import (
	"image/color"

	"github.com/charmbracelet/x/ansi"
	uv "github.com/charmbracelet/ultraviolet"
)

// CellStyle is the rendering state of one cell.
type CellStyle struct {
	Text      string
	Fg        color.Color
	Bg        color.Color
	Bold      bool
	Italic    bool
	Underline bool
	Reverse   bool
}

// Frame is the full visible screen, one row per terminal row.
type Frame struct {
	Rows int
	Cols int
	Grid [][]CellStyle
}

// Frame returns the visible screen with the style of every cell.
func (s *Session) Frame() Frame {
	cols, rows := s.Size()
	s.mu.Lock()
	defer s.mu.Unlock()
	f := Frame{Rows: rows, Cols: cols, Grid: make([][]CellStyle, rows)}
	for y := 0; y < rows; y++ {
		row := make([]CellStyle, cols)
		for x := 0; x < cols; x++ {
			c := s.emu.CellAt(x, y)
			if c == nil {
				continue
			}
			row[x] = CellStyle{
				Text:      c.Content,
				Fg:        c.Style.Fg,
				Bg:        c.Style.Bg,
				Bold:      c.Style.Attrs&uv.AttrBold != 0,
				Italic:    c.Style.Attrs&uv.AttrItalic != 0,
				Underline: c.Style.Underline != ansi.UnderlineNone,
				Reverse:   c.Style.Attrs&uv.AttrReverse != 0,
			}
		}
		f.Grid[y] = row
	}
	return f
}
