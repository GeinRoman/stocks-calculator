package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
)

func TestTransactionHistoryCursor(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "main", u, true))
	p, err := r.getDefaultProfileId(ctx, u)
	require.NoError(t, err)
	when := time.Date(2026, 1, 1, 0, 0, 0, 123456789, time.UTC)
	for i := 0; i < 102; i++ {
		_, err := r.db.ExecContext(ctx, `INSERT INTO transactions(profile_id,instrument_code,instrument_type,lot_amount,buying,lot_size,price,currency,datetime) VALUES(?1,'X','stock',1,true,1,1,'RUB',?2)`, p, when)
		require.NoError(t, err)
	}
	items, err := r.GetStockTransactions(ctx, u, model.TransactionCursor{})
	require.NoError(t, err)
	require.Len(t, items, 100)
	require.Equal(t, int64(102), items[0].ID)
	last := items[99]
	items, err = r.GetStockTransactions(ctx, u, model.TransactionCursor{Before: &last.Time, BeforeID: &last.ID})
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, int64(2), items[0].ID)
}
