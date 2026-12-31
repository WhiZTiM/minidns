package hashing

import (
	"fmt"
	"math/bits"
)

// These values decide which bits a name sets, so changing them makes saved filters unreadable.
const (
	bloomBitsPerEntry = 10
	bloomProbes       = 7
)

// Filter sizes are powers of two. The largest has 2^32 bits, the most a uint32 position can address.
const (
	bloomMinSizeLog2 = 10 // 1 KiB
	bloomMaxSizeLog2 = 29 // 512 MiB
)

// BloomFilter tells whether a name was possibly added, or certainly was not. Names are hashed with
// SipHash-2-4. Concurrent calls to Test are safe, but not while Add is running.
//
// Bloom filters were introduced by Burton H. Bloom in "Space/time trade-offs in hash coding with
// allowable errors" (1970): https://doi.org/10.1145/362686.362692. Deriving every probe from two
// hashes, as probeSequence does, is from Adam Kirsch and Michael Mitzenmacher, "Less Hashing, Same
// Performance: Building a Better Bloom Filter" (2006): https://doi.org/10.1007/11841036_42.
type BloomFilter struct {
	seed [16]byte
	bits []byte
}

// NewBloomFilter returns an empty filter sized for expectedEntries names. At that number of names,
// under 1% of names that were not added test as present. Adding more raises that rate. The seed must
// be 16 bytes.
func NewBloomFilter(seed []byte, expectedEntries uint32) (*BloomFilter, error) {
	key, err := parseBloomSeed(seed)
	if err != nil {
		return nil, err
	}
	size := (uint64(expectedEntries)*bloomBitsPerEntry + 7) / 8
	sizeLog2 := bloomMinSizeLog2
	for sizeLog2 < bloomMaxSizeLog2 && uint64(1)<<sizeLog2 < size {
		sizeLog2++
	}
	return &BloomFilter{seed: key, bits: make([]byte, 1<<sizeLog2)}, nil
}

// LoadBloomFilter returns the filter that Bytes serialized. The seed must be the one it was built
// with. The filter keeps data, which the caller must not change afterwards.
func LoadBloomFilter(seed, data []byte) (*BloomFilter, error) {
	key, err := parseBloomSeed(seed)
	if err != nil {
		return nil, err
	}
	size := uint64(len(data))
	if bits.OnesCount64(size) != 1 || size < 1<<bloomMinSizeLog2 || size > 1<<bloomMaxSizeLog2 {
		return nil, fmt.Errorf("invalid bloom filter size: %d bytes", size)
	}
	return &BloomFilter{seed: key, bits: data}, nil
}

// parseBloomSeed copies seed, so the caller may reuse the slice.
func parseBloomSeed(seed []byte) ([16]byte, error) {
	if len(seed) != 16 {
		return [16]byte{}, fmt.Errorf("invalid bloom filter seed: got %d bytes, want 16", len(seed))
	}
	return [16]byte(seed), nil
}

// Add adds name to the filter.
func (f *BloomFilter) Add(name string) {
	f.AddHash(SipHash24(f.seed, name))
}

// AddHash adds the name whose SipHash24 under the filter's seed is hash.
func (f *BloomFilter) AddHash(hash uint64) {
	pos, step, mask := f.probeSequence(hash)
	for range bloomProbes {
		p := pos & mask
		f.bits[p>>3] |= 1 << (p & 7)
		pos += step
	}
}

// Test reports whether name was possibly added. False means that it certainly was not.
func (f *BloomFilter) Test(name string) bool {
	return f.TestHash(SipHash24(f.seed, name))
}

// TestHash is Test for the name whose SipHash24 under the filter's seed is hash.
func (f *BloomFilter) TestHash(hash uint64) bool {
	pos, step, mask := f.probeSequence(hash)
	for range bloomProbes {
		p := pos & mask
		if f.bits[p>>3]&(1<<(p&7)) == 0 {
			return false
		}
		pos += step
	}
	return true
}

// Bytes returns the serialized filter: its bits only, without the seed. It is not a copy, so the
// caller must not change it, and a later Add changes it.
func (f *BloomFilter) Bytes() []byte {
	return f.bits
}

// probeSequence returns the first bit position for hash, the distance between positions, and the
// mask that keeps them inside the filter. The step is odd, so the positions never repeat.
func (f *BloomFilter) probeSequence(hash uint64) (pos, step, mask uint32) {
	// For the largest filter the size in bits wraps to 0, and the mask is still right.
	return uint32(hash), uint32(hash>>32) | 1, uint32(len(f.bits))*8 - 1
}
