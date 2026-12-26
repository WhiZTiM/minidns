# 0010: DNS engine design

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

The DNS engine answers a query by running it through a fixed pipeline: accept, classify the client,
custom records, filters, choose an upstream group, cache, forward, and checks on the answer. It reads
only immutable snapshots held in memory. This RFC describes each stage, how names and wildcards match,
how a record answers differently for different clients, the caches, the upstream groups, the DNS
library and the SQLite tables that the snapshots are built from.

## Motivation

The engine is the part that must not fail or slow down. Its stages and their order are also what users
experience as the product's behaviour, for example that a custom record always beats a blocklist.

## Proposal

### Pipeline

| Stage | What it does |
| --- | --- |
| 1. Accept | Parse the message and normalise the client address. Refuse clients outside the allowed networks |
| 2. Classify | Find which client groups the client address belongs to |
| 3. Custom records | If a zone holds the name, decide the answer for this client |
| 4. Filters | Names allowed and blocked by hand, then subscribed lists that apply to this client |
| 5. Route | Choose the upstream group from the routing rules |
| 6. Cache | Look up the answer for that group |
| 7. Forward | Ask the group's upstreams, merging identical queries already in flight |
| 8. Answer checks | Block if a CNAME target is blocked for this client. Apply TTL limits |

```mermaid
flowchart TB
    q["Query"] --> s1{"1. Accept:<br/>client allowed?"}
    s1 -- "no" --> refused["REFUSED"]
    s1 -- "yes" --> s2["2. Classify:<br/>client address to client groups"]
    s2 --> s3{"3. Custom record decides<br/>for this name and client?"}
    s3 -- "yes" --> local["Local answer"]
    s3 -- "no, or the public answer" --> s4{"4. Filters:<br/>blocked for this client?"}
    s4 -- "blocked" --> blocked["Blocked answer"]
    s4 -- "not blocked" --> s5["5. Route: choose<br/>the upstream group"]
    s5 --> s6{"6. In the cache<br/>for that group?"}
    s6 -- "hit" --> s8
    s6 -- "miss" --> s7["7. Forward, merge<br/>in-flight queries,<br/>store unfiltered answer"]
    s7 --> s8{"8. CNAME target blocked<br/>for this client?<br/>Skipped if stage 4<br/>allowed the name"}
    s8 -- "yes" --> blocked
    s8 -- "no" --> ans["Answer, TTL clamped"]
```

- Custom records come before filters, so a local record always wins.
- The upstream group is chosen before the cache is consulted, because the group is part of the cache
  key.
- The cache holds unfiltered answers, so stage 8 also runs on cache hits. This lets clients with
  different blocklists share one cache.
- A name that stage 4 explicitly allowed for this client skips the CNAME check in stage 8. The usual
  reason to allow a name is that it points at something on a list.
- Every stage can end the pipeline with an answer. Each answer records which stage and which rule
  produced it, for the query log and the lookup page.

Split horizon is the combination of stages 2, 3 and 5, not a separate mechanism.

### Accepting clients

Before anything else the client address is normalised: an IPv4 address that arrives in IPv6 form
(`::ffff:192.0.2.10`, which is what a socket on `[::]:53` delivers) becomes plain IPv4, and an IPv6
zone identifier is removed. Client groups and the allowed networks are normalised in the same way.

By default a node answers:

- loopback, private (RFC 1918 and `fc00::/7`) and link-local addresses
- every subnet configured on one of the node's own interfaces

The second line matters for IPv6. Clients on a home network usually have global IPv6 addresses, which
are not "private" but are on a connected subnet. The range `100.64.0.0/10`, used by some overlay
networks and also by some internet providers, is offered during setup and is not allowed by default.

Other clients are refused, so that a misconfigured node does not become an open resolver. When a
refused client's address looks local, the assertion `dns.clients.refused` says so, with the address.

### Clients and client groups

A client is identified by its source address. A **client group** is a named set of addresses and
CIDRs, such as `guests = 192.0.2.128/25, 2001:db8:0:2::/64`. A single device is a group with one
address.

- A group has a **key**, chosen when it is created and never changed, and a display name that can
  change. Everything refers to the group by its key.
- Stage 2 looks the address up in a prefix table built from all groups. The result is the set of
  groups that contain the client, each with the length of the prefix that matched.
- Later stages test that result, so they never compare addresses again.
- Where a rule below says one group matches a client **more closely** than another, it means the
  group whose matching prefix is longer. A device listed by its own address in one group is matched
  more closely by that group than by a group that contains its whole subnet.
- Two groups may contain the identical prefix: a tablet can be in both `kids` and `no-ads` by its own
  address. Most rules do not need a winner between them. Where one does, which is two routing rules
  for the same domain, the group with the lower key wins and the write returns a warning.

Rules can name a client group, or a literal address or CIDR. A literal stays inside the rule that
uses it. It is matched in the same way as a group, and is not a separate item that could be deleted
from under the rule.

A device with both IPv4 and IPv6 addresses is two addresses, and may land in different groups unless
the group lists both. The UI warns when a group has addresses of only one family.

minidns sees the address a query arrives from. A router or tunnel that rewrites source addresses
hides the real client, and every rule by client then sees the router. The lookup page always shows
"you are this address, in these groups" so that this is noticed.

### Custom zones and records

A **zone** is a domain for which minidns holds records, such as `home.example.com`. It has one
setting besides its name, which says what happens to names under it that have no record:

| `unlisted` | Names with no record |
| --- | --- |
| `forward` | Are looked up as usual. This is the default |
| `not_found` | Do not exist |

The default is `forward`, so that adding `app.example.com` to a zone `example.com` does not make
`www.example.com` vanish. Zones under `home.arpa` and `internal`, and reverse zones for private
address ranges, default to `not_found`, because nobody else can answer for them. When a zone is
created through the API without the setting and its name does not look public, the response carries a
warning that unlisted names, typing mistakes included, will be sent to the upstream.

A **record** has a full name, a type and an ordered list of **answers**, each with an optional client
condition. It belongs to the longest zone that its name falls under. The zone is worked out from the
name and is not part of the record's identity, so the same name can never exist twice in a parent and
a child zone.

```json
{
  "name": "nas.home.example.com",
  "type": "A",
  "ttl": 300,
  "answers": [
    { "clients": ["vpn"],                      "values": ["192.0.2.200"] },
    { "clients": ["guests", "192.0.2.64/26"],   "action": "nxdomain" },
    { "values": ["192.0.2.10"] }
  ]
}
```

```mermaid
flowchart LR
    q["nas.home.example.com A"] --> a1{"Client in<br/>group vpn?"}
    a1 -- "yes" --> v1["192.0.2.200"]
    a1 -- "no" --> a2{"Client in guests<br/>or 192.0.2.64/26?"}
    a2 -- "yes" --> v2["NXDOMAIN"]
    a2 -- "no" --> a3["No condition:<br/>192.0.2.10"]
```

- Answers are tried in order and the first whose condition matches is used. The order is the order of
  the list inside the record.
- `clients` lists one or more client groups, addresses or CIDRs. An answer without `clients` matches
  everyone, and can only be last.
- An answer gives values, or one of three actions:
  - `nodata`: an empty answer for this type.
  - `nxdomain`: the name does not exist for these clients.
  - `forward`: these clients get the public answer, as if the name were not listed.
- The server reports an answer that can never be used, because an earlier one covers all of its
  clients, as a warning on the write.

### What a client gets for a name

A name usually has more than one record, at least A and AAAA. A client must never be given a local
IPv4 address and a public IPv6 address for the same name. The engine therefore decides one **outcome
for the client and the whole name** first, and only then looks at the queried type.

For each record of the name, take the first answer that matches the client, if any. Then:

| If, across the name's records, the client matched | Outcome | Every type then gets |
| --- | --- | --- |
| an `nxdomain` answer on any record | **Hidden** | "Does not exist" |
| otherwise, values or `nodata` on any record | **Local** | See below |
| otherwise, a `forward` answer on any record | **Public** | The query continues down the pipeline |
| nothing at all | **Unlisted** | What the zone's `unlisted` setting says |

This is evaluated for every query, from whatever records exist. It needs no rule that the records of
a name agree, and it gives the same result on every node after a merge.

"Unlisted" goes straight to the zone's setting. It does not fall back to a wildcard, or an exact name
would stop hiding a wildcard for some clients only.

For a client whose outcome is **local**:

- If the record for the queried type gave values, they are the answer.
- If the name has a CNAME record and its first answer that matches this client gives a value, that
  alias is the answer for every type. For one client, an alias and values of another type cannot
  both apply, and the API refuses a write that would cause it. A name can still be an alias for
  some clients and have addresses for others: "the LAN uses the proxy's name, the TV gets its own
  address". The target is then resolved through the whole pipeline, as this client would see it,
  through at most eight aliases, and a loop ends with an empty answer.
- A, AAAA, HTTPS and SVCB with no values for this client get an empty answer. They are never
  forwarded. Otherwise a client with a local A record would be sent the public AAAA or HTTPS record
  and connect to the wrong place.
- Any other type with no values for this client is forwarded if the zone's setting is `forward`, and
  gets an empty answer if it is `not_found`. A local A record for `example.com` therefore does not
  hide its public MX record. If the upstream says the name does not exist, that is turned into an
  empty answer, because the name does exist for this client.
- The name never returns "does not exist" for any type. Resolvers treat "does not exist" as covering
  the whole name, and would stop returning the address too.

**Keeping a name's records in step.** The table gives a defined result whatever the records say.
Records that disagree are still usually a mistake: an AAAA record that answers everyone, beside an A
record with a special answer for VPN clients, hands those clients an address they may not reach.

- `PUT /dns/zones/{zone}/names/{name}` in [0008](0008-api-design.md) takes the client conditions once
  and writes every record of the name in one changeset. Where an answer gives values for some types
  only, it writes `nodata` for the others. This is the endpoint the UI uses.
- A write to a single record that leaves the name's records with different client conditions is
  accepted with a warning.
- Records of one name that disagree after a merge raise a minor assertion naming them.

Two restrictions avoid common accidents in a zone whose setting is `forward`:

- A CNAME on the zone's own name is refused. It would hide the domain's MX and TXT records.
- A wildcard does not match a name that has a label starting with an underscore, such as
  `_acme-challenge.app.example.com`. Those names carry service and verification records that a
  wildcard address or alias should not capture.

Negative answers from a zone carry a start-of-authority record that minidns makes up for the zone,
with the "authoritative" flag set and a negative TTL of 60 seconds. Without it clients do not cache
the answer.

A name with no records of its own that lies between a zone and one of its records, such as
`b.home.example.com` when only `a.b.home.example.com` exists, never gets "does not exist", which
resolvers take to cover everything beneath it. In a `not_found` zone it gets an empty answer. In a
`forward` zone it is forwarded, because the public name may have records of its own, and only an
upstream "does not exist" is turned into an empty answer.

A record must fall under a zone, and the API refuses one that does not. The zone a record belongs to
is worked out, not stored by the user: adding or deleting a zone moves every record under that
suffix to its new zone in the same transaction, and their unlisted behaviour and start-of-authority
record change with it.

### Names answered locally without a zone

Some names must never be sent to a public resolver. Unless a zone or a routing rule covers them,
minidns answers them itself:

| Name | Answer | Reference |
| --- | --- | --- |
| `localhost` and names under it | Loopback addresses | RFC 6761 |
| `invalid`, `test` | Does not exist | RFC 6761 |
| `local` | Does not exist. It belongs to multicast DNS | RFC 6762 |
| `onion` | Does not exist | RFC 7686 |
| `home.arpa`, `internal` | Does not exist | RFC 8375 |
| `resolver.arpa` | Empty answer. Forwarding it would let clients find and switch to the upstream's encrypted resolver | RFC 9462 |
| Reverse names for private address ranges | Does not exist | RFC 6303 |
| The canary names that tell browsers and operating systems not to bypass the local resolver | As each vendor specifies | [0012](0012-dns-feature-priorities.md) |

A routing rule for one of these names turns forwarding back on for it. That is how reverse lookups
are sent to the router, and how `home.arpa` is sent to another local server.

Two details:

- A name in this table that is an ancestor of a zone or of a record gets an empty answer where the
  table says "does not exist". With a zone `lan.home.arpa`, the name `home.arpa` must not deny
  everything beneath it.
- A zone under one of these names whose setting is `forward` still answers "does not exist" for
  unlisted names unless a routing rule covers them, and saving it returns a warning. Setting
  `forward` alone would otherwise send `home.arpa` names to a public resolver.

### Name matching and wildcards

Names are compared without regard to case, and stored in lower case without the trailing dot.
Internationalised names are stored in their ASCII form.

| Written as | Matches |
| --- | --- |
| `host.example.com` | That name only |
| `*.example.com` | Any name below `example.com`, at any depth, but not `example.com` itself |
| `example.com` with "include subdomains" | `example.com` and everything below it |

- The most specific match wins: an exact name over a wildcard, and a longer wildcard over a shorter
  one. If neither matches, the zone's `unlisted` setting applies.
- Lookup walks from the full name towards the root, one label at a time, testing an exact table and a
  wildcard table. Both are hash maps, so the cost depends on the number of labels and not on the
  number of records.
- Wildcards match at any depth. In zone files a wildcard does not apply below a name that exists.
  Here it does, which is what people expect from a home DNS server.
- The rules in "What a client gets for a name" apply to a wildcard as to any name.
- The same matching applies to names allowed or blocked by hand and to the domains in routing rules.
  Subscribed blocklists use the matching described in [0011](0011-blocklist-design.md).

Patterns are limited to these forms. There are no regular expressions on the query path.

### Filters

Three kinds of entry can allow or block a name: entries added by hand, subscribed allowlists and
subscribed blocklists.

**Entries added by hand** each have a name, optionally "include subdomains", a kind (allow or block)
and optionally a client group. Among all the entries that match the name and the client, one decides:

1. An entry for a client group beats an entry for everyone. Between two groups, the one that matches
   the client more closely wins. If they match equally, both go on to the next test.
2. Then the more exact name wins: an exact name over a longer suffix, over a shorter one.
3. If both an allow and a block entry are left, allow wins.

Said in one breath: rules for you beat rules for everyone, then the more exact name wins, then allow
wins. Client comes first so that allowing `music.example.com` for everyone does not undo "block
`example.com` for the children".

**Subscribed lists** are consulted only if no hand entry decided. Each subscription says whom it
applies to:

- `everyone`, optionally `except` some client groups, or
- a list of client groups, which cannot be empty.

A client in any excepted group is excepted, and a client in any listed group is included.

Removing the last group from a list is refused, with the ways out named in the error: apply the list
to everyone, turn it off, or delete it. It is never silently widened to everyone. Among the lists
that apply to the client, an allowlist entry beats a blocklist entry.

The **blocked answer** is a setting. By default it is `0.0.0.0` for A, `::` for AAAA and an empty
answer for other types, with a TTL of 10 seconds so that allowing a name takes effect quickly.
NXDOMAIN is the alternative. An Extended DNS Error is added so that clients which understand it can
say the name was blocked.

### Routing rules and upstream groups

An **upstream** is one resolver address with a protocol: UDP with TCP fallback, DoT or DoH. An
**upstream group** is an ordered set of upstreams with a strategy:

| Strategy | Behaviour |
| --- | --- |
| `fastest` | Prefer the one with the lowest recent response time, and try others occasionally. This is the default |
| `failover` | Use the first that is working |
| `race` | Ask two at once and use the first answer |
| `rotate` | Spread queries evenly |

A **routing rule** chooses the group from the queried name, the client, or both. One rule is chosen:

1. The rule with the most specific domain wins. A rule with no domain is the least specific.
2. Between rules for the same domain, a rule with a client group beats one without. Between two with
   client groups, the group that matches the client more closely wins, and on an equal match the
   group with the lower key.

The group used when no rule matches is named by the setting `dns.upstream.default`. This covers the
common cases: a work domain sent to a VPN resolver, reverse lookups for private ranges sent to the
router, and children's devices sent to a filtering resolver.

```mermaid
flowchart LR
    q["Query that reached stage 5"] --> rr{"Routing rules:<br/>most specific domain,<br/>then closest client group"}
    rr -- "corp.example.com" --> g1
    rr -- "client group kids" --> g2
    rr -- "no rule matches" --> g3
    subgraph g1["Group vpn, failover"]
        u1["192.0.2.53, UDP"]
    end
    subgraph g2["Group filtered, failover"]
        u2["DoH resolver"]
    end
    subgraph g3["Group default, fastest"]
        u3["DoT resolver 1"]
        u4["DoT resolver 2"]
    end
```

Each upstream has a health state. It is marked down after repeated failures and tried again with
increasing delays. Timeouts are short, and a query moves to the next upstream within the client's
patience.

Upstream hostnames for DoT and DoH are resolved through bootstrap addresses given with the upstream,
never through minidns itself.

### Caches

| Cache | Key | Notes |
| --- | --- | --- |
| Answers | Name, type, class, upstream group, and the DO and CD flags of the query | Shared by all clients of a group. Holds negative answers too |
| In-flight queries | The same key | Merges identical queries, so a burst causes one upstream query |
| Upstream connections | Upstream | Reuses TCP, TLS and HTTP connections |

- The answer cache has a fixed memory budget, split into shards so that cores do not contend. When
  full it evicts the entries used least recently.
- `dns.cache.size` defaults to `auto`: a share of what the memory limit leaves after the blocklist,
  between 8 MB and 48 MB. A small setup therefore gets a small cache without being told to. Settings
  shows the size that results.
- Entries are stored as bytes in a few large arrays and not as separate objects, so that the cache
  adds almost nothing to the work of the garbage collector.
- TTLs are clamped to a configured minimum and maximum, and count down while cached.
- If upstreams fail, expired entries may be served with a short TTL, as described in
  [RFC 8767](https://www.rfc-editor.org/rfc/rfc8767).
- A frequently used entry is refreshed shortly before it expires.
- The cache is flushed for a group when that group's upstreams change. Changes to blocking need no
  flush, because the cache holds unfiltered answers.
- Custom records and blocked answers are not cached. They are already in memory.

### Answer checks

- Each CNAME target in an answer is judged by the filters in stage 4, for the same client. If a
  target is blocked, the whole answer is replaced by the blocked answer.
- This is skipped when the queried name itself was allowed for the client.
- A setting can drop answers from public upstreams that contain private addresses, which protects
  devices on the network from DNS rebinding. It is off by default, because some legitimate services
  answer with private addresses on purpose.

### Snapshots

Configuration is immutable in memory. A change builds a new snapshot from the tables below and swaps
it in atomically, so queries take no lock and never see a half-applied change. Both copies exist
briefly during a swap, and memory budgets allow for that.

```mermaid
flowchart LR
    w["Write committed<br/>to config.db"] --> b["Build new snapshot<br/>from the tables"]
    b --> v{"Valid?"}
    v -- "no" --> keep["Keep the current snapshot,<br/>report the failure"]
    v -- "yes" --> swap["Atomic pointer swap"]
    swap --> newq["New queries read<br/>the new snapshot"]
    swap --> oldq["Queries in progress finish<br/>on the old one, then it is freed"]
```

A snapshot contains the prefix table for clients, the exact and wildcard tables for records, the
zones, the tables for names allowed and blocked by hand, the routing rules, and a reference to the
current compiled blocklists.

### DNS library

Use `codeberg.org/miekg/dns`, the successor to `github.com/miekg/dns`.

- The v1 README says that it "will only see specific fixes and nothing else" and that the repository
  will be archived at some point.
- The v2 README claims 2-3x the performance of v1. We have not verified this.
- A [prototype](../agent-research/2026-12-26-001-dns-library-and-storage.md) resolved, blocked and
  forwarded correctly with it.
- It supports DoT and DoH for both clients and upstreams, so serving them can be added later. DoQ would
  need another library.
- **Main risk:** v2 is before v1.0.0, reserves the right to make breaking changes, and suggests 2028
  for a stable release.

To contain that risk, pin the version and let only the listener, upstream and message-handling
packages import it.

The prototype also found problems to work around: message buffers must not be replaced with smaller
ones, and stopping a TCP server while it is handling a request causes a data race. The DoH helper sets
a fixed 10-minute cache time, which we would replace with one based on the record's TTL.

### Tables

`config.db` holds the replicated configuration. The source of truth is the packets, as defined in
[0006](0006-clustering-data.md). A packet can have several rows while it has siblings.

```sql
CREATE TABLE packet (
  type     TEXT    NOT NULL,
  id       TEXT    NOT NULL,
  sibling  BLOB    NOT NULL,           -- digest of version and value
  schema   INTEGER NOT NULL,
  value    BLOB    NOT NULL,           -- JSON
  version  BLOB    NOT NULL,           -- version vector, by node and incarnation
  term     INTEGER NOT NULL,           -- the reign: term and primary
  primary_id TEXT  NOT NULL,
  origin   TEXT    NOT NULL,
  deleted  INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (type, id, sibling)
) WITHOUT ROWID;

CREATE TABLE reign (
  term INTEGER NOT NULL, primary_id TEXT NOT NULL,
  PRIMARY KEY (term, primary_id)
) WITHOUT ROWID;

CREATE TABLE reign_parent (            -- a reign that followed a merge has several parents
  term INTEGER NOT NULL, primary_id TEXT NOT NULL,
  parent_term INTEGER NOT NULL, parent_primary_id TEXT NOT NULL,
  PRIMARY KEY (term, primary_id, parent_term, parent_primary_id)
) WITHOUT ROWID;

CREATE TABLE changeset (               -- replicated journal
  id          TEXT PRIMARY KEY,
  term        INTEGER NOT NULL, primary_id TEXT NOT NULL,
  author      TEXT,
  summary     TEXT,
  idempotency TEXT UNIQUE,
  state       TEXT NOT NULL,           -- probation, good, reverted
  before      BLOB NOT NULL            -- previous value of each packet it changed
);

CREATE TABLE purge_floor (             -- per origin, below which deletion markers were removed
  node TEXT NOT NULL, incarnation INTEGER NOT NULL, counter INTEGER NOT NULL,
  PRIMARY KEY (node, incarnation)
) WITHOUT ROWID;
```

The API needs to list, filter and page through DNS data, and to check references. For that, typed
tables are maintained from the value in use of each packet, in the same transaction as each write.
They can be rebuilt from `packet` at any time, and are never synced themselves.

```mermaid
erDiagram
    ZONE ||--o{ RECORD : "holds, by longest suffix"
    RECORD ||--|{ RECORD_ANSWER : "answers, in order"
    RECORD_ANSWER ||--o{ RECORD_ANSWER_CLIENT : "for these clients"
    CLIENT_GROUP ||--|{ CLIENT_GROUP_PREFIX : "addresses and CIDRs"
    CLIENT_GROUP ||--o{ RECORD_ANSWER_CLIENT : "named by"
    CLIENT_GROUP |o--o{ ROUTING_RULE : "condition, optional"
    CLIENT_GROUP ||--o{ LIST_SCOPE : "includes or excepts"
    CLIENT_GROUP |o--o{ NAME_OVERRIDE : "scope, optional"
    LIST_SUBSCRIPTION ||--o{ LIST_SCOPE : "applies to"
    UPSTREAM_GROUP ||--|{ UPSTREAM_GROUP_MEMBER : "ordered members"
    UPSTREAM ||--o{ UPSTREAM_GROUP_MEMBER : "member of"
    UPSTREAM_GROUP ||--o{ ROUTING_RULE : "chosen by"
```

```sql
CREATE TABLE zone (
  name TEXT PRIMARY KEY,                -- lower case
  unlisted TEXT NOT NULL                -- forward or not_found
);
CREATE TABLE record (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,                   -- full name, lower case
  wildcard INTEGER NOT NULL,
  type INTEGER NOT NULL,
  ttl INTEGER NOT NULL,
  zone TEXT NOT NULL REFERENCES zone(name),  -- worked out: the longest zone the name falls under
  UNIQUE (name, wildcard, type)
);
CREATE TABLE record_answer (
  record_id INTEGER NOT NULL REFERENCES record(id),
  position INTEGER NOT NULL,
  action TEXT NOT NULL,                 -- values, nodata, nxdomain, forward
  rdata BLOB,
  PRIMARY KEY (record_id, position)
);
CREATE TABLE record_answer_client (     -- no rows means everyone
  record_id INTEGER NOT NULL,
  position INTEGER NOT NULL,
  client_group TEXT REFERENCES client_group(key),
  prefix TEXT,                          -- a literal address or CIDR, when no group is named
  FOREIGN KEY (record_id, position) REFERENCES record_answer(record_id, position)
);
CREATE TABLE client_group (key TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE);
CREATE TABLE client_group_prefix (
  client_group TEXT NOT NULL REFERENCES client_group(key),
  prefix TEXT NOT NULL,
  PRIMARY KEY (client_group, prefix)
);
CREATE TABLE upstream (
  key TEXT PRIMARY KEY, address TEXT NOT NULL, protocol TEXT NOT NULL, bootstrap TEXT
);
CREATE TABLE upstream_group (
  key TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE, strategy TEXT NOT NULL
);
CREATE TABLE upstream_group_member (
  upstream_group TEXT NOT NULL REFERENCES upstream_group(key),
  upstream TEXT NOT NULL REFERENCES upstream(key),
  position INTEGER NOT NULL,
  PRIMARY KEY (upstream_group, upstream)
);
CREATE TABLE routing_rule (
  domain TEXT NOT NULL DEFAULT '',      -- '' means any domain
  client_group TEXT NOT NULL DEFAULT '',-- '' means everyone
  upstream_group TEXT NOT NULL REFERENCES upstream_group(key),
  PRIMARY KEY (domain, client_group)
);
CREATE TABLE list_subscription (
  url TEXT PRIMARY KEY,
  seq INTEGER NOT NULL UNIQUE,          -- small integer used in the compiled blocklist
  name TEXT NOT NULL,
  kind TEXT NOT NULL,                   -- block or allow
  enabled INTEGER NOT NULL,
  scope TEXT NOT NULL,                  -- everyone or groups
  refresh_seconds INTEGER NOT NULL
);
CREATE TABLE list_scope (
  url TEXT NOT NULL REFERENCES list_subscription(url),
  client_group TEXT NOT NULL REFERENCES client_group(key),
  excepted INTEGER NOT NULL,            -- 1: scope is everyone, and this group is left out
  PRIMARY KEY (url, client_group)       -- 0: scope is groups, and this group is included
);
CREATE TABLE name_override (
  name TEXT NOT NULL,
  include_subdomains INTEGER NOT NULL,
  client_group TEXT NOT NULL DEFAULT '',-- '' means everyone
  kind TEXT NOT NULL,                   -- block or allow
  PRIMARY KEY (name, include_subdomains, client_group)
);
```

Columns that mean "everyone" hold an empty string and not NULL. SQLite treats NULLs in a key as
distinct from each other, which would allow duplicate rows.

Settings, users and cluster members have similar tables, described in their own RFCs.

`local.db` holds data that belongs to one node:

```sql
CREATE TABLE stat_bucket (
  start INTEGER NOT NULL, kind TEXT NOT NULL, key TEXT NOT NULL, count INTEGER NOT NULL,
  PRIMARY KEY (start, kind, key)
) WITHOUT ROWID;
CREATE TABLE last_known_good (id INTEGER PRIMARY KEY CHECK (id = 1), changeset TEXT, snapshot BLOB);
```

Blocklist entries are not in SQLite. See [0011](0011-blocklist-design.md).

The database is opened in WAL mode with a small page cache. All writes go through one connection.

## Alternatives

### DNS library

- **`github.com/miekg/dns` (v1):** stable and widely used, but starting here means planning a
  migration from the first day. It is the fallback if v2 proves too unstable.
- **`golang.org/x/net/dns/dnsmessage`:** a message parser only. We would have to write the server,
  client and much of the record handling ourselves.

### Pipeline

- **Blocking before custom records.** A local record for a blocked name would then never answer, which
  would surprise anyone who added it on purpose.
- **Caching filtered answers** for each set of lists. It avoids the CNAME check on a hit, but
  multiplies the cache by the number of distinct client policies.
- **Regular expressions for names**, as Pi-hole offers. Powerful, but each one is tested against every
  query, and a careless one is slow. They could be added later behind a limit.

### Records and clients

These were proposed in review. Each changes the model more than a fix would, so they are recorded in
[the review decisions](../agent-plans/2026-12-26-001-rfc-review-decisions.md) for the maintainer and
are not adopted here.

- **One entry per name**, holding every type and one set of client rules. Records of a name could
  then never disagree, and it is how the UI in [0009](0009-ui-design.md) presents a name. It changes
  the unit of storage and replication.
- **The closest client group wins**, with no order to manage. Nothing can be shadowed by an earlier
  answer. A broad rule can then never be placed above a narrow one.
- **Names without zones**, with an optional entry for a domain that says what happens to unlisted
  names. It removes the zone as a thing to create first.
- **Blocking switched off for a client group in one place**, as a property of the group, instead of
  an exception on each list.
- **One kind of upstream**, a named entry with one or more servers, with no separate groups.

### Tables

- **Typed tables as the source of truth**, with version columns on each row and no `packet` table. One
  copy of the data instead of two, but sync and merge would then need code for each table, and a node
  could not store a type it does not know.
- **Packets only**, with the API filtering in memory. The least storage, and reasonable at these sizes.
  It gives up constraints and makes paging through a few thousand records hand-written code.

## Open questions

1. Are derived typed tables worth the second copy, or should the API read packets and filter in
   memory? At home scale either would work.
2. Should wildcards match at any depth, as proposed, or follow zone-file rules?
3. Should clients be identifiable by something other than address, such as MAC address? IPv6 privacy
   addresses change, which defeats a rule for one device, and a node on another VLAN cannot see MAC
   addresses.
4. Should PTR records be generated from A and AAAA records in custom zones?
5. Is trusting the upstream for DNSSEC enough until local validation is added? A local record for a
   name in a signed public zone fails on clients that validate for themselves.
6. Which Extended DNS Error code should a blocked answer carry: 15 (Blocked) or 17 (Filtered)?
7. Should rebinding protection be on by default, with a list of exempt domains?
