package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/servererrors"
)

func TestStockRepository(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	other, err := r.CreateNewUser(ctx, "other", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "main", u, true))
	require.NoError(t, r.InsertProfile(ctx, "main", other, true))
	require.NoError(t, r.InsertGroups(ctx, u, []model.StockGroup{{Name: "first"}}))
	require.NoError(t, r.UpdateGroupName(ctx, u, "first", "renamed"))
	require.NoError(t, r.UpdateWeights(ctx, u, []model.StockGroup{{Name: "renamed", Weight: 100}}))
	s := model.Stock{Name: "test", Code: "TST", GroupName: "renamed", LotAmount: 2, LotSize: 10, Price: 50}
	require.NoError(t, r.InsertStocks(ctx, u, []model.Stock{s}))
	stocks, err := r.GetStocks(ctx, u)
	require.NoError(t, err)
	require.Len(t, stocks, 1)
	require.Equal(t, 2, stocks[0].LotAmount)
	s.LotAmount = 3
	require.NoError(t, r.UpdateStocksAmount(ctx, u, []model.Stock{s}, []int{1}))
	require.Error(t, r.UpdateStocksAmount(ctx, u, []model.Stock{s}, nil))
	stocks, err = r.GetStocks(ctx, other)
	require.NoError(t, err)
	require.Empty(t, stocks)
	require.ErrorIs(t, r.RemoveGroups(ctx, other, []model.StockGroup{{Name: "renamed"}}), servererrors.ErrGroupNotFound)
	require.NoError(t, r.RemoveStocks(ctx, u, []model.Stock{s}))
	var count int
	require.NoError(t, r.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions`).Scan(&count))
	require.Equal(t, 3, count)
}
