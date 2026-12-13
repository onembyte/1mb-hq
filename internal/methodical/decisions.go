package methodical

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// BoardAnswer is a gate answered on the board, as one entry of the project's DECISIONS.md: in the
// skill's own form, so an agent reads it with the other decisions before it crosses the gate.
type BoardAnswer struct {
	ID         string // the entry's number, such as D-013
	Step       string // the step's ID in the plan
	StepText   string
	File       string // the plan file, PLAN.md
	Decision   string // approve, disapprove or answer
	Text       string // the typed answer
	Who        string
	At         time.Time
	Supersedes string // the step's earlier board answer, if any
}

const whenLayout = "2006-01-02 15:04 -0700"

var (
	decisionHeading = regexp.MustCompile(`(?m)^## D-(\d+)\b`)
	boardHeading    = regexp.MustCompile(`^## (D-\d+): Step (\S+) (approved|disapproved|answered) on the board$`)
	boardWho        = regexp.MustCompile(`^- Who and when: (.*), (\d{4}-\d\d-\d\d \d\d:\d\d [+-]\d{4}), on the board\.$`)
	boardWords      = regexp.MustCompile(`in the person's words: "(.*)"\. It is their instruction for that step\.$`)
	boardSupersedes = regexp.MustCompile(`^- Supersedes: (D-\d+)\.$`)
)

// DecisionIDs lists the "## D-N" headings in order, as written.
func DecisionIDs(text string) []string {
	var out []string
	for _, m := range decisionHeading.FindAllStringSubmatch(text, -1) {
		out = append(out, "D-"+m[1])
	}
	return out
}

// NextDecision is the number after the highest "## D-N" heading, at least three digits wide; D-001 in a file
// without any.
func NextDecision(text string) string {
	highest, width := 0, 3
	for _, m := range decisionHeading.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		if n > highest {
			highest = n
		}
		width = max(width, len(m[1]))
	}
	return fmt.Sprintf("D-%0*d", width, highest+1)
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// BoardEntry renders an answer as a DECISIONS.md entry, ending with a newline.
func BoardEntry(a BoardAnswer) string {
	step := oneLine(strings.ReplaceAll(a.StepText, "**", ""))
	var verb, what string
	switch a.Decision {
	case "approve":
		verb = "approved"
		what = fmt.Sprintf("approve step %s of %s, %q. An approval covers this step only.", a.Step, a.File, step)
	case "disapprove":
		verb = "disapproved"
		what = fmt.Sprintf("disapprove step %s of %s, %q. The step is not done.", a.Step, a.File, step)
	default:
		verb = "answered"
		what = fmt.Sprintf("the answer to step %s of %s, %q, in the person's words: \"%s\". It is their instruction for that step.",
			a.Step, a.File, step, oneLine(a.Text))
	}
	supersedes := "none"
	if a.Supersedes != "" {
		supersedes = a.Supersedes
	}
	return fmt.Sprintf("## %s: Step %s %s on the board\n\n- Who and when: %s, %s, on the board.\n- What: %s\n"+
		"- Why: not given on the board.\n- Rejected: none.\n- Supersedes: %s.\n",
		a.ID, a.Step, verb, oneLine(a.Who), a.At.Format(whenLayout), what, supersedes)
}

// BoardAnswers reads the board's entries from a DECISIONS.md: the newest for each step, by step ID. Decisions not
// made on the board are not read.
func BoardAnswers(text string) map[string]BoardAnswer {
	out := map[string]BoardAnswer{}
	var current *BoardAnswer
	keep := func() {
		if current != nil && !current.At.IsZero() {
			out[current.Step] = *current
		}
		current = nil
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, " \r")
		if strings.HasPrefix(line, "## ") {
			keep()
			if m := boardHeading.FindStringSubmatch(line); m != nil {
				decision := map[string]string{"approved": "approve", "disapproved": "disapprove", "answered": "answer"}[m[3]]
				current = &BoardAnswer{ID: m[1], Step: m[2], Decision: decision}
			}
			continue
		}
		if current == nil {
			continue
		}
		if m := boardWho.FindStringSubmatch(line); m != nil {
			if when, err := time.Parse(whenLayout, m[2]); err == nil {
				current.Who, current.At = m[1], when
			}
		} else if m := boardWords.FindStringSubmatch(line); m != nil && current.Decision == "answer" {
			current.Text = m[1]
		} else if m := boardSupersedes.FindStringSubmatch(line); m != nil {
			current.Supersedes = m[1]
		}
	}
	keep()
	return out
}
