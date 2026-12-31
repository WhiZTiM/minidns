package blocklist

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/WhiZTiM/minidns/app/pkg/hashing"
)

const (
	defaultCompileBufferSize = 1 << 20
	minCompileBufferSize     = 1 << 20
	defaultMaxNames          = 20_000_000
)

// ListSource is one list to compile.
type ListSource struct {
	Subscription SubscriptionID
	// Open returns the list, plain or compressed with gzip. Only one list is open at a time, and it is
	// read once, from start to end.
	Open func() (io.ReadCloser, error)
}

// CompileOptions trades memory for disk writes. The compiled names are the same whatever they are. The
// zero value uses the defaults.
type CompileOptions struct {
	// BufferSize is the memory for sorting names, in bytes. The default is also the least: 1 MiB. More
	// makes compiling a little faster. Each different name on a list takes 16 bytes. If all fit, only the
	// compiled file is written to disk. Otherwise a temporary file takes 10 more bytes for each. The rest of the compiler needs up to
	// about 10 MiB for two million names, mostly for the filter.
	BufferSize int
	// TempDir is where the temporary file goes: the directory of the compiled file by default.
	TempDir string
	// MaxNames is how many names to accept, counting each list and its duplicates: 20 million by default.
	MaxNames int
	// MaxListSize is the largest list to accept, in bytes after decompression: 128 MiB by default.
	MaxListSize int64
}

// CompileResult describes a compiled file.
type CompileResult struct {
	Names     int // different names, over all lists
	Entries   int
	Sets      int   // different combinations of lists
	FileSize  int64 // bytes
	SpillSize int64 // bytes written to the temporary file, 0 if everything fitted in memory
	Lists     []ListStats
}

// CompileBlocklist compiles lists of names to block into the file at path. The file is replaced only
// once the new one is complete. If compiling fails, a file already at path is unchanged.
func CompileBlocklist(ctx context.Context, path string, lists []ListSource, options CompileOptions) (CompileResult, error) {
	return compile(ctx, path, dbKindBlocklist, newHashSeed(), lists, options)
}

// CompileAllowlist is CompileBlocklist for lists of names to allow.
func CompileAllowlist(ctx context.Context, path string, lists []ListSource, options CompileOptions) (CompileResult, error) {
	return compile(ctx, path, dbKindAllowlist, newHashSeed(), lists, options)
}

func newHashSeed() (seed [16]byte) {
	rand.Read(seed[:]) // Never fails: it ends the program instead.
	return seed
}

func compile(ctx context.Context, path string, kind dbKind, seed [16]byte, lists []ListSource, options CompileOptions) (CompileResult, error) {
	if options.BufferSize == 0 {
		options.BufferSize = defaultCompileBufferSize
	}
	if options.TempDir == "" {
		options.TempDir = filepath.Dir(path)
	}
	if options.MaxNames == 0 {
		options.MaxNames = defaultMaxNames
	}
	if options.MaxListSize == 0 {
		options.MaxListSize = maxListSize
	}
	if len(lists) > bdbMaxSets {
		return CompileResult{}, fmt.Errorf("compile lists: %d lists, more than the limit of %d", len(lists), bdbMaxSets)
	}

	sorter := newRecordSorter(max(options.BufferSize, minCompileBufferSize)/recordSize, options.TempDir)
	defer sorter.close()
	c := listCompiler{kind: kind, seed: seed, options: options, sorter: sorter}
	result := CompileResult{Lists: make([]ListStats, len(lists))}
	subscriptions := make([]SubscriptionID, len(lists))
	for i, list := range lists {
		subscriptions[i] = list.Subscription
		result.Lists[i].Subscription = list.Subscription
		if err := c.readList(ctx, uint16(i), list, &result.Lists[i]); err != nil {
			return CompileResult{}, fmt.Errorf("compile list of subscription %s: %w", list.Subscription, err)
		}
	}
	if err := sorter.finish(); err != nil {
		return CompileResult{}, fmt.Errorf("compile lists: %w", err)
	}

	writer := bdbWriter{
		seed:          seed,
		kind:          kind,
		subscriptions: subscriptions,
		sorter:        sorter,
		sets:          newUniqueSets(len(lists), maxSetTableBytes),
	}
	if err := replaceFile(path, func(file *os.File) error { return writer.write(ctx, file) }); err != nil {
		return CompileResult{}, fmt.Errorf("compile lists: %w", err)
	}

	for i := range result.Lists {
		result.Lists[i].Duplicates = result.Lists[i].Names - writer.namesPerList[i]
	}
	result.Names = writer.hashCount
	result.Entries = writer.entryCount
	result.Sets = writer.sets.count()
	result.FileSize = writer.fileSize
	result.SpillSize = sorter.spilled
	return result, nil
}

type listCompiler struct {
	kind    dbKind
	seed    [16]byte
	options CompileOptions
	sorter  *recordSorter
	names   int
}

func (c *listCompiler) readList(ctx context.Context, number uint16, list ListSource, stats *ListStats) error {
	source, err := list.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	content, err := decompressIfGzip(source)
	if err != nil {
		return describeReadError(err)
	}
	limited := &io.LimitedReader{R: content, N: c.options.MaxListSize + 1}

	parser := listParser{kind: c.kind, stats: stats, add: func(name []byte, includeSubdomains bool) error {
		if c.names++; c.names > c.options.MaxNames {
			return fmt.Errorf("lists have more than %d names", c.options.MaxNames)
		}
		r := record{hash: hashing.SipHash24(c.seed, string(name)), tag: number}
		if includeSubdomains {
			r.tag |= subdomainsBit
		}
		return c.sorter.add(r)
	}}
	if err := parser.parse(ctx, limited); err != nil {
		return err
	}
	if limited.N == 0 {
		return fmt.Errorf("list is larger than %d bytes", c.options.MaxListSize)
	}
	return nil
}

// replaceFile writes a temporary file in the directory of path, and moves it to path once it is complete
// and on disk.
func replaceFile(path string, write func(*os.File) error) (err error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".blocklist-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(file.Name()))
		}
	}()
	defer file.Close() // Fails harmlessly if it is closed already.

	if err := write(file); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
