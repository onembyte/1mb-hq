package board

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Tile struct{ Name, Big, Sub string }
type WaitingItem struct{ Text, Age string }
type WaitingGroup struct {
	Project string
	Items   []WaitingItem
}
type RunningAgent struct{ Name, Project, Label, Tone, Age, Recap string }
type HealthHost struct{ Name, Status, Tone string }
type PhaseProgress struct {
	Title       string
	Done, Total int
	Next        string
	WaitsOnYou  bool
}
type OverviewData struct {
	Tiles   []Tile
	Waiting []WaitingGroup
	Running []RunningAgent
	Health  []HealthHost
	Phases  []PhaseProgress
	// NoProjects: the source sent its projects and found none, so a first run can say what it looks for.
	NoProjects bool
}

var links = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
var marks = regexp.MustCompile(`\*\*|__|\x60`)
var symbols = regexp.MustCompile(`[\x{2190}-\x{21ff}\x{2300}-\x{23ff}\x{2460}-\x{27bf}\x{2b00}-\x{2bff}\x{fe0f}\x{1f000}-\x{1faff}]`)

func Plain(s string) string {
	s = symbols.ReplaceAllString(s, "")
	s = marks.ReplaceAllString(s, "")
	s = links.ReplaceAllString(s, "$1")
	return strings.Join(strings.Fields(s), " ")
}

func Age(since, now string) string {
	parse := func(s string) (time.Time, error) {
		if len(s) > 19 {
			s = s[:19]
		}
		return time.Parse("2006-01-02T15:04:05", s)
	}
	b, err := parse(now)
	if err != nil {
		return ""
	}
	if len(since) == len("2006-01-02") {
		a, err := time.Parse("2006-01-02", since)
		if err != nil {
			return ""
		}
		year, month, day := b.Date()
		today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		days := int(today.Sub(a).Hours() / 24)
		if days <= 0 {
			return "today"
		}
		if days == 1 {
			return "1 day"
		}
		return fmt.Sprintf("%d days", days)
	}
	a, err := parse(since)
	if err != nil {
		return ""
	}
	minutes := int(math.Floor(b.Sub(a).Minutes()))
	if minutes < 1 {
		return "now"
	}
	if minutes < 60 {
		return fmt.Sprintf("%d min", minutes)
	}
	if minutes < 48*60 {
		return fmt.Sprintf("%d h", minutes/60)
	}
	return fmt.Sprintf("%d days", minutes/1440)
}

func Overview(f Feed) OverviewData {
	var d OverviewData
	hits := 0
	for _, hit := range f.Budget.ClaudeHits {
		if len(hit) > 2 {
			var n int
			if json.Unmarshal(hit[2], &n) == nil {
				hits += n
			}
		}
	}
	d.NoProjects = f.ProjectsView != nil && len(f.ProjectsView.Rows) == 0
	codex := codexReading(f)
	latest := "none"
	if len(f.Decisions) > 0 {
		last := f.Decisions[len(f.Decisions)-1]
		latest = "latest " + last.ID
		if last.Project != "" {
			latest += " in " + last.Project
		}
	}
	d.Tiles = []Tile{
		{"Waiting", fmt.Sprintf("%d step%s", len(f.YourCall), plural(len(f.YourCall))), "on your call"},
		{"Tasks", fmt.Sprintf("%d open", f.Tasks.Open), fmt.Sprintf("%d in progress", f.Tasks.Doing)},
		{"Agents", fmt.Sprintf("%d running", len(f.Agents.LiveAgents)), fmt.Sprintf("%d runs this week", len(f.Agents.Runs))},
		{"Limits", fmt.Sprintf("%d Claude refusals", hits), codex},
		{"Decisions", fmt.Sprintf("%d", len(f.Decisions)), latest},
	}
	waiting := append([]WaitingStep(nil), f.YourCall...)
	sort.SliceStable(waiting, func(i, j int) bool { return waiting[i].Since > waiting[j].Since })
	groups := map[string][]WaitingItem{}
	for _, w := range waiting {
		groups[w.Project] = append(groups[w.Project], WaitingItem{Plain(w.Task.Text), Age(w.Since, f.NowUTC)})
	}
	for name, items := range groups {
		d.Waiting = append(d.Waiting, WaitingGroup{name, items})
	}
	sort.Slice(d.Waiting, func(i, j int) bool {
		if len(d.Waiting[i].Items) == len(d.Waiting[j].Items) {
			return d.Waiting[i].Project < d.Waiting[j].Project
		}
		return len(d.Waiting[i].Items) > len(d.Waiting[j].Items)
	})
	d.Running = runningAgents(f)
	for _, h := range f.Fleet.Hosts {
		status, tone := "does not answer", "wait"
		if h.Reachable {
			status, tone = "answers", "ok"
		}
		d.Health = append(d.Health, HealthHost{h.Name, status, tone})
	}
	if len(f.Fleet.Hosts) == 0 {
		d.Health = codeHealth(f)
	}
	if len(f.Phases) == 0 {
		d.Phases = planProgress(f)
	}
	next := make(map[string]NextStep, len(f.Next))
	for _, n := range f.Next {
		next[n.Phase] = n
	}
	for _, p := range f.Phases {
		n, ok := next[p.Key]
		if !ok || len(p.Steps) == 0 {
			continue
		}
		done := 0
		for _, s := range p.Steps {
			if s.Status == "done" {
				done++
			}
		}
		if done == len(p.Steps) {
			continue
		}
		d.Phases = append(d.Phases, PhaseProgress{p.Title, done, len(p.Steps), strings.TrimSpace(n.Step.ID + " " + Plain(n.Step.Title)), n.WaitsOn != "" && n.WaitsOn != "team"})
	}
	return d
}

// codexReading is the Limits tile's Codex line: the longest window read, a week when there is one.
func codexReading(f Feed) string {
	rate := parseUsageRate(f.Budget.CodexRate, f.NowUTC, time.UTC)
	if len(rate.Windows) == 0 {
		return "no Codex reading"
	}
	window := rate.Windows[len(rate.Windows)-1]
	name := strings.TrimSuffix(window.Name, " window")
	if name == "7-day" {
		name = "week"
	}
	return fmt.Sprintf("Codex %s at %.0f%%", name, window.Used)
}

// codeHealth is the Health box without the server's hosts: the projects with work not yet committed or pushed, most first.
func codeHealth(f Feed) []HealthHost {
	if len(f.CodeHealth) == 0 {
		return nil
	}
	var out []HealthHost
	labels := make([]string, 0, len(f.CodeHealth))
	for label, h := range f.CodeHealth {
		if h.Dirty > 0 || h.Ahead > 0 {
			labels = append(labels, label)
		}
	}
	sort.Slice(labels, func(i, j int) bool {
		a, b := f.CodeHealth[labels[i]], f.CodeHealth[labels[j]]
		if a.Dirty+a.Ahead != b.Dirty+b.Ahead {
			return a.Dirty+a.Ahead > b.Dirty+b.Ahead
		}
		return labels[i] < labels[j]
	})
	for _, label := range labels {
		h := f.CodeHealth[label]
		var changes []string
		if h.Dirty > 0 {
			changes = append(changes, fmt.Sprintf("%d uncommitted", h.Dirty))
		}
		if h.Ahead > 0 {
			changes = append(changes, fmt.Sprintf("%d unpushed", h.Ahead))
		}
		out = append(out, HealthHost{label, strings.Join(changes, " · "), "wait"})
	}
	if len(out) == 0 {
		return []HealthHost{{"code", "all committed and pushed", "ok"}}
	}
	return out
}

// planProgress is the In progress box without the server's phases: each active plan with open steps, those with a step in
// progress first, then the most recently committed.
func planProgress(f Feed) []PhaseProgress {
	gates := map[string]int{}
	for _, w := range f.YourCall {
		gates[w.Project] = w.Task.Line
	}
	var projects []TaskProject
	for _, p := range f.Tasks.Projects {
		if p.Active && p.Next != nil {
			projects = append(projects, p)
		}
	}
	sort.SliceStable(projects, func(i, j int) bool {
		a, b := projects[i], projects[j]
		if (a.Doing > 0) != (b.Doing > 0) {
			return a.Doing > 0
		}
		return f.CodeHealth[a.Project].LastCommit > f.CodeHealth[b.Project].LastCommit
	})
	var out []PhaseProgress
	for _, p := range projects {
		line, gate := gates[p.Project]
		out = append(out, PhaseProgress{p.Project, p.Done, p.Done + p.Doing + p.Todo,
			strings.TrimSpace(p.Next.ID + " " + Plain(p.Next.Text)), gate && line == p.Next.Line})
	}
	return out
}
