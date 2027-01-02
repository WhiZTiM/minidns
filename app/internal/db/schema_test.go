package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// app/sql-schema.sql is the documented schema, and the migrations are what databases really get. This test
// fails if they differ.
func TestMigrationsMatchDocumentedSchema(t *testing.T) {
	documented, err := os.ReadFile(filepath.Join("..", "..", "sql-schema.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cluster", "local"} {
		t.Run(name, func(t *testing.T) {
			migrations, err := loadMigrations(embeddedMigrations, "migrations/"+name)
			if err != nil {
				t.Fatal(err)
			}
			part := schemaPart(t, string(documented), name+".db")

			// The part ends by setting user_version, so loading it shows which version it documents.
			fromDocument, documentedVersion := loadSchema(t, part)
			if documentedVersion != len(migrations) {
				t.Errorf(
					"sql-schema.sql sets user_version = %d for %s.db, but there are %d migrations",
					documentedVersion,
					name,
					len(migrations),
				)
			}

			path := filepath.Join(t.TempDir(), "migrated.db")
			database := openTestDatabase(t, path, migrations)
			fromMigrations, err := describeSchema(t.Context(), database.ReadPool())
			if err != nil {
				t.Fatal(err)
			}
			if len(fromDocument) == 0 {
				t.Fatal("sql-schema.sql has no tables")
			}
			for _, line := range fromDocument {
				if !slices.Contains(fromMigrations, line) {
					t.Errorf("only in sql-schema.sql: %s", line)
				}
			}
			for _, line := range fromMigrations {
				if !slices.Contains(fromDocument, line) {
					t.Errorf("only in the migrations: %s", line)
				}
			}
		})
	}
}

// schemaPart returns the lines of the schema between the markers for the database.
func schemaPart(t *testing.T, schema, fileName string) string {
	t.Helper()
	_, rest, hasStart := strings.Cut(schema, "\n-- >>> "+fileName+"\n")
	part, _, hasEnd := strings.Cut(rest, "\n-- <<< "+fileName+"\n")
	if !hasStart || !hasEnd {
		t.Fatalf("sql-schema.sql has no part for %s", fileName)
	}
	return part
}

// loadSchema runs statements on an empty database and returns its description and its user_version.
func loadSchema(t *testing.T, statements string) ([]string, int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "loaded.db")
	execSQL(t, path, statements)
	pool, err := openPool(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	lines, err := describeSchema(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	return lines, queryInt(t, pool, "PRAGMA user_version")
}

// uncomparedClauses are parts of a table that describeSchema would not notice.
var uncomparedClauses = regexp.MustCompile(`\b(collate|autoincrement|generated|as|conflict|deferrable|match)\b`)

// describeSchema returns one line for each fact about the schema. It does not compare the text of a table,
// because ALTER TABLE leaves another text than a new table with the same columns has. The order of columns
// does not count for the same reason: a migration can only add one at the end.
func describeSchema(ctx context.Context, pool *sql.DB) ([]string, error) {
	var lines []string
	// Checks can only be read from the text. So can the condition of an index, and triggers and views.
	rows, err := pool.QueryContext(ctx, "SELECT type, name, tbl_name, sql FROM sqlite_schema WHERE sql IS NOT NULL")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var objectType, name, table, text string
		if err := rows.Scan(&objectType, &name, &table, &text); err != nil {
			return nil, err
		}
		tokens := sqlTokens(text)
		if objectType != "table" {
			lines = append(lines, fmt.Sprintf("%s %s on %s: %s", objectType, name, table, strings.Join(tokens, " ")))
			continue
		}
		if clause := uncomparedClauses.FindString(strings.Join(tokens, " ")); clause != "" {
			return nil, fmt.Errorf("table %s uses %q: teach describeSchema to compare it first", name, clause)
		}
		for _, check := range checkExpressions(tokens) {
			lines = append(lines, fmt.Sprintf("table %s: check %s", name, check))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Each query returns a table and a description. An index that SQLite makes for a constraint has a
	// number in its name that depends on the order, so the name is left out.
	for _, query := range []string{
		`SELECT name, 'type ' || type || ', strict ' || strict || ', without rowid ' || wr
			FROM pragma_table_list WHERE schema = 'main' AND name NOT LIKE 'sqlite_%'`,
		`SELECT t.name, 'column ' || c.name || ' ' || c.type || ', not null ' || c."notnull"
			|| ', default ' || ifnull(c.dflt_value, 'none') || ', place in primary key ' || c.pk
			FROM sqlite_schema t, pragma_table_xinfo(t.name) c WHERE t.type = 'table'`,
		`SELECT t.name, 'foreign key ' || group_concat(f."from" || ' to ' || f."table" || '.' || ifnull(f."to", 'key'), ', ' ORDER BY f.seq)
			|| ', on update ' || f.on_update || ', on delete ' || f.on_delete
			FROM sqlite_schema t, pragma_foreign_key_list(t.name) f WHERE t.type = 'table' GROUP BY t.name, f.id`,
		`SELECT t.name, 'index from ' || i.origin || ', unique ' || i."unique" || ', partial ' || i.partial || ', columns '
			|| (SELECT group_concat(ifnull(x.name, '?') || ' ' || x.coll || ' desc ' || x."desc", ', ' ORDER BY x.seqno)
				FROM pragma_index_xinfo(i.name) x WHERE x.key)
			FROM sqlite_schema t, pragma_index_list(t.name) i WHERE t.type = 'table'`,
	} {
		described, err := describeTables(ctx, pool, query)
		if err != nil {
			return nil, err
		}
		lines = append(lines, described...)
	}
	return lines, nil
}

func describeTables(ctx context.Context, pool *sql.DB, query string) ([]string, error) {
	rows, err := pool.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var table, description string
		if err := rows.Scan(&table, &description); err != nil {
			return nil, err
		}
		lines = append(lines, fmt.Sprintf("table %s: %s", table, description))
	}
	return lines, rows.Err()
}

// sqlToken matches a comment, a quoted string or name, a word or number, or any other character.
var sqlToken = regexp.MustCompile(`--[^\n]*|(?s:/\*.*?\*/)|'(?:[^']|'')*'|"[^"]*"|\w+|\S`)

// sqlTokens splits SQL into tokens, without comments and without differences that have no meaning.
func sqlTokens(text string) []string {
	var tokens []string
	for _, token := range sqlToken.FindAllString(text, -1) {
		switch {
		case strings.HasPrefix(token, "--"), strings.HasPrefix(token, "/*"):
		case strings.HasPrefix(token, "'"):
			tokens = append(tokens, token)
		default:
			tokens = append(tokens, strings.ToLower(strings.Trim(token, `"`)))
		}
	}
	return tokens
}

// checkExpressions returns what is in the parentheses after each CHECK.
func checkExpressions(tokens []string) []string {
	var expressions []string
	for i, token := range tokens {
		if token != "check" {
			continue
		}
		depth := 0
		for end := i + 1; end < len(tokens); end++ {
			switch tokens[end] {
			case "(":
				depth++
			case ")":
				depth--
			}
			if depth == 0 {
				expressions = append(expressions, strings.Join(tokens[i+1:end+1], " "))
				break // the loop, now that the parentheses are closed
			}
		}
	}
	return expressions
}

const comparedSchema = `
CREATE TABLE parent (id INTEGER PRIMARY KEY) STRICT;
CREATE TABLE child (
  a INTEGER NOT NULL DEFAULT 1 CHECK (a > 0),  -- a comment (with a parenthesis
  b TEXT REFERENCES parent (id) ON DELETE CASCADE,
  UNIQUE (a, b)
) STRICT;
CREATE INDEX child_by_b ON child (b) WHERE b IS NOT NULL;`

// The comparison is only worth something if it notices each kind of difference.
func TestDescribeSchemaNoticesDifferences(t *testing.T) {
	original, _ := loadSchema(t, comparedSchema)
	slices.Sort(original)
	for _, change := range [][2]string{
		{"a INTEGER", "a REAL"},
		{"a INTEGER NOT NULL", "a INTEGER"},
		{"DEFAULT 1", "DEFAULT 2"},
		{"a > 0", "a >= 0"},
		{"CHECK (a > 0)", ""},
		{"CASCADE", "SET NULL"},
		{"UNIQUE (a, b)", "UNIQUE (b, a)"},
		{"UNIQUE (a, b)", "PRIMARY KEY (a, b)"},
		{"UNIQUE (a, b)\n) STRICT", "UNIQUE (a, b)\n)"},
		{"b IS NOT NULL", "b IS NULL"},
		{"child_by_b", "child_by_c"},
		{"  UNIQUE", "  c TEXT, UNIQUE"},
	} {
		changed := strings.Replace(comparedSchema, change[0], change[1], 1)
		if changed == comparedSchema {
			t.Fatalf("%q is not in the schema", change[0])
		}
		lines, _ := loadSchema(t, changed)
		slices.Sort(lines)
		if slices.Equal(lines, original) {
			t.Errorf("replacing %q with %q was not noticed", change[0], change[1])
		}
	}
}

func TestDescribeSchemaIgnoresHowATableWasMade(t *testing.T) {
	original, _ := loadSchema(t, comparedSchema)
	altered, _ := loadSchema(t, `
		CREATE TABLE parent (id INTEGER PRIMARY KEY) STRICT;
		CREATE TABLE old (b TEXT REFERENCES parent (id) ON DELETE CASCADE,
			a INTEGER NOT NULL DEFAULT 1 CHECK ( a>0 ), UNIQUE (a, b)) STRICT;
		ALTER TABLE old RENAME TO child;
		CREATE INDEX child_by_b ON child (b) WHERE b IS NOT NULL;`)
	slices.Sort(original)
	slices.Sort(altered)
	if !slices.Equal(original, altered) {
		t.Errorf("described as\n%s\nwant\n%s", strings.Join(altered, "\n"), strings.Join(original, "\n"))
	}
}
