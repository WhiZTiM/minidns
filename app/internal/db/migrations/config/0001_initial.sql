-- The first schema of config.db. What each table and column is for is in app/sql-schema.sql.

CREATE TABLE item (
  type   TEXT    NOT NULL CHECK (type <> ''),
  id     TEXT    NOT NULL,
  schema INTEGER NOT NULL CHECK (schema >= 1),
  value  BLOB    NOT NULL CHECK (length(value) <= 65536),
  rev    INTEGER NOT NULL CHECK (rev >= 1),
  PRIMARY KEY (type, id)
) STRICT, WITHOUT ROWID;

CREATE TABLE item_index (
  name TEXT NOT NULL,
  key  TEXT NOT NULL,
  type TEXT NOT NULL,
  id   TEXT NOT NULL,
  PRIMARY KEY (name, key, type, id)
) STRICT, WITHOUT ROWID;

CREATE INDEX item_index_by_item ON item_index (type, id);

CREATE TABLE changeset (
  seq            INTEGER PRIMARY KEY CHECK (seq >= 1),
  id             TEXT    NOT NULL UNIQUE,
  chain          BLOB    NOT NULL CHECK (length(chain) = 32),
  term           INTEGER NOT NULL CHECK (term >= 1),
  primary_id     TEXT    NOT NULL,
  kind           TEXT    NOT NULL
                 CHECK (kind IN ('user', 'system', 'revert', 'replay', 'aside', 'discard')),
  replays        TEXT,
  reverts        TEXT,
  created_at     INTEGER NOT NULL,
  author         TEXT,
  author_address BLOB CHECK (length(author_address) = 16),
  via_node       TEXT,
  summary        TEXT    NOT NULL,
  idempotency    TEXT,
  CHECK (kind <> 'user' OR author IS NOT NULL),
  CHECK ((kind IN ('replay', 'aside', 'discard')) = (replays IS NOT NULL)),
  CHECK ((kind = 'revert') = (reverts IS NOT NULL))
) STRICT;

CREATE INDEX changeset_by_idempotency ON changeset (idempotency) WHERE idempotency IS NOT NULL;

CREATE INDEX changeset_by_replays ON changeset (replays) WHERE replays IS NOT NULL;

CREATE INDEX changeset_by_reverts ON changeset (reverts) WHERE reverts IS NOT NULL;

CREATE TABLE changeset_change (
  seq           INTEGER NOT NULL REFERENCES changeset (seq) ON DELETE CASCADE,
  item_type     TEXT    NOT NULL,
  item_id       TEXT    NOT NULL,
  before_schema INTEGER,
  before        BLOB    CHECK (length(before) <= 65536),
  after_schema  INTEGER,
  after         BLOB    CHECK (length(after) <= 65536),
  PRIMARY KEY (seq, item_type, item_id),
  CHECK ((before IS NULL) = (before_schema IS NULL)),
  CHECK ((after IS NULL) = (after_schema IS NULL)),
  CHECK (before IS NOT NULL OR after IS NOT NULL)
) STRICT, WITHOUT ROWID;

CREATE TABLE cluster_set_aside (
  seq             INTEGER NOT NULL REFERENCES changeset (seq) ON DELETE CASCADE,
  item_type       TEXT    NOT NULL,
  item_id         TEXT    NOT NULL,
  reason          TEXT    NOT NULL
                  CHECK (reason IN ('changed_since', 'invalid', 'depends', 'membership', 'too_old')),
  expected_schema INTEGER,
  expected        BLOB    CHECK (length(expected) <= 65536),
  wanted_schema   INTEGER,
  wanted          BLOB    CHECK (length(wanted) <= 65536),
  PRIMARY KEY (seq, item_type, item_id),
  CHECK ((expected IS NULL) = (expected_schema IS NULL)),
  CHECK ((wanted IS NULL) = (wanted_schema IS NULL))
) STRICT, WITHOUT ROWID;

CREATE TABLE cluster_outbox (
  id        TEXT    PRIMARY KEY,
  position  INTEGER NOT NULL UNIQUE,
  changeset BLOB    NOT NULL
) STRICT, WITHOUT ROWID;

CREATE TABLE cluster_node_state (
  id            INTEGER PRIMARY KEY CHECK (id = 1),
  node          TEXT    NOT NULL,
  boot_counter  INTEGER NOT NULL DEFAULT 0 CHECK (boot_counter >= 0),
  highest_term  INTEGER NOT NULL DEFAULT 0 CHECK (highest_term >= 0),
  changes_from  INTEGER NOT NULL DEFAULT 1 CHECK (changes_from >= 1),
  index_version INTEGER NOT NULL DEFAULT 0 CHECK (index_version >= 0)
) STRICT;
