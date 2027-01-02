-- The first schema of local.db. What each table and column is for is in app/sql-schema.sql.

CREATE TABLE node_state (
  id                INTEGER PRIMARY KEY CHECK (id = 1),
  boot_counter      INTEGER NOT NULL DEFAULT 0 CHECK (boot_counter >= 0),
  highest_term      INTEGER NOT NULL DEFAULT 0 CHECK (highest_term >= 0),
  good_entry        TEXT,
  quarantined_entry TEXT,
  CHECK (quarantined_entry IS NULL OR good_entry IS NOT NULL)
) STRICT;

CREATE TABLE process_start (
  id         INTEGER PRIMARY KEY,
  started_at INTEGER NOT NULL,
  stopped_at INTEGER,
  settled    INTEGER NOT NULL DEFAULT 0 CHECK (settled IN (0, 1))
) STRICT;

CREATE TABLE cluster_peer (
  node         TEXT    PRIMARY KEY,
  address      TEXT    NOT NULL,
  connected_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

CREATE TABLE list_state (
  list            BLOB    PRIMARY KEY CHECK (length(list) = 16),
  status          TEXT    NOT NULL CHECK (status IN ('waiting', 'downloading', 'ready', 'failed')),
  content_hash    BLOB    CHECK (length(content_hash) = 32),
  downloaded_at   INTEGER,
  checked_at      INTEGER,
  etag            TEXT,
  last_modified   TEXT,
  next_attempt_at INTEGER,
  failures        INTEGER NOT NULL DEFAULT 0 CHECK (failures >= 0),
  last_error      TEXT,
  names           INTEGER CHECK (names >= 0),
  duplicates      INTEGER CHECK (duplicates >= 0),
  lines_skipped   TEXT    CHECK (json_valid(lines_skipped)),
  CHECK ((content_hash IS NULL) = (downloaded_at IS NULL)),
  CHECK (status <> 'ready' OR content_hash IS NOT NULL),
  CHECK (status <> 'failed' OR last_error IS NOT NULL)
) STRICT, WITHOUT ROWID;

CREATE TABLE client (
  address         BLOB    PRIMARY KEY CHECK (length(address) = 16),
  first_seen_at   INTEGER NOT NULL,
  last_seen_at    INTEGER NOT NULL,
  queries         INTEGER NOT NULL DEFAULT 0 CHECK (queries >= 0),
  blocked         INTEGER NOT NULL DEFAULT 0,
  name            TEXT    CHECK (length(name) BETWEEN 1 AND 253),
  name_source     TEXT    CHECK (name_source IN ('record', 'reverse_dns')),
  name_checked_at INTEGER,
  CHECK (blocked BETWEEN 0 AND queries),
  CHECK ((name IS NULL) = (name_source IS NULL)),
  CHECK (name IS NULL OR name_checked_at IS NOT NULL)
) STRICT, WITHOUT ROWID;

CREATE INDEX client_by_last_seen ON client (last_seen_at);

CREATE TABLE ts_metric (
  id    INTEGER PRIMARY KEY,
  name  TEXT    NOT NULL CHECK (name <> ''),
  key_1 TEXT    NOT NULL DEFAULT '',
  key_2 TEXT    NOT NULL DEFAULT '',
  UNIQUE (name, key_1, key_2)
) STRICT;

CREATE TABLE ts_sample (
  metric     INTEGER NOT NULL REFERENCES ts_metric (id) ON DELETE CASCADE,
  res_min    INTEGER NOT NULL CHECK (res_min IN (1, 10, 60, 1440)),
  bucket_min INTEGER NOT NULL CHECK (bucket_min >= 0),
  samples    BLOB    NOT NULL CHECK (length(samples) >= 2),
  PRIMARY KEY (metric, res_min, bucket_min)
) STRICT, WITHOUT ROWID;

CREATE TABLE stat_bucket (
  kind       TEXT    NOT NULL CHECK (kind <> ''),
  res_min    INTEGER NOT NULL CHECK (res_min IN (60, 1440)),
  bucket_min INTEGER NOT NULL CHECK (bucket_min >= 0 AND bucket_min % res_min = 0),
  key        TEXT    NOT NULL,
  count      INTEGER NOT NULL CHECK (count > 0),
  over       INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (kind, res_min, bucket_min, key),
  CHECK (over BETWEEN 0 AND count)
) STRICT, WITHOUT ROWID;
