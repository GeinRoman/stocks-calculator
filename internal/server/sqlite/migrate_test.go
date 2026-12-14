package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigrate(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, Migrate(ctx, db))
	require.NoError(t, Migrate(ctx, db))
	var version int
	require.NoError(t, db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	require.Equal(t, 1, version)
	_, err = db.ExecContext(ctx, `INSERT INTO profiles(user_id,name,is_default) VALUES(123,'x',true)`)
	require.Error(t, err)
	_, err = db.ExecContext(ctx, "PRAGMA user_version = 999")
	require.NoError(t, err)
	require.ErrorContains(t, Migrate(ctx, db), "newer")
}

func TestMigrateRollsBackOnFailure(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.ExecContext(ctx, `CREATE TABLE profiles(id INTEGER)`)
	require.NoError(t, err)
	require.Error(t, Migrate(ctx, db))
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE name='users'`).Scan(&count))
	require.Zero(t, count)
	var version int
	require.NoError(t, db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	require.Zero(t, version)
}
