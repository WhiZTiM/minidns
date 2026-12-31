# Top lists in statistics: how other DNS servers do it

- Date: 2026-12-31
- Related: [RFC 0002](../rfc/0002-product-requirements.md), [RFC 0016](../rfc/0016-failure-modes.md),
  the statistics tables in the [schema draft](../../app/sql-schema.sql)

## Question

How do AdGuard Home, Pi-hole and Technitium keep "top N" statistics, such as the names asked for most,
the names blocked most and the busiest clients? What do they hold in memory, what limits it, how do
they answer for a range of days, how do they survive a restart, and what has gone wrong for their
users?

## Conclusions

- **All three count every different name exactly, in a map.** None uses Space-Saving, a count-min
  sketch or any other bounded counting.
- **None limits the names of the period in progress.** AdGuard Home keeps the top 100 of each hour once
  the hour ends, and Technitium the top 1,000 of each day. Pi-hole stores every query.
- **A list added up from cut lists counts too low**, and none of them says so. In AdGuard Home a name
  just outside the top 100 in every hour never appears in a range (inferred from the code).
- **The reported problems are about ranges and rolling up**, not about counting: a lock held while a
  range is read (AdGuard Home), a table of every query (Pi-hole), and a whole day loaded at midnight
  (Technitium).
- Blocky and Knot Resolver do limit names, each in a different way. See "Others".

## Method

The source of each project was read on GitHub at the commits below, then its documentation and issues.
Nothing was run or measured. Statements about code were read in the files named. Statements marked
"inferred" are reasoning from that code.

| Project | Commit read | Latest release |
| --- | --- | --- |
| AdguardTeam/AdGuardHome | `e5cfd236` | v1.0.3 |
| pi-hole/FTL | `c7990ff1` | v6.9.1 |
| TechnitiumSoftware/DnsServer | `9c161760` | v15.6.2 |
| 0xERR0R/blocky | `f312a2d5` | v0.39.0 |
| PowerDNS/pdns | `a38702df` | not checked |

## Read in the sources

### Compared

| | AdGuard Home | Pi-hole v6 | Technitium | Blocky |
| --- | --- | --- | --- | --- |
| In memory | Exact maps for the hour | A record for each query, and exact counters | Exact maps for each minute | Exact maps for each hour |
| Limit on names | None while the hour runs. Top 100 of a stored hour | None | None for minutes and hours. Top 1,000 of a day | 10,000, then cut to 200 |
| Unit of time | Hour | Query | Minute, then hour, then day | Hour |
| List for a range | Sum of the hourly top 100s | Counters for 24 hours, or SQL over every query | Sum of minutes, hours or days | Sum of hours, 24 hours only |
| Stored as | bbolt, one value for each hour | SQLite, one row for each query | Its own binary files | Not stored |
| Written | When the hour ends, and on a clean stop | Every 60 s, and on exit | The whole hour's file, each minute | Never |
| N | Always 100 | API parameter, 10 by default | Up to 1,000 | Always 20 |

### AdGuard Home

In `internal/stats` (`unit.go`, `stats.go`, `http.go`).

- A `unit` holds one hour in maps from a string to a count: names, blocked names, clients, and two for
  upstreams. A query is counted as a name or as a blocked name, not both.
- The maps are not limited while the hour runs. When a unit is stored, each list is sorted and cut to
  100 (`maxDomains`, `maxClients`, `maxUpstreams`).
- A range loads every hour in it, adds the stored lists together, sorts and cuts to 100. 90 days is
  2,160 units.
- The file is `stats.db`. It is written when the hour changes and on a clean stop, and the hour in
  progress is read back at startup. A crash loses up to an hour (inferred).
- Statistics are kept for 24 hours by default, and for up to 365 days.
- Client addresses are made anonymous before they are counted, where that is turned on.

Reported:

- [Issue 3113](https://github.com/AdguardTeam/AdGuardHome/issues/3113): with a `stats.db` of 25 MB on a
  hard disk, DNS answers were delayed by seconds until the file was cleared. A later comment there, not
  from a maintainer, says that loading units holds the lock that counting a query needs, and measured
  about 77 ms and 156 MB for 90 days.
- [Issue 8835](https://github.com/AdguardTeam/AdGuardHome/issues/8835): a range of 30 days allocates
  about 22 MB. It proposes reading one unit at a time.

### Pi-hole FTL

In `src` (`datastructure.h`, `api/stats.c`, `api/stats_database.c`, `gc.c`).

- Shared memory holds a record of 64 bytes for each query of the last 24 hours, and a record for each
  different name (48 bytes) and client (688 bytes), each with exact counts.
- The top lists of the dashboard walk all names or clients through a small heap.
- Names are not limited. Since v6.9.1, when shared memory is 90% full, the older half of the queries in
  memory is dropped.
- A list for another range is a `GROUP BY` over the stored queries of that range: exact, at a cost that
  grows with the number of queries.
- Queries are written to `pihole-FTL.db` every 60 s and on exit. At startup the last 24 hours are read
  back and the counters rebuilt. Queries are kept for 91 days by default.

Reported:

- [Issue 3275](https://github.com/pi-hole/FTL/issues/3275), a contributor's measurement with made-up
  data on a 32-bit build: 35 MB for 100,000 queries in 24 hours, 148 MB for 500,000 and 565 MB for
  2 million. Much of it was a copy of the queries in an in-memory SQLite database, which
  [pull request 3303](https://github.com/pi-hole/FTL/pull/3303) removes.
- [A forum thread](https://discourse.pi-hole.net/t/pihole-6-slow-start-up-with-large-gravity-lists/76174):
  a database of 6.8 GB took about four minutes to read at startup. This was read through a tool that
  summarises pages, so check it before quoting it.
- [Issue 2946](https://github.com/pi-hole/FTL/issues/2946): excluded names filled the heap, so too few
  names were returned. They are now left out before they go in.

### Technitium

In `DnsServerCore/Dns/StatsManager.cs`.

- One `StatCounter` for each minute, with maps for names, blocked names, clients, query types and
  protocols. There is none for upstreams.
- "Top domains" counts only answers that were not blocked and had no error, so names that do not exist
  never enter it (inferred).
- Minutes and hours are not cut. An hour older than the last one is cut to 1,000 in memory, and a day
  to 1,000 before it is stored (`STATS_TOP_LIMIT`).
- The last hour is answered from 60 minutes, the last day from 24 hours, and longer ranges from days.
- An hour is one file of 60 minutes, and the whole file is written again each minute, in place. A day
  is one file. Files are kept for 365 days by default.

Reported:

- [Issue 1469](https://github.com/TechnitiumSoftware/DnsServer/issues/1469): memory ran short after
  midnight on a server with 150,000 to 180,000 queries a minute. The maintainer found the cause in
  loading the whole day of minutes to build the day's file.
- [Issue 2030](https://github.com/TechnitiumSoftware/DnsServer/issues/2030): the maintainer says the
  statistics "is very old and was not designed for high loads".
- [Issue 1558](https://github.com/TechnitiumSoftware/DnsServer/issues/1558): a damaged statistics file,
  which the maintainer put down to the host, for example after it was switched off without warning.

### Others

- **Blocky** (`stats/collector.go`): 24 hours of hourly maps in memory, lost at a restart, and a list of
  20. A finished hour keeps 200 names. A map that passes 10,000 names is cut to 200 at once, so a name
  that was cut starts again from zero (inferred). Samples wait in a queue of 1,024, and are dropped
  when it is full so that DNS never waits.
- **Knot Resolver** (`modules/stats/stats.c`, `lib/generic/lru.h`): counts one query in ten into a
  table of about 5,000 names that tries to keep the frequent ones. The only bounded counting found.
- **dnsdist** (`dnsdist-rings.hh`): a ring of the last 10,000 queries. A list is counted from it on
  request, with a total for the rest.

## Inferred

What this suggests for minidns. These are judgements, not decisions.

1. **A bounded summary such as Space-Saving would be unusual, and closes the gap that all three
   share:** nothing limits the names of the period in progress. It keeps the names, uses a fixed
   amount of memory, says how wrong each count may be, and summaries can be added together. A
   count-min sketch does not keep names, so it would need a list beside it.
2. **Store more than is shown.** The others store from 10 to 100 times what they show. With a list of up
   to 255, storing 255 for each hour would make a list for a week unreliable.
3. **Say what was left out.** With the total of each period and the error of each count, the API can
   show "other" and never claims more than it knows.
4. **Add each hour to its day as it ends.** Technitium's trouble at midnight comes from building a day
   in one step.
5. **Do not hold the lock of the counters while a range is read**, and read a range a piece at a time.
   Both are open complaints about AdGuard Home.
6. **Save the period in progress every few minutes, whole, in one transaction.** AdGuard Home can lose
   an hour. Technitium writes a whole file every minute.
7. **Do not work out long ranges from stored queries.** Pi-hole's trouble is the size of that table and
   the time to read it at startup.
8. **Never make DNS wait for statistics.** A queue of fixed size that drops and counts what it drops,
   as Blocky has.
9. **Leave out excluded names and clients before counting**, as Pi-hole had to learn.
10. **Clients are few in a home**, so their list is nearly always exact whatever the method. Names are
    where the limit matters.
11. **Consider leaving names that do not exist out of the list of names asked for**, or giving them a
    list of their own, so that a flood of random names does not fill it.

## Not verified

- Nothing was run. Memory and time figures are those that users and contributors reported.
- Issues and forums were searched by keyword, so a problem that was not found may still have been
  reported.
- No report was found of SD card wear from any of these statistics, nor of the size of Technitium's
  statistics folder.
- NextDNS and Unbound were not looked at.

## Sources

- [AdGuard Home, `internal/stats`](https://github.com/AdguardTeam/AdGuardHome/tree/master/internal/stats)
- [Pi-hole FTL, `src`](https://github.com/pi-hole/FTL/tree/master/src)
- [Technitium, `StatsManager.cs`](https://github.com/TechnitiumSoftware/DnsServer/blob/master/DnsServerCore/Dns/StatsManager.cs)
- [Blocky, `stats/collector.go`](https://github.com/0xERR0R/blocky/blob/main/stats/collector.go)
- [Knot Resolver, `modules/stats/stats.c`](https://github.com/CZ-NIC/knot-resolver/blob/master/modules/stats/stats.c)
  and [`lib/generic/lru.h`](https://github.com/CZ-NIC/knot-resolver/blob/master/lib/generic/lru.h)
- Metwally, Agrawal and El Abbadi, "Efficient Computation of Frequent and Top-k Elements in Data
  Streams" (2005), for Space-Saving
