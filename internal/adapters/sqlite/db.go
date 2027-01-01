// Package sqlite is the SQLite adapter: the migrations, and the stores of the
// app package (Users, Scenarios). The queries live in queries/*.sql; sqlc turns
// them into the typed functions of gen.
package sqlite

//go:generate go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	sqlitedriver "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/kiru42/simulateur-reup/internal/app"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

// The stores implement the app's ports.
var (
	_ app.UserStore     = (*Users)(nil)
	_ app.ScenarioStore = (*Scenarios)(nil)
)

// Open opens (and creates if needed) the database at path and migrates it.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	pragmas := []string{
		"_pragma=busy_timeout(10000)",
		"_pragma=journal_mode(WAL)",
		"_pragma=synchronous(NORMAL)",
		"_pragma=foreign_keys(1)",
		"_txlock=immediate",
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?"+strings.Join(pragmas, "&"))
	if err != nil {
		return nil, err
	}
	// WAL lets readers run during a write; SQLite still has a single writer,
	// which busy_timeout queues.
	conn.SetMaxOpenConns(8)
	if err := migrate(ctx, conn); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

// migrations make the schema, in order of their file names; PRAGMA
// user_version counts those already applied. Add a file at the end, never
// change one: a database already past it wouldn't run it again.
//
//go:embed migrations/*.sql
var migrations embed.FS

func migrate(ctx context.Context, conn *sql.DB) error {
	var version int
	if err := conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql") // sorted
	if err != nil {
		return err
	}
	if version > len(files) {
		return fmt.Errorf("the database is at migration %d, newer than this program (%d)", version, len(files))
	}
	for i := version; i < len(files); i++ {
		if err := apply(ctx, conn, files[i], i+1); err != nil {
			return fmt.Errorf("migration %s: %w", files[i], err)
		}
	}
	return nil
}

// apply runs one migration and records it, in one transaction.
func apply(ctx context.Context, conn *sql.DB, file string, version int) error {
	script, err := migrations.ReadFile(file)
	if err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, string(script)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}

// notFound turns "no rows" into the domain's error.
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// affected is domain.ErrNotFound when a write changed no row.
func affected(n int64, err error) error {
	if err == nil && n == 0 {
		return domain.ErrNotFound
	}
	return err
}

// isUnique reports whether err is a broken UNIQUE constraint.
func isUnique(err error) bool {
	var e *sqlitedriver.Error
	return errors.As(err, &e) && e.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
