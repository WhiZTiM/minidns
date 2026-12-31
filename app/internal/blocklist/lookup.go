package blocklist

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"sort"
	"strings"
	"sync"

	"github.com/WhiZTiM/minidns/app/pkg/hashing"
)

// bucketBuffers holds buffers for reading buckets, so that lookups do not allocate.
var bucketBuffers = sync.Pool{New: func() any { return new([]byte) }}

type blocklistLookupResult struct {
	name      string    // the listed name: the one looked up, or a parent of it
	blockRule BlockRule // how it is listed
	list      uint16    // the first list with the name that applies to the client, as an index of subscriptionList
}

// lookup finds name in the database, or else its closest parent that is listed with its subdomains. Lists
// for which appliesToClient returns false are ignored. If it is nil, every list applies. It is safe for
// concurrent use.
//
// Lists are given as indexes of subscriptionList. Match that to the configured subscriptions once, after
// opening the database, and return false for a list that is no longer configured.
//
// If a bucket cannot be read, lookup still tries the parents, and returns the error only if none is found.
// The caller should then treat name as not listed, so that a bad disk does not stop DNS.
func (r *bdbReader) lookup(name string, appliesToClient func(list uint16) bool) (result blocklistLookupResult, found bool, err error) {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	for isParent := false; name != ""; isParent = true {
		candidate, found, candidateErr := r.lookupOne(name, isParent, appliesToClient)
		if found {
			return candidate, true, nil
		}
		if err == nil {
			err = candidateErr
		}
		_, name, _ = strings.Cut(name, ".")
	}
	return blocklistLookupResult{}, false, err
}

// lookupOne finds name itself. A parent of the name looked up counts only if it is listed with its
// subdomains.
func (r *bdbReader) lookupOne(name string, isParent bool, appliesToClient func(uint16) bool) (blocklistLookupResult, bool, error) {
	hash := hashing.SipHash24(r.bodyBase.hashSeed, name)
	if !r.bodyBase.bloomFilter.TestHash(hash) {
		return blocklistLookupResult{}, false, nil
	}

	buffer := bucketBuffers.Get().(*[]byte)
	defer bucketBuffers.Put(buffer)
	entries, err := r.readBucket(uint32(hash>>48), buffer)
	if err != nil {
		return blocklistLookupResult{}, false, err
	}

	// Entries start with the rest of the hash. One name can have several.
	count := len(entries) / bdbEntrySize
	first := sort.Search(count, func(i int) bool {
		return binary.BigEndian.Uint64(entries[i*bdbEntrySize:]) >= hash<<16
	})
	for i := first; i < count; i++ {
		entry := binary.BigEndian.Uint64(entries[i*bdbEntrySize:])
		if entry>>16 != hash<<16>>16 {
			break
		}
		rule := BlockRuleExact
		if entry&subdomainsBit != 0 {
			rule = BlockRuleAllSubdomains
		} else if isParent {
			continue
		}
		set := int(entry & (bdbMaxSets - 1))
		if set >= len(r.bodyBase.uniqueSetList) {
			return blocklistLookupResult{}, false, fmt.Errorf("bucket %d refers to the missing set %d", hash>>48, set)
		}
		for _, list := range r.bodyBase.uniqueSetList[set] {
			if appliesToClient == nil || appliesToClient(list) {
				return blocklistLookupResult{name: name, blockRule: rule, list: list}, true, nil
			}
		}
	}
	return blocklistLookupResult{}, false, nil
}

// readBucket returns the entries of a bucket. They are in buffer, which it enlarges if necessary.
func (r *bdbReader) readBucket(bucket uint32, buffer *[]byte) ([]byte, error) {
	start, end := r.bodyBase.bucketIndex[bucket], r.bodyBase.bucketIndex[bucket+1]
	if start == end {
		return nil, nil
	}
	*buffer = resizeBuffer(*buffer, bdbBucketNumberSize+int(end-start))
	content := *buffer
	binary.BigEndian.PutUint32(content, bucket) // The checksum covers it too.
	if err := r.readAt(content[bdbBucketNumberSize:], int64(start)); err != nil {
		return nil, fmt.Errorf("failed to read bucket %d: %w", bucket, err)
	}
	checksumStart := len(content) - bdbChecksumSize
	if binary.BigEndian.Uint32(content[checksumStart:]) != crc32.ChecksumIEEE(content[:checksumStart]) {
		return nil, fmt.Errorf("invalid checksum of bucket %d", bucket)
	}
	return content[bdbBucketNumberSize:checksumStart], nil
}
