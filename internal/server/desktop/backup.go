package desktop

import (
	"fmt"
	"os"
	"path/filepath"
)

// SaveBackup writes a user-selected file using a private temporary file in the
// same directory, so an interrupted write does not truncate an existing backup.
func SaveBackup(path, contents string) error {
	if path == "" {
		return fmt.Errorf("backup destination is empty")
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".stocks-backup-*")
	if err != nil {
		return fmt.Errorf("create backup: %w", err)
	}
	temp := file.Name()
	defer os.Remove(temp)
	if _, err := file.WriteString(contents); err != nil {
		file.Close()
		return fmt.Errorf("write backup: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync backup: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close backup: %w", err)
	}
	if err := os.Rename(temp, path); err != nil {
		return fmt.Errorf("install backup: %w", err)
	}
	return nil
}
