package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strconv"
)

//go:embed migrations
var embeddedMigrations embed.FS

var migrationFileName = regexp.MustCompile(`^([0-9]{4})_[a-z0-9_]+\.sql$`)

// migration takes a database from the version before to version.
type migration struct {
	version    int
	fileName   string
	statements string
}

// loadMigrations reads the migrations in dir. Their numbers must run from 1 without a gap, so that the version
// of a database says exactly which of them it has.
func loadMigrations(files fs.FS, dir string) ([]migration, error) {
	entries, err := fs.ReadDir(files, dir) // sorted by name
	if err != nil {
		return nil, err
	}
	var migrations []migration
	for _, entry := range entries {
		match := migrationFileName.FindStringSubmatch(entry.Name())
		if match == nil {
			return nil, fmt.Errorf("%s/%s is not named like 0001_short_title.sql", dir, entry.Name())
		}
		version, err := strconv.Atoi(match[1])
		if err != nil {
			return nil, err
		}
		if want := len(migrations) + 1; version != want {
			return nil, fmt.Errorf("%s/%s should have number %04d", dir, entry.Name(), want)
		}
		statements, err := fs.ReadFile(files, path.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		migrations = append(migrations, migration{version, entry.Name(), string(statements)})
	}
	if len(migrations) == 0 {
		return nil, fmt.Errorf("%s has no migrations", dir)
	}
	return migrations, nil
}

// applyMigrations brings the database to the version of the last migration. If a migration fails, the database
// stays at the version before it.
func applyMigrations(ctx context.Context, pool *sql.DB, migrations []migration) error {
	for {
		version, err := readSchemaVersion(ctx, pool)
		if err != nil {
			return err
		}
		if version > len(migrations) {
			return fmt.Errorf(
				"%w: its schema has version %d, and this minidns knows versions up to %d",
				ErrNewerVersion,
				version,
				len(migrations),
			)
		}
		if version == len(migrations) {
			return nil
		}
		next := migrations[version]
		if err := applyMigration(ctx, pool, next); err != nil {
			return fmt.Errorf("migration %s: %w", next.fileName, err)
		}
	}
}

// applyMigration applies one migration and sets the new version in the same transaction. The pool must not
// enforce foreign keys, see withMigrationPool.
func applyMigration(ctx context.Context, pool *sql.DB, next migration) error {
	return runInTx(ctx, pool, nil, func(tx *sql.Tx) error {
		version, err := readSchemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		if version != next.version-1 {
			return nil // Another process applied it while this one waited for the lock.
		}
		if _, err := tx.ExecContext(ctx, next.statements); err != nil {
			return err
		}
		if err := checkForeignKeys(ctx, tx); err != nil {
			return err
		}
		// A pragma takes no parameters.
		_, err = tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", next.version))
		return err
	})
}

func checkForeignKeys(ctx context.Context, tx *sql.Tx) error {
	var table string
	err := tx.QueryRowContext(ctx, `SELECT "table" FROM pragma_foreign_key_check LIMIT 1`).Scan(&table)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("a row of table %s refers to a row that does not exist", table)
}

// rowQuerier is a *sql.DB or a *sql.Tx.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// readSchemaVersion returns the number of migrations that the database has, 0 for an empty one.
func readSchemaVersion(ctx context.Context, from rowQuerier) (int, error) {
	var version int
	if err := from.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	if version < 0 {
		return 0, fmt.Errorf("%w: schema version is %d", ErrDamaged, version)
	}
	return version, nil
}
