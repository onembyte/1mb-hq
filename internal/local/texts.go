package local

import (
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/onembyte/1mb-hq/internal/claudecode"
)

// Texts holds the prompts and replies of this computer's Claude Code sessions, in memory, for Search under D-020.
// It owns its Tail, writes nothing and is safe for one reader at a time.
type Texts struct {
	tail *Tail
}

// NewTexts returns an empty transcript reader.
func NewTexts() *Texts { return &Texts{tail: NewTail()} }

// Conversation is a session's transcript and the names of its file and project folder.
type Conversation struct {
	ID     string // the transcript's file name without .jsonl
	Folder string // the project folder's name under projects/, as Claude Code named it
	claudecode.Conversation
}

// Read folds each transcript under claudeHome/projects/*/*.jsonl, again only when its size or modified time changed,
// and returns one Conversation per session, newest Last first. Subagents' transcripts are not read.
func (t *Texts) Read(fsys fs.FS, claudeHome string) []Conversation {
	if t.tail == nil {
		t.tail = NewTail()
	}
	names, _ := fs.Glob(fsys, path.Join(claudeHome, "projects", "*", "*.jsonl"))
	seen := make(map[string]bool, len(names))
	var conversations []Conversation
	for _, name := range names {
		info, err := fs.Stat(fsys, name)
		if err != nil || info.IsDir() {
			continue
		}
		if e := t.tail.files[name]; e != nil && info.Size() < e.size {
			t.tail.forget(name)
		}
		folded, ok := t.tail.read(fsys, name, info, func() lineFolder { return &claudecode.TextFold{} })
		if !ok {
			continue
		}
		seen[name] = true
		conversations = append(conversations, Conversation{
			ID: strings.TrimSuffix(path.Base(name), ".jsonl"), Folder: path.Base(path.Dir(name)),
			Conversation: folded.(*claudecode.TextFold).Result(),
		})
	}
	for name := range t.tail.files {
		if !seen[name] {
			t.tail.forget(name)
		}
	}
	sort.SliceStable(conversations, func(i, j int) bool { return conversations[i].Last > conversations[j].Last })
	return conversations
}
