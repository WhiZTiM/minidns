// Package db opens the two SQLite databases of a node and keeps their schema up to date.
//
// cluster.db holds the configuration and its journal, which every node of a cluster has. local.db holds what only this
// node knows, such as statistics, and can be deleted while minidns is stopped. app/sql-schema.sql
// describes every table. The packages that read and write the tables build on [Database].
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

const (
	clusterFileName = "cluster.db"
	localFileName   = "local.db"

	// damagedSuffix is added to the name of a damaged local.db that is moved out of the way.
	damagedSuffix = ".damaged"
)

// Databases holds both databases of a node. Create it with [Open].
type Databases struct {
	Cluster *Database
	Local   *Database
}

// Open opens the databases in dir, which must exist. It creates a database that is missing, and applies
// the migrations that an older one lacks.
//
// A damaged cluster.db is an error that matches [ErrDamaged]. It is never replaced, because that would lose
// the configuration without anyone noticing. A damaged local.db is moved aside and created again, because
// DNS must not stay down for the sake of statistics. The logger is told about it.
func Open(ctx context.Context, dir string, logger *slog.Logger) (*Databases, error) {
	clusterMigrations, err := loadMigrations(embeddedMigrations, "migrations/cluster")
	if err != nil {
		return nil, err
	}
	localMigrations, err := loadMigrations(embeddedMigrations, "migrations/local")
	if err != nil {
		return nil, err
	}

	// cluster.db comes first. If it is damaged, local.db is left untouched, with the last configuration
	// that is known to work.
	cluster, err := openDatabase(ctx, filepath.Join(dir, clusterFileName), syncEveryCommit, clusterMigrations)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", clusterFileName, err)
	}
	local, err := openDisposableDatabase(
		ctx,
		filepath.Join(dir, localFileName),
		syncAtCheckpoints,
		localMigrations,
		logger,
	)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open %s: %w", localFileName, err), cluster.Close())
	}
	return &Databases{Cluster: cluster, Local: local}, nil
}

// Close closes both databases. Finish all transactions first.
func (d *Databases) Close() error {
	return errors.Join(d.Cluster.Close(), d.Local.Close())
}

// openDisposableDatabase is openDatabase for a database that may be lost. If it is damaged, it is moved
// aside and created again. Other failures, such as a full disk or missing permissions, are still errors,
// because a new file would not solve them.
func openDisposableDatabase(
	ctx context.Context,
	path string,
	synchronous synchronousMode,
	migrations []migration,
	logger *slog.Logger,
) (*Database, error) {
	database, err := openDatabase(ctx, path, synchronous, migrations)
	if !errors.Is(err, ErrDamaged) {
		return database, err
	}
	if err := moveDamagedAside(path); err != nil {
		return nil, err
	}
	logger.Warn("database was damaged and is created again", "moved_to", path+damagedSuffix, "error", err)
	return openDatabase(ctx, path, synchronous, migrations)
}

// moveDamagedAside renames a database, so that someone can still try to recover data from it. Only the
// latest damaged copy is kept, so that a failing disk does not fill up with them.
func moveDamagedAside(path string) error {
	// A log belongs to one database file, so an old one must not stay beside the new copy.
	for _, suffix := range []string{"", walSuffix, shmSuffix} {
		if err := os.Remove(path + damagedSuffix + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	for _, suffix := range []string{"", walSuffix, shmSuffix} {
		err := os.Rename(path+suffix, path+damagedSuffix+suffix)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
