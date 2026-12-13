package board

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type AgentRun struct {
	Name, Engine, Project, TokensIn, TokensOut, Tools, Age string
	Where, ParentName, First, Last, Models, Origin         string
	TurnsText, TokensCached, Subagents                     string
	Limits                                                 []string
	Turns, APIErrors                                       int
}

type AgentsData struct {
	Live []RunningAgent
	Runs []AgentRun
}

func runningAgents(f Feed) []RunningAgent {
	var agents []RunningAgent
	for _, a := range f.Agents.LiveAgents {
		since := a.State.Since
		if since == "" {
			since = a.Session.Since
		}
		recap := ""
		if a.Facts != nil {
			recap = a.Facts.Recap
		}
		agents = append(agents, RunningAgent{a.Session.Name, a.Session.Project, a.State.Label, a.State.Tone, Age(since, f.NowUTC), recap})
	}
	return agents
}

func shortCount(n int64) string {
	for _, unit := range []struct {
		name string
		size int64
	}{{"B", 1_000_000_000}, {"M", 1_000_000}, {"k", 1_000}} {
		if n >= unit.size {
			return fmt.Sprintf("%.1f%s", float64(n)/float64(unit.size), unit.name)
		}
	}
	return fmt.Sprint(n)
}

func Agents(f Feed) AgentsData {
	d := AgentsData{Live: runningAgents(f)}
	type runFeed struct {
		Engine        string              `json:"engine"`
		Session       string              `json:"session"`
		Title         string              `json:"title"`
		Agent         string              `json:"agent"`
		Parent        string              `json:"parent"`
		Project       string              `json:"project"`
		First         string              `json:"first"`
		Last          string              `json:"last"`
		Models        [][]json.RawMessage `json:"models"`
		Origin        string              `json:"origin"`
		Turns         int                 `json:"turns"`
		SubagentTurns int                 `json:"subagent_turns"`
		APIErrors     int                 `json:"api_errors"`
		TokensIn      int64               `json:"tokens_in"`
		TokensOut     int64               `json:"tokens_out"`
		TokensCached  int64               `json:"tokens_cached"`
		Tools         [][]json.RawMessage `json:"tools"`
		Subagents     [][]json.RawMessage `json:"subagents"`
		LimitHits     [][]json.RawMessage `json:"limit_hits"`
	}
	var runs []runFeed
	names := make(map[string]string)
	for _, raw := range f.Agents.Runs {
		var run runFeed
		if json.Unmarshal(raw, &run) != nil {
			continue
		}
		runs = append(runs, run)
		names[run.Session] = runName(run.Title, run.Session)
	}
	for _, run := range runs {
		where := "main"
		if run.Agent != "" {
			where = run.Agent
		}
		where = strings.Join([]string{where, run.Engine, run.Project}, " · ")
		parent := ""
		if run.Parent != "" {
			parent = names[run.Parent]
			if parent == "" {
				parent = runName("", run.Parent)
			}
		}
		turns := fmt.Sprint(run.Turns)
		if run.SubagentTurns > 0 {
			turns += fmt.Sprintf(" + %d sub", run.SubagentTurns)
		}
		var limits []string
		for _, hit := range run.LimitHits {
			if len(hit) < 3 {
				continue
			}
			var day, kind string
			var refused int
			if json.Unmarshal(hit[0], &day) != nil || json.Unmarshal(hit[1], &kind) != nil || json.Unmarshal(hit[2], &refused) != nil {
				continue
			}
			switch kind {
			case "five_hour":
				kind = "5-hour"
			case "seven_day":
				kind = "7-day"
			default:
				kind = strings.ReplaceAll(kind, "_", " ")
			}
			limits = append(limits, fmt.Sprintf("%s  %-6s  %d refused", day, kind, refused))
		}
		d.Runs = append(d.Runs, AgentRun{
			Name: runName(run.Title, run.Session), Engine: run.Engine, Project: run.Project,
			TokensIn: shortCount(run.TokensIn), TokensOut: shortCount(run.TokensOut), TokensCached: shortCount(run.TokensCached),
			Tools: pairCounts(run.Tools), Subagents: pairCounts(run.Subagents), Age: Age(run.Last, f.NowUTC),
			Where: where, ParentName: parent, First: runTime(run.First), Last: runTime(run.Last),
			Models: pairCounts(run.Models), Origin: run.Origin, Turns: run.Turns, TurnsText: turns,
			APIErrors: run.APIErrors, Limits: limits,
		})
	}
	return d
}

func runName(title, session string) string {
	if title != "" {
		return title
	}
	if len(session) > 8 {
		session = session[:8]
	}
	return "session " + session
}

func runTime(value string) string {
	if value == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02T15:04:05", value)
	if err != nil {
		return ""
	}
	return t.UTC().Format("2006-01-02 15:04 UTC")
}

func pairCounts(pairs [][]json.RawMessage) string {
	var items []string
	for _, pair := range pairs {
		if len(pair) < 2 {
			continue
		}
		var label string
		var count int64
		if json.Unmarshal(pair[0], &label) == nil && json.Unmarshal(pair[1], &count) == nil {
			items = append(items, fmt.Sprintf("%s %d", label, count))
		}
	}
	return strings.Join(items, " · ")
}
