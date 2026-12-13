package local

import (
	"context"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

type result struct {
	f   board.Feed
	err error
}

// gated holds every transcript read until open is closed: a first read of many transcripts, made slow.
type gated struct {
	fsys fstest.MapFS
	open chan struct{}
}

func (g gated) Open(name string) (fs.File, error) {
	if strings.HasPrefix(name, "h/.claude/projects/") {
		<-g.open
	}
	return g.fsys.Open(name)
}

func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s waited", what)
	}
}

func TestQuickShowsTheProjectsWhileTheTranscriptsAreRead(t *testing.T) {
	disk := gated{fsys: sourceDisk(), open: make(chan struct{})}
	s := source(disk.fsys)
	s.FS = disk
	q := NewQuick(s)
	ctx := context.Background()

	var first, again result
	within(t, "the first read", func() { first.f, first.err = q.Read(ctx) })
	if first.err != nil || len(first.f.ProjectsView.Rows) != 4 || len(first.f.YourCall) == 0 ||
		len(first.f.Agents.LiveAgents) != 0 || first.f.Pending != "reading sessions and usage" {
		t.Fatalf("first read %+v, %v", first.f, first.err)
	}
	within(t, "a read during the first transcripts", func() { again.f, again.err = q.Read(ctx) })
	if again.f.Pending == "" || len(again.f.Agents.LiveAgents) != 0 {
		t.Fatalf("second read %+v", again.f)
	}
	select {
	case e := <-q.Events():
		t.Fatalf("changed before the transcripts were read: %+v", e)
	default:
	}

	close(disk.open)
	within(t, "the changed event", func() {
		if e := <-q.Events(); e.Name != "changed" {
			t.Errorf("event %+v", e)
		}
	})
	var full result
	within(t, "a full read", func() { full.f, full.err = q.Read(ctx) })
	if full.err != nil || full.f.Pending != "" || len(full.f.Agents.LiveAgents) != 3 || len(full.f.Agents.Runs) == 0 ||
		len(full.f.Budget.Daily) == 0 || len(full.f.ProjectsView.Rows) != 4 {
		t.Fatalf("full read %+v, %v", full.f, full.err)
	}
}
