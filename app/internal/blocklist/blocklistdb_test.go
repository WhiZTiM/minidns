package blocklist

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"slices"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/pkg/hashing"
)

const testListedName = "ads.example.com"

// testBdb describes a database file without entries.
type testBdb struct {
	kind          dbKind
	subscriptions []SubscriptionID
	setCount      uint32 // written to the header, normally len(sets)
	sets          [][]uint16
	lastSetExtra  uint32 // added to the last end offset, to damage it
}

func newTestBdb() testBdb {
	return testBdb{
		kind:          dbKindBlocklist,
		subscriptions: []SubscriptionID{testSubscription(10), testSubscription(20), testSubscription(30)},
		setCount:      2,
		sets:          [][]uint16{{1}, {0, 2}},
	}
}

func (db testBdb) encode(t *testing.T) []byte {
	t.Helper()
	seed := []byte("0123456789abcdef")
	filter, err := hashing.NewBloomFilter(seed, 1)
	if err != nil {
		t.Fatal(err)
	}
	filter.Add(testListedName)

	buf := append([]byte{}, bdbMagicHeader[:]...)
	buf = append(buf, bdbMagicVersion[:]...)
	buf = binary.BigEndian.AppendUint32(buf, 1)     // entryCount
	buf = binary.BigEndian.AppendUint32(buf, 1<<16) // bucketCount
	indexOffset := 64 + len(seed) + len(filter.Bytes()) + len(db.subscriptions)*16 + len(db.sets)*4
	for _, set := range db.sets {
		indexOffset += len(set) * 2
	}
	buf = binary.BigEndian.AppendUint32(buf, uint32(indexOffset))
	buf = binary.BigEndian.AppendUint32(buf, db.setCount)
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(db.subscriptions)))
	buf = append(buf, 10, byte(db.kind)) // a filter of 1 KiB
	buf = append(buf, make([]byte, 16)...)
	buf = binary.BigEndian.AppendUint32(buf, crc32.ChecksumIEEE(buf))

	buf = append(buf, seed...)
	buf = append(buf, filter.Bytes()...)
	for _, subscription := range db.subscriptions {
		buf = append(buf, subscription[:]...)
	}
	end := uint32(len(buf) + len(db.sets)*4)
	for i, set := range db.sets {
		end += uint32(len(set) * 2)
		if i == len(db.sets)-1 {
			end += db.lastSetExtra
		}
		buf = binary.BigEndian.AppendUint32(buf, end)
	}
	for _, set := range db.sets {
		for _, list := range set {
			buf = binary.BigEndian.AppendUint16(buf, list)
		}
	}
	for range 1<<16 + 1 { // Every bucket is empty.
		buf = binary.BigEndian.AppendUint32(buf, uint32(indexOffset+(1<<16+1)*4+4))
	}
	return binary.BigEndian.AppendUint32(buf, crc32.ChecksumIEEE(buf[64:]))
}

func TestBdbReaderReadsDatabase(t *testing.T) {
	for _, kind := range []dbKind{dbKindBlocklist, dbKindAllowlist} {
		db := newTestBdb()
		db.kind = kind
		r, err := newBdbReader(bytes.NewReader(db.encode(t)))
		if err != nil {
			t.Fatalf("kind %d: %v", kind, err)
		}
		if r.header.dbKind != kind || r.header.bloomFilterSizeLog2 != 10 {
			t.Errorf("got kind %d and filter size %d, want %d and 10", r.header.dbKind, r.header.bloomFilterSizeLog2, kind)
		}
		if !r.bodyBase.bloomFilter.Test(testListedName) {
			t.Error("the filter lost the name that was added")
		}
		if r.bodyBase.bloomFilter.Test("unlisted.example.com") {
			t.Error("the filter found a name that was not added")
		}
		if !slices.Equal(r.bodyBase.subscriptionList, db.subscriptions) {
			t.Errorf("got subscriptions %v, want %v", r.bodyBase.subscriptionList, db.subscriptions)
		}
		if !slices.EqualFunc(r.bodyBase.uniqueSetList, db.sets, slices.Equal[[]uint16]) {
			t.Errorf("got sets %v, want %v", r.bodyBase.uniqueSetList, db.sets)
		}
	}
}

func TestBdbReaderReadsManySubscriptions(t *testing.T) {
	db := newTestBdb()
	db.subscriptions = make([]SubscriptionID, 40_000) // 640,000 bytes, more than a uint16 can count
	db.subscriptions[39_999] = testSubscription(7)
	r, err := newBdbReader(bytes.NewReader(db.encode(t)))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.bodyBase.subscriptionList, db.subscriptions) {
		t.Error("the subscriptions changed")
	}
}

func TestBdbReaderRejectsDamage(t *testing.T) {
	for name, tc := range map[string]struct {
		damage func(*testBdb)
		want   string
	}{
		"unknown kind":      {func(db *testBdb) { db.kind = 1 }, "invalid database kind"},
		"too many sets":     {func(db *testBdb) { db.setCount = 1 << 30 }, "greater than a million"},
		"odd set size":      {func(db *testBdb) { db.lastSetExtra = 1 }, "offset"},
		"oversized set":     {func(db *testBdb) { db.lastSetExtra = 1 << 30 }, "size"},
		"unknown list":      {func(db *testBdb) { db.sets[0][0] = 3 }, "there is no list 3"},
		"set end too small": {func(db *testBdb) { db.lastSetExtra = ^uint32(3) }, "offset"},
	} {
		t.Run(name, func(t *testing.T) {
			db := newTestBdb()
			tc.damage(&db)
			_, err := newBdbReader(bytes.NewReader(db.encode(t)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want one containing %q", err, tc.want)
			}
		})
	}
}
