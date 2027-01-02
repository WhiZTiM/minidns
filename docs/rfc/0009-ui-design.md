# 0009: Core UI design

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

The UI is a set of static files embedded in the binary and served by every node. It uses only the
public API. This RFC sets its principles, navigation, page layouts and interaction rules. Mockups
are kept outside the RFC, in [`docs/agent-plans/0009/`](../agent-plans/0009/index.html).

It takes most care over two things: showing the state of the cluster without needing to understand
clustering, and making a name answer differently for different clients without needing to understand
split-horizon DNS.

It does not choose a framework. That needs its own ADR.

## Motivation

The UI is how most administrators will meet every other design in these RFCs. Clustering, healing
after a split and safe mode are only as understandable as the UI makes them.

It is also used under pressure. People open it when a site does not load or when "the internet is
down", often on a phone. The answer to "why?" has to be close to where they start.

## Proposal

### Principles

**Technical**

- **No private API.** Anything the UI can do, a script can do.
- **Works on any node.** The UI opened on a standby behaves the same as on the primary, because the
  API routes requests.
- **Small and offline.** No requests to third parties, no fonts or scripts from a CDN. The home
  network may have no working DNS at the moment the UI is needed. Suggested budget: under 500 KB
  compressed for the whole UI.
- **Embedded.** The files are compiled into the binary, so there is nothing to deploy and the UI
  always matches the API it was built against.
- **Light on the server.** The server sends data and the browser renders it. Hidden tabs stop
  polling.

**Design**

- **The simple case shows no extra concepts.** One name with one address is two fields. Clients,
  order and actions appear only when asked for.
- **Say what will happen, in words.** Prefer "Guests: the name does not exist" to
  `action: nxdomain`. Show the DNS term next to it where an expert would look for it.
- **Every answer has a "why?"** Any name shown anywhere leads to its explanation in one step.
- **State before action.** If a write would be refused, say so before the user fills in a form.
- **Never lose what was typed.** Not to a refused write, an expired session or a change of primary.
- **Never show part as the whole.** Totals with a node missing say which node is missing.
- **Colour is never the only signal.** Status has a word and a shape as well.

### Visual approach

The structure takes inspiration from [minipam.com](https://minipam.com), an inventory tool for the
same kind of network. These patterns suit minidns:

| Pattern | How it is used here |
| --- | --- |
| Fixed sidebar with a few labelled sections, collapsible, with settings pinned at the bottom | The navigation below |
| Slim top bar with search in the centre, and health and account on the right | Search becomes "why is this name blocked?" and health becomes the cluster status |
| Tables that open a drawer from the right, so that the list stays in view | Query log, records, lists, clients and nodes |
| One filter bar that turns conditions into removable chips and keeps them in the URL | Query log, and any list longer than a page |
| Tables that become cards on a phone | Every table |
| "More options" sections that are closed by default and summarise what is inside | Everything called "advanced" below |
| Settings rows that show the value, its source, the default, and a way back to the inherited value | Settings |
| Delete dialogs that ask the server what depends on the item, and name the button after the effect | Client groups, zones, upstreams and nodes |
| Neutral surfaces, thin borders and one accent. Green, amber and red are kept for state | Everywhere, in light and dark themes |

minidns needs far fewer pages than an inventory, so it keeps to one level of navigation. It has no
equivalent of a site switcher: a cluster is one thing, and choosing a node is needed only on pages
that show data from one node.

Tables are compact, about 36 px per row, with names and addresses in a monospaced system font.

### Navigation

```text
Dashboard                 Is it working? What is it doing?

ACTIVITY
  Query log               What did clients ask, and why did they get that answer?
  Lookup                  What would client X get for name Y?

DNS
  Local DNS               Zones and records
  Client groups           Named sets of addresses
  Upstreams               Tabs: Upstreams | Groups | Routing rules

BLOCKING
  Blocklists              Subscriptions
  Allowed and blocked     Names added by hand

SYSTEM
  Cluster                 Tabs: Nodes | Health | Not applied (shown only while there are any)
  Settings                Tabs: Settings | Users | Tokens | Audit | Backup
```

- A **client group** is a named set of addresses, as defined in [0010](0010-dns-engine.md). It was
  called a client list in early drafts. "List" already means blocklist to most users.
- Setup and login are outside the shell.
- On a single node, Cluster stays in the navigation, because it is where a node is added.

| Page | Main content | Behind "Advanced" |
| --- | --- | --- |
| Dashboard | Queries, blocked share, top names and clients, problems, nodes | |
| Query log | Recent queries, filters, why drawer | Raw message details, upstream timing |
| Lookup | Name, client, answer and the steps to it | Query type other than addresses, another node |
| Local DNS | Zones, records, who gets which answer | TTL, record types other than addresses and aliases, empty answers |
| Client groups | Name, addresses, where it is used | |
| Upstreams | Servers with state, which group is the default | Strategy, bootstrap addresses, routing rules |
| Blocklists | Lists with size, age and errors | Refresh interval, line counts by reason |
| Allowed and blocked | Names, with the clients they apply to | |
| Cluster | Nodes, primary, sync state, problems | Weights, links, relayed paths, terms, journal positions |
| Settings | Common settings, grouped | The whole registry with dotted keys, node overrides |

"Advanced" is a closed section or tab in the place where the feature belongs, not a mode that is
switched on. It is open already if anything inside differs from its default, and its heading says
what is set, so that an unusual configuration is never hidden.

### The app shell

**Search** accepts a domain name, a client address or the name of a zone or group. For a domain name
the first result is always "Why? What happens to `ads.example.com`", which opens Lookup.

**The status control** always shows the worst current state in words, for example "Healthy",
"Degraded: pi-2 unreachable" or "Choosing a primary". Opening it lists each node with its role,
health and sync state, and links to the Cluster page.

On a single node it shows that node's health and nothing about roles.

**Banners** sit above the page and push it down. They cannot be dismissed while the condition holds.
At most one is shown in full, in this order, with "and 1 more" beside it:

| Order | Condition | Text | Action |
| --- | --- | --- | --- |
| 1 | This node cannot be reached | "Lost contact with pi-2. Retrying." | Links to the other nodes' addresses |
| 2 | Safe mode | "pi-1 only forwards: it failed to start 3 times. Local names and blocking are off there." | Review |
| 3 | Changes that were set aside | "2 changes made on pi-2 while it was disconnected were not applied." | Review |
| 3a | DNS stopped after a change | "DNS stopped answering on pi-1 after 'Change upstream quad9', a minute ago." | Undo |
| 3b | A handover was given up | "pi-1 could not take over as primary. pi-2 is still the primary." | Details |
| 4 | No primary | "The cluster is choosing a primary. Changes can be saved again in a few seconds." | None. It clears itself |
| 5 | Another halting condition | The reason and what clears it, from the API | Depends on the condition |
| 6 | Reading a node that may be behind | "Showing data from pi-2, which may be out of date." | None |

A role that cannot act on a banner sees the same text with "Ask an administrator" in place of the
button. Unreachable standbys and minor problems are not banners. They appear in the status control
and on the dashboard.

**Node selector.** Pages with data from one node have a selector in the title row: Query log,
Lookup, and the node-local parts of Health. The dashboard offers "All nodes" as well, which is its
default. Selecting a node sets `X-Host`. Lookup starts on the node whose UI is open. The choice is
kept in the URL, and the selector is absent on a single node.

**Reads when there is no primary.** Reads go to the primary by default, so they would fail during an
election. The UI then repeats the read once with `X-Host: self` and shows banner 6. Pages therefore
stay readable while writes are refused.

### First-run setup

Three steps, and only the first is required. DNS already answers with default upstreams, so leaving
after step 1 gives a working server.

Step 1 asks for the setup code before anything else. A fresh node prints it to its log and console,
and the page says where to find it. The same page offers "Join an existing cluster" instead, and
then shows the address to type on the other node. Without the code, the first person to open the
page could make themselves root. See [0008](0008-api-design.md).

The last screen says what to do next: "Set `192.0.2.2` as the DNS server in your router", with a
copy button and a live check that turns to "First query received from 192.0.2.21" when it works. If
every query arrives from one address, it explains that the router is forwarding DNS on behalf of its
clients, and that per-client rules and statistics will not work until clients ask minidns directly.

Step 1 also shows which networks will be answered: the node's own subnets by default. It offers to
add `100.64.0.0/10`, which some VPNs and internet providers use, and leaves it off unless chosen.

### Dashboard

- "Needs attention" is above the rankings, and reads "Nothing needs attention" when empty.
- Every number links to the query log with the matching filter.
- A user who may not read the query log does not see top names or top clients either, because they
  reveal the same things.
- "Pause blocking" offers 5, 30 and 60 minutes. While blocking is paused, every page shows the time
  left, with "Resume now". Viewers see the time left without the buttons.

The phone puts problems first and keeps the name search at the bottom, within reach of a thumb.

### Query log

"Why?" opens a drawer over the right half of the page.

- The drawer reports the reason recorded with the query. The configuration may have changed since,
  so "Check what happens now" opens Lookup with the same name, type and client.
- The list and its matching entry come from Lookup, with whether the entry covers subdomains. The
  entry is shown as [0011](0011-blocklist-design.md) stores it, which is the name alone and not the
  list's original line.
- After "Allow name", the drawer checks again and says "Allowed now. Your device may remember the
  old answer for up to a minute."
- If the reason was a blocked CNAME target, the drawer names the target and offers to allow that.
- Live mode pauses when the user scrolls down or opens a drawer, and shows "12 new".

### Lookup

This page answers "what would client X get for name Y?" It is where search leads.

- The client field suggests the user's own address, groups and recently seen clients. It accepts any
  address, whether or not it has ever asked anything.
- If the path reaches an upstream, the page says which group and which rule chose it. It sends the
  query only when the user selects "Ask upstream now".
- For a blocked name the page shows the lists and the same "Allow this name" panel as the drawer.

### Local DNS: zones

"Add name" is the shorter path. It takes a full name such as `nas.home.example.com`, uses the
closest existing zone, and offers to create one if there is none. Adding a zone asks a single
question beyond its name, because the wrong choice breaks a whole public domain: whether names that
are not listed should not exist, or should be looked up as usual.

The check behind the note is one ordinary lookup. If it cannot be made, neither option is chosen in
advance.

Inside a zone, names are listed once, with every type under them.

The table shows the whole decision for a name, in order, so that nobody has to open a record to
learn that guests are treated differently.

### Record editor

A home network needs the same name to answer differently in four situations:

| Situation | Example |
| --- | --- |
| Across VLANs | Guests must not find the NAS |
| One device in a VLAN | The TV uses a different media server from the rest of its VLAN |
| VPN clients | They reach the NAS at an address routed through the tunnel |
| Names that are also public | At home `www.example.com` is a local address. Guests get the public one |

The editor treats all of them as one idea: **a list of answers, read from the top, where the first
one that fits the client is used**. It edits a *name*, not a single DNS record. IPv4 and IPv6
addresses go in the same field and are always decided together, because a rule that covered A and
forgot AAAA would send some devices to the wrong place some of the time.

#### Simple state

This is what "Add name" opens. It has no mention of clients, order or record types.

- "Points to" recognises what is entered. Addresses become A and AAAA records. A name becomes a
  CNAME. Mixing the two is an error, because an alias cannot have other data.
- "Advanced" has the TTL and other types: TXT, MX and SRV, each with its own fields.
- The sentence above the buttons always says in words what will be saved.

The matching calls, with bodies in the shape used by [0010](0010-dns-engine.md):

```http
PUT /api/v1/dns/zones/home.example.com/names/nas.home.example.com
Idempotency-Key: 5f0c-1

{ "ttl": 300, "answers": [
    { "records": { "A": ["192.0.2.10"], "AAAA": ["2001:db8::10"] } } ] }
```

#### Different answers for some clients

"Answer differently for some clients" keeps what was typed as the answer for **Everyone else**,
pinned at the bottom, and adds an empty answer above it. The user therefore starts from a working
record and adds exceptions.

**The choices under "Answer":**

| Label | Action in 0010 | Explanation shown beneath it |
| --- | --- | --- |
| These addresses | `values` | |
| Another name | `values`, as a CNAME | "An alias. The client gets the other name's address." |
| The public answer | `forward` | "Ask upstream, as if this name were not listed here. Blocking still applies." |
| Name does not exist | `nxdomain` | "The client is told there is no such name." |
| Empty answer (advanced) | `nodata` | "The name exists but has no address." |

**A name that is also public** needs nothing new. "The public answer" is one of the choices:

#### Choosing clients

A rule is always for client groups, and an address is written only in a group
([0010](0010-dns-engine.md)). The user should never have to leave a rule to make a group first, so
one field does both: it finds a group, and it makes one.

The field is a combobox that holds chips. Several groups can be added, and any of them is enough.
What it offers depends on what is typed:

| Typed | Offered, in this order |
| --- | --- |
| Nothing yet | The groups used most, then clients seen lately that are in no group |
| Part of a name, such as `gue` | Groups whose name or key matches, each with its subnets beside it: "Guests · 192.0.2.128/26, 2001:db8:0:2::/64" |
| An address or a CIDR, such as `192.0.2.128/26` | The group that holds exactly that: "Guests is exactly this". Then groups that contain it or overlap it, marked as wider or as overlapping. Then "New group for 192.0.2.128/26, 64 addresses" |
| A name that matches nothing, such as `printers` | "New group 'printers'" |
| The name of a device seen lately, such as `tv` | The device with its address, which leads to the same choices as typing the address |

Choosing a group that is wider than what was typed says so before it is added: "IoT is all of
192.0.2.128/25, 126 more addresses than you typed."

**A new group is made in place.** Choosing "New group" opens a small panel under the field, inside
the editor, with two things to fill in:

- The name, with the key worked out from it and shown beneath. The focus starts here.
- The addresses, already holding what was typed. More can be added, and a note appears if they are
  of one family only.

Enter adds the group to the rule as a chip marked "new". Escape closes the panel and keeps what was
typed in the field.

The group is created when the rule is saved, in the same changeset, and not before. Cancelling the
editor therefore leaves nothing behind, and one undo removes the rule and the group together. A new
group can be used in other answers of the same editor before it is saved.

The same field is used wherever a rule is for some clients: the answers of a name, allowed and
blocked names, routing rules, and whom a list applies to.

#### Making mistakes hard

| Mistake | What the editor does |
| --- | --- |
| An answer that can never be used, because an earlier one covers all of its clients | A warning on that row: "Never used. Answer 1 (LAN) already includes 192.0.2.70." with "Move above 1" |
| Adding one device after its whole VLAN | A new answer is placed above any existing answer that contains all of its clients, and the editor says so |
| A client in two groups | The test names both and says which answer won |
| No answer for the rest | Not possible. "Everyone else" is always there and cannot be removed |
| Rules for IPv4 only, while clients also use IPv6 | A note if a group has only IPv4 addresses but its clients have been seen on IPv6: "A device that asks over IPv6 is not recognised as Guests" |
| IPv4 answer without IPv6 | The preview says "no IPv6 address". This is normal and not a warning |
| A local record for a public domain makes its other names vanish | Asked once when the zone is added, as above |
| Clients appear as the router | A note where clients are chosen: "All queries come from 192.0.2.1, so minidns cannot tell clients apart" |
| A device moves from the VLAN to the VPN and keeps the old answer | With several answers, the TTL help says: "Devices may keep an old answer for this long after changing network" |

Warnings never prevent saving. Errors, such as an invalid address, do.

Order is explicit instead of "the most specific client wins", so that the result can be read from
the list. Automatic placement of new answers gives the benefit of specificity without the hidden
rule.

Rows are reordered with the buttons, by dragging, or with Alt+Up and Alt+Down. If only one answer is
left, the editor goes back to its simple state the next time it is opened.

#### Matching API calls

For the NAS example with a new group for guests, [0008](0008-api-design.md) offers two ways. Writing
record by record:

```http
PUT /api/v1/dns/client-groups/guests
Idempotency-Key: 81aa-1

{ "name": "Guests", "prefixes": ["192.0.2.128/26", "2001:db8:0:2::/64"] }

PUT /api/v1/dns/records/nas.home.example.com/A
Idempotency-Key: 81aa-2
If-Match: "v12"

{ "ttl": 300, "answers": [
  { "clients": ["vpn"],    "values": ["192.0.2.200"] },
  { "clients": ["guests"], "action": "nxdomain" },
  { "values": ["192.0.2.10"] } ] }

PUT /api/v1/dns/records/nas.home.example.com/AAAA
Idempotency-Key: 81aa-3
If-Match: "v12"

{ "ttl": 300, "answers": [
  { "clients": ["vpn"],    "action": "nodata" },
  { "clients": ["guests"], "action": "nxdomain" },
  { "values": ["2001:db8::10"] } ] }
```

This works, but has two weaknesses:

- **It is three writes.** If the second is refused, the name is half changed.
- **The `nodata` for VPN clients is easy to forget.** Without it, a VPN client that asks for AAAA
  would fall through to "Everyone else" and get an address that it cannot reach.

The UI therefore writes a whole name at once. The conditions are stated once and cover every type,
the new group is created in the same changeset, and the server fills in `nodata` where an answer
gives no value for a type:

```http
PUT /api/v1/dns/zones/home.example.com/names/nas.home.example.com
Idempotency-Key: 81aa
If-Match: "v12"

{ "ttl": 300,
  "new_client_groups": { "guests": { "name": "Guests",
                                     "prefixes": ["192.0.2.128/26", "2001:db8:0:2::/64"] } },
  "answers": [
    { "clients": ["vpn"],    "records": { "A": ["192.0.2.200"] } },
    { "clients": ["guests"], "action": "nxdomain" },
    { "records": { "A": ["192.0.2.10"], "AAAA": ["2001:db8::10"] } } ] }

POST /api/v1/dns/lookup
{ "name": "nas.home.example.com", "types": ["A", "AAAA"], "clients": ["192.0.2.140"],
  "draft": { "ttl": 300, "answers": [ ... as above ... ] } }
```

The preview is computed by the server. Repeating the engine's matching rules in the browser would
sooner or later give a different answer from the engine.

#### On a phone

The same editor, with one answer open at a time. The buttons and the summary stay at the bottom.

### Client groups

The drawer for a group lists everything that uses it, because changing its addresses changes all of
them at once. It also shows overlaps: "192.0.2.70 is also in Kids". A VLAN is a group with the
subnets of that VLAN, and the empty state of the page says so.

**Deleting a group that is in use** must not mean removing it from hundreds of names by hand first.
The dialog says what depends on the group and offers the two ways on:

- The text: "Guests is used by 214 names, 3 routing rules, 12 blocked names and 1 list. Those rules
  will be removed. No rule will be widened to other clients." If names would be left with no answer,
  it adds: "9 names answer only for Guests and will be deleted", with a link that lists them.
- "Delete group and its rules" removes them.
- "Move rules to another group…" shows the client field, and then deletes the group.
- "Cancel" has the initial focus.

Either is one change, and the message that follows offers "Undo".

### Upstreams

Until a second group exists, the page is only the list of the default group's servers, without tabs.
State comes from one node, so the page shows the primary's and lists any node that disagrees: "pi-2
cannot reach Resolver B".

The routing rules tab shows rules in the order in which they are considered, with the default last.
The user cannot reorder them, because the most specific domain wins.

### Blocklists

Adding a list is one form. Checking the URL and downloading happen after saving, so the user can
leave the page.

"Applies to" has three choices: everyone, everyone except some client groups, or only some client
groups. Removing the last group from a list is refused, and the message offers the ways out: apply
it to everyone, turn it off or delete it.

A list that shrank so much that it was refused, as in [0016](0016-failure-modes.md), shows both
sizes and offers "Use the new version anyway".

"Allowed and blocked" is a table of names with two tabs. Its form is the "Allow this name" panel
from the query log, with a field for the name.

### Cluster

- "If pi-1 fails, pi-2 takes over" replaces an explanation of weights. "Prefer this node as primary"
  in a node's menu sets the weights, and warns that changes are refused for about 10 seconds.
- "Advanced" shows weights as numbers, which links are up, which nodes are reached only through
  others, terms and journal positions.
- Each node shows two separate things: its health, and whether it could be primary. A node whose
  upstreams are all down is unhealthy and can still be primary. A node that cannot be primary says
  why: still syncing, an older version, a damaged database, or in safe mode.
- A node in **safe mode** only forwards, because its process failed to start several times. Its
  row says since when, and its drawer offers "Start normally" to an admin.

Adding a node is one form that takes the node's address and weight. It says before the user confirms
that the new node's own configuration, users included, will be replaced by the cluster's. Progress
and failures are named steps, using the reasons in [0005](0005-clustering-design.md). If the other
node is not waiting to be joined, the step says how to allow it there. A node's menu has "Allow
this node to be joined", for root, with a time limit.

If clustering is off on this node, the page says so and gives the command that generates a key,
where to put it and that a restart is needed.

### Changes that were not applied

Shown when a split has healed and the primary could not make some of the other side's changes again,
as [0006](0006-clustering-data.md) describes. Only root can decide. Others see the same page without
the buttons.

- One row for each change, all of the same height: what was changed, who made it, on which node, and
  why it was not applied. A row opens downwards to show the value in use beside the value that was
  wanted.
- The reason is in plain words: "Changed on pi-1 in the meantime", "No longer valid: the client
  group vpn is gone", "Depends on a change above", "Changes who is in the cluster", "Too old to
  compare".
- **Apply anyway** writes the wanted value over the one in use, after one confirmation that shows
  both. It is validated like any write, and shows the usual errors if it fails.
- **Discard** closes the entry, after a confirmation. The change stays in the audit log.
- Nothing is locked meanwhile. Every item can still be changed in the ordinary way.
- Changes that were made again without help are in the audit log, marked with the node they came
  from.
- If a node still holds changes that no primary has answered for, the page names the node.
- Clocks are not trusted, so a change is identified by node and author. Times appear only as
  "according to pi-2's clock".
- With more than two sides, the choice is a list with one column per side in the comparison.

### Health and safe mode

Problems are in plain words, with the assertion's name below for searching and scripts.

**When DNS stops after a change.** If a check that depends on the configuration starts to fail
within a minute of a change, the banner and the Health tab name that change and the node, and offer
"Undo". Nothing is undone unless someone chooses it, because the pairing can be wrong: the internet
may have failed just then.

**When a risky change does not answer.** Saving an upstream, an upstream group, a routing rule or
the default group is refused if nothing answers through it. The form stays open and says what was
tried: "quad9 (192.0.2.53, DoT) did not answer within 2 seconds." Beside "Try again" is "Save
anyway", for an upstream that is down for the moment.

**Safe mode.** A node whose process failed to start three times only forwards. Its page says so at
the top: "pi-1 is in safe mode. It forwards every query, so the internet works. Local names and
blocking are off on this node." Below that:

- What is known about the failed starts, with the times.
- The configuration pages, which work as usual, so that the cause can be repaired.
- "Start normally", for an admin. If the node fails again, it is back in safe mode after the next
  start, and the page says that this happened.

### Settings

- Each row answers three questions: what is the value, where does it come from, and what would it be
  otherwise. Buttons that undo a value name the value the user will get, as in "Use 48MB".
- A row is saved by itself. "Save" and "Discard" appear when it is edited.
- Node values are collapsed to "Same on all nodes" unless one differs. Settings that cannot have an
  override do not mention nodes, and nor does a single-node installation.
- "Needs a restart" is shown before saving where it applies.
- "All settings, by key" is the whole registry with dotted keys, for experts and for following
  documentation. Static settings from `config.yaml` appear there as read-only, without the cluster
  key.

### Users

The form has a name, a password and a choice of role, with one sentence for each role taken from
[0013](0013-administration.md). Roles that the current user cannot grant are not offered. Tokens
have their own tab, and a new token's value is shown once, with a copy button and that warning.

### Interaction rules

#### Saving

**Writes are confirmed, never optimistic.** The UI shows a change as made only after the primary has
confirmed it. A DNS record that seems saved and is not costs far more than a wait of some
milliseconds. The button shows progress, and the form stays open and readable. Only personal
preferences, such as the theme and the collapsed sidebar, apply at once, and they are kept in the
browser.

After a save the message says "Saved". If a node that is reachable has not applied the change within
a few seconds, it says so: "Saved. pi-2 has not applied it yet."

```mermaid
flowchart LR
    form["Form filled in"] --> save["Save, with an<br/>Idempotency-Key"]
    save --> res{"Response"}
    res -- "confirmed" --> done["Form closes: Saved"]
    res -- "retryable, or<br/>no response" --> retry["Form stays open:<br/>Try again"]
    retry -- "same key if<br/>nothing was edited" --> save
    res -- "fields are wrong, or<br/>changed by someone else" --> fix["Form stays open:<br/>errors or both versions"] --> save
    res -- "halted" --> wait["Form stays open:<br/>what has to be settled first"]
```

**When a write is refused**, the form stays open with everything in it:

| Response | What the user sees |
| --- | --- |
| `no_primary`, `handover`, `node_unreachable` | "Not saved. The cluster is choosing a primary." with "Try again", which becomes available when the status says writes are accepted |
| Timeout, or no response | "We do not know whether this was saved." with "Try again". The same idempotency key makes this safe |
| `version_mismatch` | "Sam changed this while you were editing." Shows both versions, with "Use theirs" and "Keep editing mine" |
| `validation_failed` | Errors next to the fields, and focus moves to the first one |
| `halted` | The matching banner's text and link. No "Try again", as trying again will not help |
| `check_failed` | What was tried and what came back, with "Try again" and "Save anyway" |
| `forbidden` | "Your role no longer allows this." |
| `unauthenticated` | A sign-in dialog over the form. After signing in the form is as it was |
| `rate_limited` | "Try again" after the time in `Retry-After` |

- "Try again" is always a person's decision. The UI never repeats a write by itself.
- A repeat of the same body uses the same `Idempotency-Key`. A changed body gets a new one.
- Closing a form with changes asks first. Text is also kept in session storage, so a reload does not
  lose it. Passwords and tokens never are.

If writes are already refused when a form is opened, the form can be filled in, and the save button
is disabled with the reason beside it.

#### Destructive actions

| Level | Applies to | Confirmation |
| --- | --- | --- |
| Reversible at once | Turning a list off, removing an allowed name | None. The message offers "Undo", which is an ordinary new write |
| Deletes something | Records, lists, empty groups | A dialog that names the item: "Delete printer.home.example.com?" |
| Has dependents | Upstreams and zones in use | The dialog lists what is affected. Deletion is refused while a rule or record depends on the item, with links to each |
| Has dependents that can go with it | Client groups in use | The dialog counts what is affected and offers to remove those rules or to move them to another group, as under "Client groups" |
| Affects access or the cluster | Removing a node, demoting a root user, an import that replaces data | The user types the name of the item |

Buttons name the effect: "Delete 24 names", not "OK". The safe choice has the initial focus.

#### Loading, empty and partial states

- **Loading.** The page frame appears at once, with placeholders of the right size. After 5 seconds
  the page says what it is waiting for. A refresh keeps the old data in view.
- **Failed.** The part that failed shows the error and "Retry". The rest of the page keeps working.
- **Partial.** If the response has `missing`, the page names the nodes and states what the totals
  cover. A chart does not fill gaps with zero.
- **Filtered to nothing.** "No blocked queries from Living room TV", with "Clear filters".

| Empty page | Text and action |
| --- | --- |
| Query log | "No queries yet. Set `192.0.2.2` as the DNS server in your router." |
| Local DNS | "Give the machines in your home a name, such as nas.home.example.com." with "Add name" |
| Client groups | "You only need groups to treat some clients differently." with "Add group" |
| Blocklists | "Nothing is blocked." with "Choose a list" |
| Cluster, one node | "Add a second machine so that DNS keeps working if this one stops." with "Add node" |

#### Live data

Status is polled every 5 seconds, the dashboard every 10, and the live query log every 2. Polling
stops in a hidden tab and slows down after errors. This needs nothing new in the API and works
through any proxy. Server-sent events can replace it later without changing the pages.

#### Roles

- Actions that a role never has are **hidden**. Actions that the current *state* prevents are
  **disabled, with the reason**. A viewer does not see "Add name". An editor sees it greyed out
  while there is no primary.
- Pages that a role can read but not change are shown without their actions, and with "You can look
  at this but not change it" under the title.
- The server enforces the same rules, as in [0013](0013-administration.md). Hiding is a convenience.

| Navigation | viewer | editor | admin | root |
| --- | --- | --- | --- | --- |
| Dashboard, Local DNS, Client groups, Blocklists, Allowed and blocked | read | change | change | change |
| Query log | if the setting allows | read | read | read |
| Lookup | see open questions | yes | yes | yes |
| Upstreams | read | read | change | change |
| Cluster | read | read | read | change |
| Settings | own password | own password | change | change |

#### Accessibility and keyboard

The target is WCAG 2.2 level AA.

- Everything works with the keyboard alone, including reordering answers. The new position is
  announced: "Guests, now answer 1 of 2".
- Opening a drawer or dialog moves focus into it, and closing it returns focus to where it was.
  Escape closes the top one only.
- Banners and save results are announced politely. Only the loss of the node and safe mode
  interrupt. Live log rows are never announced.
- Charts have the same data as a table one step away.
- Text can be enlarged to 200% without loss. Motion is short and turned off when the system asks for
  that.

| Key | Action |
| --- | --- |
| `/` | Search |
| `Alt+Up`, `Alt+Down` | Move the focused answer |
| `Ctrl+Enter`, `Cmd+Enter` | Save the form |
| `Esc` | Close the drawer or dialog |
| `?` | Show these keys |

#### Phone layout

Below about 768 px:

- The sidebar becomes a menu behind a button. The status control stays in the top bar.
- Tables become cards. The first column is the title, and a card omits empty fields.
- Drawers and dialogs fill the screen, with the buttons fixed at the bottom.
- Controls are at least 44 px high, and fields use 16 px text, so that phones do not zoom in.
- Nothing is missing from the phone. A change that was not applied shows its two values one above
  the other.

### Delivery

| Phase in [0002](0002-product-requirements.md) | UI |
| --- | --- |
| MVP | Shell without cluster parts, setup, a small dashboard, pausing blocking, Lookup, Blocklists, Allowed and blocked, Local DNS with the simple editor, Upstreams without rules |
| v1 | Query log, Client groups, answers by client, routing rules, Users, Settings, Health and safe mode for one node |
| v2 | Cluster page, status control with nodes, node selector, node overrides, banners for writes, changes that were not applied, blocking schedules, import from Pi-hole |
| v3 | Totals across nodes |

### Criteria for the framework

The ADR should weigh candidates, including none, on:

- size after compression for this whole set of pages, against the 500 KB budget
- how much build tooling and how many dependencies a contributor needs, and how long they are likely
  to be maintained
- the availability of accessible dialogs, menus and comboboxes, since the client picker is the
  hardest component here and is easy to get wrong by hand
- the ability to run with a strict content security policy and without a network
- whether interactions can be tested without a real cluster

## Alternatives

- **Server-rendered pages.** Fewer moving parts in the browser, but every node would render, and a
  second client such as a script would not be exercising the same paths.
- **A separate UI project and release.** Versions of the UI and the API could then disagree.
- **A record editor with one row per DNS record**, as in most zone editors. Familiar to experts, but
  the conditions must then be repeated for A and AAAA and kept the same by hand.
- **Views, as in BIND:** a complete copy of a zone for each set of clients. Powerful, but one
  exception for one device means maintaining a second zone.
- **Rules on a page of their own**, apart from records. The record would then not show that some
  clients get a different answer.
- **The most specific client wins**, with no visible order. See "Making mistakes hard".
- **A global "advanced mode" switch.** Two people looking at the same page would see different
  things, and hidden settings would still have an effect.
- **Optimistic updates.** They feel faster, but this product has a normal state in which writes are
  refused.
- **Letting safe mode, changes that were not applied and health each have a navigation entry.** They matter rarely, and
  the banners lead to them when they do.

## Open questions

### Gaps in the API and model

An earlier version of this RFC listed sixteen gaps between the UI and the API. Review settled most
of them, in [0008](0008-api-design.md) and [0010](0010-dns-engine.md):

- A whole name is written in one request, with new client groups created in the same changeset.
- An answer can name several client groups.
- A client gets one outcome for a whole name, so A and AAAA cannot disagree about whom the name is
  hidden from. An alias can be the answer for some clients and addresses for others.
- Types with no local value are defined: address types stay empty, others follow the zone.
- "No answer matches" is defined: the zone's setting for unlisted names applies.
- Lookup takes a type, several clients and an unsaved draft, and returns the steps.
- Logging in, logging out and lookup are served by the node that received them.
- Recently seen clients, setup with a code, settings metadata, blocklist status, field paths in
  errors, an "in use" error, warnings on writes and the changeset ID of a write all have endpoints
  or fields.
- Routing rules have a defined winner, and the default upstream group is a setting.
- A rule names client groups only. A group is found or made in the field where the rule is written,
  and a group in use can be deleted together with what names it.

Still open:

1. **Storage is still one record per type.** The UI presents a name as one thing and the names
   endpoint keeps the records in step, but a script that writes single records can still make them
   disagree. Whether to store one entry per name is in
   [the review decisions](../agent-plans/2026-12-26-001-rfc-review-decisions.md).
2. **Statistics and the query log across nodes** use separate cluster endpoints. `X-Host` has no
   value for "all nodes". Whether it should is in the same document.
3. **Names for single devices** have no place in the model except as a group of one address.

### Decisions

1. Which framework, or none? This needs an ADR, using the criteria above.
2. Should blocking also be paused for one client group, once client groups exist in v1? The MVP pauses
   it for everyone, on every node.
3. Who may allow a site? [0002](0002-product-requirements.md) wants household members to do this
   without being able to break the network, but the lowest role that can do it, editor, can also
   change zones and blocklists. Options are a new role, a narrower editor, or requests that an
   editor approves.
4. Should an editor be able to change a client group that a routing rule uses? It changes routing,
   which needs admin.
5. Should Lookup be available to viewers, given that it reveals rules? The proposal is yes, but only
   for their own address.
6. Should setup suggest blocklists by name? It is convenient, but puts the project behind lists that
   others maintain.
7. Should the built UI be committed to the repository, so that building the server needs only Go?
8. Which languages should it support at first?
