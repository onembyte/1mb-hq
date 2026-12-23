package local

import (
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/onembyte/1mb-hq/internal/board"
)

// Index searches the prompts and replies of this computer's Claude Code sessions, held in memory only under D-020.
// It reads nothing until the first Search; then it reads in the background, newest sessions first, and later only
// the files that changed. It writes nothing. It is safe for use from several goroutines.
type Index struct {
	mu               sync.Mutex
	fsys             fs.FS
	home             string
	now              func() time.Time
	texts            *Texts
	sessions         map[string]Conversation
	started, reading bool
	ready            bool // the first read finished; later reads refresh quietly
	finished         time.Time
	read, total      int
	reads            int           // reads started
	done             chan struct{} // closed when the current read ends
}

func NewIndex(fsys fs.FS, claudeHome string, now func() time.Time) *Index {
	return &Index{fsys: fsys, home: claudeHome, now: now, texts: NewTexts(), sessions: make(map[string]Conversation)}
}

// Search returns at once, never waiting for a read; the first call starts the reading.
func (x *Index) Search(query string, limit int) board.SearchResult {
	x.mu.Lock()
	start := !x.reading && (!x.started || x.now().Sub(x.finished) >= 30*time.Second)
	if start {
		x.started, x.reading = true, true
		x.reads++
		x.done = make(chan struct{})
	}
	r := board.SearchResult{Read: x.read, Total: x.total, Reading: x.reading && !x.ready}
	sessions := make([]Conversation, 0, len(x.sessions))
	for _, c := range x.sessions {
		sessions = append(sessions, c) // immutable message strings and slices; no transcript text is copied
	}
	x.mu.Unlock()
	if start {
		go x.readAll()
	}
	words := strings.Fields(query)
	if len(words) == 0 {
		return r
	}
	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].Last != sessions[j].Last {
			return sessions[i].Last > sessions[j].Last
		}
		return sessionKey(sessions[i]) < sessionKey(sessions[j])
	})
	for _, c := range sessions {
		if !matches(c, words) {
			continue
		}
		r.Matches++
		if len(r.Hits) < limit {
			r.Hits = append(r.Hits, searchHit(c, words[0]))
		}
	}
	return r
}

// Conversation returns only what the index holds now, without starting or waiting for a read.
// The caller owns the returned message slice; the immutable strings can be shared.
func (x *Index) Conversation(folder, id string) (board.SearchConversation, bool) {
	x.mu.Lock()
	c, ok := x.sessions[folder+"/"+id]
	x.mu.Unlock()
	if !ok {
		return board.SearchConversation{}, false
	}
	title, project := searchNames(c)
	out := board.SearchConversation{ID: c.ID, Folder: c.Folder, CWD: c.CWD, Title: title, Project: project, First: c.First, Last: c.Last}
	if len(c.Messages) > 0 {
		out.Messages = make([]board.SearchMessage, len(c.Messages))
		for i, m := range c.Messages {
			out.Messages[i] = board.SearchMessage(m)
		}
	}
	return out, true
}

func sessionKey(c Conversation) string { return c.Folder + "/" + c.ID }

// wait blocks until the read running now, if any, has ended.
func (x *Index) wait() {
	x.mu.Lock()
	done := x.done
	x.mu.Unlock()
	if done != nil {
		<-done
	}
}

// readAll reads the transcripts. The first read publishes its progress; a later one changes the result only when
// it ends, so a refresh never shows as reading.
func (x *Index) readAll() {
	x.mu.Lock()
	first := !x.ready
	x.mu.Unlock()
	found := 0
	all := x.texts.read(x.fsys, x.home, func(total int) {
		found = total
		if first {
			x.mu.Lock()
			x.total = total
			x.mu.Unlock()
		}
	}, func(c Conversation, read, total int) {
		if first {
			x.mu.Lock()
			if c.ID != "" {
				x.sessions[sessionKey(c)] = c
			}
			x.read, x.total = read, total
			x.mu.Unlock()
		}
	})
	kept := make(map[string]Conversation, len(all))
	for _, c := range all {
		kept[sessionKey(c)] = c
	}
	x.mu.Lock()
	x.sessions = kept
	x.read, x.total = found, found
	x.finished, x.reading, x.ready = x.now(), false, true
	close(x.done)
	x.mu.Unlock()
}

func matches(c Conversation, words []string) bool {
	for _, word := range words {
		found := asciiIndex(c.Title, word) >= 0
		for i := 0; !found && i < len(c.Messages); i++ {
			found = asciiIndex(c.Messages[i].Text, word) >= 0
		}
		if !found {
			return false
		}
	}
	return true
}

func lowerASCII(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

// asciiIndex compares in place: only ASCII letters fold case, all other bytes must match exactly.
func asciiIndex(text, word string) int {
	for i := 0; i <= len(text)-len(word); i++ {
		j := 0
		for j < len(word) && lowerASCII(text[i+j]) == lowerASCII(word[j]) {
			j++
		}
		if j == len(word) {
			return i
		}
	}
	return -1
}

func searchNames(c Conversation) (title, project string) {
	title, project = c.Title, c.Folder
	if c.CWD != "" {
		project = path.Base(c.CWD)
	}
	if title == "" {
		for _, m := range c.Messages {
			if m.Role == "prompt" {
				title, _, _ = strings.Cut(m.Text, "\n")
				break
			}
		}
	}
	return title, project
}

func searchHit(c Conversation, first string) board.SearchHit {
	title, project := searchNames(c)
	h := board.SearchHit{ID: c.ID, Folder: c.Folder, CWD: c.CWD, Title: title, Project: project, Last: c.Last, Message: -1}
	for i := len(c.Messages) - 1; i >= 0; i-- {
		m := c.Messages[i]
		if at := asciiIndex(m.Text, first); at >= 0 {
			h.Role, h.Snippet, h.Message = m.Role, snippet(m.Text, at), i
			return h
		}
	}
	// A title-only match still shows the newest message as context.
	if len(c.Messages) > 0 {
		m := c.Messages[len(c.Messages)-1]
		h.Role, h.Snippet = m.Role, snippet(m.Text, 0)
	}
	return h
}

func snippet(text string, at int) string {
	start := at
	for n := 0; n < 40 && start > 0; n++ {
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
	end := start
	for n := 0; n < 120 && end < len(text); n++ {
		_, size := utf8.DecodeRuneInString(text[end:])
		end += size
	}
	s := strings.Join(strings.Fields(text[start:end]), " ")
	if start > 0 {
		s = "…" + s
	}
	if end < len(text) {
		s += "…"
	}
	return s
}
