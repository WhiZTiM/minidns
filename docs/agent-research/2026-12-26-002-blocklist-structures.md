# In-memory blocklist structures

- Date: 2026-12-26
- Related: [RFC 0001](../rfc/0001-core-server-design.md),
  [DNS library and storage](2026-12-26-001-dns-library-and-storage.md)

## Question

How can one million blocked names be held in much less memory than a Go map, with fast lookups?

## Conclusion

Store 64-bit hashes in 65,536 buckets. This takes 8.3 MB instead of 103 MB, and lookups are fast enough.
A Bloom filter in front is not worth adding.

## Method

- 1,000,000 synthetic names, hashed with `hash/maphash` and a random seed for each process.
- A lookup tests the name, then each parent domain, until it finds a match.
- "Allowed" queries match nothing. "Blocked" queries are subdomains of listed names.
- Each figure covers 200,000 distinct queries repeated 5 times on one goroutine. Ranges are from 3
  runs or more. Go 1.27.5, `darwin/arm64`, Apple M4 Pro. The code was not kept.

The structures:

- **Sorted:** one sorted array of 64-bit hashes, with binary search.
- **Buckets, 64-bit:** the same array, plus an index by the top 16 bits of the hash, so that the binary
  search covers about 15 entries.
- **Buckets, 48-bit:** as above, but storing only the 32 bits after the bucket number.
- **Bloom filter:** 10 bits per name and 7 probes, in front of the 48-bit buckets.

## Measured

| Structure | Heap | Allowed name | Blocked name |
| --- | --- | --- | --- |
| Go map of strings | 103 MB | 101-117 ns | 97-101 ns |
| Sorted, 64-bit | 8.0 MB | 382-390 ns | 231-235 ns |
| **Buckets, 64-bit** | **8.3 MB** | 157-194 ns | 87-109 ns |
| Buckets, 48-bit | 4.3 MB | 143-166 ns | 79-97 ns |
| Bloom filter and 48-bit buckets | 5.5 MB | 107-111 ns | 82-83 ns |

No structure gave a false match on the 200,000 allowed names, which is too few to observe the rates
below.

The map used 103 MB here and 86.5 MB in the server prototype, because the names differ in length and
the map was built differently.

## Calculated

A false match blocks a site that is on no list. Assuming 1M names and four names tested per query:

| Hash size | Chance per query |
| --- | --- |
| 48 bits | About 1 in 70 million |
| 64 bits | About 1 in 5 trillion |

A false match would be very hard for a user to diagnose, so the extra 4 MB is worth spending.

Recording which lists contain each name would add 1-2 MB, as a one or two byte tag for each name. This
was not built.

## Comparison with Pi-hole

Pi-hole's FTL looks names up in a SQLite database: the `gravity` table holds a domain and the ID of its
list. No Bloom filter was found in that source file.

## Not verified

- Real blocklists, which contain duplicates and other formats.
- Speed on a Raspberry Pi, or with many goroutines.
- Peak memory while building the structure.

## Sources

- [FTL gravity lookups](https://github.com/pi-hole/FTL/blob/master/src/database/gravity-db.c)
- [Pi-hole gravity schema](https://github.com/pi-hole/pi-hole/blob/master/advanced/Templates/gravity.db.sql)
- [hash/maphash](https://pkg.go.dev/hash/maphash)
