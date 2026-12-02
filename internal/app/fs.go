package app

import (
	"os"
	"path/filepath"
)

func ensureDir(dbPath string) error {
	return os.MkdirAll(filepath.Dir(dbPath), 0o755)
}
