package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/servererrors"
)

func TestSnapshotReplaceAndRollback(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	other, err := r.CreateNewUser(ctx, "other", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "old", u, true))
	require.NoError(t, r.InsertProfile(ctx, "keep", other, true))
	require.NoError(t, r.InsertCryptoGroups(ctx, u, []model.CryptoGroup{{Name: "crypto"}}))
	op := model.CryptoOperation{CryptoAsset: model.CryptoAsset{Name: "BTC", GroupName: "crypto", Platform: "exchange", Amount: 0.1}, Price: model.Money{Price: 10, Currency: "RUB"}}
	require.NoError(t, r.TransactCrypto(ctx, u, []model.CryptoOperation{op}, true))
	require.NoError(t, r.AddDeposit(ctx, u, model.Deposit{Name: "deposit", BankName: "bank", AmountRUB: 10, StartDate: "2025-01-01", EndDate: "2026-01-01"}))
	snapshot, err := r.GetSnapshot(ctx, u)
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "discard", u, false))
	require.NoError(t, r.InstallSnapshot(ctx, u, snapshot))
	restored, err := r.GetSnapshot(ctx, u)
	require.NoError(t, err)
	require.Len(t, restored.Profiles, 1)
	p := restored.Profiles[0]
	require.Equal(t, "old", p.Name)
	require.Len(t, p.CryptoGroups[0].Assets, 1)
	require.Equal(t, p.CryptoGroups[0].Assets[0].ID, p.CryptoTransactions[0].AssetID)
	require.Equal(t, p.Deposits[0].AcquisitionTransactionID, p.DepositTransactions[0].ID)
	bad := restored
	bad.Profiles = append(append([]model.SnapshotProfile{}, restored.Profiles...), restored.Profiles[0])
	require.ErrorIs(t, r.InstallSnapshot(ctx, u, bad), servererrors.ErrInvalidSnapshot)
	after, err := r.GetSnapshot(ctx, u)
	require.NoError(t, err)
	require.Equal(t, restored, after)
	invalid := restored
	invalid.Profiles = append([]model.SnapshotProfile(nil), restored.Profiles...)
	invalid.Profiles[0].CryptoGroups = append([]model.SnapshotCryptoGroup(nil), restored.Profiles[0].CryptoGroups...)
	invalid.Profiles[0].CryptoGroups[0].Assets = append([]model.SnapshotCryptoAsset(nil), restored.Profiles[0].CryptoGroups[0].Assets...)
	invalid.Profiles[0].CryptoGroups[0].Assets[0].Amount = "1/2"
	require.ErrorIs(t, r.InstallSnapshot(ctx, u, invalid), servererrors.ErrInvalidSnapshot)
	after, err = r.GetSnapshot(ctx, u)
	require.NoError(t, err)
	require.Equal(t, restored, after)
	profiles, err := r.GetProfiles(ctx, other)
	require.NoError(t, err)
	require.Equal(t, []model.Profile{{Name: "keep", Default: true}}, profiles)
}
