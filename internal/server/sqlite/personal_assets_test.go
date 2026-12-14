package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/servererrors"
)

func TestPersonalAssets(t *testing.T) {
	ctx := context.Background()
	r := testRepo(t)
	u, err := r.CreateNewUser(ctx, "user", "hash")
	require.NoError(t, err)
	require.NoError(t, r.InsertProfile(ctx, "main", u, true))
	d := model.Deposit{Name: "deposit", BankName: "bank", AmountRUB: 100, AnnualInterest: 3, StartDate: "2025-01-01", EndDate: "2026-01-01"}
	require.NoError(t, r.AddDeposit(ctx, u, d))
	bad := d
	bad.StartDate = "2027-01-01"
	require.ErrorIs(t, r.AddDeposit(ctx, u, bad), servererrors.ErrInvalidContract)
	deposits, err := r.GetDeposits(ctx, u)
	require.NoError(t, err)
	require.Len(t, deposits, 1)
	name := "changed"
	require.NoError(t, r.UpdateDeposit(ctx, u, model.DepositUpdate{ID: deposits[0].ID, Name: &name}))
	require.NoError(t, r.CloseDeposit(ctx, u, model.DepositClose{ID: deposits[0].ID, ClosingAmountRUB: 100}))
	i := model.Insurance{Name: "insurance", CompanyName: "company", AmountRUB: 50, AnnualInterest: 3, StartDate: "2025-01-01", EndDate: "2026-01-01"}
	require.NoError(t, r.AddInsurance(ctx, u, i))
	insurances, err := r.GetInsurances(ctx, u)
	require.NoError(t, err)
	require.Len(t, insurances, 1)
	require.NoError(t, r.RemoveInsurance(ctx, u, insurances[0].ID))
	card := model.CreditCard{Name: "card", BankName: "bank", MandatoryPaymentDate: "2026-01-01", OverallLimitRUB: 1000}
	require.NoError(t, r.AddCreditCard(ctx, u, card))
	cards, err := r.GetCreditCards(ctx, u)
	require.NoError(t, err)
	require.Len(t, cards, 1)
	require.NoError(t, r.UpdateCreditCard(ctx, u, model.CreditCardUpdate{ID: cards[0].ID, Name: &name}))
	require.NoError(t, r.RemoveCreditCard(ctx, u, cards[0].ID))
}
