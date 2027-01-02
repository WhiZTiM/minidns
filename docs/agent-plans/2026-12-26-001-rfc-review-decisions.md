# RFC review: what changed and what needs a decision

Status: in progress. The review is finished and its straightforward results are in the RFCs. The
decisions in "Needs the owner's decision" are open, apart from 13, 14 and 15, which later designs
have overtaken. "Mockups that need a follow-up" lists what the mockups still have to show.

2027-01-02: parts of this record describe designs that have since been replaced. The text below is
kept as it was written, with a dated note where a decision was overtaken.

- **Cluster data.** Version vectors, siblings, reigns, incarnations, deletion markers, the table of
  repairs, conflicts that root settles and merge reports are gone. Only the primary writes, and every
  change is one entry in a journal that standbys follow. After a split the primary's history stands,
  and the other side's changes are made again or set aside. Two established clusters can no longer be
  merged. See [0005](../rfc/0005-clustering-design.md) and [0006](../rfc/0006-clustering-data.md).
- **Safe mode.** Probation, blame, the automatic revert, quarantine and a mode in which only root can
  write are gone. There is a check before saving, an undo by a person, and a node that only forwards
  after three failed starts. See [0007](../rfc/0007-cluster-health.md).
- **Client groups.** A rule names client groups only, never an address or a CIDR. See
  [0010](../rfc/0010-dns-engine.md).

## What this is

RFCs 0001 to 0016 were reviewed from three directions: correctness of the designs, how well the
product hangs together for a home user, and the UI. Each reviewer replied twice. Changes that were
plainly right, and the smallest fix for anything that was actually broken, were applied to the RFCs.
Anything that would change the model the RFCs were written around was left alone and is listed here
instead.

The model that was kept: custom zones; records whose answer depends on the client's address or
CIDR; several upstreams in groups; one to eight nodes with weights; `X-Host` with `primary`, `self`
or a node name; set merges plus "which side is authoritative" for the rest; the roles root, admin,
editor and viewer; SQLite; 256 MB with two million names on a Raspberry Pi 3; and the phases MVP to
v4.

Three things limit how far this review can be trusted:

- Nothing was run. No code exists yet, and every finding is from reading.
- The correctness reviewer's second pass covered 0005, 0006, 0007, 0010, 0011, 0013 and the zone
  paths in 0008. It did **not** re-read 0002, 0012, 0015, 0016 or the rest of 0008 after they were
  changed.
- The fixes applied after the second replies were checked by nobody. They are marked "round 2"
  below. Two of them are more than a wording change: an alias that applies to some clients only,
  and the root password reset as a write by a node that is not primary.

## Changes made without being asked for

These go beyond what any earlier draft said. They were kept because the alternative was a known
defect, but each is a design choice that the owner has not seen. The first is the largest.

1. **The spanning tree is gone.** Earlier drafts had the primary compute a tree and close the other
   links. 0005 now keeps a link between every pair of nodes. Heartbeats are passed on, and
   duplicates are dropped by a counter per origin. With eight nodes that is at most 28 links. It
   removes two failures: a tree computed by a primary that has just failed, and a healing link that
   belongs to neither side's tree and is closed before the merge. See 0005, "Alternatives".
2. **Being eligible to be primary is separate from being healthy.** A node whose upstreams are all
   down is unhealthy and can still be primary. Otherwise an internet outage would leave the cluster
   with no primary.
3. **A node must be "waiting to be joined".** Knowing the cluster key is not enough to make a node
   adopt a cluster. A fresh node is waiting already. A node that was set up must be opened by root,
   for a limited time. A node that joins discards its own configuration, users included.
4. **Safe mode blames more narrowly.** A changeset is blamed only if a check that depends on
   configuration was passing, then failed, and the changeset touched the kind of data that check
   declares. If the primary fails, everything still on probation is reverted once. If only a standby
   fails, that node alone falls back to its last good configuration and asks root.
5. **Setup needs a one-time code** that a fresh node prints to its log.
6. **A new primary collects first.** It refuses writes until it holds everything that any reachable
   node holds, or a timeout passes.
7. **Siblings and reigns.** Concurrent versions of an item are all kept until one replaces them, and
   every write is stamped with the term and primary it was made under. "Sides" of a split are worked
   out from that, not stored.

## Applied

One line each, with the finding it answers. C, W and Q numbers are the correctness reviewer's; P
is the product reviewer; U is the UI reviewer.

### 0001 Core server design

- Clustering summary uses "eligible", every-pair links and the merge report (C2, item 1 above).
- Decisions table updated, and a "Review" section links to this document.

### 0002 Product requirements

- First install mentions the setup code; "Add a node" lists the steps on the first node and says
  the new node's configuration is replaced (P 3a, round 2).
- "Allow a name" and "an answer for some clients" replace "allowlist" and "rule" (P terminology).
- Requirement on lost changes now reads: in use, in a shown conflict, or in a merge report (C7).
- Cache budget, deletion-marker note and the v2 and v3 phase wording follow 0006 and 0007 (P6).

### 0003 Core architecture and 0004 Configuration

- "Client list" became "client group" everywhere (U, P).
- 0004: `dns.cache.size` defaults to `auto`; `dns.upstream.default` names the default upstream
  group; an override is keyed by node ID (P B1, U gap 10).

### 0005 Clustering design

- Every-pair links; heartbeats ordered by incarnation, boot counter and sequence (C1).
- "Eligibility" section; a lone node becomes eligible after the startup wait (C2).
- Taking over ends when the node holds what others hold, with a timeout (C3). Round 2: the test
  covers writes by nodes that are now down (W2), and the condition is met once and not re-tested
  (W1).
- A higher-ranked node that lacks only its hold time blocks a claim, to avoid a flap at every cold
  start (W3, round 2).
- `X-Host: all` removed, and left as an open question. Lookup defaults to the receiving node and
  accepts a node name (U 1, round 2).
- Joining: "waiting to be joined", `POST /cluster/joinable`, a join choice on the setup page (P 3a,
  U gap 1, round 2). Merging two clusters needs root on both.

### 0006 Clustering data

- Datasets are zones, records and upstream groups again (C8). A record's ID is its full name,
  wildcard flag and type (Q1.3).
- Incarnations and rollback detection, including a standby that never wrote (C5). Round 2: a new
  incarnation is above anything a reachable member holds for the node (W5), and a sync from the
  beginning copies the source's counters and removal points (W6).
- Reigns with several parents, and sides worked out from siblings (C4). Round 2: a node whose
  collection timed out is not a parent (W4).
- Deletion markers are removed only when every member has acknowledged them (C6).
- The primary writes the result of an automatic merge and its merge report entry together (C7).
- Table of repairs for a merged configuration that is invalid as a whole (C9, C14). Round 2: the
  row that sent a rule with a deleted upstream group to the default group was removed, because it
  contradicted the row above it (W11).
- A changeset's state only moves forward, and a merge keeps the later one (W12, round 2).
- A sync round is stored whole or not at all, identified by a round ID (C13).

### 0007 Cluster health and safe mode

- Checks declare which kinds of data they depend on; blame needs the changeset to touch one (C12).
- Quarantine for a failing standby; `cluster.quarantined` does not block eligibility elsewhere
  (C11).
- A quarantined node that must take over reverts nothing; reverting an old changeset restores only
  what has not changed since (C10).

### 0008 API design

- One request writes a whole name, with new client groups in the same changeset (P A2, U gaps 1, 4
  and 5).
- `POST /dns/lookup` with several types and clients, a draft, and warnings (U gap 6, U 8 and 9).
- Paths for setup, recent clients, routing rules, suggested lists, conflict preview, merge reports,
  cluster statistics and query log, changesets (U gaps 8 to 16).
- Writes return a changeset ID and warnings; errors carry field paths and an "in use" list (U gaps
  12 and 13).
- Security section: setup code, `Host` and `Origin` checks, token roles, what an export leaves out.
- Round 2: `/dns/names` renamed `/dns/filters` (P terminology); names addressed by full name, with
  the zone in the path checked (W9, U 10); `Host` accepts the system host name and its `.local`
  form by default (P 3b); setup answers with a session (P 3c); paths to open a node for joining,
  follow a join, ask for a merge, apply one reverted change again, accept a list that shrank, test
  an upstream, change your own password and export both sides of a conflict (U section 3).

### 0009 UI design

Prose only. The mockups were not touched.

- No tree; health and "could be primary" shown separately; quarantined nodes; join replaces the new
  node's configuration (U round 1).
- Safe mode lists every reverted change, each with "Apply again".
- Setup asks for the code, offers joining, and shows which networks are answered (U 8).
- Banners: narrower conflict text, and rows for a quarantined node and for "no root user was left"
  (U 2 and 3).
- Example calls use the real paths (U 4). "Gaps in the API and model" went from sixteen to three.
- Blocklist scope has three choices (U 9). Conflicts with no sides are described (U 7). "Why?" shows
  the stored entry, not the list's original line (U 6).

### 0010 DNS engine

Rewritten.

- A client gets one outcome for a whole name, before the type is looked at: hidden, local, public
  or unlisted (P A1, Q1.1, U gaps 1 to 3).
- Types with no local value: address types stay empty, others follow the zone (U gap 2).
- Zones have `unlisted: forward | not_found` (U gap 3).
- Accepting clients: connected subnets by default, `100.64.0.0/10` offered.
- Filters: entries for a client group, then the more exact name, then allow (Q4, P 2). List scope is
  everyone with exceptions, or a non-empty list of groups (P A3).
- Routing: most specific domain, then the closest client group (P B1).
- The cache comes after routing, and its key includes the upstream group.
- Tables with sibling rows, reigns and the changeset journal.
- Round 2: an alias can apply to some clients and addresses to others (P 1a, U 5); a prefix may be
  in two groups (P 1b); a name between a zone and a record is forwarded in a forwarding zone (W7);
  built-in "does not exist" names give an empty answer above a local zone (W8); a `home.arpa` zone
  set to forward still needs a routing rule (P 1c); a record's zone is recomputed when zones change
  (W9); alias chains are limited to eight.

### 0011 Blocklist design

- List formats follow Pi-hole's parser, checked against its source.
- SipHash-2-4 with a stored key, because Go's `hash/maphash` cannot keep a seed across restarts.
- Allow lists compile to a second file. Every entry with the same 48 bits is examined.
- A limit on partition size while compiling. A filter and checksums for every section and bucket.

### 0012 DNS feature priorities

- Special names, private reverse zones, `home.arpa`, `resolver.arpa`, start-of-authority records
  and "one outcome per name" are P0. Routing rules are P1. Rebinding protection is listed, off.

### 0013 Administration

- Setup code; tokens act with the lower of their role and their user's current role; an export by
  an admin leaves out secrets; login is limited per node; a session cookie belongs to one host.
- Users merge without a person: a deletion wins, otherwise the lower role (C14).
- The root password reset works on any node and with no primary. Round 2: it is the one write that
  a node which is not primary may make, and a reset password beats any other in a merge (W10).

### 0015 Cluster simulation harness and 0016 Failure modes

- 0015: invariants 2, 4 and 7 restated, 11 and 12 added, scenarios 16 to 23 added.
- 0016: rows for a restored disk image, a quarantined standby, an outage mistaken for a bad change,
  no eligible node, a board with no clock battery, a refused local client, DNS rebinding and a
  fresh node claimed by someone else. Two known gaps added.

## Needs the owner's decision

Ordered by how much other work waits on each.

### 1. How a name's answers are stored

- **Question.** One stored item for each name and type, as now, or one for each name?
- **Now.** One per name and type. The names endpoint keeps the records of a name in step, and the
  engine gives a defined result if they disagree. A script that writes single records can still
  make them disagree, and gets a warning.
- **Options.** (a) Keep it. (b) One item per name, holding every type.
- **Who.** The UI reviewer and the product reviewer prefer (b): the UI already presents a name as
  one thing. The correctness reviewer accepts (a) with the outcome rule, and notes that (b) makes a
  conflict cover the whole name.
- **Would change.** 0006 datasets, 0008 records paths, 0010 records and tables.
- **Blocks.** The storage format, which needs an ADR, and the record editor.

### 2. Which answer applies when several match

- **Question.** The first answer in a list ordered by the user, or the most specific client?
- **Now.** Ordered, first match.
- **Options.** (a) Ordered. (b) Most specific wins, with no order to manage.
- **Who.** The correctness reviewer prefers (b): order is one more thing that two sides of a split
  can change differently. The UI reviewer drew (a) and says (b) is a moderate change to the editor.
  The product reviewer is neutral.
- **Would change.** 0010 records, 0009 record editor, six mockup screens.

### 3. Zones, or names and domains

- **Question.** Keep zones, or let the user add names and mark some domains as local?
- **Now.** Zones, with a setting for unlisted names.
- **Who.** The product reviewer suggested names and domains as easier for a home user. Zones are
  the owner's model and were kept.
- **Would change.** 0010, 0008, 0006, 0009 and seven mockup screens.

### 4. What is in the MVP

- **Question.** Which of these move into the MVP: answers by client, Lookup, a recent query log in
  memory, export, pausing blocking, suggested blocklists?
- **Now.** 0002 puts the first three in later phases and does not have pausing.
- **Who.** The product reviewer: pausing blocking, the recent query log and suggested lists belong
  in the MVP, because "why is this blocked?" and the first-run check depend on them.
- **Would change.** 0002 phases, 0009 delivery, 0012.

### 5. Blocking off for a client group

- **Question.** Should a client group have a switch that turns all blocking off for it?
- **Now.** A list can except groups, so each list must be told about the TV. A new list blocks the
  TV again until someone excepts it.
- **Who.** The product reviewer: include, in v1.
- **Would change.** 0010 client groups and filters, 0009, five mockup screens.

### 6. Upstream groups

- **Question.** Keep upstream groups as separate items, or make a group a property of upstreams?
- **Now.** Separate, with a strategy each.
- **Who.** The product reviewer finds one fewer concept easier. Kept as the owner's model.
- **Would change.** 0010 routing, 0006 datasets, 0008, 0009.

### 7. Joining with a code instead of a shared key

- **Question.** Should a node join with a short-lived code shown in the UI, instead of a key placed
  in a file on every node?
- **Now.** A generated key in `config.yaml` on each node, then a restart. Adding a second node
  therefore needs a shell on the first.
- **Who.** The product reviewer: the key is the hardest step in the "add a node" journey.
- **Would change.** 0005 authentication and joining, 0004, 0002.

### 8. `X-Host: all`

- **Question.** Should there be a value that asks every node?
- **Now.** Removed. Combined views use `/cluster/stats` and `/cluster/querylog`.
- **Who.** The correctness reviewer: a header that changes the shape of the response is a trap. The
  UI works with either.
- **Would change.** 0005 request routing, 0008.

### 9. Third parties used by default

- **Question.** Which upstreams and which suggested blocklists does a fresh install name?
- **Now.** The RFCs name none as a decision. Quad9 and HaGeZi's lists came up as candidates.
- **Who.** The product reviewer wants suggestions in setup. The UI reviewer notes that it puts the
  project behind lists that others maintain.
- **Would change.** 0002, 0009 setup, 0011.

### 10. HTTP or self-signed HTTPS for the UI

- **Now.** HTTP by default, with a warning when a password is about to be sent over it.
- **Would change.** 0013, 0008.

### 11. What an editor may do

- **Question.** Who may allow a site? An editor can also change zones and blocklists, which is more
  than a household member needs. May an editor change a client group that a routing rule uses? May
  a viewer use Lookup?
- **Options.** A new role, a narrower editor, or requests that an editor approves.
- **Would change.** 0013 roles, 0009 roles.

### 12. Six entries in the navigation

- **Question.** The UI reviewer proposes six entries. Accept?
- **Would change.** 0009 navigation and the sidebar on every desktop mockup.

### 13. Conflicts lock an item or a whole dataset

- **Now.** Only the items in conflict are locked.
- **Who.** The correctness reviewer accepts this. The earlier draft locked the dataset, which is
  simpler to explain and blocks more.
- **Would change.** 0006 conflicts, 0009 conflicts.
- **2027-01-02: overtaken.** There are no conflicts to settle, and nothing is locked. A change that
  cannot be made again after a split is set aside, and the primary's value stays in use (0006).

### 14. Keeping the last root after a merge

- **Question.** If a merge leaves no root user, should the last one be kept automatically, or
  should recovery need a shell?
- **Now.** Kept automatically, with a banner on every page. This may restore an account that
  someone removed on purpose.
- **Would change.** 0006, 0013.
- **2027-01-02: overtaken.** A split can no longer end without a root user. The primary checks each
  change that it makes again, and one that would remove or demote the last root is set aside (0013).

### 15. A failing standby

- **Question.** Should one standby that fails after a change revert the change for the cluster?
- **Now.** No. That node is quarantined and root is asked.
- **Would change.** 0007.
- **2027-01-02: overtaken.** Nothing is reverted automatically and no node is quarantined. The UI
  names the change after which DNS stopped on the node and offers "Undo" (0007).

### 16. The root reset as a write without a primary

- **Question.** Accept the rule that a shell reset is the one write a non-primary node may make,
  and that a reset password wins a merge?
- **Now.** Applied in round 2 as the correctness reviewer proposed, and unchecked since. The
  alternative is a reset that works on one node only until the cluster is whole.
- **Would change.** 0013, 0006.
- **2027-01-02.** The rule stands in a new form, and still needs the owner's answer. The reset is a
  changeset of the kind `reset`, and the primary always applies it after a split (0013, and open
  question 3 of 0006).

### 17. Smaller questions

- Writes only when most nodes are reachable, as an option, to avoid splits (0005).
- Extended DNS Error 15 or 17 for a blocked answer (0010).
- `@@||example.com^` inside a blocklist as an exception (0011).
- Clients identified by MAC address. Both reviewers who looked say defer (0010).
- Wildcards at any depth, or as in zone files (0010).
- Rebinding protection on by default. The product reviewer says off: homelabs publish private
  addresses in public DNS on purpose (0010).
- "Hidden" as the name of the outcome for `nxdomain`, and "setup code". Both were applied in round
  2 on the product reviewer's suggestion and are easy to change back.

### Features, from the product reviewer

| Feature | Recommendation |
| --- | --- |
| Pause blocking for a set time, for everyone or a client group | Include, MVP |
| Allow or block from the query log | Include, with the query log |
| Recent query log in memory | Include, MVP |
| Suggested blocklists in setup | Include, MVP |
| Blocking off for a client group | Include, v1 |
| Client names from reverse lookups | Include, v1 |
| Statistics by device, with a cap | Include, v1 |
| Conditional forwarding, including reverse lookups to the router | Include, v1 |
| Names from DHCP leases, by forwarding to the router | Include, v1 |
| PTR records generated from local names | Include, v1 |
| Prometheus metrics | Include, v1 |
| Import from Pi-hole or AdGuard Home | Defer to v2 |
| Client names from ARP, MAC vendors, clients by MAC address | Defer |
| Schedules, blocking whole services, safe search, regular expressions | Defer |
| Rebinding protection for answers | Defer, off by default |
| DoT and DoH for clients | Defer, v4 as planned |
| Reading DHCP lease files, a DHCP server | Reject |

## Where reviewers still disagree

1. **Ordered answers or most specific.** Correctness prefers most specific. The UI is drawn for
   ordered. Product is neutral. Decision 2.
2. **One item per name.** UI and product prefer it. Correctness accepts the current form. Decision
   1.
3. **An alias for some clients only.** Product and UI asked for it and it was applied in round 2.
   The correctness reviewer had signed off the older rule, one alias for the whole name, and has not
   seen the new one. The row in 0006 for "an alias and another record both apply" changed with it.
   2027-01-02: the table with that row is gone from 0006.
4. **Lookup on another node.** The UI wants a node selector on Lookup, and 0008 now allows a node
   name. The correctness reviewer had it served only by the receiving node, so that it works with
   no primary. It still does by default.

Not a disagreement, but unchecked: every fix applied after the second replies, as said at the top.

## Mockups that need a follow-up

The mockups are local copies of Claude Design artifacts under [0009](0009/). Each screen exists as
`wireframes/wire-X`, `mockups/light-X` and `mockups/dark-X`. None was changed in this review.

2027-01-02: all mockups were [redrawn on 2026-12-30](2026-12-30-001-mockup-redesign.md), after this
list was written, so check a row against the board before working on it. The rows for `safe-mode`,
`shell-states`, `cluster` and `conflicts` asked for the old designs and have been rewritten, and the
last three rows are new. They follow [0009](../rfc/0009-ui-design.md).

Needed now:

| Screen | Change |
| --- | --- |
| `setup-1` | Add the setup code first, with where to find it, and the choice to join a cluster |
| `safe-mode` | A node that only forwards, because it failed to start three times: what is known about the failed starts, and "Start normally" for an admin. No reverted changes |
| `shell-states` | Banners for a node in safe mode, changes that were not applied, DNS that stopped after a change (with "Undo") and a handover that was given up. No conflict or quarantine banner |
| `cluster` | "Could be primary" with the reason if not, and a node in safe mode with "Start normally". No quarantined node |
| `node-add` | Say that the new node's configuration, users included, is replaced. Add "not waiting to be joined" |
| `conflicts`, now `not-applied` | Becomes "Changes that were not applied", in the tab "Not applied": one row for each change with the reason, the value in use beside the wanted one, "Apply anyway" and "Discard". Nothing is locked, and there are no sides to choose and no merge report |
| `blocklist-add` | "Applies to" becomes three choices |
| `query-log` | "Matching line" shows list syntax. Show the stored entry and whether it covers subdomains |
| `settings` | Cache size says "Default 32MB". The default is `auto`, shown with the resulting size |
| `upstreams` | "Default" says "Uses the first one that works". The default strategy is `fastest` |
| `client-groups-in-use` | Count what uses the group, and offer "Delete group and its rules" and "Move rules to another group…" |
| `record-helpers`, `routing-rules-rule`, and other boards where clients are chosen | The field finds a client group or makes one in place. A typed address is never added to the rule itself |
| `upstreams-server`, `routing-rules-rule` | The refusal when nothing answers, with what was tried, "Try again" and "Save anyway" |

Waiting on a decision:

| Screen | Decision | Change |
| --- | --- | --- |
| `record-answers`, `record-public`, `record-helpers`, `record-phone`, `zone`, `lookup` | 2 | Remove numbers, up and down, "otherwise" and "Never used" if most specific wins |
| `zones`, `zone-add`, `zone`, and the record screens | 3 | Reword if zones go |
| `client-groups`, `blocklists`, `blocklist-add`, `upstreams`, `routing-rules` | 5, 6 | A redesign, not an edit |
| Every desktop screen | 12 | New sidebar |

Cosmetic: the "Trackers" list is 9 days old on `dashboard` and `blocklists`, and 3 days on `health`.

## Where 0009 and 0010 still differ

- 0009 says single devices have no name except as a client group of one address. 0010 has nothing
  for it. Client names from reverse lookups are in the feature table above.
- 0009 has open decisions on pausing blocking and on roles that 0010 and 0013 do not mention.
- 0009's mockups show things its prose no longer says. See the table above.

Otherwise the two agree: client groups, one outcome per name, the names endpoint, list scope and
routing all use the same words and rules.

## Next steps

1. The owner decides items 1 to 3, which fix what an item holds and the record editor.
2. Have a correctness reviewer read 0005, 0006 and 0007 as rewritten on 2027-01-02, the round 2
   changes that remain in 0008, 0010 and 0013, and 0002, 0012, 0015 and 0016.
3. Update the mockups listed under "Needed now".
4. Write ADRs for the cluster protocol and the DNS library once their RFCs are accepted. The ADR for
   storage exists, [0003](../adr/0003-sqlite-for-storage.md), and is still proposed.
