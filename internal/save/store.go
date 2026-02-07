//go:build !js

package save

import (
	"os"
	"path/filepath"
)

// DefaultPath is save/save.json next to the working directory, or the user's
// config directory when that place is read-only.
func DefaultPath() string {
	if err := os.MkdirAll("save", 0o755); err == nil {
		if f, err := os.CreateTemp("save", ".probe"); err == nil {
			f.Close()
			os.Remove(f.Name())
			return filepath.Join("save", "save.json")
		}
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "battle-city", "save.json")
}

func read(path string) ([]byte, error) { return os.ReadFile(path) }

func putAside(path string) error { return os.Rename(path, path+".broken") }

// write replaces the old file in one move.
func write(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Export writes a file next to the save and tells where it is.
func Export(name string, b []byte) (string, error) {
	path := filepath.Join(filepath.Dir(DefaultPath()), name)
	return path, write(path, b)
}
