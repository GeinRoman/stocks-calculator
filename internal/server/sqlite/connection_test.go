package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenPersistsAndEnforcesForeignKeys(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "portfolio #1?.sqlite")
	db, err := Open(ctx, path)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `CREATE TABLE parent (id INTEGER PRIMARY KEY);
		CREATE TABLE child (parent_id INTEGER REFERENCES parent(id));
		INSERT INTO parent VALUES (1)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO child VALUES (2)`)
	require.Error(t, err)
	require.NoError(t, db.Close())

	db, err = Open(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM parent`).Scan(&count))
	require.Equal(t, 1, count)
	_, err = db.ExecContext(ctx, `INSERT INTO child VALUES (2)`)
	require.Error(t, err)
}

func TestOpenInvalidPath(t *testing.T) {
	_, err := Open(context.Background(), "")
	require.Error(t, err)
	_, err = Open(context.Background(), filepath.Join(t.TempDir(), "missing", "db.sqlite"))
	require.Error(t, err)
}
