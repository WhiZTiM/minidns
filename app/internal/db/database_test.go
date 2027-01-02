package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestPragmasOfEveryConnection(t *testing.T) {
	databases := openTestDatabases(t, t.TempDir())
	const fullSync, normalSync = 2, 1
	for name, tt := range map[string]struct {
		pool        *sql.DB
		connections int
		synchronous int // 0: read connections do not write, so it does not matter
	}{
		"cluster writes": {databases.Cluster.writes, 1, fullSync},
		"cluster reads":  {databases.Cluster.reads, maxReadConnections, 0},
		"local writes":   {databases.Local.writes, 1, normalSync},
		"local reads":    {databases.Local.reads, maxReadConnections, 0},
	} {
		t.Run(name, func(t *testing.T) {
			// Holding each connection makes the pool open the next one.
			for range tt.connections {
				conn, err := tt.pool.Conn(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				if got := queryInt(t, conn, "PRAGMA foreign_keys"); got != 1 {
					t.Errorf("foreign_keys = %d, want 1", got)
				}
				if got := queryInt(t, conn, "PRAGMA busy_timeout"); got != 5000 {
					t.Errorf("busy_timeout = %d, want 5000", got)
				}
				if got := queryInt(t, conn, "PRAGMA synchronous"); tt.synchronous != 0 && got != tt.synchronous {
					t.Errorf("synchronous = %d, want %d", got, tt.synchronous)
				}
				var journalMode string
				if err := conn.QueryRowContext(t.Context(), "PRAGMA journal_mode").Scan(&journalMode); err != nil {
					t.Fatal(err)
				}
				if journalMode != "wal" {
					t.Errorf("journal_mode = %q, want wal", journalMode)
				}
			}
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
			defer cancel()
			if conn, err := tt.pool.Conn(ctx); err == nil {
				conn.Close()
				t.Errorf("the pool opened more than %d connections", tt.connections)
			}
		})
	}
}

func TestForeignKeyViolationFails(t *testing.T) {
	// ts_sample refers to ts_metric, and no metric 42 exists.
	local := openTestDatabases(t, t.TempDir()).Local
	err := local.InWriteTx(t.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(t.Context(),
			"INSERT INTO ts_sample (metric, res_min, bucket_min, samples) VALUES (42, 1, 0, x'0100')")
		return err
	})
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	if !ok || sqliteErr.Code() != sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY {
		t.Errorf("error = %v, want a foreign key violation", err)
	}
}

func TestReadsCannotWrite(t *testing.T) {
	local := openTestDatabases(t, t.TempDir()).Local
	insert := func(tx *sql.Tx) error { return insertPeer(t.Context(), tx, "pi-2") }
	if err := local.InReadTx(t.Context(), insert); err == nil {
		t.Error("a read transaction could write")
	}
}

func TestReadTxSeesOneMoment(t *testing.T) {
	local := openTestDatabases(t, t.TempDir()).Local
	const countPeers = "SELECT count(*) FROM cluster_peer"
	err := local.InReadTx(t.Context(), func(readTx *sql.Tx) error {
		before := queryInt(t, readTx, countPeers)
		if err := local.InWriteTx(t.Context(), func(tx *sql.Tx) error {
			return insertPeer(t.Context(), tx, "pi-2")
		}); err != nil {
			return err
		}
		if after := queryInt(t, readTx, countPeers); after != before {
			t.Errorf("count changed from %d to %d within a read transaction", before, after)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := queryInt(t, local.ReadPool(), countPeers); got != 1 {
		t.Errorf("%d peers after the transactions, want 1", got)
	}
}

func TestWriteTxRollsBack(t *testing.T) {
	errStop := errors.New("stop")
	for name, tt := range map[string]struct {
		run       func(ctx context.Context, cancel func(), tx *sql.Tx) error
		wantErr   error
		wantPanic any
	}{
		"error": {
			run:     func(context.Context, func(), *sql.Tx) error { return errStop },
			wantErr: errStop,
		},
		"panic": {
			run:       func(context.Context, func(), *sql.Tx) error { panic("test panic") },
			wantPanic: "test panic",
		},
		"cancelled": {
			run: func(_ context.Context, cancel func(), _ *sql.Tx) error {
				cancel()
				return nil
			},
			wantErr: context.Canceled,
		},
	} {
		t.Run(name, func(t *testing.T) {
			local := openTestDatabases(t, t.TempDir()).Local
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			calls := 0
			var err error
			var panicked any
			func() {
				defer func() { panicked = recover() }()
				err = local.InWriteTx(ctx, func(tx *sql.Tx) error {
					calls++
					if err := insertPeer(ctx, tx, "pi-2"); err != nil {
						return err
					}
					return tt.run(ctx, cancel, tx)
				})
			}()
			if !errors.Is(err, tt.wantErr) || panicked != tt.wantPanic {
				t.Errorf("error = %v, panic = %v, want %v and %v", err, panicked, tt.wantErr, tt.wantPanic)
			}
			if calls != 1 {
				t.Errorf("function was called %d times, want once", calls)
			}
			// The only write connection must still work, and must not hold the old transaction.
			if err := local.InWriteTx(t.Context(), func(tx *sql.Tx) error {
				return insertPeer(t.Context(), tx, "pi-3")
			}); err != nil {
				t.Fatal(err)
			}
			if got := queryInt(t, local.ReadPool(), "SELECT count(*) FROM cluster_peer"); got != 1 {
				t.Errorf("%d peers, want only the later one", got)
			}
		})
	}
}

// Two of the writers use the same handle, and two open the files again, as a second process would.
func TestConcurrentWriters(t *testing.T) {
	dir := t.TempDir()
	first := openTestDatabases(t, dir).Local
	second := openTestDatabases(t, dir).Local
	const writesEach = 50

	var writers sync.WaitGroup
	for i, local := range []*Database{first, first, second, second} {
		writers.Go(func() {
			for n := range writesEach {
				err := local.InWriteTx(t.Context(), func(tx *sql.Tx) error {
					// Reading first is what fails with SQLITE_BUSY if the lock is not taken at the start.
					var count int
					query := "SELECT count(*) FROM cluster_peer"
					if err := tx.QueryRowContext(t.Context(), query).Scan(&count); err != nil {
						return err
					}
					return insertPeer(t.Context(), tx, fmt.Sprintf("pi-%d-%d", i, n))
				})
				if err != nil {
					t.Errorf("writer %d: %v", i, err)
					return
				}
				var count int
				query := "SELECT count(*) FROM cluster_peer"
				if err := local.ReadPool().QueryRowContext(t.Context(), query).Scan(&count); err != nil {
					t.Errorf("reader %d: %v", i, err)
					return
				}
			}
		})
	}
	writers.Wait()
	if got := queryInt(t, first.ReadPool(), "SELECT count(*) FROM cluster_peer"); got != 4*writesEach {
		t.Errorf("%d peers, want %d", got, 4*writesEach)
	}
}
