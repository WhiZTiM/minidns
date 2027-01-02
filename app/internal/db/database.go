package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const (
	// maxReadConnections is small because only the API and background work read the databases. DNS
	// queries are answered from memory.
	maxReadConnections = 2
	// readConnectionIdleTime is when an unused read connection is closed, which frees its page cache.
	readConnectionIdleTime = 5 * time.Minute

	// SQLite keeps these files beside a database in WAL mode: the write-ahead log, and an index of it.
	walSuffix = "-wal"
	shmSuffix = "-shm"
)

// These pragmas are part of the data source name, so that they apply to each connection that database/sql
// opens, also when it replaces one.
const (
	// Within minidns, writers wait for the only write connection and not for a lock. The timeout is
	// for other programs that use the file, such as the sqlite3 shell or a second minidns.
	pragmaBusyTimeout = "busy_timeout(5000)"
	// 1 MiB for each connection. With three connections to each database that is at most 6 MiB, of the
	// 16 MB that RFC 0002 gives to SQLite and the configuration in memory. SQLite's default is 2 MB.
	pragmaCacheSize = "cache_size(-1024)"

	pragmaForeignKeysOn  = "foreign_keys(1)"
	pragmaForeignKeysOff = "foreign_keys(0)"
	pragmaWAL            = "journal_mode(WAL)"
	pragmaQueryOnly      = "query_only(1)"
)

// synchronousMode says when SQLite waits for the disk. In WAL mode, a power failure damages the database in
// neither mode, unless the disk lies about what it has written.
type synchronousMode string

const (
	// syncEveryCommit keeps every committed transaction through a power failure. cluster.db needs this: a
	// change that someone saw accepted must not vanish, and a node must not forget which election it
	// has already claimed. Its writes are rare, so the wait does not matter.
	syncEveryCommit synchronousMode = "synchronous(FULL)"
	// syncAtCheckpoints can lose the latest transactions in a power failure. local.db is written every
	// few minutes and can be lost as a whole, so it spares the SD card instead.
	syncAtCheckpoints synchronousMode = "synchronous(NORMAL)"
)

var (
	// ErrDamaged means that the file is not a usable database.
	ErrDamaged = errors.New("database is damaged")
	// ErrNewerVersion means that a newer minidns has changed the schema of the database.
	ErrNewerVersion = errors.New("database was written by a newer minidns")
)

// Database is one open SQLite database. It is safe for concurrent use.
//
// SQLite allows one writer at a time. All writes share one connection, so writers queue in Go instead of
// failing with SQLITE_BUSY. Reads have their own connections, and neither wait for a writer nor block it.
type Database struct {
	writes *sql.DB
	reads  *sql.DB
}

// ReadPool returns the connections for single queries. They refuse to write.
func (d *Database) ReadPool() *sql.DB {
	return d.reads
}

// InReadTx calls fn with a transaction in which all queries see the database at the same moment. Use it when
// the results of several queries must fit together. Keep it short, because the write-ahead log keeps growing
// while it runs.
func (d *Database) InReadTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	return runInTx(ctx, d.reads, &sql.TxOptions{ReadOnly: true}, fn)
}

// InWriteTx calls fn with a transaction that can write. It commits if fn returns nil, and otherwise leaves
// the database unchanged and returns the error of fn. It never calls fn a second time.
//
// Other writers wait until fn returns. So fn must not wait for the network, and must not call InWriteTx on
// the same database, which would wait for itself until ctx is done.
func (d *Database) InWriteTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	return runInTx(ctx, d.writes, nil, fn)
}

// Close closes the connections. Finish all transactions first.
func (d *Database) Close() error {
	// The last connection to close moves the write-ahead log into the database, so it must be the one
	// that can write.
	return errors.Join(d.reads.Close(), d.writes.Close())
}

func runInTx(ctx context.Context, pool *sql.DB, options *sql.TxOptions, fn func(tx *sql.Tx) error) error {
	tx, err := pool.BeginTx(ctx, options)
	if err != nil {
		return err
	}
	// Does nothing after a commit. Being deferred, it also runs if fn panics, and the panic carries on.
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// openDatabase opens the database at path. It creates the file if it is missing, and applies the migrations
// that it lacks.
func openDatabase(
	ctx context.Context,
	path string,
	synchronous synchronousMode,
	migrations []migration,
) (*Database, error) {
	path, err := filepath.Abs(path) // A file URI has no relative paths.
	if err != nil {
		return nil, err
	}
	database, err := createOrMigrate(ctx, path, synchronous, migrations)
	if isDamage(err) {
		err = fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	return database, err
}

func createOrMigrate(
	ctx context.Context,
	path string,
	synchronous synchronousMode,
	migrations []migration,
) (*Database, error) {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		err = createDatabaseFile(ctx, path, migrations)
	}
	if err != nil {
		return nil, err
	}
	if err := migrateExistingFile(ctx, path, migrations); err != nil {
		return nil, err
	}
	return connect(ctx, path, synchronous)
}

// createDatabaseFile creates a database with all migrations applied. It prepares the file under another name,
// so that a file at path is always complete. An empty one is then known to be damaged, and not taken for a
// new database after a crash.
func createDatabaseFile(ctx context.Context, path string, migrations []migration) error {
	// SQLite could apply a log that was left behind to the new database.
	if _, err := os.Stat(path + walSuffix); err == nil {
		return fmt.Errorf("%w: the file is missing, but its log %s is there", ErrDamaged, path+walSuffix)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	newPath := path + ".new"
	for _, leftover := range []string{newPath, newPath + "-journal"} { // from a crash
		if err := os.Remove(leftover); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	// SQLite would let other users read it, and it will hold secrets. The log gets the same permissions.
	file, err := os.OpenFile(newPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer os.Remove(newPath) // Fails harmlessly once the file has been renamed.
	if err := file.Close(); err != nil {
		return err
	}

	// The file is not in WAL mode yet, so after the last commit all of it is on disk in this one file.
	if err := withMigrationPool(newPath, func(pool *sql.DB) error {
		return applyMigrations(ctx, pool, migrations)
	}); err != nil {
		return err
	}
	if err := os.Rename(newPath, path); err != nil {
		return err
	}
	return syncDirectory(filepath.Dir(path))
}

// syncDirectory makes a rename in the directory survive a power failure.
func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

func migrateExistingFile(ctx context.Context, path string, migrations []migration) error {
	return withMigrationPool(path, func(pool *sql.DB) error {
		version, err := readSchemaVersion(ctx, pool)
		if err != nil {
			return err
		}
		if version == 0 {
			return fmt.Errorf("%w: it has no schema version, so it is empty or not from minidns", ErrDamaged)
		}
		return applyMigrations(ctx, pool, migrations)
	})
}

// withMigrationPool calls fn with a connection for migrations, which does not enforce foreign keys. To change a
// column, SQLite often needs the table to be built again. With foreign keys on, dropping the old table would
// also delete the rows that refer to it, and the setting cannot be changed inside a transaction.
// applyMigration checks the foreign keys instead.
func withMigrationPool(path string, fn func(pool *sql.DB) error) error {
	pool, err := openPool(path, true, pragmaBusyTimeout, pragmaCacheSize, pragmaForeignKeysOff, string(syncEveryCommit))
	if err != nil {
		return err
	}
	pool.SetMaxOpenConns(1)
	return errors.Join(fn(pool), pool.Close())
}

// connect opens the connections that the rest of minidns uses.
func connect(ctx context.Context, path string, synchronous synchronousMode) (*Database, error) {
	writes, err := openPool(
		path,
		true,
		pragmaBusyTimeout,
		pragmaCacheSize,
		pragmaForeignKeysOn,
		pragmaWAL,
		string(synchronous),
	)
	if err != nil {
		return nil, err
	}
	writes.SetMaxOpenConns(1)

	reads, err := openPool(path, false, pragmaBusyTimeout, pragmaCacheSize, pragmaForeignKeysOn, pragmaQueryOnly)
	if err != nil {
		return nil, errors.Join(err, writes.Close())
	}
	reads.SetMaxOpenConns(maxReadConnections)
	reads.SetConnMaxIdleTime(readConnectionIdleTime)

	database := &Database{writes: writes, reads: reads}
	if err := database.checkConnections(ctx); err != nil {
		return nil, errors.Join(err, database.Close())
	}
	return database, nil
}

// checkConnections makes the first connection of each kind, so that a problem shows when minidns starts and
// not at the first change.
func (d *Database) checkConnections(ctx context.Context) error {
	// SQLite may keep the old mode without an error, for example if the file system cannot do WAL.
	// Readers and the writer would then block each other.
	var journalMode string
	if err := d.writes.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		return err
	}
	if journalMode != "wal" {
		return fmt.Errorf("cannot use WAL mode, the journal mode is %q", journalMode)
	}
	_, err := readSchemaVersion(ctx, d.reads)
	return err
}

// openPool prepares connections to the file at path, which must be absolute. The pragmas run in order on each
// connection. The first connection is made when it is needed.
func openPool(path string, canWrite bool, pragmas ...string) (*sql.DB, error) {
	query := url.Values{"_pragma": pragmas}
	if canWrite {
		// Take the write lock when a transaction begins. If a transaction that has already read asks
		// for it later, SQLite may fail at once instead of waiting.
		query.Set("_txlock", "immediate")
	}
	// As a URL, so that a "?" or "%" in the path is not taken for part of the syntax.
	source := url.URL{Scheme: "file", Path: path, RawQuery: query.Encode()}
	return sql.Open("sqlite", source.String())
}

// isDamage reports whether SQLite found that the content of the file is wrong.
func isDamage(err error) bool {
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	if !ok {
		return false
	}
	primaryCode := sqliteErr.Code() & 0xff // The other bits give details.
	return primaryCode == sqlite3.SQLITE_CORRUPT || primaryCode == sqlite3.SQLITE_NOTADB
}
