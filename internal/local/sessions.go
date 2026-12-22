package local

import (
	"bufio"
	"encoding/json"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/budget"
	"github.com/onembyte/1mb-hq/internal/claudecode"
	"github.com/onembyte/1mb-hq/internal/codex"
)

// Alive says whether a process is still running; cmd/hq asks the system, tests pass a set.
type Alive func(pid int) bool

// codexLiveMinutes: without the thread locks, a Codex thread that moved this recently counts as live.
const codexLiveMinutes = 5

// Agents reads Claude Code's and Codex's own files: live sessions, and the runs of the last Days. The homes are fs
// paths such as "Users/someone/.claude". Only claudecode's and codex's metadata leaves a transcript.
type Agents struct {
	ClaudeHome, CodexHome string
	Alive                 Alive
	// OpenThreads gives open Codex thread ids and the pids holding their writer locks; nil, or a nil answer, means
	// the locks could not be read, so recent threads count as live instead, with pid zero.
	OpenThreads func() map[string]int
	Place       func(cwd string) string // a folder's project label
	Host        string
	Days        int
	Tail        *Tail // with a tail, a file read before is read only from where the last read stopped
}

// runJSON is one run in the shape the server's board.json carries, so the Agents view reads it unchanged.
type runJSON struct {
	Engine        string          `json:"engine"`
	Session       string          `json:"session"`
	Title         string          `json:"title"`
	Agent         string          `json:"agent"`
	Parent        string          `json:"parent"`
	Project       string          `json:"project"`
	First         string          `json:"first"`
	Last          string          `json:"last"`
	Models        [][]interface{} `json:"models"`
	Origin        string          `json:"origin"`
	Turns         int             `json:"turns"`
	SubagentTurns int             `json:"subagent_turns"`
	APIErrors     int             `json:"api_errors"`
	TokensIn      int64           `json:"tokens_in"`
	TokensOut     int64           `json:"tokens_out"`
	TokensCached  int64           `json:"tokens_cached"`
	Tools         [][]interface{} `json:"tools"`
	Subagents     [][]interface{} `json:"subagents"`
	LimitHits     [][]interface{} `json:"limit_hits"`
}

func claudePairs(pairs []claudecode.Pair) [][]interface{} {
	out := [][]interface{}{}
	for _, p := range pairs {
		out = append(out, []interface{}{p.Name, p.N})
	}
	return out
}

func codexPairs(pairs []codex.Pair) [][]interface{} {
	out := [][]interface{}{}
	for _, p := range pairs {
		out = append(out, []interface{}{p.Name, p.N})
	}
	return out
}

func claudeRun(s claudecode.Summary, session, title, agent, parent string, place func(string) string) runJSON {
	hits := [][]interface{}{}
	for _, h := range s.Hits {
		hits = append(hits, []interface{}{h.Day, h.Type, h.N})
	}
	return runJSON{Engine: "claude", Session: session, Title: title, Agent: agent, Parent: parent, Project: place(s.CWD),
		First: s.First, Last: s.Last, Models: claudePairs(s.Models), Turns: s.Turns, SubagentTurns: s.Side,
		APIErrors: s.Errors, TokensIn: s.TokensIn, TokensOut: s.TokensOut, TokensCached: s.TokensCached,
		Tools: claudePairs(s.Tools), Subagents: claudePairs(s.Subagents), LimitHits: hits}
}

func appendRun(runs []json.RawMessage, r runJSON) []json.RawMessage {
	raw, err := json.Marshal(r)
	if err != nil {
		return runs
	}
	return append(runs, raw)
}

// Read returns the live sessions (Claude Code's first, then Codex's) and the runs, in the server's board.json shapes, and
// each run's usage for Budget.
func (a Agents) Read(fsys fs.FS, now time.Time) ([]board.LiveAgent, []json.RawMessage, []budget.Run) {
	since := now.Add(-time.Duration(a.Days) * 24 * time.Hour)
	recent := func(name string, keep bool) (fs.FileInfo, bool) {
		info, err := fs.Stat(fsys, name)
		return info, err == nil && (keep || !info.ModTime().Before(since))
	}

	var live []claudecode.Session
	records, _ := fs.Glob(fsys, path.Join(a.ClaudeHome, "sessions", "*.json"))
	for _, name := range records {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			continue
		}
		if s, ok := claudecode.ParseSession(data); ok && a.Alive(s.PID) {
			live = append(live, s)
		}
	}
	isLive := map[string]bool{}
	for _, s := range live {
		isLive[s.ID] = true
	}

	var runs []json.RawMessage
	var usage []budget.Run
	summaries := map[string]claudecode.Summary{}
	transcripts, _ := fs.Glob(fsys, path.Join(a.ClaudeHome, "projects", "*", "*.jsonl"))
	sort.Strings(transcripts)
	for _, name := range transcripts {
		id := strings.TrimSuffix(path.Base(name), ".jsonl")
		info, ok := recent(name, isLive[id])
		if !ok {
			continue
		}
		folded, ok := a.Tail.read(fsys, name, info, func() lineFolder { return &claudecode.Fold{} })
		if !ok {
			continue
		}
		s := folded.(*claudecode.Fold).Result()
		summaries[id] = s
		title := s.Title
		if title == "" {
			title = s.Name
		}
		runs = appendRun(runs, claudeRun(s, id, title, "", "", a.Place))
		usage = append(usage, claudeUsage(s, "", a.Place))
	}

	subagents, _ := fs.Glob(fsys, path.Join(a.ClaudeHome, "projects", "*", "*", "subagents", "agent-*.jsonl"))
	sort.Strings(subagents)
	for _, name := range subagents {
		info, ok := recent(name, false)
		if !ok {
			continue
		}
		folded, ok := a.Tail.read(fsys, name, info, func() lineFolder { return &claudecode.Fold{SidechainIsTurn: true} })
		if !ok {
			continue
		}
		// The meta file is read for its agent type and task label only; it also holds the prompt.
		var meta struct {
			AgentType   string `json:"agentType"`
			Description string `json:"description"`
		}
		if data, err := fs.ReadFile(fsys, strings.TrimSuffix(name, ".jsonl")+".meta.json"); err == nil {
			json.Unmarshal(data, &meta)
		}
		id := strings.TrimPrefix(strings.TrimSuffix(path.Base(name), ".jsonl"), "agent-")
		parent := path.Base(path.Dir(path.Dir(name)))
		s := folded.(*claudecode.Fold).Result()
		runs = appendRun(runs, claudeRun(s, id, meta.Description, meta.AgentType, parent, a.Place))
		agent := meta.AgentType
		if agent == "" {
			agent = "subagent"
		}
		usage = append(usage, claudeUsage(s, agent, a.Place))
	}

	names := map[string]string{}
	index := path.Join(a.CodexHome, "session_index.jsonl")
	if info, err := fs.Stat(fsys, index); err == nil {
		names = a.Tail.names(fsys, index, info)
	}
	var threads []codex.Summary
	rollouts, _ := fs.Glob(fsys, path.Join(a.CodexHome, "sessions", "*", "*", "*", "rollout-*.jsonl"))
	sort.Strings(rollouts)
	for _, name := range rollouts {
		info, ok := recent(name, false)
		if !ok {
			continue
		}
		folded, ok := a.Tail.read(fsys, name, info, func() lineFolder { return &codex.Fold{} })
		if !ok {
			continue
		}
		s := folded.(*codex.Fold).Result()
		if s.Session == "" {
			continue
		}
		threads = append(threads, s)
		runs = appendRun(runs, runJSON{Engine: "codex", Session: s.Session, Title: names[s.Session],
			Project: a.Place(s.CWD), First: s.First, Last: s.Last, Models: codexPairs(s.Models), Origin: s.Origin,
			Turns: s.Turns, APIErrors: s.Errors, TokensIn: s.TokensIn, TokensOut: s.TokensOut,
			TokensCached: s.TokensCached, Tools: codexPairs(s.Tools), Subagents: [][]interface{}{},
			LimitHits: [][]interface{}{}})
		buckets := make([]budget.Bucket, 0, len(s.Usage))
		for _, u := range s.Usage {
			buckets = append(buckets, budget.Bucket{Day: u.Day, Model: u.Model, In: u.In, Out: u.Out})
		}
		usage = append(usage, budget.Run{Engine: "codex", Project: a.Place(s.CWD), Turns: s.Turns, Usage: buckets,
			Rate: s.Rate})
	}

	agents := a.claudeLive(live, summaries, now)
	return append(agents, a.codexLive(threads, names, now)...), runs, usage
}

func claudeUsage(s claudecode.Summary, agent string, place func(string) string) budget.Run {
	r := budget.Run{Engine: "claude", Agent: agent, Project: place(s.CWD), Turns: s.Turns}
	for _, u := range s.Usage {
		r.Usage = append(r.Usage, budget.Bucket{Day: u.Day, Model: u.Model, In: u.In, Out: u.Out})
	}
	for _, h := range s.Hits {
		r.Hits = append(r.Hits, budget.Hit{Day: h.Day, Type: h.Type, N: h.N})
	}
	return r
}

// Budget adds up the runs' usage of the last Days through today (UTC) and reads Claude Code's windows from the file
// its status line saves (rate-limits.json in ClaudeHome; see statusline/).
func (a Agents) Budget(fsys fs.FS, usage []budget.Run, now time.Time) board.BudgetFeed {
	out := budget.View(usage, now.UTC().Format("2006-01-02"), a.Days)
	if data, err := fs.ReadFile(fsys, path.Join(a.ClaudeHome, "rate-limits.json")); err == nil {
		out.ClaudeRate = budget.ClaudeRate(data)
	}
	return out
}

func (a Agents) claudeLive(live []claudecode.Session, summaries map[string]claudecode.Summary, now time.Time) []board.LiveAgent {
	nowText := now.UTC().Format("2006-01-02T15:04:05")
	var agents []board.LiveAgent
	for _, s := range live {
		var la board.LiveAgent
		la.Engine = "Claude Code"
		la.Session.Session, la.Session.PID, la.Session.Name, la.Session.Project = s.ID, s.PID, s.Name, a.Place(s.CWD)
		la.Session.Status, la.Session.Since, la.Session.Started, la.Session.Kind = s.Status, s.Since, s.Started, s.Kind
		la.Session.Host, la.Session.CWD, la.Session.WaitingFor = a.Host, s.CWD, s.WaitingFor
		var facts *claudecode.Facts
		if sum, ok := summaries[s.ID]; ok {
			facts = &sum.Facts
			la.Facts = &struct {
				Recap         string `json:"recap"`
				AITitle       string `json:"ai_title"`
				OpenTool      string `json:"open_tool"`
				OpenSubagents int    `json:"open_subagents"`
				LastActivity  string `json:"last_activity"`
				NextWake      string `json:"next_wake"`
				LinesAdded    int    `json:"lines_added"`
				LinesRemoved  int    `json:"lines_removed"`
				Model         string `json:"model"`
			}{facts.Recap, facts.AITitle, facts.OpenTool, facts.OpenSubagents, facts.LastActivity, facts.NextWake,
				facts.LinesAdded, facts.LinesRemoved, facts.Model}
			la.Model = facts.Model
		}
		st := claudecode.Liveness(s.Status, s.Since, facts, nowText, s.WaitingFor)
		la.State.State, la.State.Label, la.State.Tone, la.State.Since, la.State.Detail = st.State, st.Label, st.Tone, st.Since, st.Detail
		agents = append(agents, la)
	}
	// Busy first, then shells, then the rest; newest status first within each, as on the server.
	rank := func(status string) int {
		switch status {
		case "busy":
			return 0
		case "shell":
			return 1
		}
		return 2
	}
	sort.SliceStable(agents, func(i, j int) bool {
		ri, rj := rank(agents[i].Session.Status), rank(agents[j].Session.Status)
		if ri != rj {
			return ri < rj
		}
		return agents[i].Session.Since > agents[j].Session.Since
	})
	return agents
}

// codexLive picks open threads with the pid holding each lock, or without the locks, recent threads with pid zero.
// Newest first.
func (a Agents) codexLive(threads []codex.Summary, names map[string]string, now time.Time) []board.LiveAgent {
	var open map[string]int
	if a.OpenThreads != nil {
		open = a.OpenThreads()
	}
	var picked []codex.Summary
	for _, s := range threads {
		if open != nil {
			if _, held := open[s.Session]; held {
				picked = append(picked, s)
			}
			continue
		}
		last, err := time.Parse("2006-01-02T15:04:05", s.Last)
		if age := now.Sub(last); err == nil && age >= 0 && age <= codexLiveMinutes*time.Minute {
			picked = append(picked, s)
		}
	}
	sort.SliceStable(picked, func(i, j int) bool { return picked[i].Last > picked[j].Last })
	var agents []board.LiveAgent
	for _, s := range picked {
		st := codex.Liveness(s.Facts, s.Last)
		var la board.LiveAgent
		la.Engine, la.Origin, la.Model = "Codex", s.Origin, s.Facts.Model
		la.Session.Session, la.Session.Name, la.Session.Project = s.Session, names[s.Session], a.Place(s.CWD)
		la.Session.PID = open[s.Session]
		if la.Session.Name == "" {
			la.Session.Name = "Codex · " + s.Origin
		}
		la.Session.Status, la.Session.Since, la.Session.Started, la.Session.Kind = st.State, st.Since, s.First, s.Origin
		la.Session.Host, la.Session.CWD = a.Host, s.Facts.CWD
		la.State.State, la.State.Label, la.State.Tone, la.State.Since, la.State.Detail = st.State, st.Label, st.Tone, st.Since, st.Detail
		agents = append(agents, la)
	}
	return agents
}

// lineFolder folds a file one complete line at a time.
type lineFolder interface{ Line([]byte) }

// Tail remembers each file's fold and where its last complete line ended, so a later read folds only the lines
// appended since. A file that shrank or got older is folded again from the start.
type Tail struct {
	files map[string]*tailEntry
	index map[string]indexEntry
}

type tailEntry struct {
	size   int64
	mod    time.Time
	offset int64
	fold   lineFolder
}

type indexEntry struct {
	size  int64
	mod   time.Time
	names map[string]string
}

// NewTail returns an empty tail.
func NewTail() *Tail { return &Tail{files: map[string]*tailEntry{}, index: map[string]indexEntry{}} }

// forget releases a transcript's fold and its saved offset.
func (t *Tail) forget(name string) { delete(t.files, name) }

// read folds the file's complete lines past the remembered offset into its fold (fresh makes a new one); a nil tail
// reads the whole file. A last line without its newline is still being written, so it waits for the next read.
func (t *Tail) read(fsys fs.FS, name string, info fs.FileInfo, fresh func() lineFolder) (lineFolder, bool) {
	var e *tailEntry
	if t != nil {
		e = t.files[name]
	}
	if e != nil && (info.Size() < e.offset || info.ModTime().Before(e.mod)) {
		e = nil
	}
	if e != nil && info.Size() == e.size && info.ModTime().Equal(e.mod) {
		return e.fold, true
	}
	if e == nil {
		e = &tailEntry{fold: fresh()}
	}
	file, err := fsys.Open(name)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	if e.offset > 0 {
		seeker, ok := file.(io.Seeker)
		if !ok {
			return nil, false
		}
		if _, err := seeker.Seek(e.offset, io.SeekStart); err != nil {
			return nil, false
		}
	}
	reader := bufio.NewReaderSize(file, 1<<16)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}
		e.fold.Line(line)
		e.offset += int64(len(line))
	}
	e.size, e.mod = info.Size(), info.ModTime()
	if t != nil {
		t.files[name] = e
	}
	return e.fold, true
}

// names reads Codex's thread names again only when the index changed.
func (t *Tail) names(fsys fs.FS, name string, info fs.FileInfo) map[string]string {
	if t != nil {
		if e, ok := t.index[name]; ok && e.size == info.Size() && e.mod.Equal(info.ModTime()) {
			return e.names
		}
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return map[string]string{}
	}
	names := codex.ThreadNames(string(data))
	if t != nil {
		t.index[name] = indexEntry{info.Size(), info.ModTime(), names}
	}
	return names
}
