package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestContainerMemoryLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		file, content string
		want          int64
		wantErr       bool
	}{
		"v2":              {file: "memory.max", content: "67108864\n", want: 64 << 20},
		"v2 no limit":     {file: "memory.max", content: "max\n"},
		"v1":              {file: "memory/memory.limit_in_bytes", content: "67108864\n", want: 64 << 20},
		"v1 no limit":     {file: "memory/memory.limit_in_bytes", content: "9223372036854771712\n"},
		"not a container": {file: "other", content: "1"},
		"unknown format":  {file: "memory.max", content: "lots", wantErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tc.file)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			dir := path[:len(path)-len(tc.file)]
			got, err := containerMemoryLimit(dir)
			if got != tc.want || (err != nil) != tc.wantErr {
				t.Errorf("got %d, %v; want %d, error %t", got, err, tc.want, tc.wantErr)
			}
		})
	}
}
