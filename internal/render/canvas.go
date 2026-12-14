package render

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// DefaultBackground is used when a cell has no background color.
var DefaultBackground color.Color = color.RGBA{R: 0x0d, G: 0x11, B: 0x17, A: 0xff}

// DefaultForeground is used when a cell has no foreground color.
var DefaultForeground color.Color = color.RGBA{R: 0xd8, G: 0xde, B: 0xe9, A: 0xff}

// Target describes one cell that has to be drawn.
type Target struct {
	Row      int
	Col      int
	Text     string
	Fg       color.Color
	Bg       color.Color
	Bold     bool
	Italic   bool
	Underline bool
	Reverse  bool
}

// Canvas draws cells onto an image using a monospace font.
type Canvas struct {
	img    *image.RGBA
	font   *Font
	face   font.Face
	fg     color.Color
}

// glyph is a rasterized character that can be blitted at any cell position.
type glyph struct {
	alpha *image.Alpha
	dx    int
	dy    int
}

// NewCanvas creates a canvas of the given size in pixels.
func NewCanvas(f *Font, width, height int, bg color.Color) *Canvas {
	if bg == nil {
		bg = DefaultBackground
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	return &Canvas{img: img, font: f, face: f.Face(), fg: DefaultForeground}
}

// Image returns the rendered image.
func (c *Canvas) Image() image.Image { return c.img }

// Size returns the canvas size in pixels.
func (c *Canvas) Size() (int, int) {
	b := c.img.Bounds()
	return b.Dx(), b.Dy()
}

// Draw paints one cell at its grid position.
func (c *Canvas) Draw(t Target) {
	cw, ch := c.font.CellWidth(), c.font.CellHeight()
	x := t.Col * cw
	y := t.Row * ch
	if x < 0 || y < 0 || x >= c.img.Bounds().Dx() || y >= c.img.Bounds().Dy() {
		return
	}
	fg, bg := t.Fg, t.Bg
	if fg == nil {
		fg = c.fg
	}
	if bg == nil {
		bg = DefaultBackground
	}
	if t.Reverse {
		fg, bg = bg, fg
	}
	cell := image.Rect(x, y, x+cw, y+ch)
	if bg != DefaultBackground {
		draw.Draw(c.img, cell, image.NewUniform(bg), image.Point{}, draw.Src)
	}
	if t.Text == "" {
		return
	}
	r := []rune(t.Text)
	if len(r) == 0 {
		return
	}
	// Block and box drawing characters are rendered as filled rectangles so
	// that borders and progress bars look correct.
	if isBlockRune(r[0]) {
		c.drawBlock(r[0], cell, fg, bg)
		return
	}
	g := c.glyphFor(r[0])
	if g == nil {
		return
	}
	dst := image.Rect(x+g.dx, y+g.dy, x+g.dx+g.alpha.Bounds().Dx(), y+g.dy+g.alpha.Bounds().Dy())
	draw.DrawMask(c.img, dst, image.NewUniform(fg), image.Point{}, g.alpha, image.Point{}, draw.Over)
	if t.Bold {
		bold := dst.Add(image.Pt(1, 0))
		draw.DrawMask(c.img, bold, image.NewUniform(fg), image.Point{}, g.alpha, image.Point{}, draw.Over)
	}
	if t.Underline {
		u := image.Rect(x, y+ch-2, x+cw, y+ch-1)
		draw.Draw(c.img, u, image.NewUniform(fg), image.Point{}, draw.Src)
	}
}

// glyphFor rasterizes a character once and caches it for later cells.
func (c *Canvas) glyphFor(r rune) *glyph {
	if g, ok := c.font.glyphs[r]; ok {
		return g
	}
	dr, mask, _, _, ok := c.face.Glyph(fixed.Point26_6{X: 0, Y: fixed.I(c.font.ascent)}, r)
	if !ok || mask == nil {
		return nil
	}
	alpha, ok := mask.(*image.Alpha)
	if !ok {
		return nil
	}
	copied := image.NewAlpha(alpha.Bounds())
	copy(copied.Pix, alpha.Pix)
	g := &glyph{alpha: copied, dx: dr.Min.X, dy: dr.Min.Y}
	c.font.glyphs[r] = g
	return g
}

func (c *Canvas) drawBlock(r rune, cell image.Rectangle, fg, bg color.Color) {
	uniform := image.NewUniform(fg)
	x0, y0 := cell.Min.X, cell.Min.Y
	x1, y1 := cell.Max.X, cell.Max.Y
	midX, midY := x0+cell.Dx()/2, y0+cell.Dy()/2
	switch r {
	case '\u2588':
		draw.Draw(c.img, cell, uniform, image.Point{}, draw.Src)
	case '\u2580':
		draw.Draw(c.img, image.Rect(x0, y0, x1, midY), uniform, image.Point{}, draw.Src)
	case '\u2584':
		draw.Draw(c.img, image.Rect(x0, midY, x1, y1), uniform, image.Point{}, draw.Src)
	case '\u258c':
		draw.Draw(c.img, image.Rect(x0, y0, midX, y1), uniform, image.Point{}, draw.Src)
	case '\u2590':
		draw.Draw(c.img, image.Rect(midX, y0, x1, y1), uniform, image.Point{}, draw.Src)
	default:
		draw.Draw(c.img, cell, image.NewUniform(bg), image.Point{}, draw.Src)
	}
}

// isBlockRune reports whether the rune is drawn as a filled block.
func isBlockRune(r rune) bool {
	switch r {
	case '█', '▀', '▄', '▌', '▐':
		return true
	}
	return false
}
