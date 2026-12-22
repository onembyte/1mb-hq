package local

import (
	"io"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/onembyte/1mb-hq/internal/claudecode"
)

const (
	textsHome = "h/.claude"
	notesText = textsHome + "/projects/-w-tools-notes/s-notes.jsonl"
	cliText   = textsHome + "/projects/-w-tools-cli/s-cli.jsonl"
	subText   = textsHome + "/projects/-w-tools-notes/s-notes/subagents/agent-a1.jsonl"
)

func textHome() fstest.MapFS {
	return fstest.MapFS{
		notesText: dated(`{"type":"ai-title","aiTitle":"Notes parser"}
{"type":"user","timestamp":"2026-12-05T11:00:00Z","cwd":"/w/tools/notes","message":{"content":"PROMPT-NOTES"}}
{"type":"assistant","timestamp":"2026-12-05T11:00:01Z","message":{"content":[{"type":"text","text":"REPLY-NOTES"}]}}
`, now.Add(-30*24*time.Hour)),
		cliText: dated(`{"type":"custom-title","customTitle":"CLI flags"}
{"type":"user","timestamp":"2026-11-01T09:00:00Z","cwd":"/w/tools/cli","message":{"content":"PROMPT-CLI"}}
`, now),
		subText: dated(`{"type":"user","timestamp":"2026-12-06T12:00:00Z","message":{"content":"HIDDEN-SUBAGENT"}}
`, now),
		textsHome + "/sessions/s-live.json": file(`{"message":{"content":"HIDDEN-LIVE-RECORD"}}`),
	}
}

type textReads struct {
	fs.FS
	opens map[string]int
	bytes map[string]int
}

func observeTexts(fsys fs.FS) *textReads {
	return &textReads{FS: fsys, opens: map[string]int{}, bytes: map[string]int{}}
}

func (r *textReads) Stat(name string) (fs.FileInfo, error) { return fs.Stat(r.FS, name) }

func (r *textReads) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(r.FS, name) }

func (r *textReads) Open(name string) (fs.File, error) {
	r.opens[name]++
	f, err := r.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return textReadFile{File: f, reads: r, name: name}, nil
}

type textReadFile struct {
	fs.File
	reads *textReads
	name  string
}

func (f textReadFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	f.reads.bytes[f.name] += n
	return n, err
}

func (f textReadFile) Seek(offset int64, whence int) (int64, error) {
	return f.File.(io.Seeker).Seek(offset, whence)
}

func TestTextsReadsSessionsOnlyNewestFirst(t *testing.T) {
	fsys := observeTexts(textHome())
	got := NewTexts().Read(fsys, textsHome)
	want := []Conversation{
		{ID: "s-notes", Folder: "-w-tools-notes", Conversation: claudecode.Conversation{
			Title: "Notes parser", CWD: "/w/tools/notes", First: "2026-12-05T11:00:00", Last: "2026-12-05T11:00:01",
			Messages: []claudecode.Message{
				{Role: "prompt", At: "2026-12-05T11:00:00", Text: "PROMPT-NOTES"},
				{Role: "reply", At: "2026-12-05T11:00:01", Text: "REPLY-NOTES"},
			},
		}},
		{ID: "s-cli", Folder: "-w-tools-cli", Conversation: claudecode.Conversation{
			Title: "CLI flags", CWD: "/w/tools/cli", First: "2026-11-01T09:00:00", Last: "2026-11-01T09:00:00",
			Messages: []claudecode.Message{{Role: "prompt", At: "2026-11-01T09:00:00", Text: "PROMPT-CLI"}},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
	if fsys.opens[subText] != 0 || fsys.opens[textsHome+"/sessions/s-live.json"] != 0 {
		t.Errorf("read outside the session transcripts: %v", fsys.opens)
	}
}

func TestTextsReadsAgainOnlyWhenSizeOrModifiedTimeChanged(t *testing.T) {
	home := textHome()
	fsys := observeTexts(home)
	texts := NewTexts()
	first := texts.Read(fsys, textsHome)
	if fsys.opens[notesText] != 1 || fsys.opens[cliText] != 1 {
		t.Fatalf("initial opens: %v", fsys.opens)
	}
	if got := texts.Read(fsys, textsHome); !reflect.DeepEqual(got, first) {
		t.Fatal("an unchanged read returned different conversations")
	}
	if fsys.opens[notesText] != 1 || fsys.opens[cliText] != 1 {
		t.Fatalf("unchanged transcripts reopened: %v", fsys.opens)
	}
	home[cliText].ModTime = now.Add(time.Minute)
	texts.Read(fsys, textsHome)
	if fsys.opens[cliText] != 2 || fsys.opens[notesText] != 1 {
		t.Fatalf("a modified-time-only change: %v", fsys.opens)
	}
	before := fsys.bytes[notesText]
	added := `{"type":"user","timestamp":"2026-12-06T11:00:00Z","message":{"content":"PROMPT-APPENDED"}}` + "\n"
	home[notesText].Data = append(home[notesText].Data, added...)
	got := texts.Read(fsys, textsHome)
	if fsys.opens[notesText] != 2 || fsys.opens[cliText] != 2 || fsys.bytes[notesText]-before != len(added) {
		t.Errorf("a size-only change: opens %v, appended bytes read %d, want %d", fsys.opens, fsys.bytes[notesText]-before, len(added))
	}
	if len(got) != 2 || len(got[0].Messages) != 3 || got[0].Messages[2].Text != "PROMPT-APPENDED" {
		t.Fatalf("append missing: %+v", got)
	}
}

func TestTextsFoldsAppendsAndRestartsShorterOrOlderFiles(t *testing.T) {
	for _, change := range []string{"append", "shorter", "older", "shorter unfinished tail"} {
		t.Run(change, func(t *testing.T) {
			home := textHome()
			if change == "shorter unfinished tail" {
				home[notesText].Data = append(home[notesText].Data, strings.Repeat(" ", 100)...)
			}
			fsys := observeTexts(home)
			texts := NewTexts()
			texts.Read(fsys, textsHome)
			oldFold := texts.tail.files[notesText].fold
			before := fsys.bytes[notesText]
			var added string
			switch change {
			case "append":
				added = `{"type":"assistant","timestamp":"2026-12-05T11:00:02Z","message":{"content":[{"type":"text","text":"REPLY-APPENDED"}]}}` + "\n"
				home[notesText].Data = append(home[notesText].Data, added...)
			case "shorter":
				home[notesText].Data = []byte(`{"type":"user","timestamp":"2026-12-06T12:00:00Z","message":{"content":"PROMPT-REPLACED"}}` + "\n")
			case "older":
				home[notesText].Data = []byte(strings.ReplaceAll(string(home[notesText].Data), "PROMPT-NOTES", "PROMPT-OTHER"))
			case "shorter unfinished tail":
				home[notesText].Data = []byte(strings.ReplaceAll(strings.TrimRight(string(home[notesText].Data), " "), "PROMPT-NOTES", "PROMPT-OTHER") + " ")
			}
			if change == "older" {
				home[notesText].ModTime = home[notesText].ModTime.Add(-time.Hour)
			} else {
				home[notesText].ModTime = now.Add(time.Minute)
			}
			got := texts.Read(fsys, textsHome)
			fresh := NewTexts().Read(home, textsHome)
			if !reflect.DeepEqual(got, fresh) {
				t.Fatalf("incremental read differs from fresh read:\n%+v\n%+v", got, fresh)
			}
			if change == "append" {
				if texts.tail.files[notesText].fold != oldFold || fsys.bytes[notesText]-before != len(added) {
					t.Fatal("append did not reuse the fold at its last offset")
				}
				if len(got[0].Messages) != 2 || got[0].Messages[1].Text != "REPLY-NOTES\n\nREPLY-APPENDED" || got[0].Last != "2026-12-05T11:00:01" {
					t.Fatalf("appended reply was not joined: %+v", got[0])
				}
			} else if texts.tail.files[notesText].fold == oldFold {
				t.Fatal("changed transcript retained its previous fold")
			}
		})
	}
}

func TestTextsWaitsForCompleteLinesWithoutCuttingLongMessages(t *testing.T) {
	long := strings.Repeat("REPLY-LONG ", 10000)
	line := `{"type":"assistant","timestamp":"2026-12-05T11:00:02Z","message":{"content":[{"type":"text","text":"` + long + `"}]}}` + "\n"
	home := textHome()
	home[notesText].Data = append(home[notesText].Data, line[:80]...)
	texts := NewTexts()
	got := texts.Read(home, textsHome)
	if len(got) != 2 || len(got[0].Messages) != 2 || got[0].Messages[1].Text != "REPLY-NOTES" {
		t.Fatalf("unfinished line was folded: %+v", got)
	}
	home[notesText].Data = append(home[notesText].Data, line[80:]...)
	home[notesText].ModTime = now.Add(time.Minute)
	got = texts.Read(home, textsHome)
	if len(got[0].Messages) != 2 || got[0].Messages[1].Text != "REPLY-NOTES\n\n"+long {
		t.Fatal("the finished long reply was not retained in full")
	}
}

func TestTextsForgetsDeletedSessionsAndTheirFolds(t *testing.T) {
	home := textHome()
	texts := NewTexts()
	texts.Read(home, textsHome)
	oldFold := texts.tail.files[notesText].fold
	restored := *home[notesText]
	delete(home, notesText)
	got := texts.Read(home, textsHome)
	if len(got) != 1 || got[0].ID != "s-cli" {
		t.Fatalf("deleted session remains: %+v", got)
	}
	if _, ok := texts.tail.files[notesText]; ok || len(texts.tail.files) != 1 {
		t.Fatalf("deleted transcript's fold remains in memory: %v", texts.tail.files)
	}
	restored.Data = []byte(strings.ReplaceAll(string(restored.Data), "PROMPT-NOTES", "PROMPT-OTHER"))
	home[notesText] = &restored
	got = texts.Read(home, textsHome)
	if len(got) != 2 || got[0].Messages[0].Text != "PROMPT-OTHER" || texts.tail.files[notesText].fold == oldFold {
		t.Fatal("a restored file reused a deleted conversation's fold")
	}
	if got := texts.Read(fstest.MapFS{}, textsHome); len(got) != 0 || len(texts.tail.files) != 0 {
		t.Fatal("a missing projects folder retained conversations or folds")
	}
}
