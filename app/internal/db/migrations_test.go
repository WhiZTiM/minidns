package db

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// testMigrations returns migrations with these statements, numbered from 1.
func testMigrations(statements ...string) []migration {
	var migrations []migration
	for i, statement := range statements {
		migrations = append(migrations, migration{version: i + 1, fileName: "test.sql", statements: statement})
	}
	return migrations
}

const createParentAndChild = `
CREATE TABLE parent (id INTEGER PRIMARY KEY) STRICT;
CREATE TABLE child (parent INTEGER NOT NULL REFERENCES parent (id) ON DELETE CASCADE) STRICT;
INSERT INTO parent VALUES (1);
INSERT INTO child VALUES (1);`

func openTestDatabase(t *testing.T, path string, migrations []migration) *Database {
	t.Helper()
	database, err := openDatabase(t.Context(), path, syncEveryCommit, migrations)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func TestPendingMigrationsAreApplied(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	openTestDatabase(t, path, testMigrations(createParentAndChild)).Close()

	database := openTestDatabase(t, path, testMigrations(
		"this one is applied already, so it must not run",
		"ALTER TABLE parent ADD COLUMN name TEXT",
		"UPDATE parent SET name = 'one'",
	))
	if got := queryInt(t, database.ReadPool(), "PRAGMA user_version"); got != 3 {
		t.Errorf("version = %d, want 3", got)
	}
	if got := queryInt(t, database.ReadPool(), "SELECT count(*) FROM parent WHERE name = 'one'"); got != 1 {
		t.Errorf("%d migrated rows, want 1", got)
	}
}

// Building a table again is the usual way to change a column in SQLite.
func TestMigrationCanRebuildReferencedTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	database := openTestDatabase(t, path, testMigrations(createParentAndChild, `
		CREATE TABLE new_parent (id INTEGER PRIMARY KEY CHECK (id > 0)) STRICT;
		INSERT INTO new_parent SELECT id FROM parent;
		DROP TABLE parent;
		ALTER TABLE new_parent RENAME TO parent;`))
	if got := queryInt(t, database.ReadPool(), "SELECT count(*) FROM child"); got != 1 {
		t.Errorf("%d rows still refer to the table, want 1", got)
	}
}

func TestFailingMigrationKeepsLastGoodVersion(t *testing.T) {
	const addName = "ALTER TABLE parent ADD COLUMN name TEXT;"
	for name, failing := range map[string]string{
		"invalid statement":   "CREATE TABLE extra (id INTEGER) STRICT; INSERT INTO missing VALUES (1);",
		"broken foreign key":  "CREATE TABLE extra (id INTEGER) STRICT; DELETE FROM parent;",
		"violated constraint": "CREATE TABLE extra (id INTEGER) STRICT; INSERT INTO parent (id) VALUES (1);",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "test.db")
			openTestDatabase(t, path, testMigrations(createParentAndChild)).Close()

			migrations := testMigrations(createParentAndChild, addName, failing)
			migrations[2].fileName = "0003_failing.sql"
			_, err := openDatabase(t.Context(), path, syncEveryCommit, migrations)
			if err == nil || !strings.Contains(err.Error(), "0003_failing.sql") {
				t.Fatalf("error = %v, want one that names the migration", err)
			}

			// The database is as the second migration left it.
			database := openTestDatabase(t, path, testMigrations(createParentAndChild, addName))
			if got := queryInt(t, database.ReadPool(), "PRAGMA user_version"); got != 2 {
				t.Errorf("version = %d, want 2", got)
			}
			if got := queryInt(t, database.ReadPool(), "SELECT count(*) FROM sqlite_schema WHERE name = 'extra'"); got != 0 {
				t.Error("the failed migration left a table behind")
			}
			if got := queryInt(t, database.ReadPool(), "SELECT count(*) FROM parent WHERE name IS NULL"); got != 1 {
				t.Errorf("%d rows, want 1", got)
			}
		})
	}
}

func TestFailedCreationLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	migrations := testMigrations(createParentAndChild, "not SQL")
	if _, err := openDatabase(t.Context(), path, syncEveryCommit, migrations); err == nil {
		t.Fatal("expected an error")
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := openDatabase(cancelled, path, syncEveryCommit, migrations[:1]); err == nil {
		t.Fatal("expected an error")
	}
	if files := readDir(t, dir); len(files) != 0 {
		t.Errorf("directory holds %d files, want none", len(files))
	}
	openTestDatabase(t, path, migrations[:1])
}

func TestLoadMigrations(t *testing.T) {
	for name, tt := range map[string]struct {
		files   []string
		wantErr string // "" for none
	}{
		"in order":           {files: []string{"0001_initial.sql", "0002_add_name.sql"}},
		"gap":                {files: []string{"0001_initial.sql", "0003_add_name.sql"}, wantErr: "0002"},
		"not from 1":         {files: []string{"0002_add_name.sql"}, wantErr: "0001"},
		"number used twice":  {files: []string{"0001_a.sql", "0001_b.sql"}, wantErr: "0002"},
		"wrong name":         {files: []string{"0001_initial.sql", "2_add_name.sql"}, wantErr: "2_add_name.sql"},
		"other file":         {files: []string{"0001_initial.sql", "notes.txt"}, wantErr: "notes.txt"},
		"no migrations here": {files: []string{"../other/0001_initial.sql"}, wantErr: "not exist"},
	} {
		t.Run(name, func(t *testing.T) {
			files := fstest.MapFS{}
			for _, file := range tt.files {
				files[filepath.Join("test", file)] = &fstest.MapFile{Data: []byte("SELECT 1")}
			}
			migrations, err := loadMigrations(files, "test")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %v, want one that contains %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := []migration{{1, tt.files[0], "SELECT 1"}, {2, tt.files[1], "SELECT 1"}}
			if !slices.Equal(migrations, want) {
				t.Errorf("migrations = %v, want %v", migrations, want)
			}
		})
	}
}
