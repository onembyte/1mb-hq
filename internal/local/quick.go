package local

import (
	"context"
	"sync"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

// Quick gives the board its first frame without waiting for the transcripts: until they have been read once,
// in the background, a read returns the projects alone with Pending set. When they are in, Events says "changed", as
// the server's stream does, and every read after is the Source's full read. The first read of a week of transcripts took 18s
// on a busy computer; a later one takes a second, as the Tail reads only what was appended.
type Quick struct {
	source  Source
	once    sync.Once
	mu      sync.Mutex
	ready   bool
	changed chan board.StreamEvent
}

func NewQuick(s Source) *Quick { return &Quick{source: s, changed: make(chan board.StreamEvent, 1)} }

// Events carries one "changed" when the first transcripts are read; it never closes.
func (q *Quick) Events() <-chan board.StreamEvent { return q.changed }

func (q *Quick) Read(ctx context.Context) (board.Feed, error) {
	q.mu.Lock()
	ready := q.ready
	q.mu.Unlock()
	if ready {
		return q.source.Read(ctx)
	}
	q.once.Do(func() { go q.warm() })
	if err := ctx.Err(); err != nil {
		return board.Feed{}, err
	}
	feed := Read(q.source.FS, q.source.Roots, q.source.Git, q.source.Now())
	feed.Pending = "reading sessions and usage"
	return feed, nil
}

// warm reads the transcripts once, filling the Tail; reads leave the Tail alone until ready is set.
func (q *Quick) warm() {
	agents := q.source.Agents
	agents.Place = placeIn(find(q.source.FS, q.source.Roots))
	agents.Read(q.source.FS, q.source.Now())
	q.mu.Lock()
	q.ready = true
	q.mu.Unlock()
	q.changed <- board.StreamEvent{Name: "changed", Data: time.Now().UTC().Format(time.RFC3339Nano)}
}
