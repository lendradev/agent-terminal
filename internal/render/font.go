package render

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

// fontCandidates are searched in order when no font path is given.
var fontCandidates = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
	"/usr/share/fonts/dejavu-sans-mono-fonts/DejaVuSansMono.ttf",
	"/usr/share/fonts/TTF/DejaVuSansMono.ttf",
	"/usr/share/fonts/liberation-mono-fonts/LiberationMono-Regular.ttf",
	"/usr/share/fonts/liberation/LiberationMono-Regular.ttf",
	"/Library/Fonts/Menlo.ttc",
	"/System/Library/Fonts/Menlo.ttc",
	"/System/Library/Fonts/SFNSMono.ttf",
	"C:\\Windows\\Fonts\\consola.ttf",
}

// Font is a monospace font loaded from a TTF or OTF file.
type Font struct {
	face   font.Face
	cellW  int
	cellH  int
	ascent int
	glyphs map[rune]*glyph
}

// LoadFont loads a monospace font from path. An empty path auto detects a
// system font and fails when none is found.
func LoadFont(path string, size int) (*Font, error) {
	if size <= 0 {
		size = 16
	}
	if path == "" {
		found, err := detectFont()
		if err != nil {
			return nil, err
		}
		path = found
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read font %q: %w", path, err)
	}
	parsed, err := parseFont(data)
	if err != nil {
		return nil, fmt.Errorf("parse font %q: %w", path, err)
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, fmt.Errorf("create face for %q: %w", path, err)
	}
	metrics := face.Metrics()
	cellW := (metrics.Ascent + metrics.Descent + metrics.Height) / 2
	if adv, ok := face.GlyphAdvance('M'); ok {
		cellW = (adv + 63) / 64
	}
	cellH := (metrics.Ascent + metrics.Descent + 63) / 64
	if cellW <= 0 || cellH <= 0 {
		return nil, fmt.Errorf("font %q produced an empty cell size", path)
	}
	return &Font{face: face, cellW: int(cellW), cellH: int(cellH), ascent: int((metrics.Ascent + 63) / 64), glyphs: map[rune]*glyph{}}, nil
}

// CellWidth returns the pixel width of one terminal cell.
func (f *Font) CellWidth() int { return f.cellW }

// CellHeight returns the pixel height of one terminal cell.
func (f *Font) CellHeight() int { return f.cellH }

// Face returns the underlying font face.
func (f *Font) Face() font.Face { return f.face }

// Close releases the font resources.
func (f *Font) Close() error {
	if f.face != nil {
		return f.face.Close()
	}
	return nil
}

func parseFont(data []byte) (*sfnt.Font, error) {
	if font, err := opentype.Parse(data); err == nil {
		return font, nil
	}
	collection, err := opentype.ParseCollection(data)
	if err != nil {
		return nil, err
	}
	return collection.Font(0)
}

func detectFont() (string, error) {
	for _, path := range fontCandidates {
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return path, nil
		}
	}
	roots := []string{"/usr/share/fonts", "/usr/local/share/fonts"}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".fonts"), filepath.Join(home, ".local/share/fonts"))
	}
	for _, root := range roots {
		found := searchFont(root)
		if found != "" {
			return found, nil
		}
	}
	return "", fmt.Errorf("no monospace font found; pass one with --font")
}

func searchFont(root string) string {
	var best string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || best != "" {
			return nil
		}
		lower := strings.ToLower(path)
		if !strings.HasSuffix(lower, ".ttf") && !strings.HasSuffix(lower, ".otf") {
			return nil
		}
		if !strings.Contains(lower, "mono") && !strings.Contains(lower, "courier") &&
			!strings.Contains(lower, "menlo") && !strings.Contains(lower, "consol") {
			return nil
		}
		best = path
		return nil
	})
	return best
}
