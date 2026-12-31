-- minidns: SQLite schema, second draft for review. Nothing in the code uses it yet.
--
-- CONTENTS
--
--   config.db      configuration, the same on every node once they have synced
--     1. Items                    packet, and the catalogue of item types; item_index
--     2. Changes and audit        changeset, changeset_change
--     3. Cluster                  cluster_tenure, cluster_tenure_parent, cluster_write_progress,
--                                 cluster_node_state, cluster_merge_report_entry
--   local.db       this node's own state, never synced, safe to delete
--     4. Recovery                 last_known_good, process_start
--     5. Cluster                  cluster_peer
--     6. Blocklist downloads      list_state
--     7. Clients seen             client
--     8. Statistics               ts_metric, ts_sample, stat_bucket
--
-- THE IDEA. SQLite is used for what it is good at here: storing versioned items in transactions, and
-- keeping history that is read by time. It does not hold a second, typed copy of the configuration.
-- Every configured item, from a zone to a user, is one row of packet, with its content as JSON. The
-- typed form is the snapshot that Go builds in memory, which the query path needs anyway. Go
-- validates it, checks its references, and lists, filters and pages it for the API. A home has
-- hundreds of items, or a few thousand.
--
-- The first draft also copied each type into tables of its own (zone, record, upstream and 22
-- others). They are gone, with the code that would have kept them in step with the packets. What
-- the API needs to find quickly is in one generic table, item_index, which points back at packets
-- and holds no content of its own. The packets are the authority, and the index is rebuilt from them.
--
-- LOADING. Each database is the part between its ">>>" and "<<<" lines. To load one part:
--   sed -n '/^-- >>> config.db/,/^-- <<< config.db/p' sql-schema.sql | sqlite3 config.db
-- Table names are unique across the parts, so the whole file also loads into one database.
--
-- MARKS
--   [MVP], [v1], [v2]   the phase in RFC 0002 that first needs the table or item type
--   replicated          sent to other nodes by sync
--   derived             worked out from the packets on each node, not sent itself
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
-- How values are written inside a packet's JSON is with the catalogue in section 1.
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

-- [MVP] replicated. One version of one item. An item has several rows only while concurrent writes
-- are unresolved (siblings, RFC 0006). The value in use is worked out in Go from all the siblings.
-- SECRET: value holds password hashes, token hashes and signing keys.
--
-- A row is stored as received, whatever is in it: an unknown type or schema is kept and passed on,
-- and a value that Go finds invalid is still stored, or the node would sync for ever. The only
-- limits here are the ones that every version of minidns shares.
CREATE TABLE packet (
  type       TEXT    NOT NULL CHECK (type <> ''),            -- from the catalogue below
  id         TEXT    NOT NULL,                               -- the item's natural key
  sibling    BLOB    NOT NULL CHECK (length(sibling) = 32),  -- digest of version and value
  schema     INTEGER NOT NULL CHECK (schema >= 1),           -- format of value, for this type
  value      BLOB    NOT NULL CHECK (length(value) <= 65536),  -- JSON, byte for byte as received
  version    BLOB    NOT NULL,              -- version vector, by node and incarnation
  term       INTEGER NOT NULL,              -- term and primary_id are the tenure of the write. Not a
  primary_id TEXT    NOT NULL,              -- foreign key: a packet may arrive before its tenure
  origin     TEXT    NOT NULL,              -- node that made the write
  -- A deletion keeps the last value: RFC 0006 brings an item back while something refers to it.
  deleted    INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)),
  PRIMARY KEY (type, id, sibling)
) STRICT, WITHOUT ROWID;

-- THE CATALOGUE. Each type, the parts of its id, and its value. The Go type for each is the
-- definition, once it exists. Merge classes are in RFC 0006.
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
--                          "password_reset": false }                  true wins a merge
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

-- [v1] derived. Where the API finds items without reading them all: one row for each key that an
-- item has in a named index. Go declares each index as a function from an item to its keys, so a new
-- one needs no change here. It may give several keys, such as one for each value of a record.
--
--   Index                 Key                        For
--   record.by_zone        zone, then name            paging through a zone in order of name
--   record.by_value       each value of each answer  "what points at 192.0.2.10?"
--   ref.client_group      group key                  what uses a group: before it is deleted, and to
--                                                    show a structural conflict
--   ref.upstream          upstream key               the same, for the groups it is in
--   ref.upstream_group    group key                  the same, for routing rules and the default
--   api_token.by_user     user name                  a user's tokens
--   conflict              type                       the conflicts page: items that have siblings
-- An index is added when the query that needs it exists. These are the ones expected.
--
-- The rules that keep the packets the authority:
--   * Written in the same transaction as the packets, by deleting the rows of each item that
--     changed and inserting its new ones.
--   * It cannot make that transaction fail: no foreign keys, and no CHECK that data could break.
--   * Keys come from the value in use, as the snapshot does, so siblings give one set of rows.
--     A deleted item has none, and nor does one of an unknown type or schema.
--   * Never a SECRET or SENSITIVE field as a key. A key is a copy, and copies are what leak.
--   * Read by the API only, which takes the ids from here and the items from the snapshot. The query
--     path and validation never read it, so a wrong row can show a wrong list and nothing more.
--   * Rebuilt whole when cluster_node_state.index_version is not the number in the binary, and when a check
--     against the packets finds a difference: delete every row, then insert from the packets.
CREATE TABLE item_index (
  name TEXT NOT NULL,                       -- which index
  key  TEXT NOT NULL,                       -- parts joined as Go decides, so that they sort
  type TEXT NOT NULL,                       -- type and id are the packet
  id   TEXT NOT NULL,
  PRIMARY KEY (name, key, type, id)         -- one index over a range of keys, in order
) STRICT, WITHOUT ROWID;
-- For replacing the rows of one item.
CREATE INDEX item_index_by_item ON item_index (type, id);

-- ================================================================================================
-- 2. Changes and audit
--
-- Tables, not packets, because they are history: read newest first, searched for a retry, and
-- removed by age.
-- ================================================================================================

-- [MVP] replicated, only added to, except state. One accepted write: the audit log, the memory for
-- retries, and what a revert works from. Old rows are removed by age and count, never in probation.
CREATE TABLE changeset (
  id             TEXT    PRIMARY KEY,
  term           INTEGER NOT NULL,
  primary_id     TEXT    NOT NULL,
  kind           TEXT    NOT NULL CHECK (kind IN ('user', 'revert', 'merge', 'system')),
  state          TEXT    NOT NULL CHECK (state IN ('probation', 'good', 'reverted')),
  created_at     INTEGER NOT NULL,
  author         TEXT,                      -- user name, kept after the user is deleted. NULL: system
  author_address BLOB CHECK (length(author_address) = 16),   -- PRIVATE
  via_node       TEXT,                      -- node that the user was connected to
  summary        TEXT    NOT NULL,
  -- Not UNIQUE: a retry on each side of a split gives two changesets with one key, and refusing
  -- the second would break the sync.
  idempotency    TEXT,
  CHECK (kind <> 'user' OR author IS NOT NULL)
) STRICT, WITHOUT ROWID;
-- For the audit page, newest first, and for removing old rows.
CREATE INDEX changeset_by_time ON changeset (created_at);
-- For recognising a retried request.
CREATE INDEX changeset_by_idempotency ON changeset (idempotency) WHERE idempotency IS NOT NULL;

-- [MVP] replicated. What each packet was before the changeset. One row for each packet, so that an
-- import of thousands stays in small pieces. SECRET: before holds the same data as packet.value.
CREATE TABLE changeset_change (
  changeset   TEXT NOT NULL REFERENCES changeset (id) ON DELETE CASCADE,
  packet_type TEXT NOT NULL,
  packet_id   TEXT NOT NULL,
  before      BLOB,                         -- NULL if the item did not exist
  PRIMARY KEY (changeset, packet_type, packet_id)
) STRICT, WITHOUT ROWID;
-- For a revert: has a later changeset changed the same packet?
CREATE INDEX changeset_change_by_packet ON changeset_change (packet_type, packet_id);

-- ================================================================================================
-- 3. Cluster
--
-- What a node needs to take part in a cluster, and to merge after a split. A single node has these
-- too: it is a cluster of one, and every write is stamped with a tenure.
-- ================================================================================================

-- [MVP] replicated, only added to. A tenure is one period during which one node was the primary: the
-- term, a number that goes up each time a node takes over, and that node's ID. Every write is
-- stamped with the tenure it was made under (packet.term and packet.primary_id). Two primaries during
-- a split have two tenures, which is how their writes are told apart afterwards (RFC 0006).
CREATE TABLE cluster_tenure (
  term       INTEGER NOT NULL CHECK (term >= 1),
  primary_id TEXT    NOT NULL,
  PRIMARY KEY (term, primary_id)
) STRICT, WITHOUT ROWID;

-- [v2] replicated, only added to. Which tenures came before, to tell the sides of a split apart. A
-- parent may be unknown here, so it is not a foreign key.
CREATE TABLE cluster_tenure_parent (
  term              INTEGER NOT NULL,
  primary_id        TEXT    NOT NULL,
  parent_term       INTEGER NOT NULL,
  parent_primary_id TEXT    NOT NULL,
  PRIMARY KEY (term, primary_id, parent_term, parent_primary_id),
  FOREIGN KEY (term, primary_id) REFERENCES cluster_tenure (term, primary_id) ON DELETE CASCADE,
  CHECK (parent_term < term)
) STRICT, WITHOUT ROWID;

-- The next two tables are local, but here and not in local.db: both must change in the same
-- transaction as the packets, and must be lost together with them.

-- [MVP] local. How far this node has received each node's writes, itself included.
CREATE TABLE cluster_write_progress (
  node        TEXT    NOT NULL,
  incarnation INTEGER NOT NULL CHECK (incarnation >= 1),
  received    INTEGER NOT NULL CHECK (received >= 0),  -- highest counter received
  purged      INTEGER NOT NULL DEFAULT 0,              -- deletion markers up to here were removed
  PRIMARY KEY (node, incarnation),
  CHECK (purged BETWEEN 0 AND received)
) STRICT, WITHOUT ROWID;

-- [MVP] local, one row. Numbers that must never go back while this database is in use. In local.db,
-- deleting that file would make this node's heartbeats look old to the others.
CREATE TABLE cluster_node_state (
  id                  INTEGER PRIMARY KEY CHECK (id = 1),
  node                TEXT    NOT NULL,     -- must match the key on disk, or the database was copied
  incarnation         INTEGER NOT NULL CHECK (incarnation >= 1),
  boot_counter        INTEGER NOT NULL DEFAULT 0 CHECK (boot_counter >= 0),
  highest_term        INTEGER NOT NULL DEFAULT 0 CHECK (highest_term >= 0),  -- saved before a claim
  followed_term       INTEGER,              -- the last tenure followed, parent of the next one
  followed_primary_id TEXT,
  -- The definition of item_index that its rows were built with. 0: build it.
  index_version       INTEGER NOT NULL DEFAULT 0 CHECK (index_version >= 0),
  CHECK ((followed_term IS NULL) = (followed_primary_id IS NULL))
) STRICT;

-- [v2] replicated. A write that an automatic merge set aside, so that no change is lost silently.
-- changeset is the one that wrote the merged value. SECRET, as packet.value.
CREATE TABLE cluster_merge_report_entry (
  changeset   TEXT    NOT NULL REFERENCES changeset (id) ON DELETE CASCADE,
  packet_type TEXT    NOT NULL,
  packet_id   TEXT    NOT NULL,
  sibling     BLOB    NOT NULL CHECK (length(sibling) = 32),
  term        INTEGER NOT NULL,             -- the tenure under which it was written
  primary_id  TEXT    NOT NULL,
  author      TEXT,
  deleted     INTEGER NOT NULL CHECK (deleted IN (0, 1)),  -- 1: the write set aside was a deletion
  value       BLOB    NOT NULL,
  used_value  BLOB,                         -- used in its place. NULL if the item stayed deleted
  PRIMARY KEY (changeset, packet_type, packet_id, sibling)
) STRICT, WITHOUT ROWID;

PRAGMA user_version = 1;

-- <<< config.db


-- >>> local.db

-- ================================================================================================
-- 4. Recovery
-- ================================================================================================

-- [v1] local, one row. The last configuration that worked on this node, to serve from if a change
-- breaks it or config.db is damaged. SECRET: the snapshot includes password hashes.
CREATE TABLE last_known_good (
  id                    INTEGER PRIMARY KEY CHECK (id = 1),
  changeset             TEXT    NOT NULL,
  saved_at              INTEGER NOT NULL,
  snapshot              BLOB    NOT NULL,   -- packets in use, as compressed JSON
  quarantined_changeset TEXT                -- set while serving from here: the change that failed
) STRICT;

-- [v1] local. The last few starts, for the crash counter of RFC 0016. The count is of the newest
-- rows in a row that have neither settled nor stopped_at. Several: start from last_known_good. The
-- times are for display, and at most a second opinion: the wall clock of a board that has just
-- started is often wrong, so they never decide alone.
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

-- [v2] local. Where another member was last reached, tried first after a restart.
CREATE TABLE cluster_peer (
  node         TEXT    PRIMARY KEY,         -- a cluster_member id in config.db
  address      TEXT    NOT NULL,            -- host:port
  connected_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

-- ================================================================================================
-- 6. Blocklist downloads
-- ================================================================================================

-- [MVP] local. What this node has of each subscribed list. The key is the SubscriptionID that the
-- compiled file uses too, so the URL is only in config.db. No row, or no content_hash: not
-- downloaded yet. A failure changes the error columns and keeps the last good copy.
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

-- [v1] local, PRIVATE. An address that has sent queries, for the API's list of recent clients. An
-- address, not a device. Written in batches from memory, never while answering a query. Source
-- addresses can be forged and IPv6 devices change theirs, so rows are limited in number and deleted
-- after clients.retention.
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

-- [v1] local. One series: a name, and up to two keys that tell series of one name apart. The keys
-- are from a small fixed set, such as an upstream or a kind of answer. Never a name that was asked
-- for or a client: those are for stat_bucket.
CREATE TABLE ts_metric (
  id    INTEGER PRIMARY KEY,                -- small, because ts_sample repeats it
  name  TEXT    NOT NULL CHECK (name <> ''),  -- such as 'dns.queries'
  key_1 TEXT    NOT NULL DEFAULT '',        -- '' if the series has no such key
  key_2 TEXT    NOT NULL DEFAULT '',
  UNIQUE (name, key_1, key_2)
) STRICT;

-- [v1] local. The values of one series over one span of time, at one resolution. A resolution is the
-- length of an interval in minutes, and decides how long a row's span is:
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
-- samples is a format of our own: a header of 2 bytes, then one number for each interval of the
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

-- [v1] local, PRIVATE. Top lists: for one kind and one span of time, the keys counted most. This is
-- the saved form of a Space-Saving summary, which is what Go keeps in memory for the hour in
-- progress.
--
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
