// Package codex reads Codex's own files: a thread's rollout (~/.codex/sessions/YYYY/MM/DD/rollout-*.jsonl), one
// JSON line at a time, and Codex's thread names (~/.codex/session_index.jsonl). It parses records and derives
// thread summaries and state without I/O. It keeps names, times and counts only: an instruction, a
// prompt, a reply, a tool's input or output, or an error's text never leaves Line.
package codex

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Pair is a name and how many times it was seen.
type Pair struct {
	Name string
	N    int
}

// Usage is the tokens one model used on one day, as Codex reported them.
type Usage struct {
	Day, Model string
	In, Out    int64
}

// Rate is the newest rate-limit report in a thread: the five-hour and weekly windows, each a share used, the
// window's length in minutes and when it resets (Unix seconds). A field Codex left out stays nil.
type Rate struct {
	At, Plan               string
	Used5, UsedWeek        *float64
	Window5, Resets5       *int64
	WindowWeek, ResetsWeek *int64
}

// Facts is what a thread is doing now.
type Facts struct {
	CWD, Model          string // the newest turn's folder and model
	TurnOpen            bool   // a turn started and has not ended
	TurnSince           string // when the open turn started, or when the last one ended
	Aborted             bool   // the last turn was interrupted
	OpenTool, OpenSince string // the newest tool call still waiting for its output
}

// Summary is one rollout, folded.
type Summary struct {
	Session, Origin, Provider, CWD, First, Last string
	Commit                                      string // the git commit the thread started on, for finding its repo
	Models, Tools                               []Pair
	Turns, Errors, Bad                          int
	TokensIn, TokensOut, TokensCached           int64
	Usage                                       []Usage
	Rate                                        *Rate
	Facts                                       Facts
}

type call struct{ name, since string }

// Fold folds rollout lines in order; the zero value is ready.
type Fold struct {
	s      Summary
	open   map[string]call
	order  []string
	models map[string]int
	tools  map[string]int
	usage  map[[2]string][2]int64
}

type tokens struct {
	Input  int64 `json:"input_tokens"`
	Output int64 `json:"output_tokens"`
	Cached int64 `json:"cached_input_tokens"`
}

type window struct {
	UsedPercent   *float64 `json:"used_percent"`
	WindowMinutes *int64   `json:"window_minutes"`
	ResetsAt      *int64   `json:"resets_at"`
}

// record holds only the fields the fold reads; json skips everything else, text included.
type record struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Payload   struct {
		Type          string          `json:"type"`
		ID            string          `json:"id"`
		Originator    string          `json:"originator"`
		Source        json.RawMessage `json:"source"`
		ModelProvider string          `json:"model_provider"`
		CWD           string          `json:"cwd"`
		Model         string          `json:"model"`
		Name          string          `json:"name"`
		CallID        string          `json:"call_id"`
		Git           struct {
			CommitHash string `json:"commit_hash"`
		} `json:"git"`
		RateLimits *struct {
			PlanType  string  `json:"plan_type"`
			Primary   *window `json:"primary"`
			Secondary *window `json:"secondary"`
		} `json:"rate_limits"`
		ThreadTokenUsage *tokens `json:"thread_token_usage"`
		Usage            *tokens `json:"usage"` // this response's own; turn_token_usage is the turn's running total
	} `json:"payload"`
}

var commit = regexp.MustCompile(`^[0-9a-f]{40}$`)

func stamp(value string) string {
	if len(value) > 19 {
		return value[:19]
	}
	return value
}

// Line folds one rollout line; a line that is not a JSON object counts as bad.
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
		f.open, f.models, f.tools, f.usage = map[string]call{}, map[string]int{}, map[string]int{}, map[[2]string][2]int64{}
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
	p := &r.Payload
	facts := &f.s.Facts
	switch {
	case r.Type == "session_meta":
		if p.ID != "" {
			f.s.Session = p.ID
		}
		f.s.Origin = origin(p.Originator, p.Source)
		if p.ModelProvider != "" {
			f.s.Provider = p.ModelProvider
		}
		if p.CWD != "" {
			f.s.CWD = p.CWD
		}
		if commit.MatchString(p.Git.CommitHash) {
			f.s.Commit = p.Git.CommitHash
		}
	case r.Type == "turn_context":
		f.s.Turns++
		if p.CWD != "" {
			facts.CWD = p.CWD
		}
		if p.Model != "" {
			facts.Model = p.Model
			f.models[p.Model]++
		}
	case r.Type == "event_msg" && (p.Type == "task_started" || p.Type == "task_complete" || p.Type == "turn_aborted"):
		facts.TurnOpen, facts.Aborted, facts.TurnSince = p.Type == "task_started", p.Type == "turn_aborted", at
		f.open, f.order = map[string]call{}, nil
	case r.Type == "response_item" && (p.Type == "custom_tool_call" || p.Type == "function_call"):
		f.tools[p.Name]++
		if p.CallID != "" {
			if _, seen := f.open[p.CallID]; !seen {
				f.order = append(f.order, p.CallID)
			}
			f.open[p.CallID] = call{p.Name, at}
		}
	case r.Type == "response_item" && (p.Type == "custom_tool_call_output" || p.Type == "function_call_output"):
		if _, ok := f.open[p.CallID]; ok {
			delete(f.open, p.CallID)
			for i, id := range f.order {
				if id == p.CallID {
					f.order = append(f.order[:i], f.order[i+1:]...)
					break
				}
			}
		}
	case r.Type == "event_msg" && (p.Type == "error" || p.Type == "stream_error"):
		f.s.Errors++
	case r.Type == "event_msg" && p.RateLimits != nil && at != "":
		pri, sec := p.RateLimits.Primary, p.RateLimits.Secondary
		if pri == nil && sec == nil {
			break
		}
		rate := &Rate{At: at, Plan: p.RateLimits.PlanType}
		if pri != nil {
			rate.Used5, rate.Window5, rate.Resets5 = pri.UsedPercent, pri.WindowMinutes, pri.ResetsAt
		}
		if sec != nil {
			rate.UsedWeek, rate.WindowWeek, rate.ResetsWeek = sec.UsedPercent, sec.WindowMinutes, sec.ResetsAt
		}
		f.s.Rate = rate
	case r.Type == "token_usage_record":
		if t := p.ThreadTokenUsage; t != nil {
			f.s.TokensIn, f.s.TokensOut, f.s.TokensCached = t.Input, t.Output, t.Cached
		}
		if u := p.Usage; u != nil && at != "" {
			model := facts.Model
			if model == "" {
				model = "unknown"
			}
			key := [2]string{at[:10], model}
			v := f.usage[key]
			f.usage[key] = [2]int64{v[0] + u.Input, v[1] + u.Output}
		}
	}
}

// Result returns the summary so far.
func (f *Fold) Result() Summary {
	s := f.s
	if s.Origin == "" {
		s.Origin = "unknown"
	}
	s.Models, s.Tools = pairs(f.models), pairs(f.tools)
	for key, v := range f.usage {
		s.Usage = append(s.Usage, Usage{key[0], key[1], v[0], v[1]})
	}
	sort.Slice(s.Usage, func(i, j int) bool {
		return s.Usage[i].Day+s.Usage[i].Model < s.Usage[j].Day+s.Usage[j].Model
	})
	if n := len(f.order); n > 0 {
		newest := f.open[f.order[n-1]]
		s.Facts.OpenTool, s.Facts.OpenSince = newest.name, newest.since
	}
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

// origin says what started a thread, from its session_meta: headless runs, subagents, a terminal, an IDE or app.
func origin(originator string, source json.RawMessage) string {
	var text string
	if json.Unmarshal(source, &text) == nil {
		switch text {
		case "exec":
			return "headless (codex exec)"
		case "cli":
			return "terminal"
		case "vscode":
			if originator == "" || originator == "codex-tui" || originator == "codex_vscode" {
				return "IDE or app"
			}
			return "app: " + originator
		}
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(source, &object) == nil {
		if kind, ok := object["subagent"]; ok {
			var name string
			if json.Unmarshal(kind, &name) != nil {
				var inner map[string]json.RawMessage
				if json.Unmarshal(kind, &inner) == nil {
					json.Unmarshal(inner["other"], &name)
					if name == "" {
						keys := make([]string, 0, len(inner))
						for k := range inner {
							keys = append(keys, k)
						}
						sort.Strings(keys)
						if len(keys) > 0 {
							name = keys[0]
						}
					}
				}
			}
			if name == "" {
				return "subagent"
			}
			return "subagent (" + name + ")"
		}
	}
	switch {
	case originator != "":
		return originator
	case text != "":
		return text
	}
	return "unknown"
}

// State is one thread's state, as the board shows it.
type State struct {
	State, Label, Tone, Since, Detail string
}

// Liveness gives a thread's state from its rollout. Codex does not write approvals there, so a thread is never
// "waiting on you".
func Liveness(f Facts, last string) State {
	switch {
	case f.TurnOpen && f.OpenTool != "":
		return State{"working", "working · " + f.OpenTool, "doing", f.OpenSince, ""}
	case f.TurnOpen:
		return State{"thinking", "thinking", "doing", f.TurnSince, ""}
	case f.Aborted:
		return State{"interrupted", "interrupted", "plain", f.TurnSince, ""}
	}
	since := f.TurnSince
	if since == "" {
		since = last
	}
	return State{"idle", "idle", "plain", since, ""}
}

// ThreadNames reads Codex's session_index.jsonl (id, thread_name, updated_at): the newest name of each thread.
func ThreadNames(text string) map[string]string {
	type entry struct{ when, name string }
	newest := map[string]entry{}
	for _, line := range strings.Split(text, "\n") {
		var r struct {
			ID         string `json:"id"`
			ThreadName string `json:"thread_name"`
			UpdatedAt  string `json:"updated_at"`
		}
		if json.Unmarshal([]byte(line), &r) != nil || r.ID == "" || r.ThreadName == "" {
			continue
		}
		if old, ok := newest[r.ID]; !ok || r.UpdatedAt >= old.when {
			newest[r.ID] = entry{r.UpdatedAt, r.ThreadName}
		}
	}
	out := map[string]string{}
	for id, e := range newest {
		out[id] = e.name
	}
	return out
}

// HeldLocks reads `lsof -nP -Fpn +d ~/.codex/thread-writer-locks`: open thread ids and the pids holding their writer
// locks. When a thread appears more than once, it keeps the first holder.
func HeldLocks(lsof string) map[string]int {
	out := map[string]int{}
	pid := 0
	for _, line := range strings.Split(lsof, "\n") {
		if strings.HasPrefix(line, "p") {
			pid, _ = strconv.Atoi(line[1:])
			continue
		}
		if !strings.HasPrefix(line, "n") {
			continue
		}
		name := line[strings.LastIndex(line, "/")+1:]
		if strings.HasSuffix(name, ".lock") && !strings.HasPrefix(name, ".") {
			id := strings.TrimSuffix(name, ".lock")
			if _, held := out[id]; !held {
				out[id] = pid
			}
		}
	}
	return out
}
