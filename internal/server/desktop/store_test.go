package desktop

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/sqlite"
)

func TestStoreInitializesAndPreservesDataAcrossRestarts(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "nested", "data")
	store, err := OpenStoreAt(ctx, dir)
	require.NoError(t, err)
	require.Positive(t, store.UserID)
	id := store.UserID
	profiles, err := store.Repository.GetProfiles(ctx, id)
	require.NoError(t, err)
	require.Empty(t, profiles)
	require.NoError(t, store.Repository.InsertProfile(ctx, "portfolio", id, true))
	require.NoError(t, store.Close())

	store, err = OpenStoreAt(ctx, dir)
	require.NoError(t, err)
	require.Equal(t, id, store.UserID)
	profiles, err = store.Repository.GetProfiles(ctx, id)
	require.NoError(t, err)
	require.Equal(t, []model.Profile{{Name: "portfolio", Default: true}}, profiles)
	require.NoError(t, store.Repository.RemoveProfile(ctx, "portfolio", id))
	require.NoError(t, store.Close())

	store, err = OpenStoreAt(ctx, dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })
	profiles, err = store.Repository.GetProfiles(ctx, id)
	require.NoError(t, err)
	require.Empty(t, profiles)
	user, err := store.Repository.FindUserByUsername(ctx, localUsername)
	require.NoError(t, err)
	require.Error(t, bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("anything")))
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, databaseFilename))
		require.NoError(t, err)
		require.Zero(t, info.Mode().Perm()&0077)
	}
}

func TestStoreRejectsNonDesktopDatabaseWithoutChangingUsers(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, databaseFilename)
	db, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, sqlite.Migrate(ctx, db))
	_, err = db.ExecContext(ctx, `INSERT INTO users(name,password) VALUES('other','hash')`)
	require.NoError(t, err)
	require.NoError(t, db.Close())
	_, err = OpenStoreAt(ctx, dir)
	require.ErrorContains(t, err, "single desktop user")
	db, err = sqlite.Open(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	var name string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT name FROM users`).Scan(&name))
	require.Equal(t, "other", name)
}

func TestStoreInitializationErrors(t *testing.T) {
	ctx := context.Background()
	_, err := OpenStoreAt(ctx, "")
	require.Error(t, err)
	dir := t.TempDir()
	db, err := sqlite.Open(ctx, filepath.Join(dir, databaseFilename))
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `PRAGMA user_version=999`)
	require.NoError(t, err)
	require.NoError(t, db.Close())
	_, err = OpenStoreAt(ctx, dir)
	require.ErrorContains(t, err, "newer")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	cancelledDir := filepath.Join(t.TempDir(), "not-created")
	_, err = OpenStoreAt(cancelled, cancelledDir)
	require.ErrorIs(t, err, context.Canceled)
	_, err = os.Stat(cancelledDir)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestOpenStoreUsesXDGDataDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("XDG data directories are used on Linux")
	}
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	store, err := OpenStore(context.Background())
	require.NoError(t, err)
	require.NoError(t, store.Close())
	_, err = os.Stat(filepath.Join(base, applicationDirectory, databaseFilename))
	require.NoError(t, err)
}

func TestDataDirectoryIgnoresRelativeXDGPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("XDG data directories are used on Linux")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "relative")
	dir, err := dataDirectory()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, ".local", "share", applicationDirectory), dir)
}
