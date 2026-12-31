package blocklist

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"math/bits"

	"github.com/WhiZTiM/minidns/app/pkg/hashing"
)

// The file continues after the unique sets, whose offsets count from the start of the file, with:
//
//	bucket index  bdbBucketCount+1 offsets of 4 bytes, from the start of the file. The last is the
//	              file size. Two equal offsets mean an empty bucket.
//	checksum      CRC-32 of everything from the end of the header up to here
//	buckets       for each one that is not empty: its entries of 8 bytes in ascending order, then the
//	              CRC-32 of the bucket number (4 bytes) and the entries
//
// The top 16 bits of a name's hash are its bucket number. An entry is the other 48 bits, then a bit that
// is set if subdomains match too, then 15 bits for the unique set. A name has several entries if no set
// number was left for its lists.
const (
	bdbBucketCount      = 1 << 16
	bdbMaxSets          = 1 << 15
	bdbEntrySize        = 8
	bdbChecksumSize     = 4
	bdbBucketNumberSize = 4
	bdbBucketIndexSize  = (bdbBucketCount + 1) * 4

	// maxSetTableBytes bounds the memory for unique sets while compiling.
	maxSetTableBytes = 4 << 20
	// More names than this still work, but let more lookups through the largest filter.
	maxFilterNames = bdbBloomFilterSizeMax * 8 / 10

	writeBufferSize = 64 << 10
)

// uniqueSets numbers the distinct combinations of lists. Set number n is list n on its own, for every
// list, so that a name can always be stored, if necessary with one entry for each list.
type uniqueSets struct {
	listCount int
	maxBytes  int

	numbers map[string]uint16 // sets of two or more lists
	members []uint16          // those sets one after the other, in order of number
	ends    []uint32          // where each of them ends in members
	key     []byte
}

func newUniqueSets(listCount, maxBytes int) *uniqueSets {
	return &uniqueSets{listCount: listCount, maxBytes: maxBytes, numbers: map[string]uint16{}}
}

func (u *uniqueSets) count() int {
	return u.listCount + len(u.ends)
}

func (u *uniqueSets) memberCount() int {
	return u.listCount + len(u.members)
}

// find returns the number of the set of lists. It returns false if the set was not added.
func (u *uniqueSets) find(lists []uint16) (uint16, bool) {
	if len(lists) == 1 {
		return lists[0], true
	}
	u.key = u.key[:0]
	for _, list := range lists {
		u.key = binary.BigEndian.AppendUint16(u.key, list)
	}
	number, found := u.numbers[string(u.key)]
	return number, found
}

// add gives the set of lists a number, if it has none. It returns false if there is no room. The same
// set never fits later, so a name is stored in the same way each time the names are read.
func (u *uniqueSets) add(lists []uint16) bool {
	if _, found := u.find(lists); found {
		return true
	}
	const mapEntryBytes = 64 // roughly
	usedBytes := len(u.members)*4 + len(u.ends)*mapEntryBytes
	if u.count() == bdbMaxSets || usedBytes+len(lists)*4+mapEntryBytes > u.maxBytes {
		return false
	}
	u.numbers[string(u.key)] = uint16(u.count())
	u.members = append(u.members, lists...)
	u.ends = append(u.ends, uint32(len(u.members)))
	return true
}

// bdbWriter writes a database from sorted records. It reads them twice: first to learn the sizes of all
// sections, then to write the entries. That way each byte of the file is written only once.
type bdbWriter struct {
	seed          [16]byte
	kind          dbKind
	subscriptions []SubscriptionID
	sorter        *recordSorter
	sets          *uniqueSets

	// Known after measure.
	entryCounts   []uint32 // for each bucket
	entryCount    int
	hashCount     int
	namesPerList  []int // without duplicates
	filter        *hashing.BloomFilter
	setsOffset    int64
	indexOffset   int64
	bucketsOffset int64
	fileSize      int64
}

func (w *bdbWriter) write(ctx context.Context, file io.WriteSeeker) error {
	if err := w.measure(ctx); err != nil {
		return err
	}
	if _, err := file.Seek(w.bucketsOffset, io.SeekStart); err != nil {
		return err
	}
	out := bufio.NewWriterSize(file, writeBufferSize)
	if err := w.writeBuckets(ctx, out); err != nil {
		return err
	}
	if err := out.Flush(); err != nil {
		return err
	}
	// The filter is complete only now.
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	out.Reset(file)
	if err := w.writeHeaderAndBody(out); err != nil {
		return err
	}
	return out.Flush()
}

func (w *bdbWriter) measure(ctx context.Context) error {
	w.entryCounts = make([]uint32, bdbBucketCount)
	w.namesPerList = make([]int, len(w.subscriptions))
	var previousHash uint64
	err := w.sorter.eachName(ctx, func(name listedName) error {
		if w.hashCount == 0 || name.hash != previousHash {
			w.hashCount++
			previousHash = name.hash
		}
		for _, list := range name.lists {
			w.namesPerList[list]++
		}
		entries := 1
		if !w.sets.add(name.lists) {
			entries = len(name.lists)
		}
		w.entryCounts[name.hash>>48] += uint32(entries)
		w.entryCount += entries
		return nil
	})
	if err != nil {
		return err
	}

	w.filter, err = hashing.NewBloomFilter(w.seed[:], uint32(min(w.hashCount, maxFilterNames)))
	if err != nil {
		return err
	}
	subscriptionsOffset := int64(bdbHeaderSize + len(w.seed) + len(w.filter.Bytes()))
	w.setsOffset = subscriptionsOffset + int64(len(w.subscriptions))*subscriptionIDSize
	w.indexOffset = w.setsOffset + int64(w.sets.count())*4 + int64(w.sets.memberCount())*2
	w.bucketsOffset = w.indexOffset + bdbBucketIndexSize + bdbChecksumSize
	w.fileSize = w.bucketsOffset
	for _, count := range w.entryCounts {
		w.fileSize += bucketSize(count)
	}
	if w.fileSize > math.MaxUint32 {
		return fmt.Errorf("compiled file would be %d bytes, more than its offsets can hold", w.fileSize)
	}
	return nil
}

func bucketSize(entryCount uint32) int64 {
	if entryCount == 0 {
		return 0
	}
	return int64(entryCount)*bdbEntrySize + bdbChecksumSize
}

func (w *bdbWriter) writeBuckets(ctx context.Context, out io.Writer) error {
	current := -1
	var buf []byte // the bucket number, then the entries
	flush := func() error {
		if current < 0 {
			return nil
		}
		buf = binary.BigEndian.AppendUint32(buf, crc32.ChecksumIEEE(buf))
		_, err := out.Write(buf[bdbBucketNumberSize:])
		return err
	}
	err := w.sorter.eachName(ctx, func(name listedName) error {
		if bucket := int(name.hash >> 48); bucket != current {
			if err := flush(); err != nil {
				return err
			}
			current = bucket
			buf = binary.BigEndian.AppendUint32(buf[:0], uint32(bucket))
		}
		w.filter.AddHash(name.hash)

		entry := name.hash << 16
		if name.includeSubdomains {
			entry |= subdomainsBit
		}
		if set, found := w.sets.find(name.lists); found {
			buf = binary.BigEndian.AppendUint64(buf, entry|uint64(set))
			return nil
		}
		for _, list := range name.lists {
			buf = binary.BigEndian.AppendUint64(buf, entry|uint64(list))
		}
		return nil
	})
	if err != nil {
		return err
	}
	return flush()
}

func (w *bdbWriter) writeHeaderAndBody(out io.Writer) error {
	if _, err := out.Write(w.encodeHeader()); err != nil {
		return err
	}
	checksum := crc32.NewIEEE()
	body := io.MultiWriter(out, checksum)
	for _, section := range [][]byte{
		w.seed[:], w.filter.Bytes(), w.encodeSubscriptions(), w.encodeSets(), w.encodeBucketIndex(),
	} {
		if _, err := body.Write(section); err != nil {
			return err
		}
	}
	_, err := out.Write(binary.BigEndian.AppendUint32(nil, checksum.Sum32()))
	return err
}

func (w *bdbWriter) encodeHeader() []byte {
	buf := make([]byte, 0, bdbHeaderSize)
	buf = append(buf, bdbMagicHeader[:]...)
	buf = append(buf, bdbMagicVersion[:]...)
	buf = binary.BigEndian.AppendUint32(buf, uint32(w.entryCount))
	buf = binary.BigEndian.AppendUint32(buf, bdbBucketCount)
	buf = binary.BigEndian.AppendUint32(buf, uint32(w.indexOffset))
	buf = binary.BigEndian.AppendUint32(buf, uint32(w.sets.count()))
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(w.subscriptions)))
	buf = append(buf, byte(bits.TrailingZeros(uint(len(w.filter.Bytes())))), byte(w.kind))
	buf = append(buf, make([]byte, bdbHeaderSize-bdbChecksumSize-len(buf))...) // reserved
	return binary.BigEndian.AppendUint32(buf, crc32.ChecksumIEEE(buf))
}

func (w *bdbWriter) encodeSubscriptions() []byte {
	var buf []byte
	for _, subscription := range w.subscriptions {
		buf = append(buf, subscription[:]...)
	}
	return buf
}

func (w *bdbWriter) encodeSets() []byte {
	membersOffset := uint32(w.setsOffset) + uint32(w.sets.count())*4
	var buf []byte
	for list := range w.sets.listCount {
		buf = binary.BigEndian.AppendUint32(buf, membersOffset+uint32(list+1)*2)
	}
	for _, end := range w.sets.ends {
		buf = binary.BigEndian.AppendUint32(buf, membersOffset+(uint32(w.sets.listCount)+end)*2)
	}
	for list := range w.sets.listCount {
		buf = binary.BigEndian.AppendUint16(buf, uint16(list))
	}
	for _, list := range w.sets.members {
		buf = binary.BigEndian.AppendUint16(buf, list)
	}
	return buf
}

func (w *bdbWriter) encodeBucketIndex() []byte {
	buf := make([]byte, 0, bdbBucketIndexSize)
	offset := w.bucketsOffset
	for _, count := range w.entryCounts {
		buf = binary.BigEndian.AppendUint32(buf, uint32(offset))
		offset += bucketSize(count)
	}
	return binary.BigEndian.AppendUint32(buf, uint32(offset))
}
