package render

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

func BenchmarkRenderGrid(b *testing.B) {
	f, err := LoadFont("", 16)
	if err != nil {
		b.Skip(err)
	}
	defer f.Close()
	cells := make([]Cell, 0, 200*50)
	for y := 0; y < 50; y++ {
		for x := 0; x < 200; x++ {
			cells = append(cells, Cell{Row: y, Col: x, Text: "A", Fg: color.RGBA{R: 200, G: 200, B: 200, A: 255}})
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		canvas := NewCanvas(f, f.CellWidth()*200, f.CellHeight()*50, color.RGBA{A: 255})
		for _, cell := range cells {
			canvas.Draw(Target{Row: cell.Row, Col: cell.Col, Text: cell.Text, Fg: cell.Fg})
		}
	}
}

func BenchmarkPNGEncode(b *testing.B) {
	f, err := LoadFont("", 16)
	if err != nil {
		b.Skip(err)
	}
	defer f.Close()
	canvas := NewCanvas(f, f.CellWidth()*200, f.CellHeight()*50, color.RGBA{A: 255})
	for y := 0; y < 50; y++ {
		for x := 0; x < 200; x++ {
			canvas.Draw(Target{Row: y, Col: x, Text: "A", Fg: color.RGBA{R: 200, G: 200, B: 200, A: 255}})
		}
	}
	img := canvas.Image()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var buf bytes.Buffer
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := enc.Encode(&buf, img); err != nil {
			b.Fatal(err)
		}
	}
}
