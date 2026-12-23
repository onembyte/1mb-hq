package local

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

func TestIndexConversationReturnsAnOwnedSnapshotWithSearchNames(t *testing.T) {
	x := NewIndex(searchHome(), textsHome, func() time.Time { return now })
	awaitIndex(t, x, "", 50)
	want := board.SearchConversation{
		ID: "s-notes", Folder: "-w-tools-notes", Title: "Lunar Map", Project: "notes",
		CWD:   "/w/tools/notes",
		First: "2026-12-05T11:00:00", Last: "2026-12-05T11:00:01",
		Messages: []board.SearchMessage{
			{Role: "prompt", At: "2026-12-05T11:00:00", Text: "Alpha café under the moon\nsecond line"},
			{Role: "reply", At: "2026-12-05T11:00:01", Text: "BETA joins alpha\t\n  neatly."},
		},
	}
	got, ok := x.Conversation(want.Folder, want.ID)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatal("conversation does not contain the indexed prompts, replies and metadata")
	}
	got.Title, got.Project = "changed", "changed"
	got.Messages[0] = board.SearchMessage{Role: "reply", Text: "changed"}
	got.Messages = append(got.Messages, board.SearchMessage{Text: "extra"})
	again, ok := x.Conversation(want.Folder, want.ID)
	if !ok || !reflect.DeepEqual(again, want) {
		t.Fatal("caller changed the index's conversation")
	}
	for _, h := range x.Search("alpha", 50).Hits {
		c, ok := x.Conversation(h.Folder, h.ID)
		if !ok || c.Title != h.Title || c.Project != h.Project || c.Last != h.Last {
			t.Fatal("conversation names differ from Search, including fallback title and project")
		}
	}
	for _, key := range [][2]string{{"-w-tools-notes", "missing"}, {"wrong-folder", "s-notes"}} {
		c, ok := x.Conversation(key[0], key[1])
		if ok || !reflect.DeepEqual(c, board.SearchConversation{}) {
			t.Fatal("missing conversation returned content")
		}
	}
}

func TestIndexHitIdentifiesTheSnippetMessage(t *testing.T) {
	x := NewIndex(searchHome(), textsHome, func() time.Time { return now })
	awaitIndex(t, x, "", 50)
	for _, tc := range []struct {
		query string
		want  int
	}{{"alpha", 1}, {"moon", 0}, {"Lunar", -1}} {
		r := x.Search(tc.query, 1)
		if len(r.Hits) != 1 || r.Hits[0].Message != tc.want {
			t.Errorf("query %q did not identify message %d", tc.query, tc.want)
		}
	}
}

func TestIndexConversationNeverStartsOrWaitsForARead(t *testing.T) {
	d := newIndexDisk(textHome())
	d.block = notesText
	x := NewIndex(d, textsHome, func() time.Time { return now })
	if _, ok := x.Conversation("-w-tools-cli", "s-cli"); ok || readsStarted(x) != 0 {
		t.Fatal("lookup before Search started a read or returned text")
	}
	x.Search("", 50)
	select {
	case <-d.reached:
	case <-time.After(3 * time.Second):
		t.Fatal("reader did not reach the paused transcript")
	}
	t.Cleanup(func() { close(d.gate); x.wait() })
	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, ok := x.Conversation("-w-tools-notes", "s-notes"); ok {
			t.Error("unread conversation was returned")
		}
		if c, ok := x.Conversation("-w-tools-cli", "s-cli"); !ok || c.Title != "CLI flags" {
			t.Error("already published conversation was not returned")
		}
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("lookup waited for the paused read")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.order) != 2 || readsStarted(x) != 1 {
		t.Fatal("lookup performed I/O")
	}
}

func TestIndexConversationDropsDeletedSessionsAfterRefresh(t *testing.T) {
	home := textHome()
	var clock atomic.Int64
	x := NewIndex(home, textsHome, func() time.Time { return now.Add(time.Duration(clock.Load())) })
	awaitIndex(t, x, "", 50)
	delete(home, notesText)
	clock.Store(int64(30 * time.Second))
	x.Search("", 50)
	x.wait()
	if c, ok := x.Conversation("-w-tools-notes", "s-notes"); ok || !reflect.DeepEqual(c, board.SearchConversation{}) {
		t.Fatal("deleted conversation remains in the index")
	}
}

func TestIndexConcurrentConversationLookupDuringRead(t *testing.T) {
	d := newIndexDisk(searchHome())
	d.block = cliText
	x := NewIndex(d, textsHome, func() time.Time { return now })
	x.Search("", 50)
	select {
	case <-d.reached:
	case <-time.After(3 * time.Second):
		t.Fatal("reader did not start")
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			for range 100 {
				c, ok := x.Conversation("-w-tools-notes", "s-notes")
				if !ok || len(c.Messages) != 2 {
					t.Error("published conversation missing during read")
					return
				}
				c.Messages[0].Text = "caller owns this slice"
				x.Conversation("-w-tools-cli", "s-cli")
				x.Search("alpha", 50)
			}
		})
	}
	close(d.gate)
	wg.Wait()
	x.wait()
	if c, _ := x.Conversation("-w-tools-notes", "s-notes"); c.Messages[0].Text != "Alpha café under the moon\nsecond line" {
		t.Fatal("concurrent caller changed indexed text")
	}
}
