// Package blocklist contains the database implementation for the blocklist package.
// This is WIP

package blocklist

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"slices"

	"github.com/WhiZTiM/minidns/app/pkg/hashing"
)

type BlockRule uint8
type dbKind uint8

const (
	dbKindAllowlist dbKind = 0b0000_0010
	dbKindBlocklist dbKind = 0b0000_0100
)

const (
	BlockRuleExact         BlockRule = 0b0000_0010
	BlockRuleAllSubdomains BlockRule = 0b0000_0100
)

const bdbHeaderSize = 64

var bdbMagicHeader = [8]byte{0xE4, 0x02, 0x33, 0x78, 0xBA, 0x02, 0x33, 0x78}
var bdbMagicVersion = [16]byte{'B', 'l', 'o', 'c', 'k', 'l', 'i', 's', 't', '-', 'D', 'B', '-', 'v', '0', '0'}

const bdbBloomFilterSizeMin = 1 << 10
const bdbBloomFilterSizeMax = 1 << 24

// bdbHeader represents the header of the blocklist database.
type bdbHeader struct {
	// magic is for documentation only, it is a representation of the magic header
	magic [8]byte

	// version usually has a value "Blocklist-DB-v00" (exactly 16bytes), new versions can have
	// "Blocklist-DB-v01", "Blocklist-DB-v02", etc...
	version [16]byte

	// entryCount is the total count of blocklist in the database
	entryCount uint32

	// bucketCount is the total count of items in the <entry-list> segment
	bucketCount uint32

	// ---- 32Bytes here

	// bucketIndexOffset is the offset of the <bucket-index> segment in the database
	bucketIndexOffset uint32

	// uniqueSetCount is the number items in the <uniqueSet-list> segment
	// This segment is special, because, the first
	uniqueSetCount uint32

	// subscriptionListCount is the number of items in the <subscription-list> segment.
	subscriptionListCount uint16

	// bloomFilterSize is the enum that determines the size of the bloomfilter in the <bloom-filter> segment
	// these sizes are enums of fixed sizes that are hardcoded
	// [
	//      10-> 1KB
	//      11-> 2KB
	//      12-> 4KB
	//		13-> 8KB,
	//		14-> 16KB,
	//		15-> 32KB,
	//		16-> 64KB,
	//		17-> 128KB,
	//		18-> 256KB,
	//		19-> 512KB,
	//		20-> 1MB,
	//		21-> 2MB,
	//      22-> 4MB,
	//      23-> 8MB,
	//      24-> 16MB,
	// ],
	// other values are reserved
	bloomFilterSizeLog2 uint8

	// dbKind uint8 determines kind
	dbKind dbKind

	// _ reserved, must be zero
	_ [16]byte

	// checksum CRC-32 bit checksum of what we've read so far
	checksum uint32
}

type bdbBodyRaw struct {
	// hashSeed is the 128bit siphash seed used to hash the bloomfilter
	hashSeed [16]byte

	// bloomFilter <bloom-filter> segment. its size is determined by bdbHeader.bloomFilterSize
	bloomFilter []byte

	// subscriptionList <subscription-list> segment, its size is determined by bdbHeader.subscriptionListCount
	subscriptionList []SubscriptionID

	// uniqueSetList <uniqueSet-list> segment
	// specifies the offset from the end of <uniqueSet-list> onwards
	uniqueSetList []uint32
}

type bdbBodyDeserialized struct {
	// hashSeed is the siphash seed for every name in the database
	hashSeed [16]byte

	bloomFilter *hashing.BloomFilter

	// subscriptionList <subscription-list> segment, its size is determined by bdbHeader.subscriptionListCount
	subscriptionList []SubscriptionID

	// uniqueSetList <uniqueSet-list> segment
	// specifies the offset from the end of <uniqueSet-list> onwards
	uniqueSetList [][]uint16

	// bucketIndex <bucket-index> segment. Bucket n is from bucketIndex[n] up to bucketIndex[n+1]
	bucketIndex []uint32
}

type bdbReader struct {
	reader   io.ReaderAt
	header   bdbHeader
	bodyBase bdbBodyDeserialized
}

// newBdbReader immediately reads the header and parses it. From this point,
// if no errors are returned queries can be performed.
func newBdbReader(reader io.ReaderAt) (*bdbReader, error) {
	headerBytes := [64]byte{}
	headerBuff := headerBytes[:]
	readLen, err := reader.ReadAt(headerBuff, 0)
	if err != nil {
		return nil, err
	}
	if readLen != len(headerBuff) {
		return nil, fmt.Errorf("invalid header size")
	}

	r := &bdbReader{reader: reader}

	// parse header
	if err := r.parseHeader(headerBuff); err != nil {
		return nil, err
	}

	// the body is only parsed if it is not damaged
	if err := r.verifyBody(); err != nil {
		return nil, err
	}

	// parse essential part of the body
	if err := r.parseBody(); err != nil {
		return nil, err
	}
	if err := r.parseBucketIndex(); err != nil {
		return nil, fmt.Errorf("failed to parse <bucket-index>: %w", err)
	}

	return r, nil
}

func (r *bdbReader) parseHeader(buff []byte) error {
	// 01. validate magic header
	if !bytes.Equal(buff[:8], bdbMagicHeader[:]) {
		return fmt.Errorf("invalid magic header, got %x", buff[:8])
	}

	// 02. validate version
	if !bytes.Equal(buff[8:24], bdbMagicVersion[:]) {
		return fmt.Errorf("invalid version, got %x", buff[8:12])
	}

	// 03. extract entryCount
	r.header.entryCount = binary.BigEndian.Uint32(buff[24:28])

	// 04. extract bucketCount
	r.header.bucketCount = binary.BigEndian.Uint32(buff[28:32])
	if r.header.bucketCount != bdbBucketCount {
		return fmt.Errorf("invalid bucket count, got %d", r.header.bucketCount)
	}

	//// ---- 32Bytes here

	// 05. extract bucketIndexOffset
	r.header.bucketIndexOffset = binary.BigEndian.Uint32(buff[32:36])

	// 06. extract uniqueSetCount
	r.header.uniqueSetCount = binary.BigEndian.Uint32(buff[36:40])

	// 07. extract subscriptionListCount
	r.header.subscriptionListCount = binary.BigEndian.Uint16(buff[40:42])

	// 08. extract bloomFilterSize
	bloomFilterSizeLog2, kind := buff[42], dbKind(buff[43])
	if bloomFilterSizeLog2 < 10 || bloomFilterSizeLog2 > 24 {
		return fmt.Errorf("invalid bloom-filter size (log2=%d)", bloomFilterSizeLog2)
	}
	if !slices.Contains([]dbKind{dbKindAllowlist, dbKindBlocklist}, kind) {
		return fmt.Errorf("invalid database kind, got %d", kind)
	}
	r.header.bloomFilterSizeLog2 = bloomFilterSizeLog2
	r.header.dbKind = kind

	// 09. check reserved field
	emptyReserved := [16]byte{}
	if !bytes.Equal(emptyReserved[:], buff[44:60]) {
		return fmt.Errorf("invalid reserved field")
	}

	// 10. checksum CRC-32 bit checksum of what we've read so far
	r.header.checksum = binary.BigEndian.Uint32(buff[60:64])

	// 11. validate checksum
	if r.header.checksum != crc32.Checksum(buff[:60], crc32.IEEETable) {
		return fmt.Errorf("invalid checksum")
	}

	return nil
}

// bodyChecksumOffset is where the body ends, right after the <bucket-index>.
func (r *bdbReader) bodyChecksumOffset() int64 {
	return int64(r.header.bucketIndexOffset) + bdbBucketIndexSize
}

func (r *bdbReader) verifyBody() error {
	checksum := crc32.NewIEEE()
	body := io.NewSectionReader(r.reader, bdbHeaderSize, r.bodyChecksumOffset()-bdbHeaderSize)
	if n, err := io.Copy(checksum, body); err != nil {
		return fmt.Errorf("failed to read body: %w", err)
	} else if n != body.Size() {
		return fmt.Errorf("failed to read body: %w", io.ErrUnexpectedEOF)
	}

	var saved [bdbChecksumSize]byte
	if err := r.readAt(saved[:], r.bodyChecksumOffset()); err != nil {
		return fmt.Errorf("failed to read body checksum: %w", err)
	}
	if binary.BigEndian.Uint32(saved[:]) != checksum.Sum32() {
		return fmt.Errorf("invalid body checksum")
	}
	return nil
}

func (r *bdbReader) parseBody() (err error) {
	// read offset
	offset := int64(64)

	// we use bdbBodyRaw as reference
	var raw bdbBodyRaw

	// 01. header is always 64bytes. So we start from offset 64
	if err := r.readAt(raw.hashSeed[:], offset); err != nil {
		return fmt.Errorf("failed to read hash seed: %w", err)
	}
	offset += int64(len(raw.hashSeed))
	r.bodyBase.hashSeed = raw.hashSeed

	// 02. Read bloom-filter
	bloomSize := uint32(1 << r.header.bloomFilterSizeLog2)
	if bloomSize < bdbBloomFilterSizeMin || bloomSize > bdbBloomFilterSizeMax { // sanity check
		return fmt.Errorf("invalid bloom filter size, got %d", bloomSize)
	}
	raw.bloomFilter = make([]byte, bloomSize)
	if err := r.readAt(raw.bloomFilter, offset); err != nil {
		return fmt.Errorf("failed to read bloom filter: %w", err)
	}
	offset += int64(len(raw.bloomFilter))

	// 03. We have the seed, now we construct the bloom filter
	r.bodyBase.bloomFilter, err = hashing.LoadBloomFilter(raw.hashSeed[:], raw.bloomFilter)
	if err != nil {
		return fmt.Errorf("failed to load bloom filter: %w", err)
	}

	// Now, we get a reusable buffer
	localBuffer := make([]byte, 128)

	// 04. Subscription list
	// first need to ensure space for r.header.subscriptionListCount * subscriptionIDSize
	localBuffer = resizeBuffer(localBuffer, int(r.header.subscriptionListCount)*subscriptionIDSize)
	if err := r.readAt(localBuffer, offset); err != nil {
		return fmt.Errorf("failed to read <subscription-list>: %w", err)
	}
	offset += int64(len(localBuffer))

	r.bodyBase.subscriptionList = make([]SubscriptionID, r.header.subscriptionListCount)
	for i, _ := range r.bodyBase.subscriptionList {
		copy(r.bodyBase.subscriptionList[i][:], localBuffer[i*subscriptionIDSize:])
	}

	// 05. Unique Set list
	if err := r.parseBodyUniqueSetList(offset, localBuffer); err != nil {
		return fmt.Errorf("failed to parse <unique-set-list>: %w", err)
	}

	return nil
}

func (r *bdbReader) parseBodyUniqueSetList(offset int64, localBuffer []byte) (err error) {
	// sanity check. anything greater than a million set will probably cause further issues
	if r.header.uniqueSetCount > 1_000_000 {
		return fmt.Errorf("too high <uniqueSet-list> count, number is greater than a million")
	}

	// first need to ensure space for r.header.uniqueSetCount * sizeOf(uint32)
	localBuffer = resizeBuffer(localBuffer, int(r.header.uniqueSetCount)*4)
	if err := r.readAt(localBuffer, offset); err != nil {
		return fmt.Errorf("failed to read <<uniqueSet-list>: %w", err)
	}
	offset += int64(len(localBuffer))

	endOffsets := make([]int, r.header.uniqueSetCount)
	for i := range endOffsets {
		endOffsets[i] = int(binary.BigEndian.Uint32(localBuffer[i*4:]))
	}

	r.bodyBase.uniqueSetList = make([][]uint16, r.header.uniqueSetCount)
	for i := range r.header.uniqueSetCount {

		if endOffsets[i] <= int(offset) { //sanity check
			return fmt.Errorf("invalid <uniqueSet-list> offset")
		}
		setSize := endOffsets[i] - int(offset)
		if setSize%2 != 0 { //sanity check
			return fmt.Errorf("invalid <uniqueSet-list> offset")
		}
		// a set has each subscription at most once, so a larger one means a damaged offset
		if setSize > int(r.header.subscriptionListCount)*2 {
			return fmt.Errorf("invalid <uniqueSet-list> size, got %d bytes", setSize)
		}

		localBuffer = resizeBuffer(localBuffer, setSize)
		if err := r.readAt(localBuffer, offset); err != nil {
			return fmt.Errorf("failed to read <<uniqueSet-list>: %w", err)
		}
		offset = int64(endOffsets[i])

		count := len(localBuffer) / 2
		r.bodyBase.uniqueSetList[i] = make([]uint16, count)
		for x, _ := range r.bodyBase.uniqueSetList[i] {
			list := binary.BigEndian.Uint16(localBuffer[x*2:])
			if list >= r.header.subscriptionListCount {
				return fmt.Errorf("invalid <uniqueSet-list>, there is no list %d", list)
			}
			r.bodyBase.uniqueSetList[i][x] = list
		}
	}

	return nil
}

func (r *bdbReader) parseBucketIndex() error {
	buf := make([]byte, bdbBucketIndexSize)
	if err := r.readAt(buf, int64(r.header.bucketIndexOffset)); err != nil {
		return err
	}
	index := make([]uint32, bdbBucketCount+1)
	for i := range index {
		index[i] = binary.BigEndian.Uint32(buf[i*4:])
	}

	// lookups rely on these checks to slice buckets safely
	if int64(index[0]) != r.bodyChecksumOffset()+bdbChecksumSize {
		return fmt.Errorf("the first bucket is at %d, not after the body", index[0])
	}
	for i, start := range index[:bdbBucketCount] {
		end := index[i+1]
		if end == start {
			continue
		}
		if end < start+bdbEntrySize+bdbChecksumSize || (end-start-bdbChecksumSize)%bdbEntrySize != 0 {
			return fmt.Errorf("invalid size of bucket %d", i)
		}
	}
	// a truncated file fails here, and not later in some lookups
	if end := index[bdbBucketCount]; end > index[0] {
		if err := r.readAt(make([]byte, 1), int64(end)-1); err != nil {
			return fmt.Errorf("failed to read the last bucket: %w", err)
		}
	}
	r.bodyBase.bucketIndex = index
	return nil
}

func (r *bdbReader) readAt(p []byte, off int64) error {
	readLen, err := r.reader.ReadAt(p, off)
	if err != nil {
		return err
	}
	if readLen != len(p) {
		return fmt.Errorf("failed to read expected number of bytes")
	}
	return nil
}

func resizeBuffer(buf []byte, n int) []byte {
	if cap(buf) < n {
		return make([]byte, n)
	}
	return buf[:n]
}
