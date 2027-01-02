// Package logging takes care of where the log goes.
package logging

import (
	"io"
	"log/slog"
	"slices"
	"sync/atomic"
	"time"
)

const (
	// queuedEntries is how many entries may wait. A burst fits in it, such as every service reporting an outage.
	queuedEntries = 1024
	// closeTimeout is how long the entries that still wait may take to be written at the end.
	closeTimeout = time.Second
)

// QueuedWriter passes log entries on to another writer without making the caller wait for it. If that writer is
// blocked, such as a standard error that nobody reads, entries are dropped and counted, and DNS goes on. It is safe
// for concurrent use.
type QueuedWriter struct {
	output   io.Writer
	entries  chan []byte
	dropped  atomic.Uint64
	closing  chan struct{}
	finished chan struct{}
}

// NewQueuedWriter returns a writer that passes entries on to output, in order. Call [QueuedWriter.Close] at the end.
func NewQueuedWriter(output io.Writer) *QueuedWriter {
	q := &QueuedWriter{
		output:   output,
		entries:  make(chan []byte, queuedEntries),
		closing:  make(chan struct{}),
		finished: make(chan struct{}),
	}
	go q.writeEntries()
	return q
}

// Write takes one entry. It never fails: there is nobody to tell.
func (q *QueuedWriter) Write(entry []byte) (int, error) {
	select {
	case q.entries <- slices.Clone(entry): // The caller uses its buffer again.
	default:
		q.dropped.Add(1)
	}
	return len(entry), nil
}

// Close writes the entries that still wait, for at most [closeTimeout]. Call it once. What is written to q
// afterwards is lost.
func (q *QueuedWriter) Close() {
	close(q.closing)
	select {
	case <-q.finished:
	case <-time.After(closeTimeout):
	}
}

func (q *QueuedWriter) writeEntries() {
	defer close(q.finished)
	for {
		select {
		case entry := <-q.entries:
			q.writeEntry(entry)
		case <-q.closing:
			for {
				select {
				case entry := <-q.entries:
					q.writeEntry(entry)
				default:
					return
				}
			}
		}
	}
}

func (q *QueuedWriter) writeEntry(entry []byte) {
	_, _ = q.output.Write(entry) // If this fails, there is no other place to report it.
	if dropped := q.dropped.Swap(0); dropped > 0 {
		slog.New(slog.NewTextHandler(q.output, nil)).Warn("log entries dropped", "count", dropped)
	}
}
