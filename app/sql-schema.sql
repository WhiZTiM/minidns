-- minidns: SQLite schema, third draft for review. Nothing in the code uses it yet.
--
-- This draft follows docs/agent-research/2026-12-31-006-cluster-design-simpler.md, design B. It
-- departs from RFC 0006, which still describes version vectors and siblings. Until an ADR is
-- accepted and that RFC is revised, treat the cluster parts here as a proposal.
--
-- CONTENTS
--
--   config.db      configuration, the same on every node once they have synced
--     1. Items                    item, and the catalogue of item types; item_index
--     2. The journal              changeset, changeset_change
--     3. Cluster                  cluster_set_aside, cluster_outbox, cluster_node_state
--   local.db       this node's own state, never synced, safe to delete
--     4. Recovery                 last_known_good, process_start
--     5. Cluster                  cluster_peer
--     6. Blocklist downloads      list_state
--     7. Clients seen             client
--     8. Statistics               ts_metric, ts_sample, stat_bucket
--
-- THE IDEA. SQLite is used for what it is good at here: storing items in transactions, and keeping
-- history that is read in order. It does not hold a second, typed copy of the configuration. Every
-- configured item, from a zone to a user, is one row of item, with its content as JSON. The typed
-- form is the snapshot that Go builds in memory, which the query path needs anyway. Go validates
-- it, checks its references, and lists, filters and pages it for the API. A home has hundreds of
-- items, or a few thousand.
--
-- What the API needs to find quickly is in one generic table, item_index, which points back at
-- items and holds no content of its own. The items are the authority, and the index is rebuilt from them.
--
-- HOW NODES STAY THE SAME. Only the primary accepts changes. Each accepted change is a changeset: one
-- entry in a journal that has a single order. The items are what you get by applying the journal.
--   * A standby asks the primary for the changesets after its own last one and applies them in order.
--     If the primary no longer keeps that part of the journal, the standby takes a whole copy.
--   * Two nodes compare the seq and chain of their last changeset. Equal means the same history.
--   * After a split in which both sides had a primary, the two journals part ways at some changeset.
--     One node stays primary. The other moves its changesets after that point to cluster_outbox,
--     takes the primary's history, and hands the outbox to the primary to replay.
--   * To replay a changeset is to make the same change again through the ordinary, validated write
--     path, on the condition that every item it touched is still as that change found it. If so, it
--     becomes a new changeset. If not, it is set aside (cluster_set_aside) for a person to apply or
--     discard. No change is dropped without a record.
-- Nodes never merge items. There are no version vectors, no two versions of one item, and no markers
-- for deleted items.
--
-- LOADING. Each database is the part between its ">>>" and "<<<" lines. To load one part:
--   sed -n '/^-- >>> config.db/,/^-- <<< config.db/p' sql-schema.sql | sqlite3 config.db
-- Table names are unique across the parts, so the whole file also loads into one database.
--
-- MARKS
--   [MVP], [v1], [v2]   the phase in RFC 0002 that first needs the table or item type
--   replicated          sent to other nodes by sync
--   derived             worked out from the items on each node, not sent itself
--   local               belongs to this node only
--   SECRET              never returned by the API, never logged, left out of an admin's export
--   SENSITIVE           may hold a credential: shown to those who may edit it, never logged
--   PRIVATE             shows what people in the house do
--
-- HOW VALUES ARE STORED IN COLUMNS
--   Time       INTEGER, Unix milliseconds in UTC, in columns that end in _at. For display and expiry
--              only. Never for deciding which write is newer: small boards often have a wrong clock.
--   Boolean    INTEGER, 0 or 1.
--   Address    BLOB of 16 bytes, as netip.Addr.As16 gives it. IPv4 is stored as ::ffff:a.b.c.d, and
--              the IPv6 zone is dropped. Byte order is address order, so BETWEEN finds a range.
--   Digest     BLOB of 32 bytes, SHA-256. A node ID is one in hexadecimal TEXT.
--   List       BLOB of 16 bytes, a blocklist.SubscriptionID: the start of the SHA-256 of the list's
--              URL. Safe to log, unlike the URL.
-- How values are written inside an item's JSON is with the catalogue in section 1.
--
-- RULES
--   * Tables about the cluster start with cluster_.
--   * Tables are STRICT. Those with a natural key are WITHOUT ROWID, to store the key once.
--   * A CHECK catches what would fail silently later. Full validation is in Go, which can explain
--     the problem.
--   * An index exists only for a query named beside it. Tables of a few dozen rows have none.
--
-- EVERY CONNECTION must run: PRAGMA foreign_keys = ON. Each database is in WAL mode, with one
-- connection for writes. The schema version is PRAGMA user_version, set at the end of each part.
--
-- NOT HERE, on purpose
--   Blocked names     compiled files of hashes (RFC 0011, internal/blocklist), one for blocklists and
--                     one for allowlists. The normalised lists are files too, named by their hash.
--   Query log         recent entries in memory, optional size-capped files (RFC 0003, 0004)
--   Sessions          signed cookies, checked with a session_signing_key item (RFC 0013)
--   Health, upstream state, DNS cache, login attempts, setup code    memory only
--   Listen addresses, cluster key, node private key                  files (RFC 0004)
--   Names learned for clients from DHCP, mDNS or reverse DNS         no RFC asks for them yet


-- >>> config.db

-- ================================================================================================
-- 1. Items
-- ================================================================================================

-- TABLE item                                                              [MVP] replicated, SECRET
--
-- What it is. The configuration itself. Each row is one thing that someone configured: a zone, a
-- DNS record, an upstream server, a blocklist subscription, a setting, a user. type says which kind
-- of thing, id names it, and value holds its content as JSON. The kinds and their JSON are listed in
-- the catalogue below this table.
--
-- What it is for. When minidns starts, and after every change, Go reads these rows and builds the
-- typed form in memory that answers DNS queries and serves the API. Nothing else is the
-- configuration: delete a row here and the thing is gone.
--
-- Example. The address of a NAS, last changed by changeset 42:
--   type 'record', id '1/nas.home.example.com', schema 1, rev 42,
--   value {"ttl": 300, "answers": [{"action": "values", "values": ["192.0.2.10"]}]}
--
-- Who writes it. Always together with the changeset that changed it, in one transaction: the primary
-- when it accepts a change, a standby when it applies one. A deleted item has no row.
--
-- Good to know.
--   * SECRET: value holds password hashes, token hashes and signing keys.
--   * A standby stores a value as it was sent, even of a type or schema it does not know, and passes
--     it on. Only the primary validates, before it accepts. So the limits below are only those that
--     every version of minidns shares.
CREATE TABLE item (
  type   TEXT    NOT NULL CHECK (type <> ''),              -- from the catalogue below
  id     TEXT    NOT NULL,                                 -- the item's natural key
  schema INTEGER NOT NULL CHECK (schema >= 1),             -- format of value, for this type
  value  BLOB    NOT NULL CHECK (length(value) <= 65536),  -- JSON, byte for byte as sent
  -- The seq of the changeset that last wrote it. The API gives it out as the ETag, and a write that
  -- names another rev is refused: someone else changed the item in between.
  rev    INTEGER NOT NULL CHECK (rev >= 1),
  PRIMARY KEY (type, id)
) STRICT, WITHOUT ROWID;

-- THE CATALOGUE. Each type, the parts of its id, and its value. The Go type for each is the
-- definition, once it exists.
--
-- An id with several parts joins them with '/', so no key, name or domain may contain one. An empty
-- part stands for "everyone" or the root. This spelling is a proposal.
--
-- Inside a value, everything is written as the API and an export show it:
--   Address, prefix   printed: "192.0.2.10", "2001:db8::/32"
--   Domain            lower case, ASCII (punycode) form, no final dot. "" is the root
--   Duration, size    with the unit: "2s", "64KiB"
--   Digest            hexadecimal.  Key material: base64.  Time: Unix milliseconds
--   Optional field    left out, not null
--
--   DNS
--   zone                 [MVP]  id: name
--                        { "unlisted": "forward" | "not_found" }      for names without records
--   record               [MVP]  id: type number / name, with "*." in front for a wildcard
--                               such as "1/nas.home.example.com", "28/*.home.example.com"
--                        { "ttl": 300,                                seconds, 0 to 2147483647
--                          "answers": [                               tried in order, first that fits
--                            { "action": "values" | "nodata" | "nxdomain" | "forward",
--                              "values": ["192.0.2.10"],              as in a zone file. Only for "values"
--                              "clients": [{"group": "vpn"}, {"prefix": "192.0.2.0/24"}] } ] }
--                                                                     [v1] left out means everyone
--                        Its zone is not stored: it is the longest zone that the name falls under.
--   filter_entry         [MVP]  id: name / 0 or 1 for "and subdomains" / client group
--                        { "kind": "block" | "allow" }                by hand, wins over every list
--
--   Clients
--   client_group         [v1]   id: key, chosen once and never changed
--                        { "name": "Guests", "prefixes": ["192.0.2.0/24"] }
--   client_label         [v1]   id: address.  PRIVATE.  A proposal, in no RFC yet
--                        { "name": "Living room TV" }
--
--   Upstreams
--   upstream             [MVP]  id: key
--                        { "protocol": "plain" | "dot" | "doh",       plain: UDP, then TCP
--                          "host": "dns.example.com", "port": 853,
--                          "path": "/dns-query",                      doh only. SENSITIVE
--                          "server_name": "...",                      name in the certificate, if not host
--                          "root_ca_pem": "...",                      trusted instead of the system's
--                          "bootstrap": ["192.0.2.53"] }              [v1] if host is a name
--   upstream_group       [MVP]  id: key
--                        { "name": "Default",
--                          "strategy": "fastest" | "failover" | "race" | "rotate",
--                          "upstreams": ["quad9", "isp"] }            in the order "failover" follows
--   routing_rule         [v1]   id: domain / client group
--                        { "upstream_group": "vpn-dns" }              for the domain and all below it
--
--   Blocklists
--   list_subscription    [MVP]  id: the URL.  SENSITIVE: it may contain a token
--                        { "name": "...", "kind": "block" | "allow", "enabled": true,
--                          "refresh": "24h",
--                          "scope": "everyone" | "groups",
--                          "groups": ["kids"] }                       [v1] left out of "everyone", or
--                                                                     the only ones in "groups". Never
--                                                                     empty: that must not mean everyone
--   list_manifest        [v2]   id: the list's SubscriptionID, hexadecimal.  Written by the primary
--                        { "content_hash": "...", "size_bytes": 0, "entry_count": 0, "fetched_at": 0 }
--
--   Settings and cluster
--   setting              [MVP]  id: key, see the list below
--                        { "value": "2s" }
--   setting_override     [v2]   id: node ID / key
--                        { "value": "1MB" }                           for one node, wins over setting
--   cluster              [v2]   id: "cluster".  Absent: this node was never in a cluster
--                        { "cluster_id": "..." }
--   cluster_member       [v2]   id: node ID
--                        { "name": "pi-2", "weight": 10, "address": "pi-2.home.example.com:6813" }
--   safe_mode            [v1]   id: "safe_mode".  Exists while safe mode is on
--                        { "entered_at": 0, "node": "...", "assertion": "dns.upstream.any",
--                          "revert_changeset": "..." }
--
--   Users.  All SECRET in part
--   user                 [MVP]  id: name.  The MVP has only the root user
--                        { "role": "viewer" | "editor" | "admin" | "root",
--                          "password_hash": "$...",                   SECRET. Slow and salted
--                          "password_reset": false }                  set by a reset from the shell
--   api_token            [v1]   id: token ID
--                        { "user": "alice", "name": "ansible", "role": "editor",
--                          "token_hash": "...",                       SECRET. SHA-256, a token is random
--                          "expires_at": 0 }
--   session_signing_key  [MVP]  id: key ID
--                        { "key": "...", "created_at": 0 }            SECRET, and not a hash
--
-- SETTINGS. A default is never stored, so that a release can improve it. Go declares each key with
-- its type, bounds, default and scope. Keys that RFC 0004 does not list are proposals.
--
--   Key                              Default    From
--   dns.upstream.timeout             2s         resolver.attemptTimeout
--   dns.upstream.attempts            2          resolver.forwardAttempts
--   dns.upstream.default             default    RFC 0004, an upstream_group key
--   dns.ratelimit.rate               100        ratelimiter, queries per second for each client
--   dns.ratelimit.burst              1000       ratelimiter
--   dns.cache.size                   auto       RFC 0004
--   dns.block.response               zero_ip    RFC 0010, the other choice is nxdomain
--   dns.block.ttl                    10s        RFC 0010
--   dns.blocklist.storage            auto       RFC 0004
--   sys.download.buffer_size         64KiB      blocklist.downloadBufferSize
--   sys.download.max_size            128MiB     blocklist.maxListSize
--   sys.download.stall_timeout       30s        blocklist.stallTimeout
--   sys.download.timeout             10m        blocklist.downloadTimeout
--   cluster.heartbeat.interval       2s         RFC 0005
--   safe_mode.probation              60s        RFC 0007
--   clients.retention                30d        proposed, see client in local.db
--   stats.top.size                   25         proposed, see stat_bucket. From 10 to 255

-- TABLE item_index                                                              [v1] derived
--
-- What it is. A lookup table for the API. Each row says "the item (type, id) can be found under
-- this key in this index". It holds no content, only pointers to rows of item.
--
-- What it is for. Questions that would otherwise mean reading every item: "the records of this
-- zone, 50 at a time, in order of name", "what points at 192.0.2.10?", "may this client group be
-- deleted, or does something still use it?". The API finds the ids here and then takes the items
-- from memory. The DNS query path never reads this table.
--
-- Example. The record above appears twice: once to be listed in its zone, once under its address.
--   name 'record.by_zone',  key 'home.example.com/nas', type 'record', id '1/nas.home.example.com'
--   name 'record.by_value', key '192.0.2.10',           type 'record', id '1/nas.home.example.com'
--
-- The indexes expected so far. Go declares each one as a function from an item to its keys, so a new
-- index needs no change to this table. One is added when the query that needs it exists.
--
--   Index                 Key                        For
--   record.by_zone        zone, then name            paging through a zone in order of name
--   record.by_value       each value of each answer  "what points at 192.0.2.10?"
--   ref.client_group      group key                  what uses a group, before it is deleted
--   ref.upstream          upstream key               the same, for the groups it is in
--   ref.upstream_group    group key                  the same, for routing rules and the default
--   api_token.by_user     user name                  a user's tokens
--
-- Why it can be trusted to stay a copy. item is the authority, and these rules keep it so:
--   * Written in the same transaction as the items, by deleting the rows of each item that changed
--     and inserting its new ones.
--   * It cannot make that transaction fail: no foreign keys, and no CHECK that data could break.
--   * An item of an unknown type or schema has no rows.
--   * Never a SECRET or SENSITIVE field as a key. A key is a copy, and copies are what leak.
--   * A wrong row can show a wrong list in the UI and nothing more, because only the API reads it.
--   * Rebuilt whole when cluster_node_state.index_version is not the number in the binary, and when
--     a check against the items finds a difference: delete every row, then insert from the items.
CREATE TABLE item_index (
  name TEXT NOT NULL,                       -- which index
  key  TEXT NOT NULL,                       -- parts joined as Go decides, so that they sort
  type TEXT NOT NULL,                       -- type and id are the item
  id   TEXT NOT NULL,
  PRIMARY KEY (name, key, type, id)         -- one index over a range of keys, in order
) STRICT, WITHOUT ROWID;
-- For replacing the rows of one item.
CREATE INDEX item_index_by_item ON item_index (type, id);

-- ================================================================================================
-- 2. The journal
--
-- Every change to the items, in the one order in which the primary accepted them. It is what
-- standbys follow, what the audit page shows, what a revert works from, and what tells two nodes
-- whether they hold the same history.
-- ================================================================================================

-- TABLE changeset                                                             [MVP] replicated
--
-- What it is. The journal: one row for every change that the primary accepted, in the order in
-- which it accepted them. A row says who changed something, when, through which node, and gives a
-- one-line summary. What exactly changed is in changeset_change.
--
-- What it is for.
--   * Sync. A standby asks for the rows after its own last seq and applies them in order.
--   * Comparing nodes. The same seq and chain on two nodes means the same history.
--   * The audit page: "ada added nas.home.example.com, 3 minutes ago, on pi-2".
--   * Undo, and recognising a request that a client sent twice.
--
-- Example. Changeset 42, made by ada through pi-2 while pi-1 was the primary in term 7:
--   seq 42, id 'k3f9...', term 7, primary_id (pi-1's ID), kind 'user', author 'ada',
--   via_node (pi-2's ID), summary 'Add nas.home.example.com'
--
-- Who writes it. The primary, once for each accepted change. Standbys copy the rows as they are. A
-- row is never changed afterwards. What happened to a changeset later is said by a later row that
-- names it:
--   reverted           a 'revert' whose reverts is its id
--   set aside, open    an 'aside' whose replays is its id, with no later 'replay' or 'discard' that
--                      has the same replays
--
-- The kinds.
--   kind      Made when
--   user      a person or a token changed something through the API
--   system    minidns changed something itself, such as a list_manifest after a download
--   revert    a changeset was undone, by a person or by safe mode (RFC 0007)
--   replay    a changeset from another history was made again here, with its first author and time.
--             Also when a person chooses "apply anyway" for one that was set aside
--   aside     a changeset from another history could not be made again. It changes no item: its rows
--             are in cluster_set_aside
--   discard   a person decided that a set-aside changeset is not wanted. It changes no item
-- "Another history" is what a node wrote while it was the primary on the other side of a split.
--
-- Good to know. Whether a changeset is still in probation (RFC 0007) is not stored here. Each node
-- knows it about itself: it is every changeset after the one named in last_known_good, in local.db.
CREATE TABLE changeset (
  -- The place in the history, the same on every node. After a split a node gives up its own
  -- changesets from the point where the histories parted, and the primary's take those numbers.
  seq            INTEGER PRIMARY KEY CHECK (seq >= 1),
  id             TEXT    NOT NULL UNIQUE,   -- random. Stays the same when the changeset is replayed
  -- SHA-256 of the chain of the changeset before and this id. Two nodes with the same seq and chain
  -- hold the same history up to there, so the last one they share is found by comparing a few.
  chain          BLOB    NOT NULL CHECK (length(chain) = 32),
  term           INTEGER NOT NULL CHECK (term >= 1),  -- the election that made primary_id the primary
  primary_id     TEXT    NOT NULL,          -- node that accepted it
  kind           TEXT    NOT NULL
                 CHECK (kind IN ('user', 'system', 'revert', 'replay', 'aside', 'discard')),
  replays        TEXT,                      -- id of the changeset from the other history
  reverts        TEXT,                      -- id of the changeset that is undone
  created_at     INTEGER NOT NULL,          -- for a replay: when the first one was made
  author         TEXT,                      -- user name, kept after the user is deleted. NULL: system
  author_address BLOB CHECK (length(author_address) = 16),   -- PRIVATE
  via_node       TEXT,                      -- node that the user was connected to
  summary        TEXT    NOT NULL,
  -- Not UNIQUE: Go looks it up and answers a retry with the first result.
  idempotency    TEXT,
  CHECK (kind <> 'user' OR author IS NOT NULL),
  CHECK ((kind IN ('replay', 'aside', 'discard')) = (replays IS NOT NULL)),
  CHECK ((kind = 'revert') = (reverts IS NOT NULL))
) STRICT;
-- For recognising a retried request.
CREATE INDEX changeset_by_idempotency ON changeset (idempotency) WHERE idempotency IS NOT NULL;
-- For "was this one replayed, set aside or discarded already?", which makes a second replay harmless.
CREATE INDEX changeset_by_replays ON changeset (replays) WHERE replays IS NOT NULL;
-- For "was this one reverted?".
CREATE INDEX changeset_by_reverts ON changeset (reverts) WHERE reverts IS NOT NULL;

-- TABLE changeset_change                                              [MVP] replicated, SECRET
--
-- What it is. The detail of a changeset: one row for each item that it created, changed or deleted,
-- with the item's value before and after.
--
-- What it is for.
--   * after is what a standby writes into item when it applies the changeset.
--   * before is what an undo puts back.
--   * before is also the test when a changeset is replayed after a split: the change is made again
--     only if the item is still as before says.
--   * Together they are the "what changed" view of the audit page.
--
-- Example. Changeset 57 moved the NAS to another address:
--   seq 57, item_type 'record', item_id '1/nas.home.example.com',
--   before {... "values": ["192.0.2.10"] ...},  after {... "values": ["192.0.2.11"] ...}
-- A new item has no before, and a deleted item has no after.
--
-- Good to know. One row for each item, so that an import of thousands of records stays in small
-- pieces. SECRET: before and after hold the same data as item.value.
CREATE TABLE changeset_change (
  seq           INTEGER NOT NULL REFERENCES changeset (seq) ON DELETE CASCADE,
  item_type     TEXT    NOT NULL,
  item_id       TEXT    NOT NULL,
  before_schema INTEGER,
  before        BLOB    CHECK (length(before) <= 65536),  -- NULL: the item did not exist
  after_schema  INTEGER,
  after         BLOB    CHECK (length(after) <= 65536),   -- NULL: the item was deleted
  PRIMARY KEY (seq, item_type, item_id),
  CHECK ((before IS NULL) = (before_schema IS NULL)),
  CHECK ((after IS NULL) = (after_schema IS NULL)),
  CHECK (before IS NOT NULL OR after IS NOT NULL)
) STRICT, WITHOUT ROWID;

-- KEEPING THE JOURNAL SHORT. Each node removes old entries by count, never by the clock, and its
-- choice affects no other node. Two things are removed at different ages:
--   * The rows of changeset_change, which are the bulk. Without them a changeset can no longer be
--     sent to a standby or reverted. cluster_node_state.changes_from says where they start.
--   * The rows of changeset, much later. They are small, and they are what lets a node that was away
--     for a long time still find the last changeset that it shares with the primary.
-- A standby that needs changes from before changes_from takes a whole copy.

-- ================================================================================================
-- 3. Cluster
--
-- What is needed after two nodes were both primary for a while, and what a node must remember about
-- itself. A single node has these too: it is a cluster of one.
-- ================================================================================================

-- TABLE cluster_set_aside                                              [v2] replicated, SECRET
--
-- What it is. The changes that were made on the losing side of a split and could not be made again
-- on the primary. One row for each item of such a change, with what the change expected to find,
-- what it wanted to write, and why it was not done.
--
-- What it is for. So that no change disappears silently. The UI lists these rows as "changes that
-- were not applied" and offers "apply anyway" and "discard" for each changeset.
--
-- Example. While pi-1 and pi-2 could not reach each other, the NAS was given a new address on both.
-- pi-1 stayed the primary, so pi-2's edit is here:
--   seq 61 (a changeset of kind 'aside', which carries pi-2's author, time and summary),
--   item_type 'record', item_id '1/nas.home.example.com', reason 'changed_since',
--   expected {... "192.0.2.10" ...},  wanted {... "192.0.2.12" ...}
--
-- Who writes it. The primary, while it replays the changesets that another node hands over. The
-- rows travel to the standbys with the journal. They are never removed when the person decides:
-- "apply anyway" adds a 'replay' changeset and "discard" a 'discard' one, and a row counts as open
-- while neither exists.
--
--   reason          The change was not made because
--   changed_since   the item was no longer as the change found it: someone changed it on this side
--   invalid         the result would not pass validation here, such as a reference to an item that
--                   is gone
--   depends         an earlier change in the same replay, which it builds on, was set aside
--   membership      it changes who is in the cluster, which is never done without a person
--   too_old         no shared changeset could be found, so there is nothing to compare with
CREATE TABLE cluster_set_aside (
  seq             INTEGER NOT NULL REFERENCES changeset (seq) ON DELETE CASCADE,
  item_type       TEXT    NOT NULL,
  item_id         TEXT    NOT NULL,
  reason          TEXT    NOT NULL
                  CHECK (reason IN ('changed_since', 'invalid', 'depends', 'membership', 'too_old')),
  expected_schema INTEGER,
  expected        BLOB    CHECK (length(expected) <= 65536),  -- what the change found. NULL: no item
  wanted_schema   INTEGER,
  wanted          BLOB    CHECK (length(wanted) <= 65536),    -- what it wrote. NULL: a deletion
  PRIMARY KEY (seq, item_type, item_id),
  CHECK ((expected IS NULL) = (expected_schema IS NULL)),
  CHECK ((wanted IS NULL) = (wanted_schema IS NULL))
) STRICT, WITHOUT ROWID;

-- The next two tables are local, but here and not in local.db: both must change in the same
-- transaction as the journal, and must be lost together with it.

-- TABLE cluster_outbox                                                      [v2] local, SECRET
--
-- What it is. A waiting list on a node that used to be the primary: the changesets that it accepted
-- and that the present primary has never seen.
--
-- What it is for. After a split this node takes over the primary's history, which does not contain
-- those changesets. They are parked here so that they are not lost, and sent to the primary, which
-- makes each one again or sets it aside. On a node that was never on the losing side of a split the
-- table is empty.
--
-- Example. pi-2 was the primary for an hour and accepted two changes. Back under pi-1 it holds:
--   id 'b2...', position 1, changeset (the edit of the NAS record, as it would be sent to a standby)
--   id 'b3...', position 2, changeset (the new blocklist)
--
-- Who writes it. This node, in the same transaction that removes the changesets from its journal
-- and takes the primary's. A row is deleted when the primary's journal shows a 'replay' or an
-- 'aside' with that id in replays. Until then the row is offered again, which is harmless.
CREATE TABLE cluster_outbox (
  id        TEXT    PRIMARY KEY,            -- the changeset's id
  position  INTEGER NOT NULL UNIQUE,        -- replayed in this order, which is the order of their seq
  changeset BLOB    NOT NULL                -- the changeset and its changes, as sent to a standby
) STRICT, WITHOUT ROWID;

-- TABLE cluster_node_state                                                 [MVP] local, one row
--
-- What it is. What this node must remember about itself between restarts. Always exactly one row.
--
-- What it is for.
--   * node: to notice that the database was copied from another machine. It must match the key file
--     on disk, and if it does not, the node must not act as the one the database belongs to.
--   * boot_counter and highest_term: numbers that other nodes compare, and that must therefore never
--     go back. boot_counter goes up at every start and puts a node's heartbeats in order.
--     highest_term is the highest election number this node has seen or claimed, saved before it
--     claims to be primary, so that it never claims the same term twice after a crash.
--   * changes_from and index_version: bookkeeping for the journal and for item_index.
--
-- Example. node (this node's ID), boot_counter 214, highest_term 7, changes_from 1800,
-- index_version 3.
--
-- Good to know. It is in config.db and not in local.db on purpose: local.db may be deleted, and
-- losing these numbers would make this node's heartbeats look old to the others.
CREATE TABLE cluster_node_state (
  id            INTEGER PRIMARY KEY CHECK (id = 1),
  node          TEXT    NOT NULL,           -- must match the key on disk, or the database was copied
  boot_counter  INTEGER NOT NULL DEFAULT 0 CHECK (boot_counter >= 0),  -- orders heartbeats
  highest_term  INTEGER NOT NULL DEFAULT 0 CHECK (highest_term >= 0),  -- saved before a claim
  -- changeset_change has rows from this seq on. Earlier ones were removed to keep the journal short.
  changes_from  INTEGER NOT NULL DEFAULT 1 CHECK (changes_from >= 1),
  -- The definition of item_index that its rows were built with. 0: build it.
  index_version INTEGER NOT NULL DEFAULT 0 CHECK (index_version >= 0)
) STRICT;

PRAGMA user_version = 1;

-- <<< config.db


-- >>> local.db

-- ================================================================================================
-- 4. Recovery
-- ================================================================================================

-- TABLE last_known_good                                             [v1] local, one row, SECRET
--
-- What it is. A complete copy of the configuration as it was the last time DNS was seen to work on
-- this node. At most one row.
--
-- What it is for. A fallback. If a change breaks DNS, or config.db is damaged, the node serves from
-- this copy instead, so the network keeps resolving names while a person sorts it out (RFC 0007,
-- RFC 0016).
--
-- Example. changeset 'k3f9...' (the last change this copy includes), saved_at (yesterday, 21:04),
-- snapshot (every item, compressed), quarantined_changeset NULL.
-- After a change that stopped DNS, quarantined_changeset names that change, and the node is serving
-- from the snapshot.
--
-- Who writes it. This node, each time a changeset has passed its probation. SECRET: the snapshot
-- includes password hashes.
CREATE TABLE last_known_good (
  id                    INTEGER PRIMARY KEY CHECK (id = 1),
  changeset             TEXT    NOT NULL,   -- id of the last changeset that it includes
  saved_at              INTEGER NOT NULL,
  snapshot              BLOB    NOT NULL,   -- the items, as compressed JSON
  quarantined_changeset TEXT                -- set while serving from here: the change that failed
) STRICT;

-- TABLE process_start                                                              [v1] local
--
-- What it is. A short log of the last few times the minidns process started on this node, and
-- whether each start went on to run normally.
--
-- What it is for. Noticing a crash loop. If the newest few starts all ended without settling and
-- without a clean stop, the configuration is probably what kills the process, and the next start
-- serves from last_known_good instead (RFC 0016).
--
-- Example. Three crashes in a row, then the start that is running now:
--   id 88, started_at ..., stopped_at NULL, settled 0      crashed
--   id 89, started_at ..., stopped_at NULL, settled 0      crashed
--   id 90, started_at ..., stopped_at NULL, settled 0      crashed
--   id 91, started_at ..., stopped_at NULL, settled 0      running, from last_known_good
--
-- Good to know. The decision counts rows, it does not compare times. The wall clock of a board that
-- has just started is often wrong, so the times are for display, and at most a second opinion.
CREATE TABLE process_start (
  id         INTEGER PRIMARY KEY,
  started_at INTEGER NOT NULL,
  stopped_at INTEGER,                       -- NULL: still running, or it crashed
  -- 1 once this start has run for a few minutes by the process's own monotonic clock.
  settled    INTEGER NOT NULL DEFAULT 0 CHECK (settled IN (0, 1))
) STRICT;

-- ================================================================================================
-- 5. Cluster
-- ================================================================================================

-- TABLE cluster_peer                                                               [v2] local
--
-- What it is. An address book: for each other node of the cluster, the address where this node last
-- reached it.
--
-- What it is for. Finding the cluster again quickly after a restart. The addresses in the
-- configuration (the cluster_member items) are tried too. This table only says which one worked
-- last, which matters when a node has several addresses or its address changed.
--
-- Example. node (pi-2's ID), address '192.0.2.12:6813', connected_at (two minutes ago).
CREATE TABLE cluster_peer (
  node         TEXT    PRIMARY KEY,         -- a cluster_member id in config.db
  address      TEXT    NOT NULL,            -- host:port
  connected_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

-- ================================================================================================
-- 6. Blocklist downloads
-- ================================================================================================

-- TABLE list_state                                                                [MVP] local
--
-- What it is. The download status of each blocklist or allowlist that the configuration subscribes
-- to, on this node. One row for each list.
--
-- What it is for.
--   * The Blocklists page: "Ads: 81,204 names, updated 3 hours ago", or "failed: 404 Not Found".
--   * The downloader: when to try next, and the ETag that lets the server answer "not changed".
--   * Finding the downloaded file, which is named by content_hash.
-- The list itself, with its name and URL, is a list_subscription item in config.db. This table is
-- only about this node's copy, because each node downloads for itself (ADR 0002).
--
-- Example. list (the 16 bytes that stand for the URL), status 'ready', content_hash (of the file),
-- downloaded_at (3 hours ago), names 81204, duplicates 310, failures 0.
--
-- Good to know. A failed download changes the error columns and keeps the last good copy, so
-- blocking carries on with the older list. No row, or no content_hash: not downloaded yet. The key
-- is the SubscriptionID that the compiled blocklist file uses too, so the URL, which may contain a
-- token, is never stored here.
CREATE TABLE list_state (
  list            BLOB    PRIMARY KEY CHECK (length(list) = 16),
  status          TEXT    NOT NULL CHECK (status IN ('waiting', 'downloading', 'ready', 'failed')),
  content_hash    BLOB    CHECK (length(content_hash) = 32),  -- the copy on disk, and its file name
  downloaded_at   INTEGER,                  -- when that copy was fetched
  checked_at      INTEGER,                  -- when the server last said it is still current
  etag            TEXT,                     -- sent back, so that an unchanged list costs little
  last_modified   TEXT,
  next_attempt_at INTEGER,
  failures        INTEGER NOT NULL DEFAULT 0 CHECK (failures >= 0),  -- in a row, for longer waits
  last_error      TEXT,                     -- must not contain the URL
  -- The counts of blocklist.ListStats for that copy, only displayed.
  names           INTEGER CHECK (names >= 0),        -- accepted, duplicates included
  duplicates      INTEGER CHECK (duplicates >= 0),
  lines_skipped   TEXT    CHECK (json_valid(lines_skipped)),  -- by reason: {"invalid": 3, ...}
  CHECK ((content_hash IS NULL) = (downloaded_at IS NULL)),
  CHECK (status <> 'ready' OR content_hash IS NOT NULL),
  CHECK (status <> 'failed' OR last_error IS NOT NULL)
) STRICT, WITHOUT ROWID;

-- ================================================================================================
-- 7. Clients seen
-- ================================================================================================

-- TABLE client                                                           [v1] local, PRIVATE
--
-- What it is. The devices that have sent DNS queries to this node, by address: when each was first
-- and last seen, and a name for it if one could be found.
--
-- What it is for. Showing people something they recognise. The UI's lists of clients, the "busiest
-- clients" of the dashboard and the pickers for client groups show "Living room TV" and not only
-- "192.0.2.70". Nothing here decides how a query is answered.
--
-- Example. address 192.0.2.70, first_seen_at (in March), last_seen_at (a minute ago),
-- name 'tv.home.example.com', name_source 'reverse_dns', name_checked_at (40 minutes ago).
--
-- Who writes it. This node, in batches from memory, never while answering a query. Source addresses
-- can be forged and IPv6 devices change theirs, so the rows are limited in number and deleted after
-- clients.retention.
--
-- THE NAME is a label for people, and only that. The address is what identifies a client: it is all
-- that a query carries, and all that a rule matches. A name comes from the network, where any device
-- can claim any name, so treat it as untrusted text and never use it to decide what a client may do.
--
-- The name to show for an address is the first of these that exists:
--   1. a client_label item in config.db, which a person typed
--   2. the name here, if its source is 'record': a record of ours has this address as a value
--   3. the name here, if its source is 'reverse_dns': the answer to a PTR query, sent where the
--      routing rules send it, which is usually the router that gave out the address
-- Only 2 and 3 are stored here, and 2 replaces 3.
--
-- It is looked up in the background: when the address is first seen, and again when name_checked_at
-- is older than about an hour and the client is still sending queries. Never while answering a
-- query. "No name" is stored too, as a row with name_checked_at and no name, so that an address
-- without one is not asked about every time. When an address passes to another device, the name is
-- wrong until the next look, which is harmless for a label.
CREATE TABLE client (
  address         BLOB    PRIMARY KEY CHECK (length(address) = 16),
  first_seen_at   INTEGER NOT NULL,
  last_seen_at    INTEGER NOT NULL,
  name            TEXT    CHECK (length(name) BETWEEN 1 AND 253),
  name_source     TEXT    CHECK (name_source IN ('record', 'reverse_dns')),
  name_checked_at INTEGER,                  -- NULL: never looked up
  CHECK ((name IS NULL) = (name_source IS NULL)),
  CHECK (name IS NULL OR name_checked_at IS NOT NULL)
) STRICT, WITHOUT ROWID;
-- For the recent clients list, and for deleting old rows.
CREATE INDEX client_by_last_seen ON client (last_seen_at);

-- ================================================================================================
-- 8. Statistics
-- ================================================================================================

-- Two kinds of numbers, stored differently. A count over time, such as queries answered, is a
-- series: a few dozen of them, each with a value for every minute. A top list, such as the names
-- blocked most, has a key for everything seen, and most keys are seen once. Series go in ts_sample,
-- many values to a row. Top lists go in stat_bucket, with a limit on the keys for each span.
--
-- All of it is written from memory in batches, every few minutes, and never while answering a query.
-- A row's time comes from the wall clock, so nothing is recorded until the clock is known to be
-- right: a board that has just started may believe it is 1970.

-- TABLE ts_metric                                                                 [v1] local
--
-- What it is. The list of things that minidns counts over time. Each row is one series, which is
-- one line on a chart: "queries answered from the cache", "queries blocked", "queries sent to the
-- upstream quad9". The row gives the series a small number, id.
--
-- What it is for. ts_sample stores the numbers of a series and repeats its id in every row, so a
-- small integer there saves space over repeating the name. To draw the dashboard's chart, Go looks
-- up here which ids belong to 'dns.queries' and then reads their rows from ts_sample.
--
-- Example. Three series of one name, told apart by their keys:
--   id 1, name 'dns.queries', key_1 'cache',    key_2 ''
--   id 2, name 'dns.queries', key_1 'blocked',  key_2 ''
--   id 3, name 'dns.queries', key_1 'upstream', key_2 'quad9'
--
-- Who writes it. Go adds a row the first time it has a number for a series. There are a few dozen.
--
-- Good to know. A key is always from a small fixed set, such as a kind of answer or an upstream.
-- Never a name that was asked for or a client's address: there is no limit to those, and they go in
-- stat_bucket.
CREATE TABLE ts_metric (
  id    INTEGER PRIMARY KEY,                -- small, because ts_sample repeats it
  name  TEXT    NOT NULL CHECK (name <> ''),  -- such as 'dns.queries'
  key_1 TEXT    NOT NULL DEFAULT '',        -- '' if the series has no such key
  key_2 TEXT    NOT NULL DEFAULT '',
  UNIQUE (name, key_1, key_2)
) STRICT;

-- TABLE ts_sample                                                                 [v1] local
--
-- What it is. The numbers of the series in ts_metric. One row holds the values of one series for
-- one stretch of time, packed into a single blob: for example, the 60 per-minute counts of "queries
-- blocked" between 14:00 and 15:00.
--
-- What it is for. Every chart of counts over time: the dashboard's "Queries per 30 minutes", the
-- totals above it, and the share that was blocked. A chart of the last day reads a few dozen rows.
--
-- Example. Series 2 ("queries blocked"), per minute, for the hour that starts at 14:00:
--   metric 2, res_min 1, bucket_min (14:00 as Unix minutes), samples (2 header bytes, 60 numbers)
-- The same series is also kept more coarsely, for longer:
--   metric 2, res_min 60, bucket_min (Monday 00:00), samples (2 header bytes, 168 hourly numbers)
--
-- Who writes it. Go, from memory, every few minutes. Old rows are deleted for each series by the
-- primary key, so there is no index on the time alone.
--
-- Why packed. A count for every minute as a row of its own would be half a million rows a year for
-- each series. Packed, an hour is one small row, and counts that change little take about a byte.
--
-- RESOLUTIONS. A resolution is the length of an interval in minutes, and decides how long a row's
-- span is:
--
--   res_min   One value for each   Span of a row   Values in a row
--         1   minute               hour                  60
--        10   10 minutes           day                  144
--        60   hour                 week                 168
--      1440   day                  year                 365 or 366
--
-- bucket_min is the start of the span, so it is a multiple of the span, except for a year. The
-- coarser resolutions are worked out from the finer ones, and each is kept for longer. How long is
-- for settings to say.
--
-- THE FORMAT OF samples is our own: a header of 2 bytes, then one number for each interval of the
-- span, in order.
--
--   byte 0   version of the format, now 1
--   byte 1   bits 0 to 3: encoding of the numbers.  Bits 4 to 7: flags, none yet, written as 0
--
--   Encoding   Each number is
--          0   the value, as an unsigned varint
--          1   the value less the one before it (delta), as a signed varint
--          2   the delta less the delta before it (delta of delta), as a signed varint
-- Varints are as encoding/binary writes them. Before the first value, the value and the delta count
-- as 0. The writer may pick the encoding for each row: 0 suits counts that jump about, 2 a count that
-- grows steadily. The header is what lets an encoding be added without touching the rows there are.
--
-- A value is the count in that interval plus 1, and 0 means there is none: the process was not
-- running, or the clock was not right. A row that is still being filled has fewer numbers, and the
-- intervals it lacks have no value yet.
--
-- Go must accept any bytes here without failing. A row with a version, encoding or flag it does not
-- know is left alone and shown as no data, never guessed at.
--
-- Old rows are deleted for each series by the primary key, so there is no index on the time alone.
CREATE TABLE ts_sample (
  metric     INTEGER NOT NULL REFERENCES ts_metric (id) ON DELETE CASCADE,
  res_min    INTEGER NOT NULL CHECK (res_min IN (1, 10, 60, 1440)),
  bucket_min INTEGER NOT NULL CHECK (bucket_min >= 0),   -- Unix minutes in UTC
  samples    BLOB    NOT NULL CHECK (length(samples) >= 2),   -- the header, at least
  PRIMARY KEY (metric, res_min, bucket_min) -- the dashboard reads one series over a range of time
) STRICT, WITHOUT ROWID;

-- TABLE stat_bucket                                                      [v1] local, PRIVATE
--
-- What it is. The "top" lists: for each hour and each day, how often each of the most frequent
-- names, clients or upstreams was seen. One row is one key and its count in one span of time.
--
-- What it is for. The dashboard's "Most blocked names" and "Busiest clients", and the same lists
-- for any range of time the user picks. They survive a restart because they are stored here.
--
-- Example. Between 14:00 and 15:00, ads.example.com was blocked 212 times:
--   kind 'blocked_name', res_min 60, bucket_min (14:00 as Unix minutes), key 'ads.example.com',
--   count 212, over 0
--
-- Why not ts_sample. A series there has a value for every minute. Here there is a key for every
-- name that anyone asked for, most of them seen once, and a device can ask for endless random names.
-- So this table keeps only a limited number of keys for each span, chosen by the method below, which
-- is called a Space-Saving summary. Go keeps the same thing in memory for the hour in progress.
-- HOW IT COUNTS. A summary has room for m keys. A key that is in it is counted. A new key takes a
-- free place, and if none is free it takes the place of the key with the lowest count, and carries
-- on from that count. So:
--   * While a span has had no more than m different keys, every count is exact. That is the usual
--     case in a home.
--   * Memory and rows are limited to m, however many random names a device asks for.
--   * A count is never too low. over says by how much it may be too high: the count that the key
--     started from, 0 if it found a free place. count - over is certain.
--   * A key that is not in a full summary was asked for at most as often as the lowest count in it.
-- m is at least four times the size of the lists that the user wants (stats.top.size, 10 to 255),
-- and never under 256: a list added up over many spans needs more keys than it shows.
--
-- SPANS. res_min is as in ts_sample, with only two values: 60 for an hour and 1440 for a day in UTC.
-- An hour that ends is added to its day at once, so that no day is ever built from 24 hours
-- together. A day is cut down to its m highest keys when it ends, with over raised by the lowest
-- count left out. Hours are kept for a short time and days for a long one, which settings say.
--
-- A top list over any range is one query: SUM(count) and SUM(over) by key over the rows of the
-- range, highest first. What the keys left out add up to is the total, which is a series in
-- ts_sample, less the sum of the list. The API shows it as "other".
--
-- WRITING. The hour in progress is saved every few minutes, when it ends and on a clean stop, all its
-- keys in one transaction that replaces the rows of that hour. After a restart those rows are read
-- back into memory, so the hour carries on with the same counts. A crash loses the minutes since.
--
-- Go leaves out a client or a name that settings exclude before it counts, never afterwards: a key
-- that is hidden must not take a place.
CREATE TABLE stat_bucket (
  kind       TEXT    NOT NULL CHECK (kind <> ''),  -- 'asked_name', 'blocked_name', 'client', 'upstream'
  res_min    INTEGER NOT NULL CHECK (res_min IN (60, 1440)),
  bucket_min INTEGER NOT NULL CHECK (bucket_min >= 0 AND bucket_min % res_min = 0),  -- Unix minutes
  key        TEXT    NOT NULL,              -- always text, so an address is in its printed form here
  count      INTEGER NOT NULL CHECK (count > 0),
  over       INTEGER NOT NULL DEFAULT 0,    -- see above
  PRIMARY KEY (kind, res_min, bucket_min, key),  -- one kind over a range of time
  CHECK (over BETWEEN 0 AND count)
) STRICT, WITHOUT ROWID;

PRAGMA user_version = 1;

-- <<< local.db
