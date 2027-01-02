-- minidns: SQLite schema, sixth draft for review. Nothing in the code uses it yet.
--
-- It follows RFC 0006 as revised on 2027-01-02, which is a draft. How nodes follow the journal, copy
-- the database and heal after a split is described there and not repeated here.
--
-- CONTENTS
--
--   cluster.db     what every node of a cluster holds, and nothing else
--     1. item                     the configuration, and the catalogue of item types
--     2. journal                  every change to the items, in order
--   local.db       this node's own state, never sent to another node
--     3. Node                     node_state
--     4. Recovery                 process_start
--     5. Cluster                  cluster_peer
--     6. Blocklist downloads      list_state
--     7. Clients seen             client
--     8. Statistics               ts_metric, ts_sample, stat_bucket
--
-- THE IDEA. cluster.db is the cluster's data and only that. Two nodes whose journals end with the
-- same seq and chain hold the same rows in both tables, and a node that cannot catch up from the
-- journal takes a copy of another node's file. So the file has two rules:
--   * Nothing in it belongs to one node. What a node must remember about itself is in local.db.
--   * Nothing in it is worked out from something else in it. Go builds the typed configuration in
--     memory, which the query path needs anyway, and lists, filters and pages it for the API from
--     there. A home has hundreds of items, or a few thousand.
--
-- LOADING. Each database is the part between its ">>>" and "<<<" lines. To load one part:
--   sed -n '/^-- >>> cluster.db/,/^-- <<< cluster.db/p' sql-schema.sql | sqlite3 cluster.db
-- Table names are unique across the parts, so the whole file also loads into one database.
--
-- MARKS
--   [MVP], [v1], [v2]   the phase in RFC 0002 that first needs the table or item type
--   replicated          the same on every node of the cluster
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
--   * Tables are STRICT. Those with a natural key are WITHOUT ROWID, to store the key once.
--   * A CHECK catches what would fail silently later. Full validation is in Go, which can explain
--     the problem.
--   * No CHECK limits a size that a release might want to raise, such as the length of a value.
--     Those limits are in Go (RFC 0006, "Limits"), so that raising one needs no migration. A CHECK
--     on a length is only for a fixed format, such as the 32 bytes of a hash.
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
--   Changes that a node holds and the primary lacks, after a split   the file that the node saved
--                                                                    beside cluster.db (RFC 0006)


-- >>> cluster.db

-- ================================================================================================
-- 1. Items
-- ================================================================================================

-- TABLE item                                                              [MVP] replicated, SECRET
--
-- The configuration itself. Each row is one thing that someone configured: a zone, a DNS record, an
-- upstream, a blocklist subscription, a setting, a user. Delete a row and the thing is gone: nothing
-- marks a deletion.
--
-- Example. The address of a NAS, last written by journal entry 42:
--   type 'record', id 'nas.home.example.com/1', schema 1, rev 42,
--   value {"ttl": 300, "answers": [{"action": "values", "values": ["192.0.2.10"]}]}
--
-- Always written in the same transaction as the journal entry that says so: by the primary when it
-- accepts a change, by a standby when it applies one. A standby stores a value as it was sent, even
-- of a type or schema that it does not know. Only the primary validates. How large a value may be is
-- for Go to say, not for this table. SECRET: values hold password hashes and signing keys.
CREATE TABLE item (
  type   TEXT    NOT NULL CHECK (type <> ''),              -- from the catalogue below
  id     TEXT    NOT NULL,                                 -- the item's natural key
  schema INTEGER NOT NULL CHECK (schema >= 1),             -- format of value, for this type
  value  BLOB    NOT NULL,                                 -- JSON, byte for byte as sent
  -- The seq of the journal entry that last wrote it. The API gives it out as the ETag, and a write
  -- that names another rev is refused: someone else changed the item in between.
  rev    INTEGER NOT NULL CHECK (rev >= 1),
  PRIMARY KEY (type, id)
) STRICT, WITHOUT ROWID;

-- THE CATALOGUE. Each type, the parts of its id, and its value. The Go type for each is the
-- definition, once it exists.
--
-- An id with several parts joins them with '/', so no key, name or domain may contain one. An empty
-- part stands for "everyone" or the root. This spelling is a proposal.
--
-- An id is shaped as the key that a lookup would use, with the name first. Go keeps the whole
-- configuration in memory today. Should a later release answer from disk on a small board, then
-- "every record of this name" is one range read of the primary key, and needs no index (RFC 0010).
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
--   record               [MVP]  id: name / type number, with "*." in front of a wildcard's name
--                               such as "nas.home.example.com/1", "*.home.example.com/28"
--                        { "ttl": 300,                                seconds, 0 to 2147483647
--                          "answers": [                               tried in order, first that fits
--                            { "action": "values" | "nodata" | "nxdomain" | "forward",
--                              "values": ["192.0.2.10"],              as in a zone file. Only for "values"
--                              "clients": ["vpn", "guests"] } ] }     [v1] keys of client groups.
--                                                                     Left out means everyone
--                        Its zone is not stored: it is the longest zone that the name falls under.
--                        An answer never holds an address or a prefix of clients: those are written
--                        in a client_group and nowhere else. Go allows at most 32 answers.
--   filter_entry         [MVP]  id: name / 0 or 1 for "and subdomains" / client group
--                        { "kind": "block" | "allow" }                by hand, wins over every list
--
--   Clients
--   client_group         [v1]   id: key, chosen once and never changed
--                        { "name": "Guests", "prefixes": ["192.0.2.0/24"] }
--                        A VLAN is a group with its subnets. The only place where an address or a
--                        prefix of clients is written: records, filter entries, routing rules and
--                        list subscriptions name a group by its key. Deleting a group that is in
--                        use removes those references in the same changeset, or moves them to
--                        another group (RFC 0010).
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
--   set_aside            [v2]   id: the id of the changeset that could not be made again.  SECRET in part
--                        { "node": "...", "author": "ada", "at": 0, "summary": "Change nas",
--                          "reason": "changed_since" | "invalid" | "depends" | "membership" | "too_old",
--                          "changes": [ { "type": "record", "id": "nas.home.example.com/1",
--                                         "schema": 1, "wanted": { ... } } ] }
--                        A change that the primary could not make again after a split (RFC 0006). It
--                        exists until root applies or discards it, and either is a changeset that
--                        deletes it. "wanted" left out: the change was a deletion. If the whole is
--                        over the limit for this type, "changes" has no "schema" or "wanted", and the
--                        values are only in the file that the node saved.
--
--   Users.  All SECRET in part
--   user                 [MVP]  id: name.  The MVP has only the root user
--                        { "role": "viewer" | "editor" | "admin" | "root",
--                          "password_hash": "$..." }                  SECRET. Slow and salted
--                        A reset from the shell is not marked here: its journal entry has the kind "reset".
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
--   querylog.memory.entries          10000      proposed, RFC 0004
--   sys.profile                      standard   RFC 0004. low_memory changes the defaults of a few
--                                               keys above, for a small board. For one node

-- ================================================================================================
-- 2. The journal
-- ================================================================================================

-- TABLE journal                                                           [MVP] replicated, SECRET
--
-- Every change to the items, in the one order in which the primary accepted them. One row is one
-- changeset: everything that one request changed, which is one transaction here and on every
-- standby. It is what standbys follow, what the audit page shows, what an undo works from, and what
-- tells two nodes whether they hold the same history.
--
-- A row is stored as it is sent to a standby and as it is hashed: the same bytes, never encoded
-- again.
--
--   head      JSON, small. Who, when, and what kind of change:
--               { "id": "k3f9", "term": 7, "primary": "<node id>", "kind": "user",
--                 "author": "ada", "address": "192.0.2.40", "via": "<node id>", "at": 1798848000000,
--                 "summary": "Change nas.home.example.com", "idempotency": "...", "reverts": "...",
--                 "batch": "k3f1" }
--             kind      user     a person or a token, through the API
--                       system   minidns itself, such as the list_manifest items after a refresh
--                       reset    the root password, from a node's shell (RFC 0013)
--                       revert   an undo, by a person or by safe mode (RFC 0007). "reverts" names it
--                       replay   a change from another history, made again here after a split
--                       aside    such a change that could not be made. It writes a set_aside item
--             A standby does not check kind, so a newer primary may use one that it does not know.
--             "batch" is only in the entries of a request that was too large for one changeset,
--             such as an import: the id of the first of them. The audit page shows them as one.
--             "address" is PRIVATE. "at" is for display and decides nothing.
--   changes   JSON, one change to a line. What each item was before, and what it is after:
--               { "type": "record", "id": "nas.home.example.com/1",
--                 "before": { "schema": 1, "value": { ... } }, "after": { "schema": 1, "value": { ... } } }
--             No "before": the item was created. No "after": it was deleted. A standby writes
--             "after", and first checks that what it holds is "before". An undo puts "before" back.
--             After a split, a change is made again only if the item is still as "before" says.
--
-- Good to know.
--   * A change made again after a split keeps its id. So "was this one handled already?" is a
--     lookup of id, and the UNIQUE index makes handling one twice impossible.
--   * A retried request is recognised by "idempotency" in the heads of the last 1,000 rows. That is
--     a scan of small rows, a few times a day, so it has no index.
--   * Each node shortens its own journal, by count and never by the clock. changes is set to NULL
--     in all but the last 1,000 rows: those can no longer be sent or undone, and a standby that
--     needs one takes a copy of the database. Rows are deleted beyond the last 50,000: until then
--     seq, id and chain let a node that was away find the last entry that it shares with the
--     primary. Both numbers are suggestions.
--   * Whether an entry is still in probation (RFC 0007) is not stored. Each node knows it about
--     itself: it is every entry after node_state.good_entry, in local.db.
CREATE TABLE journal (
  -- The place in the history, going up by one. After a split a node gives up its own entries from
  -- where the histories parted, and the primary's take those numbers.
  seq     INTEGER PRIMARY KEY CHECK (seq >= 1),
  id      TEXT    NOT NULL UNIQUE,                         -- random. The "id" of head
  -- SHA-256 of: the chain of the row before, the SHA-256 of head, the SHA-256 of changes. Before
  -- the first row, the chain is the SHA-256 of the cluster's ID. Two nodes with the same seq and
  -- chain hold the same entries with the same content up to there.
  chain   BLOB    NOT NULL CHECK (length(chain) = 32),
  head    BLOB    NOT NULL,
  changes BLOB                                             -- NULL: removed to save space
) STRICT;

PRAGMA user_version = 1;

-- <<< cluster.db


-- >>> local.db

-- ================================================================================================
-- 3. Node
-- ================================================================================================

-- TABLE node_state                                                         [v1] local, one row
--
-- What this node must remember about itself between restarts.
--
-- Two numbers that other nodes compare, and that should therefore not go back:
--   * boot_counter goes up at every start, and puts this node's heartbeats in order across restarts.
--   * highest_term is the highest election number that this node has seen or claimed, saved before
--     it claims to be primary.
--
-- Two marks for safe mode (RFC 0007). They name journal entries by id, because a seq can come to
-- mean another entry after a split:
--   * good_entry is the newest entry under which DNS was seen to work on this node for a probation
--     period. Every later entry is still on probation here.
--   * quarantined_entry is set while this node answers from the configuration as it was at
--     good_entry, and names the entry that broke DNS here.
-- There is no stored copy of that older configuration. Go works it out in memory: the items as they
-- are, with the "before" of every journal entry after good_entry put back, newest first. cluster.db
-- is not changed by this. If good_entry is no longer in the journal, or the changes after it were
-- removed, there is nothing to go back to: the node keeps the configuration it has and says so.
--
-- Good to know. local.db may be lost, and may lose its last write in a power failure. Neither number
-- is trusted alone for that reason. In the handshake a member says the highest boot counter that it
-- has seen from this node, and this node carries on above it. A term is also at least the term of
-- the last journal entry, and a term claimed twice does no harm to the data: the chain tells two
-- histories apart, not the term (RFC 0005, RFC 0006). Without good_entry, the configuration that
-- the node has counts as good.
CREATE TABLE node_state (
  id                INTEGER PRIMARY KEY CHECK (id = 1),
  boot_counter      INTEGER NOT NULL DEFAULT 0 CHECK (boot_counter >= 0),
  highest_term      INTEGER NOT NULL DEFAULT 0 CHECK (highest_term >= 0),
  good_entry        TEXT,                   -- a journal id in cluster.db. NULL: none yet
  quarantined_entry TEXT,                   -- a journal id. NULL: not quarantined
  CHECK (quarantined_entry IS NULL OR good_entry IS NOT NULL)
) STRICT;

-- ================================================================================================
-- 4. Recovery
-- ================================================================================================

-- TABLE process_start                                                              [v1] local
--
-- What it is. A short log of the last few times the minidns process started on this node, and
-- whether each start went on to run normally.
--
-- What it is for. Noticing a crash loop. If the newest few starts all ended without settling and
-- without a clean stop, the configuration is probably what kills the process, and the next start
-- answers from the configuration at node_state.good_entry instead (RFC 0016).
--
-- Example. Three crashes in a row, then the start that is running now:
--   id 88, started_at ..., stopped_at NULL, settled 0      crashed
--   id 89, started_at ..., stopped_at NULL, settled 0      crashed
--   id 90, started_at ..., stopped_at NULL, settled 0      crashed
--   id 91, started_at ..., stopped_at NULL, settled 0      running, from the last good entry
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
  node         TEXT    PRIMARY KEY,         -- a cluster_member id in cluster.db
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
-- The list itself, with its name and URL, is a list_subscription item in cluster.db. This table is
-- only about this node's copy of the file: the primary downloads it, and a standby fetches it from
-- another node (ADR 0002).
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
-- and last seen, how many queries it sent, and a name for it if one could be found.
--
-- What it is for. Showing people something they recognise. The UI's lists of clients, the "busiest
-- clients" of the dashboard and the pickers for client groups show "Living room TV" and not only
-- "192.0.2.70". Nothing here decides how a query is answered.
--
-- Example. address 192.0.2.70, first_seen_at (in March), last_seen_at (a minute ago),
-- queries 184220, blocked 9310,
-- name 'tv.home.example.com', name_source 'reverse_dns', name_checked_at (40 minutes ago).
--
-- Who writes it. This node, in batches from memory, never while answering a query. Go counts in
-- memory and decides when to write: it adds what it counted since the last write to queries and
-- blocked, and sets last_seen_at, for the clients that sent anything. A crash loses the counts since
-- the last write, which is acceptable for figures that are only displayed. Source addresses can be
-- forged and IPv6 devices change theirs, so the rows are limited in number and deleted after
-- clients.retention.
--
-- THE COUNTS are totals on this node since first_seen_at, and are gone when the row is deleted. The
-- cluster's figure for a client is the sum over the nodes, added up when it is asked for. How the
-- counts moved over time is not here: that is in the statistics of section 8.
--
-- THE NAME is a label for people, and only that. The address is what identifies a client: it is all
-- that a query carries, and all that a rule matches. A name comes from the network, where any device
-- can claim any name, so treat it as untrusted text and never use it to decide what a client may do.
--
-- The name to show for an address is the first of these that exists:
--   1. a client_label item in cluster.db, which a person typed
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
  queries         INTEGER NOT NULL DEFAULT 0 CHECK (queries >= 0),   -- answered for it, any outcome
  blocked         INTEGER NOT NULL DEFAULT 0,                        -- of those, blocked by a filter
  name            TEXT    CHECK (length(name) BETWEEN 1 AND 253),
  name_source     TEXT    CHECK (name_source IN ('record', 'reverse_dns')),
  name_checked_at INTEGER,                  -- NULL: never looked up
  CHECK (blocked BETWEEN 0 AND queries),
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
