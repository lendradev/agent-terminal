package cli

import (
	"fmt"
	"os"

	"github.com/lendradev/agent-terminal/internal/render"
	"github.com/lendradev/agent-terminal/internal/term"
)

// writeSnapshot renders the current screen to a PNG and writes the optional
// JSON grid and plain text sidecars.
func writeSnapshot(session *term.Session, font *render.Font, out string, opts Options) error {
	frame := session.Frame()
	grid := render.Grid{Rows: frame.Rows, Cols: frame.Cols}
	for y, row := range frame.Grid {
		for x, cell := range row {
			if cell.Text == "" {
				continue
			}
			grid.Cells = append(grid.Cells, render.Cell{
				Row:       y,
				Col:       x,
				Text:      cell.Text,
				Fg:        cell.Fg,
				Bg:        cell.Bg,
				Bold:      cell.Bold,
				Italic:    cell.Italic,
				Underline: cell.Underline,
				Reverse:   cell.Reverse,
			})
		}
	}
	if err := render.Render(grid, font, out, nil, nil); err != nil {
		return fmt.Errorf("write %q: %w", out, err)
	}
	if !opts.Quiet {
		fmt.Printf("snapshot: %s\n", out)
	}
	if opts.JSON != "" {
		data, err := session.SnapshotJSON()
		if err != nil {
			return err
		}
		if err := os.WriteFile(opts.JSON, data, 0o644); err != nil {
			return fmt.Errorf("write %q: %w", opts.JSON, err)
		}
	}
	if opts.Text != "" {
		text := session.Snapshot().Text
		if err := os.WriteFile(opts.Text, []byte(text), 0o644); err != nil {
			return fmt.Errorf("write %q: %w", opts.Text, err)
		}
	}
	return nil
}
