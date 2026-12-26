# Product cohesion review: split horizon, concepts and defaults

- Date: 2026-12-26
- Related: RFCs [0002](../rfc/0002-product-requirements.md), [0004](../rfc/0004-configuration.md),
  [0005](../rfc/0005-clustering-design.md), [0006](../rfc/0006-clustering-data.md),
  [0008](../rfc/0008-api-design.md), [0009](../rfc/0009-ui-design.md),
  [0010](../rfc/0010-dns-engine.md), [0012](../rfc/0012-dns-feature-priorities.md),
  [0013](../rfc/0013-administration.md)

## Question

Do the draft RFCs describe one coherent product for homes and homelabs? In particular, is it easy,
and hard to get wrong, to make a name resolve differently depending on who asks?

This reviews the RFC drafts as they stood on 2026-12-26. They were being edited at the time, so check
the current text before acting on a point. No code exists yet, and nothing here was tested.

## Conclusions

1. **Split horizon has the right ingredients but the wrong unit.** Drafts choose an answer for each
   name *and type*. A client can then get a local A record and a public or empty AAAA or HTTPS record
   for the same name. Choose once for each name.
2. **Replace ordered answers with one rule: the most specific client group wins.** Use it for records,
   blocking and upstreams alike.
3. **Overriding one public name must not take over its domain.** In 0010 a zone answers "does not
   exist" for unlisted names by default, so adding `app` to a zone `example.com` breaks
   `www.example.com`.
4. **Rename "client list" to "client group"** and let the group carry its blocking and upstream
   choices. "List" already means blocklist.
5. **Ten configuration nouns can become five:** names, client groups, blocklists, upstreams and
   domains. Most homes need only the first three.
6. **The default allowed networks refuse real home clients:** those with global IPv6 addresses, and
   those on Tailscale.
7. **Source addresses often lie.** Address translation in Docker and in VPN subnet routers hides the
   client. The UI has to show which address minidns sees.
8. **Adding a second node takes a shell on both machines and a restart.** A one-time join code removes
   most of that.
9. **Bring client groups, split horizon, lookup and export into the MVP.**

## Split horizon

### Problems in the current model

| # | Current text | What goes wrong |
| --- | --- | --- |
| 1 | Answers are tried in order (0010) | A VLAN rule placed above a device rule hides it. The order must be right in every record |
| 2 | A record is one name and one type (0010, 0006) | Overriding A leaves AAAA and HTTPS separate. With `forward` on A, AAAA still gets an empty local answer |
| 3 | A zone denies names it does not have, by default (0010) | Overriding one name in a public domain breaks the others |
| 4 | "If none matches, the query continues as if the record did not exist" (0010) | Contradicts row 3 when the zone denies missing names. An internal name may also leak to public DNS |
| 5 | No rows in `list_scope` means everyone (0010) | Removing the last group from a list applies the list to the whole house |
| 6 | Client lists have a unique name and an opaque ID (0008, 0010) | Both sides of a split can create `guests`. After the merge the unique constraint fails |
| 7 | CNAME targets inside custom records are not described (0010) | Unclear whether `app -> proxy` gives each client its own view of `proxy` |

### Proposed model

A **client group** is a named set of addresses and ranges. `everyone` is built in, contains every
address and cannot be deleted. A **name** holds one answer for each group that needs one, and always
has an answer for `everyone`.

**One rule covers everything:**

> The most specific group that has something to say wins. If none does, `everyone` applies.

- Specificity is the longest prefix *within the group* that contains the client. A single address beats
  a VLAN, a VLAN beats a site-wide range, and `everyone` (`0.0.0.0/0`, `::/0`) comes last.
- Groups that say nothing about a name are skipped. A NAS in both `servers` and `lan` gets the `lan`
  answer if the name has none for `servers`.
- The queried name is matched first, then the client. An exact name beats a wildcard for every client.
- The same rule picks the group's blocking and its upstream, each on its own.

Blocky documents the same principle with "exactly one entry applies to a client". That has a side
effect: giving a device its own entry detaches it from its subnet's entry. Skipping silent groups
avoids this.

**Ties.** Two groups can tie only if both contain the identical prefix.

- Allow the overlap, because a tablet may be in both `kids` and `media`.
- Refuse a write that leaves both groups answering for the same name, or both setting blocking or
  upstream. The error names the prefix, the two groups and the name.
- A merge after a split can still create a tie without a packet conflict: one side edits the group and
  the other the name. Settle it by the lower group ID, and fail a minor assertion.

**Cost.** The address's longest matching prefix determines every wider prefix that also matches. The
ordered chain of groups can therefore be computed when the snapshot is built. A query does one prefix
lookup and walks a chain of usually one to three groups. This replaces the bit set in 0010 stage 2.

**What an answer can be:**

| API | UI wording | Meaning |
| --- | --- | --- |
| `records` | These addresses | Answer with these records |
| `alias` | Same as another name | Follow the other name *as this client sees it* |
| `"action": "forward"` | Whatever public DNS says | Continue down the pipeline: filters, cache, upstream |
| `"action": "nxdomain"` | Not found | The name does not exist for this group |

`nodata` can go. Nobody at home will choose between it and `nxdomain`.

**Types move together.** An answer with an address or alias takes over A, AAAA, HTTPS and SVCB for that
name. If only an A record is given, the other three are empty for that client. Otherwise a browser
could use a public HTTPS record's address hints and leave the LAN. Other types that have no local
record, such as MX and TXT, continue as if the name were not listed. That keeps mail records for
`example.com` working, and `_acme-challenge` TXT lookups under a wildcard.

**The default answer is always explicit.** If a request omits `everyone`, the server adds it and
returns it:

- `nxdomain` if the name is under a domain marked as local, such as `home.arpa`
- `forward` otherwise

**Aliases reduce repetition.** A homelab typically has twenty services behind one reverse proxy. Set
split horizon once on `proxy.example.com` and alias the rest to it.

**TTL.** Use 300 seconds for local names, and 60 seconds when a name has more than one answer, because
a laptop may move from the LAN to the VPN while holding the old answer.

### Domains instead of zones and routing rules

Names are created by their full name and need no zone. A separate, optional **domain** entry says what
happens to names under it that are *not* listed:

| `otherwise` | Example | Replaces |
| --- | --- | --- |
| `not_found` | `home.arpa`, `internal` | A zone that denies missing names |
| An upstream | `corp.example.com` to the VPN resolver, reverse ranges to the router | A routing rule by domain |
| No domain entry | `example.com` | A zone marked to forward missing names |

The trap in problem 3 disappears, because overriding `app.example.com` never creates a claim over
`example.com`. Routing rules by client become a field on the group. If a domain and a group both choose
an upstream, the domain wins, so children's devices still reach the router for reverse lookups. A
domain rule limited to some clients is dropped until someone needs it.

If zones must stay, the minimum change is to forward missing names by default, except in `home.arpa`,
`internal` and reverse zones.

### API payloads

Group keys are readable, chosen at creation and permanent, with a display name that can change. This
gives a merge the natural key that 0006 asks for. A key must not parse as an address, so `for` accepts
either a group key or a literal address or CIDR.

```
/dns/names            /dns/names/{name}
/dns/client-groups    /dns/client-groups/{key}
/dns/domains          /dns/domains/{domain}
/dns/upstreams        /dns/upstreams/{key}
/dns/blocklists       /dns/blocklists/{id}
/dns/filters          names allowed or blocked by hand
/dns/lookup           preview and explanation
```

All payloads below are proposals, not the current API. The scenarios use these groups:

```json
[
  { "key": "lan",    "name": "Home LAN", "members": ["192.0.2.0/25", "2001:db8:0:1::/64"] },
  { "key": "guests", "name": "Guests",   "members": ["192.0.2.128/25"], "upstream": "family" },
  { "key": "vpn",    "name": "VPN",      "members": ["198.51.100.0/24"] },
  { "key": "tv",     "name": "TV",       "members": ["192.0.2.40"], "blocking": { "mode": "off" } }
]
```

#### Scenario 1: a public name with LAN and VPN addresses

`PUT /api/v1/dns/names/app.example.com`

```json
{
  "answers": [
    { "for": "lan", "records": [
      { "type": "A",    "value": "192.0.2.10" },
      { "type": "AAAA", "value": "2001:db8:0:1::10" }
    ] },
    { "for": "vpn", "records": [ { "type": "A", "value": "198.51.100.10" } ] },
    { "for": "everyone", "action": "forward" }
  ]
}
```

| Client | A | AAAA |
| --- | --- | --- |
| `192.0.2.20` | `192.0.2.10` | `2001:db8:0:1::10` |
| `198.51.100.7` | `198.51.100.10` | Empty, so the client uses the tunnel address |
| `192.0.2.200`, a guest | The public answer | The public answer |

Under 0010 this needs a zone, two records and the right order in each.

#### Scenario 2: different answers across VLANs

`PUT /api/v1/dns/names/nas.home.arpa`. Guests must not find the NAS.

```json
{
  "answers": [
    { "for": "lan", "records": [ { "type": "A", "value": "192.0.2.10" } ] },
    { "for": "everyone", "action": "nxdomain" }
  ]
}
```

The form fills in "not found" for everyone, because `home.arpa` is a local domain. Hiding a name is not
access control. The UI should say that a firewall rule is still needed.

#### Scenario 3: one device within a VLAN

The TV needs a plain HTTP address of the media server, and everything else uses the proxy.

`PUT /api/v1/dns/names/media.example.com`

```json
{
  "answers": [
    { "for": "lan", "alias": "proxy.example.com" },
    { "for": "tv",  "records": [ { "type": "A", "value": "192.0.2.15" } ] },
    { "for": "everyone", "action": "forward" }
  ]
}
```

`lan` is listed first and the TV still gets its own answer. With ordered answers it would not. For
names that do not mention `tv`, the TV gets the `lan` answer.

#### Scenario 4: every service behind the proxy, with an exception

`PUT /api/v1/dns/names/*.example.com`, with the `*` percent-encoded where a client requires it:

```json
{
  "answers": [
    { "for": "lan", "alias": "proxy.example.com" },
    { "for": "vpn", "alias": "proxy.example.com" },
    { "for": "everyone", "action": "forward" }
  ]
}
```

`status.example.com` is hosted elsewhere, so it gets a name with only `everyone: forward`. When a user
adds a name that a wildcard already covers, the form should say so: the new name replaces the wildcard
for *all* clients, and can start as a copy of it.

#### Scenario 5: blocking and upstreams for some clients

`PATCH /api/v1/dns/client-groups/guests`

```json
{ "blocking": { "mode": "custom", "blocklists": ["ads", "adult"] }, "upstream": "family" }
```

| `blocking.mode` | Meaning |
| --- | --- |
| `inherit` | Use the next group in the chain. The default |
| `off` | Block nothing for this group |
| `custom` | Exactly the lists named |

Choices sit on the group and not on the list. Deleting a group then returns its clients to the
defaults and cannot widen a list. Names allowed or blocked by hand keep an optional `for`, with the
same rule.

### Preview: "what would client X get for name Y?"

`GET /dns/lookup` in 0008 is right, but works only on saved data and one client. Extend it in two ways.

1. Without `client`, return one row for each group that gets a distinct result.
2. Accept an unsaved change, so the form can show the outcome before saving.

`POST /api/v1/dns/lookup`

```json
{
  "name": "media.example.com", "type": "A",
  "clients": ["192.0.2.40", "192.0.2.20"],
  "draft": { "answers": [ { "for": "lan", "alias": "proxy.example.com" } ] }
}
```

```json
{
  "c": { "p": "node-a", "s": "node-a" },
  "data": [ {
    "client": "192.0.2.40",
    "groups": ["tv", "lan", "everyone"],
    "decided_by": { "stage": "names", "name": "media.example.com", "for": "lan" },
    "answer": [ { "type": "A", "value": "192.0.2.10", "ttl": 60 } ],
    "steps": [
      "tv has no answer for this name",
      "lan: same as proxy.example.com",
      "proxy.example.com for lan: 192.0.2.10"
    ]
  } ]
}
```

- `groups` is ordered from most to least specific, which teaches the rule by example.
- A `forward` result makes a real upstream query and shows the public answer. If the public name does
  not exist, the form says that everyone else will get "not found".
- This is a `POST` that changes nothing. Any role that may read DNS data may call it, on any node.

Writes also need a `warnings` array beside `data` in the envelope, for things that are valid but
probably wrong: a group outside the allowed networks, a group no client has matched, or a name covered
by a wildcard.

### Form flows

**Add a name.** The simple case needs two fields.

```
Name      [ app.example.com            ]
Address   [ 192.0.2.10                 ]   ( ) Same as another name
          [+ Different answer for some clients ]

Everyone else gets   (o) what public DNS says    ( ) not found
```

Pressing the button turns "Address" into rows:

```
For [ Home LAN      v ]  Answer [ 192.0.2.10    ]
For [ VPN           v ]  Answer [ 198.51.100.10 ]
For [ Everyone else   ]  Answer [ Whatever public DNS says v ]     (always last, cannot be removed)

Preview    This device (192.0.2.20, Home LAN)   192.0.2.10
           VPN                                  198.51.100.10
           Everyone else                        203.0.113.10  (public)
```

- Rows are sorted by specificity by the UI. There are no drag handles, because order has no meaning.
- "For" lists groups, then recently seen devices by name. Choosing a device offers to create a group for
  it. "New group" opens inline and does not lose the form.
- One address field accepts IPv4 and IPv6, and sets the record type.

**Add a client group.** Offer the subnets of the node's own interfaces and the ranges seen in recent
queries, instead of an empty CIDR field. Show how many recent clients match.

**From the query log.** Each row offers "Allow for this device", "Allow for everyone" and "Answer
differently for this device".

### When the source address is not the client

This is the likeliest cause of "split horizon does not work", and no RFC mentions it.

| Situation | What minidns sees | What to do |
| --- | --- | --- |
| Tailscale subnet router, default settings | The router's LAN address, so VPN clients look like LAN clients | Give VPN clients the node's own tunnel address as DNS, or turn off SNAT on the router |
| Docker bridge network | Often the bridge gateway, for every client | Document host networking as the default. Warn when nearly all queries come from one gateway address |
| The router forwards DNS itself | The router's address | Setup says to hand out the node's address by DHCP, not as the router's own upstream |
| A device with IPv6 privacy addresses | A changing IPv6 address, so rules for its IPv4 address do not match | For per-device rules, advertise only the node's IPv4 address as DNS. AAAA records still work |
| A dual-stack socket | `::ffff:192.0.2.20` | Unmap to IPv4 before matching. 0010 should require this |

The UI should always show "You are 192.0.2.20, in Home LAN" on the Clients page and in the preview. If
someone on the VPN sees a LAN address there, the problem is explained.

**MAC addresses.** They would solve the changing-address problem for devices on the node's own network
segment. They are not visible across a router, so two nodes on different VLANs could answer the same
device differently, which breaks requirement 3 in 0002. Start with addresses and DHCP reservations.
Store members so that a `mac:` form can be added without a migration.

## Conceptual load

| Today | Proposed | Change |
| --- | --- | --- |
| Zone, record, answer | **Name** | One resource. Its answers are rows in a form |
| Client list, anonymous client list | **Client group** | Renamed. Literals stay possible in `for` |
| List scope, client routing rule | Fields on the client group | Two concepts removed |
| Upstream, upstream group | **Upstream** | One named entry with one or more servers and a strategy |
| Domain routing rule, forward-missing flag | **Domain** | Under "Advanced" |
| Blocklist, allowlist subscription | **Blocklist** | An allowlist subscription is a type, under "Advanced" |
| Name override, `/dns/names` | **Allowed and blocked names** (`/dns/filters`) | `/dns/names` now means local names |

"Client group" is better than "network", because a group may hold two devices from one VLAN. Merging
upstream groups into upstreams also avoids two kinds of "group".

Terms, weights, packets, changesets and safe mode should not appear until a user has a second node or
something fails.

**Navigation.** 0009 lists fifteen pages. Six entries cover them:

| Entry | Contains |
| --- | --- |
| Home | Dashboard, health, pause button |
| Activity | Query log, lookup |
| Names | Local names, and domains under "Advanced" |
| Blocking | Blocklists, allowed and blocked names |
| Clients | Groups, devices seen |
| System | Upstreams, nodes, settings, users, audit, backup |

Conflicts and safe mode are banners that lead to their own page, and are not menu entries.

## Defaults

"Verified" is what comparable products do. The choice and its reason are this review's judgement.

| Setting | Proposed default | Why |
| --- | --- | --- |
| Upstreams | Quad9, its IPv4 and IPv6 addresses, chosen for the user and changeable in setup | DNS must work before setup. One provider, because mixing a filtering and a non-filtering resolver gives inconsistent answers. Use DoT once it exists |
| Upstream strategy | `fastest` | Avoids a slow server without doubling queries as `race` does. Ship `fastest` and `failover` first and leave the other two out. Verified: Blocky defaults to `parallel_best`, AdGuard Home to `load_balance` |
| Upstream timeout | 2 s for each try | Clients commonly give up after about 5 s. Verified: Blocky uses 2 s |
| Blocked response | `0.0.0.0` and `::`, and empty for other types | Clients fail at once. Verified: the default in Pi-hole and Blocky |
| Blocked response TTL | 10 s | Allowing a site must work "in seconds" (0002), and 0010 sets no value. Verified: Pi-hole uses 2 s, Blocky 6 h |
| Cache size | 16 MB, fixed | 0002 budgets 48 MB, which does not fit its own 64 MB target for a small setup. Verified: AdGuard Home uses 4 MiB |
| Cached TTL | Minimum 0, maximum 1 day, negative answers 5 minutes | Respect the source, but recover quickly from "does not exist" |
| Stale answers | On, up to 1 day old, 30 s TTL | An internet outage should be invisible for popular names |
| Allowed clients | Loopback, link-local, private and ULA ranges, plus every subnet on the node's interfaces, re-read when they change | See below |
| Rate limit | 100 queries per second per address, with a burst of 1,000. Loopback exempt | A NAT gateway can stand for a whole house. Verified: Pi-hole allows 1,000 per minute, AdGuard Home 20 per second |
| Blocklist in setup | One, ticked: HaGeZi Multi Normal. "Lighter" and "stronger" as alternatives | Its author suggests it where no admin is at hand. It has about 199,000 entries, which matches the small-setup target. Link to it and do not bundle it: it is GPL-3.0 |
| List refresh | Every 24 h with random delay | Lists change daily, and hosts should not be hit at the same minute |
| Query log | On, in memory, last 24 h or 10,000 entries. Disk off | Needed for "why is this broken?" without wearing the SD card. Verified: AdGuard Home keeps 90 days on disk, and Pi-hole 91 days |
| Statistics | On, hourly totals for 30 days | Small, and answers most questions without a log |
| UI transport | HTTP on 8080, HTTPS optional | See "Decisions" |
| `home.arpa` | Local domain, present from the start. Suggested suffix for new names | It is reserved for this (RFC 8375). Treat `internal` the same way |
| Private reverse lookups | Own names first, then the router if it answers, then not found. Never public DNS | Gives device names in the log with no setup |
| PTR records | Generated from local names when exactly one name has the address | With several names behind a proxy there is no right guess |
| Browser and OS bypass | `use-application-dns.net`, `mask.icloud.com` and `mask-h2.icloud.com` not found, `resolver.arpa` empty. One switch, on | Without it, Firefox and Apple devices may skip blocking and split horizon. Verified: Pi-hole does all of these by default |
| Client subnet (ECS) | Removed | Privacy |
| Node's own name | `minidns.home.arpa` answers with a node address | A UI address people can remember |

**Allowed clients.** 0002 and 0010 allow only loopback, private and link-local addresses.

- A LAN client with a global IPv6 address is refused, which will look like random failures on
  dual-stack networks. Including the node's own subnets fixes this, and follows a changing ISP prefix.
- Tailscale uses `100.64.0.0/10`, which is not a private range and is not on a LAN interface. ISPs use
  it too, so do not allow it silently. If the node has an address in it, setup offers "Allow VPN
  clients".
- Refusals must be visible: "12 queries refused from 198.51.100.7. Allow this network?"

**Loop guard.** If the router uses minidns as its upstream, sending reverse lookups to the router
creates a loop. Probe it with a random name before enabling, and stop if the question comes back.

## Journeys

### First run

Setup needs one mandatory field. DNS already works with the defaults.

1. **Password** for the first user.
2. **Blocking and upstream**, both preselected. "Continue" accepts them.
3. **Point your router here.** Shows this node's address to copy. The page waits for the first query
   from another device and then shows it: "Seen: 192.0.2.20". This is the step where people get stuck,
   and 0009 has nothing for it.

Afterwards, Home offers optional steps: add a local name, name your networks, add a second node,
download a backup. Remind users that a second DNS server in DHCP must not be a public one, because
clients may use either and would skip blocking.

### Second node

0002 describes this as installing with the same key and adding an address. According to 0005,
clustering is off until `config.yaml` holds a key. The real steps are: generate a key on A, edit A's
file, restart A, copy the key to B, start B, create a cluster in the UI, then add B's address.

Proposed:

1. On A, "Add a node" shows a one-time **join code**, valid for 15 minutes. It contains A's address,
   A's key fingerprint and a secret.
2. On B, the first setup page offers "Set up a new network" or "Join an existing one". Paste the code.
   For scripts, `minidns join <code>` does the same.
3. B syncs. The UI shows B's address to add to the router, and confirms when B gets its first query.

- The cluster key is generated on first start and kept in its own file, which also answers open question
  2 in 0004. B receives it over the authenticated connection. Nobody handles it, and the rule in 0013
  that secrets are never shown still holds.
- The cluster port stays closed until the first join code is issued.
- 0005 does not say what happens to B's existing configuration, including its root user. A joining node
  should discard it after a clear warning. Merging belongs only to the explicit merge of two clusters.
- 0005 and 0013 say a login works on every node. Browsers scope cookies to a host, so a user who opens
  B by its own address must log in again. The accounts are shared, not the session.

## Delivery phases

The order in 0002 is mostly right. Clustering in v2 is acceptable because its data shape exists from
the start. These moves would help:

| Item | Now | Proposed | Why |
| --- | --- | --- | --- |
| Client groups, answers by group, lookup with preview | v1 | MVP | The main difference from other products, and it fixes the shape of stored names |
| Query log in memory | v1 | MVP | Nobody can debug blocking without it |
| Export and import | v1 | MVP | 0016 lists a failed disk on a single node as a known gap |
| Pause blocking, bypass switch, `home.arpa` | Missing, or v1 | MVP | Small, and expected on the first day |
| Forward a domain or reverse range to the router | v1 in 0002, v2 to v3 in 0012 | v1 | Needed for device names |
| Blocking and upstream by group, DoT and DoH upstreams | v1 | v1 | No change |
| Roles beyond the first user | v1 | v1, after the items above | Most homes have one administrator |
| `race` and `rotate` | v1 | On demand | Little benefit at home |

## Expected features

| Feature | Advice | Reason |
| --- | --- | --- |
| Pause blocking for 5, 30 or 60 minutes, for everyone or a group | Include, MVP | The quickest test of "is it the ad blocker?". Store an end time, so a restart cannot leave it off. Verified in Technitium and AdGuard Home |
| Device names from PTR | Include, v1 | An address means nothing to a household. A name set by hand wins |
| Device names from ARP and MAC vendor | Defer | Works only on the local segment |
| Local DNS for DHCP leases | Include by forwarding, v1 | A domain with `otherwise: router`. Reading lease files depends on the router's software |
| Conditional forwarding | Include, v1 | Work VPNs and routers |
| Statistics by device | Include, v1 | Top clients, and what was blocked for each. Cap the number tracked |
| Allow from the query log in one step | Include, MVP | The most frequent task after setup |
| Suggested lists | Include, MVP | A blank URL field is a dead end |
| Import from Pi-hole or AdGuard Home | Defer to v2, but document a script | Helps switching. Formats belong to others and change |
| Schedules, such as no games after 21:00 | Defer | Needs a correct clock and time zone |
| Blocking whole services, safe search | Defer | Needs lists that someone must maintain. A filtering upstream for a group covers much of it |
| Regular expressions | Defer | Subdomain matching covers most uses |
| DHCP server | Reject | Already a non-goal. A second critical service on the same node |
| DoT and DoH for clients | Defer to v4 | Android upgrades to DoT when offered and otherwise uses plain DNS. Away from home, the VPN covers it |
| Prometheus metrics | Include, v1 | Homelab users expect it, and the text format needs no library |
| Rebinding protection | Defer, off by default | Many homelabs publish private addresses in public DNS on purpose |

## Inconsistencies between RFCs

| Where | Issue | Fix |
| --- | --- | --- |
| 0002, 0003, 0010 | A record has "a rule", "rules", or "answers" with a "client condition" | "Answers for a client group" everywhere |
| 0006, 0010 | 0006 puts list scope in routing rules, 0010 in `list_scope` | Put it on the client group |
| 0006, 0010 | A hand-made override is one packet per name, but the table allows one per name and client list | One per name and group |
| 0010 | `name_override` has a nullable column in its primary key. SQLite treats NULLs there as distinct, so duplicates are possible | Store `everyone`, not NULL |
| 0008, 0010 | IDs are opaque, but the example uses `"clients": "vpn"` | Permanent readable keys |
| 0008, 0009 | `/dns/rules` has no page | Removed with routing rules |
| 0002, 0012 | Conditional forwarding is in v1 and in priority 2 | v1 |
| 0010, 0012 | The engine describes prefetching as core. 0012 has it in priority 2 | Mark it as later in 0010 |
| 0002 | A 48 MB cache against a 64 MB total for a small setup | 16 MB default |
| 0004, 0010 | "Defaults are never stored", but there is "always a default group" | State that `everyone` and the default upstream are built in, and stored only once changed |
| 0002, 0013 | A household member can allow a site "without being able to break the network", but an editor can delete zones | See "Decisions" |
| 0006 | Merged data can refer to a deleted group or upstream without any packet conflict | Ignore the dangling reference, fail an assertion and show it |
| 0013 | The UI warns before sending a password over HTTP, and HTTP is the starting state, so everyone sees it | Decide the default first |

## Decisions for the maintainer

1. **Most specific wins, or ordered answers?** Recommended: most specific. The cost is that a user cannot
   force a broad rule over a narrow one.
2. **Replace zones with names and domains?** Recommended. It departs from familiar DNS vocabulary. The
   smaller alternative is under "Domains instead of zones and routing rules".
3. **Is address-only identification enough for "specific devices"?** Recommended for v1, with a member
   format that leaves room for MAC addresses.
4. **HTTP or self-signed HTTPS by default?** Recommended: HTTP on the LAN, with HTTPS one step away. A
   browser warning on the first page teaches people to ignore warnings. The cost is a password readable
   on the local network.
5. **Which default upstream and blocklist?** Quad9 and HaGeZi Normal are proposed. Both are a statement
   of trust in a third party.
6. **What may an editor do?** Recommended: allow and block names, pause blocking and manage blocklists.
   Names, groups and domains move to admin.
7. **Join code in place of a copied cluster key?** Recommended. It adds a second way to authenticate, so
   it needs the same security review as the handshake.

## Verified

Read on 2026-12-26 in documentation or source code. None of these products was run.

- **Blocky** has per-client answers. The most specific of client name, address, wildcard name and longest
  subnet applies, and an unmatched client continues to the upstream. The defaults quoted above are from
  [its configuration reference](https://github.com/0xERR0R/blocky/blob/main/docs/configuration.md).
- **Technitium** offers split horizon through an app whose record data is JSON. In its
  [source](https://github.com/TechnitiumSoftware/DnsServer/blob/master/Apps/SplitHorizonApp/SimpleAddress.cs),
  the first matching *named* network wins, and literal ranges use the longest prefix. It handles only A
  and AAAA. Users in [discussion 815](https://github.com/TechnitiumSoftware/DnsServer/discussions/815)
  and [discussion 912](https://github.com/TechnitiumSoftware/DnsServer/discussions/912) had trouble
  setting it up. Pausing is in its
  [API](https://github.com/TechnitiumSoftware/DnsServer/blob/master/APIDOCS.md).
- **Pi-hole** defaults are from its
  [configuration reference](https://docs.pi-hole.net/ftldns/configfile/). Clients belong to
  [groups](https://docs.pi-hole.net/group_management/example/), with a Default group for the rest.
- **AdGuard Home** defaults are from
  [`config.go`](https://github.com/AdguardTeam/AdGuardHome/blob/master/internal/home/config.go). It names
  clients from hosts files, reverse DNS, ARP and DHCP, and matches MAC addresses only when it is the DHCP
  server ([clients](https://adguard-dns.io/kb/adguard-home/clients/)).
- **Tailscale** subnet routers
  [use SNAT by default](https://tailscale.com/kb/1019/subnets), and devices get addresses in
  [`100.64.0.0/10`](https://tailscale.com/kb/1015/100.x-addresses).
- **Apple** asks networks that block Private Relay to
  [answer "no error, no answer" or NXDOMAIN](https://developer.apple.com/icloud/prepare-your-network-for-icloud-private-relay/)
  for its two host names.
- **Android** [upgrades to DoT](https://android-developers.googleblog.com/2018/04/dns-over-tls-support-in-android-p.html)
  by default when the network's server supports it.
- **HaGeZi** list sizes, advice and licence are from
  [its README](https://github.com/hagezi/dns-blocklists). Counts change with each build.

## Inferred or not verified

- Docker's bridge hiding client addresses comes from user reports, such as
  [this one](https://discourse.pi-hole.net/t/wireguard-docker-bridge-ip-used-in-pi-hole-want-client-ip-used/72305).
  Behaviour depends on the setup, and some users see correct addresses.
- Browsers leaving the LAN because of public HTTPS records follows from the record's purpose. It was not
  tested.
- Returning an alias for address types while forwarding TXT and MX differs from strict CNAME rules. Test
  it with a caching resolver, such as a router, between the client and minidns.
- Whether AdGuard Home can vary a rewrite by client was not established.
- How Pi-hole ranks overlapping subnets in its current version was not established.
- Mozilla's page on the canary domain could not be read. Its use here rests on 0012 and Pi-hole's setting.
- That clients give up after about 5 seconds, and that `internal` is reserved for private use, are from
  general knowledge.
- Quad9 was chosen from general knowledge. Its filtering, privacy terms and speed were not compared with
  others.
- The rate limit, TTL, cache and log sizes are starting points, not measurements.
