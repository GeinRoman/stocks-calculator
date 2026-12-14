package sqlite

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"stocks_calculator/internal/model"
)

// The optional ID makes a timestamp boundary inclusive only for smaller IDs.
func readTransactionHistory[T any](ctx context.Context, r *repo, user int, cursor model.TransactionCursor, query string, scan func(*sql.Rows, *T) error, key func(T) (time.Time, int64)) ([]T, error) {
	profile, err := r.getDefaultProfileId(ctx, user)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, query, profile)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		a, ai := key(items[i])
		b, bi := key(items[j])
		if a.Equal(b) {
			return ai > bi
		}
		return a.After(b)
	})
	filtered := items[:0]
	for _, item := range items {
		t, id := key(item)
		if cursor.Before != nil && !(t.Before(*cursor.Before) || (cursor.BeforeID != nil && t.Equal(*cursor.Before) && id < *cursor.BeforeID)) {
			continue
		}
		filtered = append(filtered, item)
		if len(filtered) == 100 {
			break
		}
	}
	return filtered, nil
}

func (r *repo) GetDepositTransactions(ctx context.Context, user int, cursor model.TransactionCursor) ([]model.DepositTransaction, error) {
	return readTransactionHistory(ctx, r, user, cursor, `SELECT id,name,bank_name,amount_rub,buying,created_at FROM deposit_transactions
		WHERE profile_id=?1`, func(rows *sql.Rows, item *model.DepositTransaction) error {
		return rows.Scan(&item.ID, &item.Name, &item.BankName, &item.AmountRUB, &item.Buying, &item.CreatedAt)
	}, func(item model.DepositTransaction) (time.Time, int64) { return item.CreatedAt, item.ID })
}
func (r *repo) GetInsuranceTransactions(ctx context.Context, user int, cursor model.TransactionCursor) ([]model.InsuranceTransaction, error) {
	return readTransactionHistory(ctx, r, user, cursor, `SELECT id,name,company_name,amount_rub,buying,created_at FROM insurance_transactions
		WHERE profile_id=?1`, func(rows *sql.Rows, item *model.InsuranceTransaction) error {
		return rows.Scan(&item.ID, &item.Name, &item.CompanyName, &item.AmountRUB, &item.Buying, &item.CreatedAt)
	}, func(item model.InsuranceTransaction) (time.Time, int64) { return item.CreatedAt, item.ID })
}
func (r *repo) GetCryptoTransactions(ctx context.Context, user int, cursor model.TransactionCursor) ([]model.CryptoTransaction, error) {
	return readTransactionHistory(ctx, r, user, cursor, `SELECT id,asset_id,asset_name,platform,amount,buying,price,currency,created_at FROM crypto_transactions
		WHERE profile_id=?1`, func(rows *sql.Rows, item *model.CryptoTransaction) error {
		return rows.Scan(&item.ID, &item.AssetID, &item.AssetName, &item.Platform, &item.Amount, &item.Buying, &item.Price, &item.Currency, &item.CreatedAt)
	}, func(item model.CryptoTransaction) (time.Time, int64) { return item.CreatedAt, item.ID })
}
func (r *repo) GetStockTransactions(ctx context.Context, user int, cursor model.TransactionCursor) ([]model.StockTransaction, error) {
	return readTransactionHistory(ctx, r, user, cursor, `SELECT id,instrument_code,lot_amount,buying,lot_size,price,currency,datetime FROM transactions
		WHERE profile_id=?1 AND instrument_type='stock'`, func(rows *sql.Rows, item *model.StockTransaction) error {
		return rows.Scan(&item.ID, &item.InstrumentCode, &item.LotAmount, &item.Buying, &item.LotSize, &item.Price, &item.Currency, &item.Time)
	}, func(item model.StockTransaction) (time.Time, int64) { return item.Time, item.ID })
}
func (r *repo) GetBondTransactions(ctx context.Context, user int, cursor model.TransactionCursor) ([]model.BondTransaction, error) {
	return readTransactionHistory(ctx, r, user, cursor, `SELECT id,instrument_code,lot_amount,buying,lot_size,price,currency,datetime FROM transactions
		WHERE profile_id=?1 AND instrument_type='bond'`, func(rows *sql.Rows, item *model.BondTransaction) error {
		return rows.Scan(&item.ID, &item.InstrumentCode, &item.LotAmount, &item.Buying, &item.LotSize, &item.Price, &item.Currency, &item.Time)
	}, func(item model.BondTransaction) (time.Time, int64) { return item.Time, item.ID })
}
