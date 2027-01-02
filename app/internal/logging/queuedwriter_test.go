package logging

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// blockedWriter does not return from Write until it is released.
type blockedWriter struct {
	bytes.Buffer
	release chan struct{}
}

func (w *blockedWriter) Write(p []byte) (int, error) {
	<-w.release
	return w.Buffer.Write(p)
}

func TestQueuedWriterKeepsOrderAndWritesAllAtTheEnd(t *testing.T) {
	var output, want bytes.Buffer
	q := NewQueuedWriter(&output)
	buffer := make([]byte, 0, 32) // Used again for each entry, as slog does.
	for i := range queuedEntries / 2 {
		buffer = fmt.Appendf(buffer[:0], "entry %d\n", i)
		want.Write(buffer)
		if n, err := q.Write(buffer); n != len(buffer) || err != nil {
			t.Fatalf("Write returned %d, %v", n, err)
		}
	}
	q.Close()
	if output.String() != want.String() {
		t.Errorf("got %q, want %q", output.String(), want.String())
	}
}

func TestQueuedWriterDropsInsteadOfWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		output := &blockedWriter{release: make(chan struct{})}
		q := NewQueuedWriter(output)
		q.Write([]byte("entry\n"))
		synctest.Wait() // The first entry is taken from the queue, and blocks.
		for range queuedEntries + 37 {
			q.Write([]byte("entry\n"))
		}
		close(output.release)
		q.Close()

		if got := strings.Count(output.String(), "entry\n"); got != queuedEntries+1 {
			t.Errorf("%d entries, want %d", got, queuedEntries+1)
		}
		if got := output.String(); strings.Count(got, "log entries dropped") != 1 || !strings.Contains(got, "count=37") {
			t.Error("the log does not say once that 37 entries were dropped")
		}
	})
}

func TestQueuedWriterDoesNotWaitForeverAtTheEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		output := &blockedWriter{release: make(chan struct{})}
		q := NewQueuedWriter(output)
		q.Write([]byte("entry\n"))
		start := time.Now()
		q.Close()
		if waited := time.Since(start); waited != closeTimeout {
			t.Errorf("waited %s, want %s", waited, closeTimeout)
		}
		close(output.release)
	})
}
