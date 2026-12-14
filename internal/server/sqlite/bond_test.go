package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
)

func TestBondRepository(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "main", u, true))
	require.NoError(t, r.InsertBondGroups(ctx, u, []model.BondGroup{{Name: "first"}}))
	require.NoError(t, r.UpdateBondGroupName(ctx, u, "first", "renamed"))
	require.NoError(t, r.UpdateBondWeights(ctx, u, []model.BondGroup{{Name: "renamed", Weight: 100}}))
	b := model.BondOperation{Name: "test", Code: "BND", GroupName: "renamed", LotAmount: 2, LotSize: 1, Price: model.Money{Price: 100, Currency: "RUB"}}
	require.NoError(t, r.InsertBonds(ctx, u, []model.BondOperation{b}))
	bonds, err := r.GetBonds(ctx, u)
	require.NoError(t, err)
	require.Len(t, bonds, 1)
	require.Equal(t, 2, bonds[0].LotAmount)
	b.LotAmount = 3
	require.NoError(t, r.UpdateBondsAmount(ctx, u, []model.BondOperation{b}, []int{1}))
	require.NoError(t, r.RemoveBonds(ctx, u, []model.BondOperation{b}))
	var count int
	require.NoError(t, r.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE instrument_type='bond'`).Scan(&count))
	require.Equal(t, 3, count)
}
