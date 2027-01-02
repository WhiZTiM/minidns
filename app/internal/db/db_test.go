package db

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func openTestDatabases(t *testing.T, dir string) *Databases {
	t.Helper()
	databases, err := Open(t.Context(), dir, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { databases.Close() })
	return databases
}

// execSQL runs statements on the file at path as another program would, without the checks of Open.
func execSQL(t *testing.T, path, statements string) {
	t.Helper()
	err := withMigrationPool(path, func(pool *sql.DB) error {
		_, err := pool.ExecContext(t.Context(), statements)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func insertPeer(ctx context.Context, tx *sql.Tx, node string) error {
	_, err := tx.ExecContext(
		ctx,
		"INSERT INTO cluster_peer (node, address, connected_at) VALUES (?, '192.0.2.12:6813', 1)",
		node,
	)
	return err
}

func queryInt(t *testing.T, from rowQuerier, query string) int {
	t.Helper()
	var value int
	if err := from.QueryRowContext(t.Context(), query).Scan(&value); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return value
}

func TestOpenCreatesDatabases(t *testing.T) {
	// SQLite is given the path in a URL, where these characters have a meaning.
	dir := filepath.Join(t.TempDir(), "a ?mode=ro&b#c%20d")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	databases := openTestDatabases(t, dir)

	for name, database := range map[string]*Database{"cluster": databases.Cluster, "local": databases.Local} {
		migrations, err := loadMigrations(embeddedMigrations, "migrations/"+name)
		if err != nil {
			t.Fatal(err)
		}
		if got := queryInt(t, database.ReadPool(), "PRAGMA user_version"); got != len(migrations) {
			t.Errorf("%s.db has version %d, want %d", name, got, len(migrations))
		}
		for _, suffix := range []string{"", walSuffix} {
			info, err := os.Stat(filepath.Join(dir, name+".db"+suffix))
			if err != nil {
				t.Fatal(err)
			}
			if mode := info.Mode().Perm(); mode != 0o600 {
				t.Errorf("%s has permissions %o, want 600", info.Name(), mode)
			}
		}
	}

	if err := databases.Close(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Errorf("after closing, the directory holds %v, want only the two databases", entries)
	}
}

func TestReopenKeepsData(t *testing.T) {
	dir := t.TempDir()
	databases := openTestDatabases(t, dir)
	err := databases.Local.InWriteTx(t.Context(), func(tx *sql.Tx) error {
		return insertPeer(t.Context(), tx, "pi-2")
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := databases.Close(); err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{}
	for _, name := range []string{clusterFileName, localFileName} {
		if before[name], err = os.ReadFile(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}

	databases = openTestDatabases(t, dir)
	if got := queryInt(t, databases.Local.ReadPool(), "SELECT count(*) FROM cluster_peer"); got != 1 {
		t.Errorf("%d peers after reopening, want 1", got)
	}
	if err := databases.Close(); err != nil {
		t.Fatal(err)
	}
	for name, content := range before {
		after, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(content, after) {
			t.Errorf("reopening changed %s", name)
		}
	}
}

func TestOpenNeedsDirectory(t *testing.T) {
	_, err := Open(t.Context(), filepath.Join(t.TempDir(), "missing"), slog.New(slog.DiscardHandler))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error = %v, want that the directory does not exist", err)
	}
}

func TestOpenRefusesNewerDatabase(t *testing.T) {
	for _, name := range []string{clusterFileName, localFileName} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			openTestDatabases(t, dir).Close()
			path := filepath.Join(dir, name)
			execSQL(t, path, "PRAGMA user_version = 999")

			_, err := Open(t.Context(), dir, slog.New(slog.DiscardHandler))
			if !errors.Is(err, ErrNewerVersion) || !strings.Contains(err.Error(), "999") {
				t.Errorf("error = %v, want that version 999 is too new", err)
			}
			if _, err := os.Stat(path + damagedSuffix); err == nil {
				t.Error("a newer database was moved aside as if it were damaged")
			}
		})
	}
}

// damages are ways in which a file can be unusable.
var damages = map[string]func(t *testing.T, path string){
	"not a database": func(t *testing.T, path string) {
		writeTestFile(t, path, strings.Repeat("not a database ", 1000))
	},
	"empty": func(t *testing.T, path string) {
		writeTestFile(t, path, "")
	},
	"cut short": func(t *testing.T, path string) {
		if err := os.Truncate(path, 5000); err != nil {
			t.Fatal(err)
		}
	},
	"header only": func(t *testing.T, path string) {
		if err := os.Truncate(path, 100); err != nil {
			t.Fatal(err)
		}
	},
	"schema overwritten": func(t *testing.T, path string) {
		file, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := file.WriteAt(bytes.Repeat([]byte{0xff}, 3996), 100); err != nil {
			t.Fatal(err)
		}
	},
	"negative version": func(t *testing.T, path string) {
		execSQL(t, path, "PRAGMA user_version = -1")
	},
	"missing, but its log is there": func(t *testing.T, path string) {
		if err := os.Rename(path, path+walSuffix); err != nil {
			t.Fatal(err)
		}
	},
}

func TestDamagedConfigIsRefused(t *testing.T) {
	for name, damage := range damages {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			openTestDatabases(t, dir).Close()
			damage(t, filepath.Join(dir, clusterFileName))
			before := readDir(t, dir)

			_, err := Open(t.Context(), dir, slog.New(slog.DiscardHandler))
			if !errors.Is(err, ErrDamaged) {
				t.Errorf("error = %v, want ErrDamaged", err)
			}
			after := readDir(t, dir)
			for file, content := range before {
				if after[file] != content {
					t.Errorf("%s was changed", file)
				}
			}
			if len(after) != len(before) {
				t.Errorf("directory holds %d files, want %d", len(after), len(before))
			}
		})
	}
}

func readDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	contents := map[string]string{}
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		contents[entry.Name()] = string(content)
	}
	return contents
}

func TestDamagedLocalIsReplaced(t *testing.T) {
	for name, damage := range damages {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			openTestDatabases(t, dir).Close()
			path := filepath.Join(dir, localFileName)
			// From an earlier time. The log must not end up beside the new damaged copy.
			writeTestFile(t, path+damagedSuffix, "old")
			writeTestFile(t, path+damagedSuffix+walSuffix, "old")
			damage(t, path)
			before := readDir(t, dir)

			var logged bytes.Buffer
			databases, err := Open(t.Context(), dir, slog.New(slog.NewTextHandler(&logged, nil)))
			if err != nil {
				t.Fatal(err)
			}
			defer databases.Close()
			if got := queryInt(t, databases.Local.ReadPool(), "SELECT count(*) FROM cluster_peer"); got != 0 {
				t.Errorf("new database has %d peers", got)
			}
			if !strings.Contains(logged.String(), "damaged") {
				t.Errorf("logged %q, want a warning", logged.String())
			}
			after := readDir(t, dir)
			for _, suffix := range []string{"", walSuffix} {
				if after[localFileName+damagedSuffix+suffix] != before[localFileName+suffix] {
					t.Errorf("%s was not kept", localFileName+suffix)
				}
			}
		})
	}
}

func TestMissingLocalIsCreated(t *testing.T) {
	dir := t.TempDir()
	databases := openTestDatabases(t, dir)
	err := databases.Cluster.InWriteTx(t.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(t.Context(),
			"INSERT INTO item (type, id, schema, value, rev) VALUES ('zone', 'home.example.com', 1, x'7b7d', 1)")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	databases.Close()
	if err := os.Remove(filepath.Join(dir, localFileName)); err != nil {
		t.Fatal(err)
	}

	databases = openTestDatabases(t, dir)
	if got := queryInt(t, databases.Local.ReadPool(), "SELECT count(*) FROM cluster_peer"); got != 0 {
		t.Errorf("new local.db has %d peers", got)
	}
	if got := queryInt(t, databases.Cluster.ReadPool(), "SELECT count(*) FROM item"); got != 1 {
		t.Errorf("cluster.db has %d items, want 1", got)
	}
}
