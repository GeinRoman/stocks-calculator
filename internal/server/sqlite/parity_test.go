package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/app"
	"stocks_calculator/internal/server/servererrors"
)

func TestSnapshotThroughApplication(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "main", u, true))
	require.NoError(t, r.InsertCryptoGroups(ctx, u, []model.CryptoGroup{{Name: "crypto"}}))
	op := model.CryptoOperation{CryptoAsset: model.CryptoAsset{Name: "BTC", GroupName: "crypto", Platform: "exchange", Amount: 0.1}, Price: model.Money{Price: 10, Currency: "RUB"}}
	require.NoError(t, r.TransactCrypto(ctx, u, []model.CryptoOperation{op}, true))
	a := app.New(r, nil, nil)
	snapshot, err := a.GetSnapshot(ctx, u)
	require.NoError(t, err)
	require.NoError(t, a.InstallSnapshot(ctx, u, snapshot))
	bad := snapshot
	bad.Version = 99
	require.ErrorIs(t, a.InstallSnapshot(ctx, u, bad), servererrors.ErrInvalidSnapshot)
	after, err := a.GetSnapshot(ctx, u)
	require.NoError(t, err)
	require.Len(t, after.Profiles, 1)
	require.Equal(t, "0.1", after.Profiles[0].CryptoGroups[0].Assets[0].Amount)
}
