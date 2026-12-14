package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/servererrors"
)

func TestCryptoRepository(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "main", u, true))
	require.NoError(t, r.InsertCryptoGroups(ctx, u, []model.CryptoGroup{{Name: "crypto"}}))
	op := model.CryptoOperation{CryptoAsset: model.CryptoAsset{Name: "BTC", GroupName: "crypto", Platform: "exchange", Amount: 0.1}, Price: model.Money{Price: 100, Currency: "RUB"}}
	require.NoError(t, r.TransactCrypto(ctx, u, []model.CryptoOperation{op}, true))
	assets, err := r.GetCryptoAssets(ctx, u)
	require.NoError(t, err)
	require.Len(t, assets, 1)
	op.ID, op.Amount = assets[0].ID, 0.2
	require.NoError(t, r.TransactCrypto(ctx, u, []model.CryptoOperation{op}, true))
	var amount string
	require.NoError(t, r.db.QueryRowContext(ctx, `SELECT amount FROM crypto_assets WHERE id=?1`, op.ID).Scan(&amount))
	require.Equal(t, "0.3", amount)
	require.ErrorIs(t, r.RemoveCryptoGroups(ctx, u, []model.CryptoGroup{{Name: "crypto"}}), servererrors.ErrCryptoGroupNotEmpty)
	op.Amount = 0.3
	require.NoError(t, r.TransactCrypto(ctx, u, []model.CryptoOperation{op}, false))
	assets, err = r.GetCryptoAssets(ctx, u)
	require.NoError(t, err)
	require.Empty(t, assets)
	require.NoError(t, r.RemoveCryptoGroups(ctx, u, []model.CryptoGroup{{Name: "crypto"}}))
}
