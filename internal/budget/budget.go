// Package budget adds up usage and limits for the Usage view, in the server's board.json shapes:
// tokens per day and per project as each API reported them in its transcripts, Claude
// Code's refusals, Codex's newest window reading, and Claude Code's windows as its status line last saved them. Pure:
// runs and readings in, the feed's budget out.
package budget

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/codex"
)

// Bucket is the tokens one model used on one day.
type Bucket struct {
	Day, Model string
	In, Out    int64
}

// Hit is how many times a limit refused Claude Code on one day.
type Hit struct {
	Day, Type string
	N         int
}

// Run is one session's usage: a Claude Code session or subagent (Agent names its type), or a Codex thread.
type Run struct {
	Engine  string // "claude" or "codex"
	Agent   string // a subagent's type; empty for a main session or a Codex thread
	Project string
	Turns   int
	Usage   []Bucket
	Hits    []Hit
	Rate    *codex.Rate // a Codex thread's newest window reading
}

func raw(v interface{}) json.RawMessage {
	out, _ := json.Marshal(v)
	return out
}

// View adds up the runs' tokens of the last days through today (UTC dates, as the transcripts stamp them).
// ClaudeRate stays empty: it comes from the status line's file.
func View(runs []Run, today string, days int) board.BudgetFeed {
	out := board.BudgetFeed{Days: days}
	end, err := time.Parse("2006-01-02", today)
	if err != nil {
		return out
	}
	since := end.AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	type sums struct{ in, out int64 }
	daily := map[[2]string]*sums{}
	type project struct {
		claudeIn, claudeOut, codexIn, codexOut int64
		sessions, turns                        int
	}
	projects := map[string]*project{}
	hits := map[[2]string]int{}
	var rate *codex.Rate
	for _, r := range runs {
		inWindow := false
		for _, b := range r.Usage {
			if b.Day < since || b.Day > today {
				continue
			}
			inWindow = true
			key := [2]string{b.Day, r.Engine}
			if daily[key] == nil {
				daily[key] = &sums{}
			}
			daily[key].in += b.In
			daily[key].out += b.Out
			p := projects[r.Project]
			if p == nil {
				p = &project{}
				projects[r.Project] = p
			}
			if r.Engine == "claude" {
				p.claudeIn += b.In
				p.claudeOut += b.Out
			} else {
				p.codexIn += b.In
				p.codexOut += b.Out
			}
		}
		if inWindow && r.Agent == "" {
			projects[r.Project].sessions++
			projects[r.Project].turns += r.Turns
		}
		for _, h := range r.Hits {
			if since <= h.Day && h.Day <= today {
				hits[[2]string{h.Day, h.Type}] += h.N
			}
		}
		if r.Rate != nil && (rate == nil || r.Rate.At > rate.At) {
			rate = r.Rate
		}
	}
	for key, s := range daily {
		out.Daily = append(out.Daily, board.UsageDailyFeed{Day: key[0], Engine: key[1], TokensIn: s.in, TokensOut: s.out})
	}
	sort.Slice(out.Daily, func(i, j int) bool {
		a, b := out.Daily[i], out.Daily[j]
		return a.Day < b.Day || (a.Day == b.Day && a.Engine < b.Engine)
	})
	for name, p := range projects {
		if p.claudeIn == 0 && p.claudeOut == 0 && p.codexIn == 0 && p.codexOut == 0 {
			continue
		}
		out.ByProject = append(out.ByProject, board.UsageProjectFeed{Project: name, ClaudeIn: p.claudeIn,
			ClaudeOut: p.claudeOut, CodexIn: p.codexIn, CodexOut: p.codexOut, Sessions: p.sessions, Turns: p.turns})
	}
	sort.Slice(out.ByProject, func(i, j int) bool {
		a, b := out.ByProject[i], out.ByProject[j]
		if ao, bo := a.ClaudeOut+a.CodexOut, b.ClaudeOut+b.CodexOut; ao != bo {
			return ao > bo
		}
		if ai, bi := a.ClaudeIn+a.CodexIn, b.ClaudeIn+b.CodexIn; ai != bi {
			return ai > bi
		}
		return a.Project < b.Project
	})
	keys := make([][2]string, 0, len(hits))
	for key := range hits {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i][0]+keys[i][1] < keys[j][0]+keys[j][1] })
	for _, key := range keys {
		out.ClaudeHits = append(out.ClaudeHits, []json.RawMessage{raw(key[0]), raw(key[1]), raw(hits[key])})
	}
	if rate != nil {
		out.CodexRate = []json.RawMessage{raw(rate.At), raw(rate.Plan), raw(rate.Used5), raw(rate.Window5),
			raw(rate.Resets5), raw(rate.UsedWeek), raw(rate.WindowWeek), raw(rate.ResetsWeek)}
	}
	return out
}

// ClaudeRate reads the file the status line saves (~/.claude/rate-limits.json: the time read, without a zone, and the
// five_hour and seven_day windows, each used_percentage 0 to 100 and resets_at in Unix seconds). A window that does
// not hold up reads as unknown; with neither window, or a bad file, there is no reading.
func ClaudeRate(saved []byte) []json.RawMessage {
	var file map[string]json.RawMessage
	if json.Unmarshal(saved, &file) != nil {
		return nil
	}
	var read string
	if json.Unmarshal(file["read"], &read) != nil {
		return nil
	}
	if _, err := time.Parse("2006-01-02T15:04:05.999999", read); err != nil {
		return nil
	}
	window := func(name string, minutes int) []json.RawMessage {
		unknown := []json.RawMessage{raw(nil), raw(nil), raw(nil)}
		var w struct {
			Used   json.RawMessage `json:"used_percentage"`
			Resets json.RawMessage `json:"resets_at"`
		}
		if json.Unmarshal(file[name], &w) != nil || !number(w.Used) || !number(w.Resets) {
			return unknown
		}
		used, err := strconv.ParseFloat(string(w.Used), 64)
		if err != nil || used < 0 || used > 100 {
			return unknown
		}
		resets, err := strconv.ParseInt(string(w.Resets), 10, 64)
		if err != nil {
			return unknown
		}
		return []json.RawMessage{w.Used, raw(minutes), raw(resets)}
	}
	five, week := window("five_hour", 300), window("seven_day", 10080)
	if string(five[0]) == "null" && string(week[0]) == "null" {
		return nil
	}
	out := []json.RawMessage{raw(read), raw(nil)}
	return append(append(out, five...), week...)
}

// number says whether a JSON value is a number (not a string, a bool or null).
func number(value json.RawMessage) bool {
	value = bytes.TrimSpace(value)
	return len(value) > 0 && (value[0] == '-' || (value[0] >= '0' && value[0] <= '9'))
}
