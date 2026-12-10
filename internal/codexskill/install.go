package codexskill

import (
	"os"
	"path/filepath"
)

// InstallFile atomically replaces a bundled file in the dedicated Codex home.
func InstallFile(home, path string, data []byte) error {
	dest := filepath.Join(home, "skills", path)
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".skill-*")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(name, dest)
}
