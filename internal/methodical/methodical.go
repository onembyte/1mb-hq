// Package methodical reads the files the methodical skill keeps (skill/methodical): the steps table in PLAN.md and
// the project.yaml manifest. It is pure: text in, values out.
package methodical

import (
	"regexp"
	"strings"
)

// Step is one row of a plan's steps table (| # | Step | Done when | Status |).
type Step struct {
	Line     int    // 1-based line in PLAN.md
	ID       string // the # cell
	Text     string // the step, without its (ask) mark
	DoneWhen string
	Status   string // the status cell as written
	State    string // todo, doing, done, blocked or dropped; anything else reads as todo
	Done     string // the YYYY-MM-DD of a done step, when written
	Gate     bool   // marked (ask): the agent stops before it and asks the person
	Section  string // the heading above the table
}

// Open says whether the step is still to be done.
func (s Step) Open() bool { return s.State != "done" && s.State != "dropped" }

var (
	askMark   = regexp.MustCompile(`\s*(\*\*)?\(ask\)(\*\*)?`)
	separator = regexp.MustCompile(`^:?-+:?$`)
	doneDate  = regexp.MustCompile(`^done\s+(\d{4}-\d{2}-\d{2})\b`)
)

// ParsePlan returns the rows of every steps table in a plan, in order.
func ParsePlan(text string) []Step {
	var steps []Step
	section, inTable := "", false
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "|") {
			section, inTable = strings.TrimSpace(strings.TrimLeft(line, "#")), false
			continue
		}
		if !strings.HasPrefix(line, "|") {
			inTable = false
			continue
		}
		cells := splitRow(line)
		if !inTable {
			inTable = isStepsHeader(cells)
			continue
		}
		if isSeparator(cells) {
			continue
		}
		for len(cells) < 4 {
			cells = append(cells, "")
		}
		step := Step{Line: i + 1, ID: cells[0], DoneWhen: cells[2], Status: cells[3], Section: section}
		step.Gate = askMark.MatchString(cells[1])
		step.Text = strings.TrimSpace(askMark.ReplaceAllString(cells[1], ""))
		step.State, step.Done = state(cells[3])
		steps = append(steps, step)
	}
	return steps
}

func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	if strings.HasSuffix(line, "|") && !strings.HasSuffix(line, `\|`) {
		line = line[:len(line)-1]
	}
	var cells []string
	var cell strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cell.WriteByte('|')
			i++
		case line[i] == '|':
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteByte(line[i])
		}
	}
	return append(cells, strings.TrimSpace(cell.String()))
}

func isStepsHeader(cells []string) bool {
	want := []string{"#", "step", "done when", "status"}
	if len(cells) != len(want) {
		return false
	}
	for i, cell := range cells {
		if strings.ToLower(cell) != want[i] {
			return false
		}
	}
	return true
}

func isSeparator(cells []string) bool {
	for _, cell := range cells {
		if !separator.MatchString(cell) {
			return false
		}
	}
	return true
}

func state(status string) (string, string) {
	lower := strings.ToLower(strings.TrimSpace(status))
	if m := doneDate.FindStringSubmatch(lower); m != nil {
		return "done", m[1]
	}
	for _, s := range []string{"done", "doing", "todo", "blocked", "dropped"} {
		if lower == s || strings.HasPrefix(lower, s+":") || strings.HasPrefix(lower, s+" ") {
			return s, ""
		}
	}
	return "todo", ""
}

// Waiting returns the step that waits on the person: the first open step, when it is a gate. A gate further down
// does not wait yet, because the agent works the steps in order.
func Waiting(steps []Step) (Step, bool) {
	for _, s := range steps {
		if s.Open() {
			return s, s.Gate
		}
	}
	return Step{}, false
}

// WaitingSince is the date the last step before the waiting one was done, or "" when none says.
func WaitingSince(steps []Step, waiting Step) string {
	since := ""
	for _, s := range steps {
		if s.Line >= waiting.Line {
			break
		}
		if s.Done != "" {
			since = s.Done
		}
	}
	return since
}

// Manifest is a project's project.yaml: flat `key: value` lines.
type Manifest struct {
	Name, Category, Status, Summary, Test string
	OK                                    bool // name, category and status are all present
}

// ParseManifest reads the manifest's keys; unknown keys and comments are skipped.
func ParseManifest(text string) Manifest {
	var m Manifest
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		switch strings.TrimSpace(key) {
		case "name":
			m.Name = value
		case "category":
			m.Category = value
		case "status":
			m.Status = value
		case "summary":
			m.Summary = value
		case "test":
			m.Test = value
		}
	}
	m.OK = m.Name != "" && m.Category != "" && m.Status != ""
	return m
}
