// Package claudecode reads Claude Code's own files: a live session's record (~/.claude/sessions/*.json) and a
// session's transcript, one JSON line at a time. It parses records and derives session state without I/O.
// Fold keeps names, times and counts only, plus Claude Code's own title and recap: a prompt or reply never leaves
// Fold.Line. TextFold, in text.go, keeps prompts and replies in memory for Search and its reader under D-020;
// it never keeps a tool's input or output, thinking or system text.
package claudecode

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// RecapChars is how long a recap may be on the board.
const RecapChars = 300

// waitingForMax keeps Claude Code's waiting reason a label: anything longer could be someone's words.
const waitingForMax = 40

// cronLoopMinutes is how recently a scheduled task must have fired for an idle session to count as looping.
const cronLoopMinutes = 10

// Pair is a name and how many times it was seen.
type Pair struct {
	Name string
	N    int
}

// Usage is the tokens one model used on one day, as the API reported them.
type Usage struct {
	Day, Model string
	In, Out    int64
}

// Hit is how many times a limit refused a call on one day.
type Hit struct {
	Day, Type string
	N         int
}

// Facts is what a session is doing now.
type Facts struct {
	OpenTool      string // the newest tool call still waiting for its result
	OpenSince     string
	OpenSubagents int // Agent calls still running
	LastTurnEnd   string
	NextWake      string // when the last ScheduleWakeup asked to wake (UTC)
	LastCronFire  string
	LastActivity  string
	AITitle       string
	Recap         string
	LinesAdded    int
	LinesRemoved  int
	Model         string
}

// Summary is one transcript, folded.
type Summary struct {
	Title, Name, CWD, First, Last     string
	Models, Tools, Subagents          []Pair
	Turns, Side, Errors, Bad          int
	TokensIn, TokensOut, TokensCached int64
	Usage                             []Usage
	Hits                              []Hit
	Facts                             Facts
}

type call struct{ name, since string }

// Fold folds transcript lines in order; the zero value is ready. SidechainIsTurn is set for a subagent's own
// transcript, where every message is on the side chain.
type Fold struct {
	SidechainIsTurn bool

	s         Summary
	open      map[string]call
	order     []string
	models    map[string]int
	tools     map[string]int
	subagents map[string]int
	usage     map[[2]string][2]int64
	hits      map[[2]string]int
}

// record holds only the fields the fold reads; json skips everything else, text included.
type record struct {
	Type              string          `json:"type"`
	Subtype           string          `json:"subtype"`
	Timestamp         string          `json:"timestamp"`
	CWD               string          `json:"cwd"`
	IsSidechain       bool            `json:"isSidechain"`
	IsMeta            bool            `json:"isMeta"`
	IsCompactSummary  bool            `json:"isCompactSummary"`
	IsAPIError        bool            `json:"isApiErrorMessage"`
	CustomTitle       string          `json:"customTitle"`
	AgentName         string          `json:"agentName"`
	AITitle           string          `json:"aiTitle"`
	TotalLinesAdded   int             `json:"totalLinesAdded"`
	TotalLinesRemoved int             `json:"totalLinesRemoved"`
	Content           json.RawMessage `json:"content"` // read only for an away_summary, Claude Code's own recap
	QuotaLimits       *struct {
		Status        string `json:"status"`
		RateLimitType string `json:"rateLimitType"`
	} `json:"quotaLimits"`
	Message struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
		Usage   struct {
			Input       int64 `json:"input_tokens"`
			CacheRead   int64 `json:"cache_read_input_tokens"`
			CacheCreate int64 `json:"cache_creation_input_tokens"`
			Output      int64 `json:"output_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

// block is a content block reduced to its kind, ids and the two tool inputs the fold reads.
type block struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	ToolUseID string `json:"tool_use_id"`
	Input     struct {
		SubagentType string   `json:"subagent_type"`
		DelaySeconds *float64 `json:"delaySeconds"`
	} `json:"input"`
}

var recapTail = regexp.MustCompile(`\s*\(disable recaps in /config\)\s*$`)

func stamp(value string) string {
	if len(value) > 19 {
		return value[:19]
	}
	return value
}

func blocks(raw json.RawMessage) []block {
	var out []block
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return out
}

func startsTurn(r record, content []block) bool {
	if r.Type == "fork-context-ref" {
		return true
	}
	if r.Type != "user" || r.IsMeta || r.IsCompactSummary {
		return false
	}
	for _, b := range content {
		if b.Type == "tool_result" {
			return false
		}
	}
	return true
}

// Line folds one transcript line; a line that is not a JSON object counts as bad.
func (f *Fold) Line(line []byte) {
	if len(strings.TrimSpace(string(line))) == 0 {
		return
	}
	var r record
	if json.Unmarshal(line, &r) != nil {
		f.s.Bad++
		return
	}
	if f.open == nil {
		f.open, f.models, f.tools, f.subagents = map[string]call{}, map[string]int{}, map[string]int{}, map[string]int{}
		f.usage, f.hits = map[[2]string][2]int64{}, map[[2]string]int{}
	}
	content := blocks(r.Message.Content)
	if startsTurn(r, content) {
		if r.IsSidechain && !f.SidechainIsTurn {
			f.s.Side++
		} else {
			f.s.Turns++
		}
	}
	at := stamp(r.Timestamp)
	if at != "" {
		if f.s.First == "" {
			f.s.First = at
		}
		if at > f.s.Last {
			f.s.Last = at
		}
	}
	if f.s.CWD == "" && r.CWD != "" {
		f.s.CWD = r.CWD
	}
	facts := &f.s.Facts
	switch r.Type {
	case "custom-title":
		if r.CustomTitle != "" {
			f.s.Title = r.CustomTitle
		}
	case "agent-name":
		if r.AgentName != "" {
			f.s.Name = r.AgentName
		}
	case "ai-title":
		if r.AITitle != "" {
			facts.AITitle = r.AITitle
		}
	case "cost-state":
		facts.LinesAdded, facts.LinesRemoved = r.TotalLinesAdded, r.TotalLinesRemoved
	case "system":
		switch r.Subtype {
		case "turn_duration":
			facts.LastTurnEnd = at
		case "scheduled_task_fire":
			facts.LastCronFire = at
		case "away_summary":
			var recap string
			if json.Unmarshal(r.Content, &recap) == nil {
				facts.Recap = cut(recapTail.ReplaceAllString(recap, ""), RecapChars)
			}
		}
	case "user":
		for _, b := range content {
			if b.Type == "tool_result" {
				f.close(b.ToolUseID)
			}
		}
	case "assistant":
		if q := r.QuotaLimits; q != nil && q.Status == "rejected" && at != "" {
			kind := q.RateLimitType
			if kind == "" {
				kind = "unknown"
			}
			f.hits[[2]string{at[:10], kind}]++
		}
		if r.IsAPIError {
			f.s.Errors++
		}
		model := r.Message.Model
		real := model != "" && model != "<synthetic>"
		if real {
			f.models[model]++
			facts.Model = model
		}
		u := r.Message.Usage
		in, out := u.Input+u.CacheRead+u.CacheCreate, u.Output
		f.s.TokensIn += in
		f.s.TokensOut += out
		f.s.TokensCached += u.CacheRead
		if real && at != "" && (in != 0 || out != 0) {
			key := [2]string{at[:10], model}
			v := f.usage[key]
			f.usage[key] = [2]int64{v[0] + in, v[1] + out}
		}
		for _, b := range content {
			if b.Type != "tool_use" {
				continue
			}
			f.tools[b.Name]++
			if b.ID != "" {
				f.close(b.ID)
				f.open[b.ID] = call{b.Name, at}
				f.order = append(f.order, b.ID)
			}
			if b.Name == "Agent" && b.Input.SubagentType != "" {
				f.subagents[b.Input.SubagentType]++
			}
			if b.Name == "ScheduleWakeup" && b.Input.DelaySeconds != nil {
				facts.NextWake = plusSeconds(at, *b.Input.DelaySeconds)
			}
		}
	}
}

func (f *Fold) close(id string) {
	if _, ok := f.open[id]; !ok {
		return
	}
	delete(f.open, id)
	for i, o := range f.order {
		if o == id {
			f.order = append(f.order[:i], f.order[i+1:]...)
			break
		}
	}
}

// Result returns the summary so far.
func (f *Fold) Result() Summary {
	s := f.s
	s.Models, s.Tools, s.Subagents = pairs(f.models), pairs(f.tools), pairs(f.subagents)
	for key, v := range f.usage {
		s.Usage = append(s.Usage, Usage{key[0], key[1], v[0], v[1]})
	}
	sort.Slice(s.Usage, func(i, j int) bool {
		return s.Usage[i].Day+s.Usage[i].Model < s.Usage[j].Day+s.Usage[j].Model
	})
	for key, n := range f.hits {
		s.Hits = append(s.Hits, Hit{key[0], key[1], n})
	}
	sort.Slice(s.Hits, func(i, j int) bool { return s.Hits[i].Day+s.Hits[i].Type < s.Hits[j].Day+s.Hits[j].Type })
	if n := len(f.order); n > 0 {
		newest := f.open[f.order[n-1]]
		s.Facts.OpenTool, s.Facts.OpenSince = newest.name, newest.since
	}
	for _, c := range f.open {
		if c.name == "Agent" {
			s.Facts.OpenSubagents++
		}
	}
	s.Facts.LastActivity = s.Last
	return s
}

func pairs(counts map[string]int) []Pair {
	var out []Pair
	for name, n := range counts {
		out = append(out, Pair{name, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].N != out[j].N {
			return out[i].N > out[j].N
		}
		return out[i].Name < out[j].Name
	})
	return out
}

const layout = "2006-01-02T15:04:05"

func plusSeconds(at string, seconds float64) string {
	t, err := time.Parse(layout, at)
	if err != nil {
		return ""
	}
	return t.Add(time.Duration(seconds * float64(time.Second))).Format(layout)
}

// cut collapses spaces and keeps at most limit runes, ending a shortened text at a word with "…".
func cut(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	room := limit - 1
	kept := runes[:room]
	if !unicode.IsSpace(runes[room]) {
		for i := room - 1; i >= room/2; i-- {
			if unicode.IsSpace(runes[i]) {
				kept = runes[:i]
				break
			}
		}
	}
	return strings.TrimRightFunc(string(kept), unicode.IsSpace) + "…"
}

// Session is a live session's record.
type Session struct {
	PID                              int
	ID, Name, CWD, Status            string
	Since, Started, Kind, WaitingFor string
}

// ParseSession reads one ~/.claude/sessions record; ok is false without a pid.
func ParseSession(data []byte) (Session, bool) {
	var r struct {
		PID             int    `json:"pid"`
		SessionID       string `json:"sessionId"`
		Name            string `json:"name"`
		CWD             string `json:"cwd"`
		Status          string `json:"status"`
		StatusUpdatedAt int64  `json:"statusUpdatedAt"`
		StartedAt       int64  `json:"startedAt"`
		Kind            string `json:"kind"`
		WaitingFor      string `json:"waitingFor"`
	}
	if json.Unmarshal(data, &r) != nil || r.PID <= 0 {
		return Session{}, false
	}
	s := Session{PID: r.PID, ID: r.SessionID, Name: r.Name, CWD: r.CWD, Status: r.Status, Since: utc(r.StatusUpdatedAt),
		Started: utc(r.StartedAt), Kind: r.Kind}
	if s.Name == "" {
		s.Name = "(unnamed)"
	}
	if w := strings.TrimSpace(r.WaitingFor); len(w) <= waitingForMax {
		s.WaitingFor = w
	}
	return s, true
}

var remoteID = regexp.MustCompile(`\Asession_[A-Za-z0-9]{1,64}\z`)

// RemotePage is the claude.ai address of the session in a ~/.claude/sessions record, empty when the record is not that
// process's or the session is not under Remote Control.
func RemotePage(data []byte, pid int) string {
	var r struct {
		PID    int    `json:"pid"`
		Bridge string `json:"bridgeSessionId"`
	}
	if json.Unmarshal(data, &r) != nil || r.PID != pid || !remoteID.MatchString(r.Bridge) {
		return ""
	}
	return "https://claude.ai/code/" + r.Bridge
}

func utc(ms int64) string {
	if ms == 0 {
		return ""
	}
	return time.UnixMilli(ms).UTC().Format(layout)
}

// State is one live session's state, as the board shows it.
type State struct {
	State, Label, Tone, Since, Detail string
}

func minutes(a, b string) float64 {
	ta, err1 := time.Parse(layout, a)
	tb, err2 := time.Parse(layout, b)
	if err1 != nil || err2 != nil {
		return 1e9
	}
	return tb.Sub(ta).Minutes()
}

// Liveness gives one state per live session from Claude Code's own status and its transcript: waiting on you
// first, then work in progress, then loops, then idle.
func Liveness(status, since string, f *Facts, now, waitingFor string) State {
	switch status {
	case "waiting":
		label := "waiting on you"
		if waitingFor != "" {
			label += " · " + waitingFor
		}
		return State{"waiting", label, "wait", since, ""}
	case "busy":
		subs := 0
		if f != nil {
			subs = f.OpenSubagents
		}
		word := "subagents"
		if subs == 1 {
			word = "subagent"
		}
		running := ""
		if subs > 0 {
			running = strconv.Itoa(subs) + " " + word + " running"
		}
		if f != nil && f.OpenTool == "Agent" && subs > 0 {
			return State{"working", "working · " + strconv.Itoa(subs) + " " + word, "doing", f.OpenSince, running}
		}
		if f != nil && f.OpenTool != "" {
			return State{"working", "working · " + f.OpenTool, "doing", f.OpenSince, running}
		}
		if since == "" && f != nil {
			since = f.LastActivity
		}
		return State{"working", "working", "doing", since, running}
	case "idle":
		if f != nil && now != "" && f.NextWake != "" && f.NextWake > now {
			if since == "" {
				since = f.LastTurnEnd
			}
			return State{"looping", "looping · next wake", "ok", since, f.NextWake}
		}
		if f != nil && now != "" && f.LastCronFire != "" && minutes(f.LastCronFire, now) <= cronLoopMinutes {
			return State{"looping", "looping · scheduled task", "ok", f.LastCronFire, ""}
		}
		if since == "" && f != nil {
			since = f.LastTurnEnd
		}
		return State{"idle", "idle", "plain", since, ""}
	}
	label := status
	if label == "" {
		label = "unknown"
	}
	return State{label, label, "plain", since, ""}
}
