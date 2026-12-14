// Package desktop initializes the local persistence used by the desktop app.
package desktop

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"stocks_calculator/internal/server/app"
	"stocks_calculator/internal/server/sqlite"
)

const (
	applicationDirectory = "stocks-calculator"
	databaseFilename     = "portfolio.sqlite3"
	localUsername        = "__desktop_local_user__"
	// This is deliberately not a valid bcrypt hash; it is not a login credential.
	localPasswordMarker = "!desktop-local-only!"
)

// Store owns the local database. Close it when the application exits.
type Store struct {
	Repository app.Repository
	UserID     int
	db         *sql.DB
}

// OpenStore initializes a store in the current OS user's data directory.
func OpenStore(ctx context.Context) (*Store, error) {
	dir, err := dataDirectory()
	if err != nil {
		return nil, err
	}
	return OpenStoreAt(ctx, dir)
}

// OpenStoreAt initializes a store in dir. It does not create a default profile,
// so an intentionally empty or restored portfolio remains unchanged on restart.
func OpenStoreAt(ctx context.Context, dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("desktop data directory is empty")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create desktop data directory: %w", err)
	}
	path := filepath.Join(dir, databaseFilename)
	// Create new files privately without changing permissions of existing data.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err == nil {
		if err := file.Close(); err != nil {
			return nil, fmt.Errorf("close new desktop database file: %w", err)
		}
	} else if !errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("create desktop database file: %w", err)
	}
	db, err := sqlite.Open(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("open desktop database: %w", err)
	}
	if err := sqlite.Migrate(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate desktop database: %w", err)
	}
	user, err := localUser(ctx, db)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize desktop user: %w", err)
	}
	return &Store{Repository: sqlite.New(db), UserID: user, db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func dataDirectory() (string, error) {
	var base string
	if runtime.GOOS == "windows" {
		base = os.Getenv("LOCALAPPDATA")
		if base == "" {
			var err error
			base, err = os.UserConfigDir()
			if err != nil {
				return "", fmt.Errorf("find user data directory: %w", err)
			}
		}
	} else {
		base = os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(base) {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("find user data directory: %w", err)
			}
			base = filepath.Join(home, ".local", "share")
		}
	}
	if !filepath.IsAbs(base) {
		return "", errors.New("user data directory is not absolute")
	}
	return filepath.Join(base, applicationDirectory), nil
}

func localUser(ctx context.Context, db *sql.DB) (int, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id,name,password FROM users LIMIT 2`)
	if err != nil {
		return 0, err
	}
	var id, count int
	var name, password string
	for rows.Next() {
		count++
		if err := rows.Scan(&id, &name, &password); err != nil {
			rows.Close()
			return 0, err
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	if count > 1 || (count == 1 && (name != localUsername || password != localPasswordMarker)) {
		return 0, errors.New("database does not contain a single desktop user")
	}
	if count == 0 {
		if err := tx.QueryRowContext(ctx, `INSERT INTO users(name,password) VALUES(?1,?2) RETURNING id`, localUsername, localPasswordMarker).Scan(&id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}
