package cli

import (
	"os"
	"path/filepath"
)

// writeFile writes data to path and creates the parent directories when they
// are missing, so an agent can point at any path it wants.
func writeFile(path string, data []byte) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}
