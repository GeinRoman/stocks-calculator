package desktop

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSaveBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snapshot.json")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0600))
	raw := `{"id":9007199254740993}`
	require.NoError(t, SaveBackup(path, raw))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, raw, string(data))
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.Zero(t, info.Mode().Perm()&0077)
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestSaveBackupFailure(t *testing.T) {
	dir := t.TempDir()
	require.Error(t, SaveBackup("", "data"))
	require.Error(t, SaveBackup(filepath.Join(dir, "missing", "snapshot.json"), "data"))
	require.Error(t, SaveBackup(dir, "data"))
	entries, err := os.ReadDir(filepath.Dir(dir))
	require.NoError(t, err)
	for _, entry := range entries {
		require.NotContains(t, entry.Name(), ".stocks-backup-")
	}
}
