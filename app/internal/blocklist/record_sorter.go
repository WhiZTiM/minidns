package blocklist

import (
	"bufio"
	"cmp"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"slices"
	"unsafe"
)

const (
	recordSize        = int(unsafe.Sizeof(record{}))
	spilledRecordSize = 10
	spillBufferSize   = 64 << 10

	subdomainsBit = 1 << 15
)

// record is one name on one list.
type record struct {
	hash uint64
	tag  uint16 // subdomainsBit, and the list number in the other bits
}

func compareRecords(a, b record) int {
	if a.hash != b.hash {
		return cmp.Compare(a.hash, b.hash)
	}
	return cmp.Compare(a.tag, b.tag)
}

// recordSorter sorts more records than fit in memory. It keeps up to limit records, and writes nothing
// to disk if that is enough. Otherwise it writes sorted runs to a temporary file, each record once, and
// merges them as they are read.
type recordSorter struct {
	limit   int
	tempDir string

	records []record
	file    *os.File
	writer  *bufio.Writer
	runs    []spilledRun
	spilled int64 // bytes in file
}

type spilledRun struct {
	offset int64
	count  int
}

func newRecordSorter(limit int, tempDir string) *recordSorter {
	return &recordSorter{limit: limit, tempDir: tempDir}
}

func (s *recordSorter) add(r record) error {
	if len(s.records) == cap(s.records) {
		if err := s.makeRoom(); err != nil {
			return err
		}
	}
	s.records = append(s.records, r)
	return nil
}

func (s *recordSorter) makeRoom() error {
	if cap(s.records) < s.limit {
		// Grow only once, from small to full, so that the old and new memory together stay close to the
		// limit. Small lists never need the full size.
		size := s.limit
		if s.records == nil {
			size = min(s.limit, max(s.limit/64, 1024))
		}
		s.records = append(make([]record, 0, size), s.records...)
		return nil
	}
	s.sortInMemory()
	// Removing duplicates may have made enough room. A list that repeats one name never reaches the disk.
	if len(s.records) <= s.limit/4*3 {
		return nil
	}
	return s.spill()
}

func (s *recordSorter) sortInMemory() {
	slices.SortFunc(s.records, compareRecords)
	s.records = slices.Compact(s.records)
}

func (s *recordSorter) spill() error {
	if s.file == nil {
		file, err := os.CreateTemp(s.tempDir, ".blocklist-*.tmp")
		if err != nil {
			return err
		}
		s.file = file
		s.writer = bufio.NewWriterSize(file, spillBufferSize)
	}
	s.runs = append(s.runs, spilledRun{offset: s.spilled, count: len(s.records)})
	var buf [spilledRecordSize]byte
	for _, r := range s.records {
		binary.BigEndian.PutUint64(buf[:], r.hash)
		binary.BigEndian.PutUint16(buf[8:], r.tag)
		if _, err := s.writer.Write(buf[:]); err != nil {
			return fmt.Errorf("write temporary file: %w", err)
		}
	}
	s.spilled += int64(len(s.records)) * spilledRecordSize
	s.records = s.records[:0]
	return nil
}

// finish must be called after the last add, and before each.
func (s *recordSorter) finish() error {
	s.sortInMemory()
	if s.file == nil {
		return nil
	}
	if len(s.records) > 0 {
		if err := s.spill(); err != nil {
			return err
		}
	}
	if err := s.writer.Flush(); err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}
	s.writer = nil
	return nil
}

// close removes the temporary file.
func (s *recordSorter) close() {
	if s.file != nil {
		s.file.Close()
		os.Remove(s.file.Name())
	}
}

// each calls visit with every record in order. It can be called more than once. A record that is in
// several runs is visited for each of them.
func (s *recordSorter) each(visit func(record) error) error {
	if s.file == nil {
		for _, r := range s.records {
			if err := visit(r); err != nil {
				return err
			}
		}
		return nil
	}
	return s.eachSpilled(visit)
}

// runCursor reads one run through a window of the sorter's memory.
type runCursor struct {
	window []record // full length
	loaded []record // the part of window not visited yet
	rest   spilledRun
}

func (s *recordSorter) eachSpilled(visit func(record) error) error {
	raw := make([]byte, spillBufferSize)
	// The runs share the memory that was used for sorting.
	memory := s.records[:cap(s.records)]
	windowSize := min(len(memory)/len(s.runs), len(raw)/spilledRecordSize)
	if windowSize == 0 {
		return fmt.Errorf("buffer is too small to merge %d runs", len(s.runs))
	}

	// cursors is a heap: each one's next record is not after those of its children.
	cursors := make([]runCursor, len(s.runs))
	for i, run := range s.runs {
		cursors[i] = runCursor{window: memory[i*windowSize : (i+1)*windowSize], rest: run}
		if err := s.load(&cursors[i], raw); err != nil {
			return err
		}
	}
	for i := len(cursors)/2 - 1; i >= 0; i-- {
		siftDown(cursors, i)
	}

	for len(cursors) > 0 {
		first := &cursors[0]
		if err := visit(first.loaded[0]); err != nil {
			return err
		}
		first.loaded = first.loaded[1:]
		if len(first.loaded) == 0 {
			if first.rest.count > 0 {
				if err := s.load(first, raw); err != nil {
					return err
				}
			} else {
				cursors[0] = cursors[len(cursors)-1]
				cursors = cursors[:len(cursors)-1]
			}
		}
		siftDown(cursors, 0)
	}
	return nil
}

func (s *recordSorter) load(c *runCursor, raw []byte) error {
	count := min(len(c.window), c.rest.count)
	raw = raw[:count*spilledRecordSize]
	if n, err := s.file.ReadAt(raw, c.rest.offset); n < len(raw) {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return fmt.Errorf("read temporary file: %w", err)
	}
	c.loaded = c.window[:count]
	for i := range c.loaded {
		b := raw[i*spilledRecordSize:]
		c.loaded[i] = record{hash: binary.BigEndian.Uint64(b), tag: binary.BigEndian.Uint16(b[8:])}
	}
	c.rest.offset += int64(len(raw))
	c.rest.count -= count
	return nil
}

func siftDown(cursors []runCursor, i int) {
	for {
		child := 2*i + 1
		if child >= len(cursors) {
			return
		}
		if child+1 < len(cursors) && compareRecords(cursors[child+1].loaded[0], cursors[child].loaded[0]) < 0 {
			child++
		}
		if compareRecords(cursors[i].loaded[0], cursors[child].loaded[0]) <= 0 {
			return
		}
		cursors[i], cursors[child] = cursors[child], cursors[i]
		i = child
	}
}

// listedName is one name, as an exact match or with its subdomains, and the lists it is on.
type listedName struct {
	hash              uint64
	includeSubdomains bool
	lists             []uint16 // ascending, and valid only until the next name
}

// eachName calls visit with every name in order of hash, and an exact match before one with subdomains.
func (s *recordSorter) eachName(ctx context.Context, visit func(listedName) error) error {
	var current listedName
	visited := 0
	err := s.each(func(r record) error {
		list, includeSubdomains := r.tag&^subdomainsBit, r.tag&subdomainsBit != 0
		if n := len(current.lists); n > 0 {
			if r.hash == current.hash && includeSubdomains == current.includeSubdomains {
				if list != current.lists[n-1] {
					current.lists = append(current.lists, list)
				}
				return nil
			}
			if err := visit(current); err != nil {
				return err
			}
			if visited++; visited%4096 == 0 && ctx.Err() != nil {
				return context.Cause(ctx)
			}
		}
		current = listedName{r.hash, includeSubdomains, append(current.lists[:0], list)}
		return nil
	})
	if err != nil || len(current.lists) == 0 {
		return err
	}
	return visit(current)
}
