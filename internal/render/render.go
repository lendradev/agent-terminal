package render

import (
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// Cell is one cell to draw, with colors already resolved.
type Cell struct {
	Row       int
	Col       int
	Text      string
	Fg        color.Color
	Bg        color.Color
	Bold      bool
	Italic    bool
	Underline bool
	Reverse   bool
}

// Grid is a screen to render.
type Grid struct {
	Rows int
	Cols int
	Cells []Cell
}

// Render draws the grid and writes it to a PNG file.
func Render(g Grid, f *Font, path string, fg, bg color.Color) error {
	cw, ch := f.CellWidth(), f.CellHeight()
	canvas := NewCanvas(f, g.Cols*cw, g.Rows*ch, bg)
	if fg != nil {
		canvas.fg = fg
	}
	for _, cell := range g.Cells {
		canvas.Draw(Target{
			Row:       cell.Row,
			Col:       cell.Col,
			Text:      cell.Text,
			Fg:        cell.Fg,
			Bg:        cell.Bg,
			Bold:      cell.Bold,
			Italic:    cell.Italic,
			Underline: cell.Underline,
			Reverse:   cell.Reverse,
		})
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return enc.Encode(out, canvas.Image())
}
