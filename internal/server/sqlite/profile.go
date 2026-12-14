package sqlite

import (
	"context"
	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/servererrors"
)

func (r *repo) GetProfiles(ctx context.Context, user int) ([]model.Profile, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT name,is_default FROM profiles WHERE user_id=$1`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	profiles := []model.Profile{}
	for rows.Next() {
		var profile model.Profile
		if err := rows.Scan(&profile.Name, &profile.Default); err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}

func (r *repo) RemoveProfile(ctx context.Context, profile string, user int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM profiles WHERE user_id=$1 AND name=$2`, user, profile)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return servererrors.ErrProfileNotFound
	}
	return nil
}

func (r *repo) InsertProfile(ctx context.Context, profile string, user int, def bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO profiles(user_id,name,is_default) VALUES($1,$2,$3)`, user, profile, def)
	if isUnique(err) {
		return servererrors.ErrProfileExists
	}
	if err != nil {
		return err
	}
	if def {
		if _, err = tx.ExecContext(ctx, `UPDATE profiles SET is_default=(name=$1) WHERE user_id=$2`, profile, user); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *repo) SetDefaultProfile(ctx context.Context, profile string, user int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE profiles SET is_default=(name=$1) WHERE user_id=$2`, profile, user)
	return err
}

func (r *repo) RenameProfile(ctx context.Context, name, newName string, user int) error {
	res, err := r.db.ExecContext(ctx, `UPDATE profiles SET name=$1 WHERE user_id=$2 AND name=$3`, newName, user, name)
	if isUnique(err) {
		return servererrors.ErrProfileExists
	}
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return servererrors.ErrProfileNotFound
	}
	return nil
}
