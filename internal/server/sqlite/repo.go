package sqlite

import (
	"database/sql"

	"stocks_calculator/internal/server/app"
)

var _ app.Repository = (*repo)(nil)

type repo struct{ db *sql.DB }

// New constructs a SQLite repository using an already migrated database.
func New(db *sql.DB) *repo { return &repo{db: db} }
