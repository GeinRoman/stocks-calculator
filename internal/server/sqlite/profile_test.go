package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/servererrors"
)

func testRepo(t *testing.T) *repo {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, Migrate(context.Background(), db))
	return New(db)
}

func TestUsersAndProfiles(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	a, err := r.CreateNewUser(ctx, "a", "hash")
	require.NoError(t, err)
	b, err := r.CreateNewUser(ctx, "b", "hash")
	require.NoError(t, err)
	_, err = r.CreateNewUser(ctx, "a", "hash")
	require.ErrorIs(t, err, servererrors.ErrUserExists)
	user, err := r.FindUserByUsername(ctx, "a")
	require.NoError(t, err)
	require.Equal(t, a, user.Id)
	_, err = r.FindUserByUsername(ctx, "missing")
	require.ErrorIs(t, err, servererrors.ErrWrongCredentials)
	require.NoError(t, r.InsertRefreshToken(ctx, a, "token"))
	id, err := r.UserIdByRefreshToken(ctx, "token")
	require.NoError(t, err)
	require.Equal(t, a, id)
	_, err = r.UserIdByRefreshToken(ctx, "missing")
	require.ErrorIs(t, err, servererrors.ErrInvalidRefreshToken)
	require.NoError(t, r.InsertProfile(ctx, "one", a, true))
	require.NoError(t, r.InsertProfile(ctx, "two", a, true))
	require.NoError(t, r.InsertProfile(ctx, "one", b, true))
	require.ErrorIs(t, r.InsertProfile(ctx, "one", a, false), servererrors.ErrProfileExists)
	require.ErrorIs(t, r.RenameProfile(ctx, "two", "one", a), servererrors.ErrProfileExists)
	require.ErrorIs(t, r.RemoveProfile(ctx, "two", b), servererrors.ErrProfileNotFound)
	profiles, err := r.GetProfiles(ctx, a)
	require.NoError(t, err)
	require.ElementsMatch(t, []model.Profile{{Name: "one"}, {Name: "two", Default: true}}, profiles)
	require.NoError(t, r.SetDefaultProfile(ctx, "one", a))
	require.NoError(t, r.RenameProfile(ctx, "two", "renamed", a))
	require.NoError(t, r.RemoveProfile(ctx, "renamed", a))
	profiles, err = r.GetProfiles(ctx, b)
	require.NoError(t, err)
	require.Equal(t, []model.Profile{{Name: "one", Default: true}}, profiles)
}
