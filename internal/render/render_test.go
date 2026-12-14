package render

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFontAutoDetect(t *testing.T) {
	f, err := LoadFont("", 16)
	if err != nil {
		t.Skipf("no monospace font on this machine: %v", err)
	}
	defer f.Close()
	if f.CellWidth() <= 0 || f.CellHeight() <= 0 {
		t.Errorf("cell size = %dx%d, want both positive", f.CellWidth(), f.CellHeight())
	}
}

func TestLoadFontMissingFile(t *testing.T) {
	if _, err := LoadFont(filepath.Join(t.TempDir(), "nope.ttf"), 16); err == nil {
		t.Error("LoadFont should fail for a missing file")
	}
}

func TestCanvasDrawsGlyph(t *testing.T) {
	f, err := LoadFont("", 16)
	if err != nil {
		t.Skipf("no monospace font on this machine: %v", err)
	}
	defer f.Close()
	canvas := NewCanvas(f, f.CellWidth()*4, f.CellHeight()*2, color.RGBA{R: 0, G: 0, B: 0, A: 255})
	canvas.Draw(Target{Row: 0, Col: 0, Text: "A", Fg: color.RGBA{R: 255, A: 255}})
	lit := 0
	for y := 0; y < f.CellHeight(); y++ {
		for x := 0; x < f.CellWidth(); x++ {
			r, _, _, _ := canvas.Image().At(x, y).RGBA()
			if r > 0x8000 {
				lit++
			}
		}
	}
	if lit == 0 {
		t.Error("no lit pixels after drawing a glyph")
	}
}

func TestCanvasDrawsBlock(t *testing.T) {
	f, err := LoadFont("", 16)
	if err != nil {
		t.Skipf("no monospace font on this machine: %v", err)
	}
	defer f.Close()
	canvas := NewCanvas(f, f.CellWidth(), f.CellHeight(), color.RGBA{A: 255})
	canvas.Draw(Target{Row: 0, Col: 0, Text: "█", Fg: color.RGBA{R: 255, A: 255}})
	r, _, _, _ := canvas.Image().At(1, 1).RGBA()
	if r < 0x8000 {
		t.Error("block character did not fill the cell")
	}
}

func TestRenderWritesPNG(t *testing.T) {
	f, err := LoadFont("", 16)
	if err != nil {
		t.Skipf("no monospace font on this machine: %v", err)
	}
	defer f.Close()
	out := filepath.Join(t.TempDir(), "shot.png")
	grid := Grid{Rows: 2, Cols: 4, Cells: []Cell{{Row: 0, Col: 0, Text: "H", Fg: color.RGBA{R: 255, A: 255}}}}
	if err := Render(grid, f, out, nil, nil); err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if len(data) < 8 || string(data[1:4]) != "PNG" {
		t.Error("output is not a PNG file")
	}
}

func TestRenderSizeMatchesGrid(t *testing.T) {
	f, err := LoadFont("", 16)
	if err != nil {
		t.Skipf("no monospace font on this machine: %v", err)
	}
	defer f.Close()
	canvas := NewCanvas(f, f.CellWidth()*10, f.CellHeight()*5, color.RGBA{A: 255})
	b := canvas.Image().Bounds()
	if b.Dx() != f.CellWidth()*10 || b.Dy() != f.CellHeight()*5 {
		t.Errorf("canvas size = %dx%d, want %dx%d", b.Dx(), b.Dy(), f.CellWidth()*10, f.CellHeight()*5)
	}
	if image.Pt(0, 0) == image.Pt(1, 1) {
		t.Error("sanity check failed")
	}
}
