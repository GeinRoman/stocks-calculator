package sqlite

import (
	"context"
	"database/sql"
	"reflect"

	"stocks_calculator/internal/model"
)

func snapshotRows[T any](ctx context.Context, tx *sql.Tx, query string, arg any) ([]T, error) {
	rows, err := tx.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		var item T
		v := reflect.ValueOf(&item).Elem()
		dest := make([]any, v.NumField())
		for i := range dest {
			dest[i] = v.Field(i).Addr().Interface()
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type snapshotGroup struct {
	ID     int64
	Name   string
	Weight int
}
type snapshotProfile struct {
	ID      int64
	Name    string
	Default bool
}

func (r *repo) GetSnapshot(ctx context.Context, user int) (model.Snapshot, error) {
	result := model.Snapshot{Version: 1, Profiles: []model.SnapshotProfile{}}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	profiles, err := snapshotRows[snapshotProfile](ctx, tx, `SELECT id,name,is_default FROM profiles WHERE user_id=?1 ORDER BY id`, user)
	if err != nil {
		return result, err
	}
	for _, profile := range profiles {
		p := model.SnapshotProfile{Name: profile.Name, Default: profile.Default, StockGroups: []model.SnapshotStockGroup{}, BondGroups: []model.SnapshotBondGroup{}, CryptoGroups: []model.SnapshotCryptoGroup{}}
		groups, err := snapshotRows[snapshotGroup](ctx, tx, `SELECT id,name,weight FROM groups WHERE profile_id=?1 ORDER BY id`, profile.ID)
		if err != nil {
			return result, err
		}
		for _, g := range groups {
			items, err := snapshotRows[model.SnapshotStock](ctx, tx, `SELECT name,code,lot_amount,lot_size FROM stocks WHERE group_id=?1 ORDER BY id`, g.ID)
			if err != nil {
				return result, err
			}
			p.StockGroups = append(p.StockGroups, model.SnapshotStockGroup{Name: g.Name, Weight: g.Weight, Stocks: items})
		}
		groups, err = snapshotRows[snapshotGroup](ctx, tx, `SELECT id,name,weight FROM bond_groups WHERE profile_id=?1 ORDER BY id`, profile.ID)
		if err != nil {
			return result, err
		}
		for _, g := range groups {
			items, err := snapshotRows[model.SnapshotStock](ctx, tx, `SELECT name,code,lot_amount,lot_size FROM bonds WHERE group_id=?1 ORDER BY id`, g.ID)
			if err != nil {
				return result, err
			}
			p.BondGroups = append(p.BondGroups, model.SnapshotBondGroup{Name: g.Name, Weight: g.Weight, Bonds: items})
		}
		groups, err = snapshotRows[snapshotGroup](ctx, tx, `SELECT id,name,weight FROM crypto_groups WHERE profile_id=?1 ORDER BY id`, profile.ID)
		if err != nil {
			return result, err
		}
		for _, g := range groups {
			items, err := snapshotRows[model.SnapshotCryptoAsset](ctx, tx, `SELECT id,name,platform,url,annual_interest,amount FROM crypto_assets WHERE group_id=?1 ORDER BY id`, g.ID)
			if err != nil {
				return result, err
			}
			p.CryptoGroups = append(p.CryptoGroups, model.SnapshotCryptoGroup{Name: g.Name, Weight: g.Weight, Assets: items})
		}
		if p.Deposits, err = snapshotRows[model.SnapshotDeposit](ctx, tx, `SELECT name,bank_name,amount_rub,annual_interest,start_date,end_date,acquisition_transaction_id FROM deposits WHERE profile_id=?1 ORDER BY id`, profile.ID); err != nil {
			return result, err
		}
		if p.Insurances, err = snapshotRows[model.SnapshotInsurance](ctx, tx, `SELECT name,company_name,amount_rub,annual_interest,start_date,end_date,acquisition_transaction_id FROM insurances WHERE profile_id=?1 ORDER BY id`, profile.ID); err != nil {
			return result, err
		}
		if p.CreditCards, err = snapshotRows[model.CreditCard](ctx, tx, `SELECT id,name,bank_name,mandatory_payment_date,mandatory_payment_amount_rub,overall_limit_rub FROM credit_cards WHERE profile_id=?1 ORDER BY id`, profile.ID); err != nil {
			return result, err
		}
		if p.Transactions, err = snapshotRows[model.SnapshotTransaction](ctx, tx, `SELECT id,instrument_code,instrument_type,lot_amount,buying,lot_size,price,currency,datetime FROM transactions WHERE profile_id=?1 ORDER BY id`, profile.ID); err != nil {
			return result, err
		}
		if p.CryptoTransactions, err = snapshotRows[model.SnapshotCryptoTransaction](ctx, tx, `SELECT id,asset_id,asset_name,platform,amount,buying,price,currency,created_at FROM crypto_transactions WHERE profile_id=?1 ORDER BY id`, profile.ID); err != nil {
			return result, err
		}
		if p.DepositTransactions, err = snapshotRows[model.DepositTransaction](ctx, tx, `SELECT id,name,bank_name,amount_rub,buying,created_at FROM deposit_transactions WHERE profile_id=?1 ORDER BY id`, profile.ID); err != nil {
			return result, err
		}
		if p.InsuranceTransactions, err = snapshotRows[model.InsuranceTransaction](ctx, tx, `SELECT id,name,company_name,amount_rub,buying,created_at FROM insurance_transactions WHERE profile_id=?1 ORDER BY id`, profile.ID); err != nil {
			return result, err
		}
		result.Profiles = append(result.Profiles, p)
	}
	if err := tx.Commit(); err != nil {
		return result, err
	}
	return result, nil
}
