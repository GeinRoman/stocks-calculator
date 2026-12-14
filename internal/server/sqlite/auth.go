package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"stocks_calculator/internal/model"
	"stocks_calculator/internal/server/servererrors"

	"modernc.org/sqlite"
)

func (r *repo) CreateNewUser(ctx context.Context, user, hash string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `INSERT INTO users(name,password) VALUES($1,$2) RETURNING id`, user, hash).Scan(&id)
	if isUnique(err) {
		return 0, servererrors.ErrUserExists
	}
	return id, err
}

func (r *repo) FindUserByUsername(ctx context.Context, name string) (model.User, error) {
	user := model.User{Name: name}
	err := r.db.QueryRowContext(ctx, `SELECT id,password FROM users WHERE name=$1`, name).Scan(&user.Id, &user.Password)
	if errors.Is(err, sql.ErrNoRows) {
		return user, servererrors.ErrWrongCredentials
	}
	return user, err
}

func (r *repo) InsertRefreshToken(ctx context.Context, user int, token string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO refresh_tokens(user_id,token) VALUES($1,$2)`, user, token)
	return err
}

func (r *repo) UserIdByRefreshToken(ctx context.Context, token string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `SELECT user_id FROM refresh_tokens WHERE token=$1`, token).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, servererrors.ErrInvalidRefreshToken
	}
	return id, err
}

func isUnique(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && (sqliteErr.Code() == 2067 || sqliteErr.Code() == 1555)
}
