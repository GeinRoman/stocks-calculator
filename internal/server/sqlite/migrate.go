package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrate applies all pending SQLite migrations atomically.
func Migrate(ctx context.Context, db *sql.DB) error {
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	var scripts []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".up.sql") {
			scripts = append(scripts, entry.Name())
		}
	}
	sort.Strings(scripts)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var current int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return err
	}
	if current > len(scripts) {
		return fmt.Errorf("sqlite schema version %d is newer than supported version %d", current, len(scripts))
	}
	for i, script := range scripts {
		version := i + 1
		if !strings.HasPrefix(script, fmt.Sprintf("%06d_", version)) {
			return fmt.Errorf("invalid sqlite migration sequence: %s", script)
		}
		if version <= current {
			continue
		}
		data, err := migrations.ReadFile("migrations/" + script)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(data)); err != nil {
			return fmt.Errorf("apply sqlite migration %s: %w", script, err)
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = "+strconv.Itoa(version)); err != nil {
			return err
		}
	}
	return tx.Commit()
}
