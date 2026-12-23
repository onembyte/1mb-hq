package local

import (
	"context"
	"encoding/json"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
	"unicode/utf8"

	"github.com/onembyte/1mb-hq/internal/board"
)

// indexDisk can pause one transcript while allowing directory discovery and searches to proceed.
type indexDisk struct {
	fs.FS
	mu            sync.Mutex
	opens         map[string]int
	bytes         map[string]int
	order         []string
	block         string
	gate, reached chan struct{}
	once          sync.Once
}

func newIndexDisk(home fstest.MapFS) *indexDisk {
	return &indexDisk{FS: home, opens: map[string]int{}, bytes: map[string]int{}, gate: make(chan struct{}), reached: make(chan struct{})}
}
func (d *indexDisk) Stat(name string) (fs.FileInfo, error)      { return fs.Stat(d.FS, name) }
func (d *indexDisk) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(d.FS, name) }
func (d *indexDisk) Open(name string) (fs.File, error) {
	d.mu.Lock()
	d.opens[name]++
	d.order = append(d.order, name)
	d.mu.Unlock()
	if name == d.block {
		d.once.Do(func() { close(d.reached) })
		<-d.gate
	}
	f, err := d.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return &indexFile{File: f, disk: d, name: name}, nil
}

type indexFile struct {
	fs.File
	disk *indexDisk
	name string
}

func (f *indexFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	f.disk.mu.Lock()
	f.disk.bytes[f.name] += n
	f.disk.mu.Unlock()
	return n, err
}
func (f *indexFile) Seek(offset int64, whence int) (int64, error) {
	return f.File.(interface {
		Seek(int64, int) (int64, error)
	}).Seek(offset, whence)
}

func awaitIndex(t *testing.T, x *Index, query string, limit int) board.SearchResult {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		got := x.Search(query, limit)
		if !got.Reading {
			return got
		}
		select {
		case <-deadline:
			t.Fatal("index did not finish reading")
		case <-time.After(time.Millisecond):
		}
	}
}

func TestIndexStartsLazilyOnceAndPublishesEachNewestFile(t *testing.T) {
	d := newIndexDisk(textHome())
	d.block = notesText // cli's modified time is newer, though notes has the newest message
	x := NewIndex(d, textsHome, func() time.Time { return now })
	if len(d.opens) != 0 {
		t.Fatal("constructor read files")
	}
	first := x.Search("PROMPT", 50)
	if !first.Reading || first.Read != 0 || first.Total != 0 || len(first.Hits) != 0 {
		t.Fatalf("first result: %+v", first)
	}
	t.Cleanup(func() { close(d.gate); awaitIndex(t, x, "", 50) })
	select {
	case <-d.reached:
	case <-time.After(3 * time.Second):
		t.Fatal("read did not reach blocked file")
	}
	for range 20 {
		part := x.Search("PROMPT", 50)
		if !part.Reading || part.Read != 1 || part.Total != 2 || part.Matches != 1 || len(part.Hits) != 1 || part.Hits[0].ID != "s-cli" {
			t.Fatalf("part-way result: %+v", part)
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.order) != 2 || d.order[0] != cliText || d.order[1] != notesText || d.opens[cliText] != 1 || d.opens[notesText] != 1 {
		t.Fatalf("read order or duplicate reader: %v", d.order)
	}
}

func searchHome() fstest.MapFS {
	home := textHome()
	home[notesText] = dated(`{"type":"custom-title","customTitle":"Lunar Map"}
{"type":"user","timestamp":"2026-12-05T11:00:00Z","cwd":"/w/tools/notes","message":{"content":"Alpha café under the moon\nsecond line"}}
{"type":"assistant","timestamp":"2026-12-05T11:00:01Z","message":{"content":[{"type":"text","text":"BETA joins alpha\t\n  neatly."}]}}
`, now)
	home[cliText] = dated(`{"type":"user","timestamp":"2026-11-01T09:00:00Z","message":{"content":"Alpha BETA\nDo not use this as the title."}}
`, now.Add(-time.Hour))
	return home
}

func TestIndexMatchesWordsAcrossMessagesAndTitleUsingASCIIOnly(t *testing.T) {
	x := NewIndex(searchHome(), textsHome, func() time.Time { return now })
	awaitIndex(t, x, "", 50)
	for _, tc := range []struct {
		query   string
		matches int
	}{
		{"bETA alpha", 2}, {"  alpha   BETA  ", 2}, {"MAP beta café", 1}, {"café", 1}, {"CAFé", 1},
		{"CAFÉ", 0}, {"alpha missing", 0}, {"", 0}, {"   ", 0}, {"HIDDEN-SUBAGENT", 0},
	} {
		if got := x.Search(tc.query, 50); got.Matches != tc.matches {
			t.Errorf("query %q: %d matches, want %d", tc.query, got.Matches, tc.matches)
		}
	}
	got := x.Search("alpha beta", 1)
	if got.Matches != 2 || got.Read != 2 || got.Total != 2 || got.Reading || len(got.Hits) != 1 {
		t.Fatalf("counts: %+v", got)
	}
	hit := got.Hits[0]
	if hit.ID != "s-notes" || hit.Folder != "-w-tools-notes" || hit.Title != "Lunar Map" || hit.Project != "notes" || hit.Last != "2026-12-05T11:00:01" || hit.Role != "reply" || hit.Snippet != "BETA joins alpha neatly." {
		t.Fatalf("hit: %+v", hit)
	}
	got = x.Search("alpha", 50)
	if len(got.Hits) != 2 || got.Hits[1].Title != "Alpha BETA" || got.Hits[1].Project != "-w-tools-cli" {
		t.Fatalf("fallback title/project: %+v", got.Hits)
	}
	if got := x.Search("Lunar", 50); got.Matches != 1 || got.Hits[0].Title != "Lunar Map" {
		t.Fatal("title-only match missing")
	}
	if got := x.Search("Lunar", 50).Hits[0]; got.Role != "reply" || got.Snippet != "BETA joins alpha neatly." {
		t.Fatal("title-only match did not show the newest message as context")
	}
	if got := x.Search("alpha", 0); got.Matches != 2 || len(got.Hits) != 0 {
		t.Fatalf("zero limit: %+v", got)
	}
	if got := x.Search("alpha", -1); got.Matches != 2 || len(got.Hits) != 0 {
		t.Fatal("negative limit")
	}
}

func TestIndexSnippetsKeepCharactersAndMarkOnlyCutEnds(t *testing.T) {
	for _, tc := range []struct {
		text        string
		left, right bool
	}{
		{"needle\t\n  right", false, false},
		{strings.Repeat("α", 100) + " needle " + strings.Repeat("β", 160), true, true},
		{"needle " + strings.Repeat("β", 160), false, true},
		{strings.Repeat("α", 160) + " needle", true, false},
	} {
		raw, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]string{"content": tc.text}})
		home := fstest.MapFS{notesText: file(string(raw) + "\n")}
		x := NewIndex(home, textsHome, func() time.Time { return now })
		got := awaitIndex(t, x, "needle", 1)
		if len(got.Hits) != 1 {
			t.Fatal("snippet match missing")
		}
		s := got.Hits[0].Snippet
		if !utf8.ValidString(s) || !strings.Contains(s, "needle") || strings.HasPrefix(s, "…") != tc.left || strings.HasSuffix(s, "…") != tc.right || strings.ContainsAny(s, "\t\n") || strings.Contains(s, "  ") || utf8.RuneCountInString(s) > 125 {
			t.Fatalf("bad snippet: %q", s)
		}
		if !tc.left && !tc.right && s != "needle right" {
			t.Fatalf("whitespace: %q", s)
		}
	}
}

func TestIndexRefreshWaitsThirtySecondsThenTailsOnlyChangesAndDropsDeleted(t *testing.T) {
	home := textHome()
	d := newIndexDisk(home)
	var clock atomic.Int64
	x := NewIndex(d, textsHome, func() time.Time { return now.Add(time.Duration(clock.Load())) })
	awaitIndex(t, x, "PROMPT", 50)
	clock.Store(int64(29 * time.Second))
	x.Search("PROMPT", 50)
	x.wait()
	if readsStarted(x) != 1 {
		t.Fatal("refreshed too soon")
	}
	clock.Store(int64(30 * time.Second))
	if got := x.Search("PROMPT", 50); got.Reading || got.Read != 2 || got.Total != 2 {
		t.Fatalf("a refresh showed as the first read: %+v", got)
	}
	x.wait()
	if readsStarted(x) != 2 {
		t.Fatal("did not refresh at 30 seconds")
	}
	if d.opens[notesText] != 1 || d.opens[cliText] != 1 {
		t.Fatal("unchanged files reopened")
	}
	added := `{"type":"user","timestamp":"2026-12-07T11:00:00Z","message":{"content":"newly appended"}}` + "\n"
	before := d.bytes[notesText]
	home[notesText].Data = append(home[notesText].Data, added...)
	home[notesText].ModTime = now.Add(time.Minute)
	delete(home, cliText)
	clock.Store(int64(60 * time.Second))
	x.Search("appended", 50)
	x.wait()
	got := x.Search("appended", 50)
	if got.Read != 1 || got.Total != 1 || got.Matches != 1 || d.opens[notesText] != 2 || d.bytes[notesText]-before != len(added) || d.opens[cliText] != 1 {
		t.Fatalf("refresh: %+v", got)
	}
	if x.Search("CLI", 50).Matches != 0 {
		t.Fatal("deleted session retained")
	}
}

func TestIndexConcurrentSearchDuringRead(t *testing.T) {
	d := newIndexDisk(textHome())
	d.block = notesText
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
				x.Search("PROMPT", 50)
				x.Search("reply", 1)
			}
		})
	}
	close(d.gate)
	wg.Wait()
	awaitIndex(t, x, "", 50)
}

func TestIndexRefreshFindsSameSizeReplacement(t *testing.T) {
	home := textHome()
	var clock atomic.Int64
	x := NewIndex(home, textsHome, func() time.Time { return now.Add(time.Duration(clock.Load())) })
	awaitIndex(t, x, "PROMPT-NOTES", 50)
	home[notesText].Data = []byte(strings.ReplaceAll(string(home[notesText].Data), "PROMPT-NOTES", "PROMPT-OTHER"))
	home[notesText].ModTime = now.Add(time.Minute)
	clock.Store(int64(30 * time.Second))
	x.Search("PROMPT-OTHER", 50)
	x.wait()
	if got := x.Search("PROMPT-OTHER", 50); got.Matches != 1 {
		t.Fatal("same-size replacement was not folded again")
	}
	if x.Search("PROMPT-NOTES", 50).Matches != 0 {
		t.Fatal("replaced prompt retained")
	}
}

func TestIndexTextNeverReachesTheLocalFeed(t *testing.T) {
	home := textHome()
	home[notesText].ModTime = now // the feed must read this transcript too, rather than discard it as old
	home[notesText].Data = []byte(strings.ReplaceAll(strings.ReplaceAll(string(home[notesText].Data), "PROMPT-NOTES", "PROMPT-SECRET"), "REPLY-NOTES", "REPLY-SECRET"))
	x := NewIndex(home, textsHome, func() time.Time { return now })
	if got := awaitIndex(t, x, "SECRET", 50); got.Matches != 1 {
		t.Fatal("fixture was not indexed")
	}
	feed, err := source(home).Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(feed)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"s-notes"`) {
		t.Fatal("privacy fixture transcript was absent from the feed")
	}
	for _, secret := range []string{"PROMPT-SECRET", "REPLY-SECRET"} {
		if strings.Contains(string(raw), secret) {
			t.Fatal("transcript text escaped into feed")
		}
	}
}

func readsStarted(x *Index) int {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.reads
}

func TestIndexRefreshIsQuietWhileItReads(t *testing.T) {
	home := textHome()
	d := newIndexDisk(home)
	var clock atomic.Int64
	x := NewIndex(d, textsHome, func() time.Time { return now.Add(time.Duration(clock.Load())) })
	awaitIndex(t, x, "PROMPT", 50)
	d.mu.Lock()
	d.block, d.gate, d.reached, d.once = notesText, make(chan struct{}), make(chan struct{}), sync.Once{}
	d.mu.Unlock()
	home[notesText].Data = append(home[notesText].Data, `{"type":"user","timestamp":"2026-12-07T11:00:00Z","message":{"content":"PROMPT-LATER"}}`+"\n"...)
	home[notesText].ModTime = now.Add(time.Minute)
	clock.Store(int64(30 * time.Second))
	x.Search("PROMPT", 50)
	<-d.reached
	if got := x.Search("PROMPT", 50); got.Reading || got.Read != 2 || got.Total != 2 || got.Matches != 2 {
		t.Fatalf("while a refresh reads, the result must stay as it was: %+v", got)
	}
	close(d.gate)
	x.wait()
	if got := x.Search("PROMPT-LATER", 50); got.Matches != 1 {
		t.Fatalf("the refresh did not bring the new prompt: %+v", got)
	}
}
