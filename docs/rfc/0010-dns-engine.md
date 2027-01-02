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

A rule names client groups by key, and never an address or a CIDR of its own. An address is written
in a group and nowhere else:

- **A VLAN is a client group** with the subnets of that VLAN, in IPv4 and IPv6. minidns never sees a
  VLAN tag, only the address that a query comes from.
- **Renumbering is one edit.** Change the subnet in the group, and every record, filter entry,
  routing rule and list that names the group follows.
- **"What uses this subnet?" has an answer.** The group lists everything that names it.
- **A rule for one subnet that has no group yet** does not need a detour. The UI creates and names the
  group from the place where the rule is written, and the API saves both in one changeset
  ([0008](0008-api-design.md), [0009](0009-ui-design.md)).

A device with both IPv4 and IPv6 addresses is two addresses, and may land in different groups unless
the group lists both. The UI warns when a group has addresses of only one family.

minidns sees the address a query arrives from. A router or tunnel that rewrites source addresses
hides the real client, and every rule by client then sees the router. The lookup page always shows
"you are this address, in these groups" so that this is noticed.

#### Deleting a group that is in use

A group that hundreds of records name must not have to be removed from each by hand first, and
deleting it must not change who sees what by accident. A delete therefore says what happens to the
references, and the group and its references change in one changeset, which one undo puts back.

| Request | Effect |
| --- | --- |
| Delete, and say nothing about references | Refused with `in_use` and a count of what names the group. Nothing changes |
| Delete and **remove** the references | Each reference is removed as in the table below |
| Delete and **move** the references to another group | The other group's key takes the place of this one everywhere |

Removing never widens a rule. It can take an answer away from some clients, and it can never hand
one to clients who did not have it.

| Reference | When it is removed |
| --- | --- |
| An answer of a record, for this group only | The answer is removed. The record's other answers stay |
| An answer of a record, for several groups | Only this group is taken out of the answer |
| A record left with no answers | The record is deleted. The refusal counts these separately, so that the person sees it first |
| A filter entry or a routing rule for this group | Deleted |
| A list that applies to this group only | Switched off. It is not widened to everyone |
| A list that applies to several groups, or excepts this one | The group is taken out |

When references are moved and the other group already has a rule in the same place, such as a filter
entry for the same name, the other group's rule stays and the moved one is dropped. The response says
how many.

A removal that touches more items than one changeset may hold is written as several, with the group
deleted in the last ([0006](0006-clustering-data.md)).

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
    { "clients": ["guests", "iot"],             "action": "nxdomain" },
    { "values": ["192.0.2.10"] }
  ]
}
```

```mermaid
flowchart LR
    q["nas.home.example.com A"] --> a1{"Client in<br/>group vpn?"}
    a1 -- "yes" --> v1["192.0.2.200"]
    a1 -- "no" --> a2{"Client in guests<br/>or iot?"}
    a2 -- "yes" --> v2["NXDOMAIN"]
    a2 -- "no" --> a3["No condition:<br/>192.0.2.10"]
```

- Answers are tried in order and the first whose condition matches is used. The order is the order of
  the list inside the record.
- `clients` lists the keys of one or more client groups. An answer without `clients` matches
  everyone, and can only be last.
- A record has at most 32 answers. The limit is checked by the program, so a release can raise it
  without changing the database.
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
a name agree, and it gives the same result on every node.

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
- Records of one name that disagree raise a minor assertion naming them.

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

**Pausing blocking** turns off every block for a limited time, as the quickest test of whether blocking
broke a site:

- Stage 4 then blocks nothing, whether by hand or by a list, and stage 8 skips the CNAME check. Custom
  records, routing rules and the names answered locally work as before.
- It applies to every client, and to every node of a cluster.
- A pause always has an end, at most 24 hours ahead. The end is stored as a time in the replicated
  configuration, so neither a restart nor a change of primary leaves blocking off.
- Each node compares that time with its own clock. A node whose clock is wrong resumes early or late.
- Answers given during a pause stay in the caches of clients until their TTL runs out.

**Blocking on a schedule** comes in v2. Its design is open. See the open questions.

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

Configuration is immutable in memory. A change makes a new snapshot and swaps it in atomically, so
queries take no lock and never see a half-applied change.

A snapshot holds one index for each kind of item: the prefix table for clients, the exact and
wildcard tables for records, the zones, the entries allowed and blocked by hand, the routing rules,
the upstream groups, and a reference to the current compiled blocklists.

A snapshot is not rebuilt from the database at each change. A changeset already says which items
changed, so it is applied to the snapshot in memory, in the same way on the primary and on a standby:

```mermaid
flowchart LR
    w["Changeset committed<br/>to cluster.db"] --> c["Copy the indexes of the<br/>kinds it touches, apply it"]
    c --> v{"Valid?"}
    v -- "no" --> keep["Keep the current snapshot,<br/>report the failure"]
    v -- "yes" --> swap["Atomic pointer swap"]
    swap --> newq["New queries read<br/>the new snapshot"]
    swap --> oldq["Queries in progress finish<br/>on the old one, then it is freed"]
```

- **After a failed apply, the next snapshot is built from the database.** A node that kept its
  snapshot because a changeset could not be applied does not apply the next changeset on top of it:
  the snapshot would then lack the one that failed, while the journal says that the node is up to
  date. It marks the snapshot as behind, and on every later changeset builds a whole snapshot from
  `cluster.db`, as at a start, until one is valid. Only then does it apply changesets in memory
  again.
- **Only what changed is copied.** Adding one record copies the record index and shares every other
  index with the snapshot before. With 10,000 records that is estimated at about a millisecond and a
  megabyte of short-lived memory. Neither figure has been measured.
- **The DNS cache is told what changed.** A changed record or filter entry evicts that name. A changed
  client group or routing rule empties the cache.
- **The whole is read from `cluster.db` only at start,** and after a node took a copy of the
  database.

What a change sets off, by kind:

| Changed | In memory | Besides |
| --- | --- | --- |
| Record, filter entry | Copy that index | Evict the name from the cache |
| Zone | Rebuild the list of zones. A record finds its zone at lookup | Evict names under the zone |
| Client group | Rebuild the prefix table | Empty the cache |
| Upstream, upstream group | Rebuild the groups | Close and open connections |
| Routing rule | Rebuild the rule index | Empty the cache |
| List subscription | Update the list of subscriptions | Download and compile, off the query path ([0011](0011-blocklist-design.md)) |
| Setting | None | The component that owns the key is reconfigured |

#### Lookups behind interfaces

The resolver does not reach into the snapshot's maps. Each stage asks through a small Go interface,
such as "the records of this name", "the filter entries for this name and its parents" and "the
routing rules for this domain and its parents". The snapshot in memory is the one implementation.

This leaves room for a later one that answers from `cluster.db` on a board with very little memory,
behind the same interfaces, without touching the resolver. It is not built now, for these reasons:

- **The saving is small.** All the configuration of a home with 10,000 records is estimated at 3 to
  5 MB. Blocklists, the DNS cache and statistics use far more, and each of those already has a
  limit. The low-memory profile in [0004](0004-configuration.md) is made of those limits.
- **Most lookups are misses.** Nearly every query is for a name with no record here, so a cache of
  recent hits does not help. A disk-backed lookup needs a set of all names in memory to say "not
  here" without reading, which is already much of what the full index costs.
- **DNS would depend on the database.** Today a node whose `cluster.db` is busy or damaged keeps
  answering from memory.

The storage is shaped so that it stays possible. An item's id is the key that a lookup would use,
with the name first: every record of `nas.home.example.com` is one range read of the primary key of
`item`, from `nas.home.example.com/`, and needs no index. If it is built, it is for records, filter
entries and routing rules only, which are the kinds that can be large. Zones, groups, upstreams and
settings are in memory in every profile.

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

`cluster.db` holds the replicated configuration in two tables, as defined in
[0006](0006-clustering-data.md): `item`, with one row for each configured thing, and the journal of
changesets. Both are in [`app/sql-schema.sql`](../../app/sql-schema.sql), which says what each table
and column is for, and lists each kind of item with its id and its value.

There is no table for each kind of DNS data. A home has a few thousand items, and up to about 10,000
records at the most. All of it is read at start and held in memory, where the API lists, filters and
pages it, and where references are checked.

The diagram shows how the things relate. It is a model of the data, not of tables: each box that is
marked as an item is one row of `item`, and the other boxes are lists inside that row's value.

```mermaid
erDiagram
    ZONE ||--o{ RECORD : "holds, by longest suffix"
    RECORD ||--|{ RECORD_ANSWER : "answers, in order, inside the record"
    CLIENT_GROUP ||--|{ CLIENT_GROUP_PREFIX : "addresses and CIDRs, inside the group"
    CLIENT_GROUP }o--o{ RECORD_ANSWER : "named by, by key"
    CLIENT_GROUP |o--o{ ROUTING_RULE : "condition, optional"
    CLIENT_GROUP }o--o{ LIST_SUBSCRIPTION : "included or excepted, by key"
    CLIENT_GROUP |o--o{ FILTER_ENTRY : "scope, optional"
    UPSTREAM_GROUP }o--|{ UPSTREAM : "ordered members, by key"
    UPSTREAM_GROUP ||--o{ ROUTING_RULE : "chosen by"
```

| Thing | Stored as | Id | Holds inside its value |
| --- | --- | --- | --- |
| Zone | item `zone` | the zone's name | what happens to unlisted names |
| Record | item `record` | name / type, such as `nas.home.example.com/1` | the TTL and the ordered answers, each with its values or action and the keys of its client groups |
| Client group | item `client_group` | its key | the display name and the prefixes |
| Filter entry | item `filter_entry` | name / subdomains or not / client group | allow or block |
| Upstream | item `upstream` | its key | protocol, host, port and the rest |
| Upstream group | item `upstream_group` | its key | the strategy and the ordered keys of its upstreams |
| Routing rule | item `routing_rule` | domain / client group | the key of the upstream group |
| List subscription | item `list_subscription` | the URL | name, kind, refresh, and the keys of the groups it applies to or excepts |

What follows from storing a thing as one row:

- **One edit is one small write.** Changing an answer of a record rewrites that record's row, of a
  few hundred bytes, and appends one journal entry.
- **An order cannot be half changed.** The answers of a record and the members of an upstream group
  are lists in one value.
- **Deleting a thing takes its parts with it.** No answer or prefix is left behind.
- **A reference is a key, and the program keeps it true.** The database does not know that a record
  names a client group. The primary refuses a write that names a group, an upstream or an upstream
  group that does not exist, and a delete says what happens to what names the item, as above.
- **A part that means "everyone" is empty** in an id, such as a routing rule for `corp.example.com`
  and all clients: `corp.example.com/`.

Settings, users and cluster members are items too, described in their own RFCs.

`local.db` holds what belongs to one node: its counters and marks, the clients it has seen with
their counts, the state of its list downloads and its statistics. Those have tables of their own,
because they are written often or read by range. They are in the schema file too.

Blocklist entries are not in SQLite. See [0011](0011-blocklist-design.md).

Both databases are opened in WAL mode with a small page cache. All writes to one go through one
connection.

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

- **Typed tables as the source of truth**, with no `item` table. The database could then enforce
  references and sort and page for the API. The journal would need a form for each table, a node
  could not store a kind that it does not know, and each new kind would be a migration on every node.
- **Typed tables beside `item`**, maintained from each value in the same transaction. An earlier
  draft proposed this for the API. It is a second copy that can disagree with the first, in a file
  that must be identical on every node, for data that fits in memory many times over.
- **A row for each answer of a record.** Two people who changed different answers of one record on
  the two sides of a split would then not conflict. Reordering would touch several rows, a lookup
  would be a range read, and deleting a record would have to delete its answers.
- **An address or a CIDR written in a rule**, beside group keys. It saves creating a group for a
  subnet that is used once. The same subnet then ends up written in many rules, a renumbering means
  finding each of them, and deleting or moving a group misses them. The UI gives the shortcut
  instead, by creating the group where the rule is written.
- **Answering from SQLite on the query path**, with a cache of recent answers in front, to save
  memory. See "Lookups behind interfaces" for why it waits.

## Open questions

1. Is 32 answers for one record the right limit, and should a limit on items of each kind exist at
   all, beside the limit on the whole database?
2. Should wildcards match at any depth, as proposed, or follow zone-file rules?
3. Should clients be identifiable by something other than address, such as MAC address? IPv6 privacy
   addresses change, which defeats a rule for one device, and a node on another VLAN cannot see MAC
   addresses.
4. Should PTR records be generated from A and AAAA records in custom zones?
5. Is trusting the upstream for DNSSEC enough until local validation is added? A local record for a
   name in a signed public zone fails on clients that validate for themselves.
6. Which Extended DNS Error code should a blocked answer carry: 15 (Blocked) or 17 (Filtered)?
7. Should rebinding protection be on by default, with a list of exempt domains?
8. How should blocking on a schedule work in v2? It needs a time zone that is the same on every node, a
   rule for the change to and from summer time, and a safe behaviour on a board that starts with the
   wrong time.
