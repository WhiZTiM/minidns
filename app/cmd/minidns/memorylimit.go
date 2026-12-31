package main

import (
	"errors"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
)

// limitMemory sets Go's soft memory limit to 80% of the container's limit, because Go does not read that
// itself. The rest is for memory that Go does not manage. It does nothing outside a container with a limit,
// or if GOMEMLIMIT is set, which Go applies on its own.
func limitMemory(logger *slog.Logger) {
	if os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	limit, err := containerMemoryLimit("/sys/fs/cgroup")
	if err != nil {
		logger.Warn("container memory limit not read, so there is no memory limit", "error", err)
		return
	}
	if limit == 0 {
		return
	}
	soft := limit / 10 * 8
	debug.SetMemoryLimit(soft)
	logger.Info("memory limit set", "bytes", soft, "container_bytes", limit)
}

// containerMemoryLimit returns the memory limit in bytes from the cgroup files in dir, or 0 if there is none.
func containerMemoryLimit(dir string) (int64, error) {
	content, err := os.ReadFile(filepath.Join(dir, "memory.max"))
	if errors.Is(err, fs.ErrNotExist) { // cgroup v1, which some older systems use.
		content, err = os.ReadFile(filepath.Join(dir, "memory", "memory.limit_in_bytes"))
	}
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	text := strings.TrimSpace(string(content))
	if text == "max" {
		return 0, nil
	}
	limit, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, err
	}
	if limit > math.MaxInt64/2 { // How cgroup v1 says that there is no limit.
		return 0, nil
	}
	return limit, nil
}
