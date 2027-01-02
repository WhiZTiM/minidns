-- The first schema of cluster.db. What each table and column is for is in app/sql-schema.sql.

CREATE TABLE item (
  type   TEXT    NOT NULL CHECK (type <> ''),
  id     TEXT    NOT NULL,
  schema INTEGER NOT NULL CHECK (schema >= 1),
  value  BLOB    NOT NULL,
  rev    INTEGER NOT NULL CHECK (rev >= 1),
  PRIMARY KEY (type, id)
) STRICT, WITHOUT ROWID;

CREATE TABLE journal (
  seq     INTEGER PRIMARY KEY CHECK (seq >= 1),
  id      TEXT    NOT NULL UNIQUE,
  chain   BLOB    NOT NULL CHECK (length(chain) = 32),
  head    BLOB    NOT NULL,
  changes BLOB
) STRICT;
