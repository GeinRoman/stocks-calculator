package sqlite

import "database/sql"

type repo struct{ db *sql.DB }

// New constructs a SQLite repository using an already migrated database.
func New(db *sql.DB) *repo { return &repo{db: db} }
