package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
)

func TestSnapshotExport(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "main", u, true))
	require.NoError(t, r.InsertGroups(ctx, u, []model.StockGroup{{Name: "stocks"}}))
	require.NoError(t, r.InsertStocks(ctx, u, []model.Stock{{Name: "stock", Code: "ST", GroupName: "stocks", LotAmount: 1, LotSize: 10, Price: 100}}))
	require.NoError(t, r.InsertBondGroups(ctx, u, []model.BondGroup{{Name: "bonds"}}))
	require.NoError(t, r.InsertBonds(ctx, u, []model.BondOperation{{Name: "bond", Code: "BN", GroupName: "bonds", LotAmount: 1, LotSize: 1, Price: model.Money{Price: 10, Currency: "RUB"}}}))
	require.NoError(t, r.InsertCryptoGroups(ctx, u, []model.CryptoGroup{{Name: "crypto"}}))
	require.NoError(t, r.TransactCrypto(ctx, u, []model.CryptoOperation{{CryptoAsset: model.CryptoAsset{Name: "BTC", GroupName: "crypto", Platform: "exchange", Amount: 0.1}, Price: model.Money{Price: 100, Currency: "RUB"}}}, true))
	require.NoError(t, r.AddDeposit(ctx, u, model.Deposit{Name: "deposit", BankName: "bank", AmountRUB: 1, StartDate: "2025-01-01", EndDate: "2026-01-01"}))
	snapshot, err := r.GetSnapshot(ctx, u)
	require.NoError(t, err)
	require.Len(t, snapshot.Profiles, 1)
	p := snapshot.Profiles[0]
	require.Len(t, p.StockGroups[0].Stocks, 1)
	require.Len(t, p.BondGroups[0].Bonds, 1)
	require.Equal(t, "0.1", p.CryptoGroups[0].Assets[0].Amount)
	require.Len(t, p.Transactions, 2)
	require.Len(t, p.CryptoTransactions, 1)
	require.Len(t, p.Deposits, 1)
	require.Len(t, p.DepositTransactions, 1)
	require.NotNil(t, p.Insurances)
	require.NotNil(t, p.CreditCards)
}
