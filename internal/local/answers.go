package local

import (
	"context"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/methodical"
)

// AnswerError is an answer the board did not write; Notice says why, for the person.
type AnswerError struct{ notice string }

func (e AnswerError) Error() string  { return "answer not written: " + e.notice }
func (e AnswerError) Notice() string { return e.notice }

func refuse(notice string) error { return AnswerError{notice} }

// Answers writes a gate's answer into its project's DECISIONS.md, in the methodical skill's own form, so
// the agent finds it with the other decisions before it crosses the gate. It appends one entry with one write and
// never rewrites the file; it writes nothing unless the step is still the project's waiting gate.
type Answers struct {
	FS     fs.FS    // reads the projects, as Read does
	Roots  []string // the project roots, as Read gets them
	Append func(name string, data []byte) error
	Who    string
	Now    func() time.Time
}

// gate is a project's waiting step as the board shows it, if its plan stops at a gate.
func gate(label string, steps []methodical.Step) (board.WaitingStep, bool) {
	waiting, ok := methodical.Waiting(steps)
	if !ok {
		return board.WaitingStep{}, false
	}
	var w board.WaitingStep
	w.Project, w.File, w.Since = label, "PLAN.md", methodical.WaitingSince(steps, waiting)
	w.Task.Line, w.Task.ID, w.Task.Text, w.Task.Status, w.Task.Note = waiting.Line, waiting.ID, waiting.Text, waiting.State, waiting.DoneWhen
	return w, true
}

// stepKey is the step part of an item: the step's ID, or a digest of its text when it has none.
func stepKey(item string) string {
	parts := strings.SplitN(item, "|", 3)
	if len(parts) < 3 {
		return ""
	}
	return parts[2]
}

// target is where an answer to item goes: the step, checked to be still its project's waiting gate, and the
// DECISIONS.md entry it would take.
type target struct {
	name, existing, prefix string
	missing                bool
	step                   board.WaitingStep
	key, id, supersedes    string
}

func (a Answers) target(item string) (target, error) {
	parts := strings.SplitN(item, "|", 3)
	if len(parts) != 3 || parts[1] != "PLAN.md" {
		return target{}, refuse("the board does not know that step")
	}
	var dir string
	for _, p := range find(a.FS, a.Roots) {
		if p.label() == parts[0] {
			dir = p.dir
			break
		}
	}
	if dir == "" {
		return target{}, refuse("its project is no longer under the roots")
	}
	plan, err := fs.ReadFile(a.FS, path.Join(dir, "PLAN.md"))
	if err != nil {
		return target{}, refuse("its plan cannot be read")
	}
	w, ok := gate(parts[0], methodical.ParsePlan(string(plan)))
	if !ok || board.ItemID(w) != item {
		return target{}, refuse("that step is no longer waiting: its plan changed")
	}
	t := target{name: path.Join(dir, "DECISIONS.md"), step: w, key: stepKey(item)}
	existing, err := fs.ReadFile(a.FS, t.name)
	t.existing, t.missing = string(existing), err != nil
	switch {
	case t.missing:
		t.prefix = "# Decisions\n\n"
	case t.existing == "" || strings.HasSuffix(t.existing, "\n\n"):
	case strings.HasSuffix(t.existing, "\n"):
		t.prefix = "\n"
	default:
		t.prefix = "\n\n"
	}
	t.id = methodical.NextDecision(t.existing)
	if earlier, ok := methodical.BoardAnswers(t.existing)[t.key]; ok {
		t.supersedes = earlier.ID
	}
	return t, nil
}

func knownDecision(decision string) bool {
	return decision == "approve" || decision == "disapprove" || decision == "answer"
}

// Preview says which entry an answer would add, for the confirmation bar, without writing; empty when the answer
// would be refused, and Send then says why.
func (a Answers) Preview(_ context.Context, item, decision string) string {
	if !knownDecision(decision) {
		return ""
	}
	t, err := a.target(item)
	if err != nil {
		return ""
	}
	out := "adds " + t.id + " to DECISIONS.md"
	if t.missing {
		out = "creates DECISIONS.md with " + t.id
	}
	if t.supersedes != "" {
		out += ", superseding " + t.supersedes
	}
	return out
}

// Send writes the answer: decision is approve, disapprove or answer (with text).
func (a Answers) Send(_ context.Context, item, decision, text string) error {
	if !knownDecision(decision) {
		return refuse("the board does not know that choice")
	}
	if decision != "answer" {
		text = ""
	} else if strings.TrimSpace(text) == "" {
		return refuse("the answer is empty")
	}
	t, err := a.target(item)
	if err != nil {
		return err
	}
	answer := methodical.BoardAnswer{ID: t.id, Step: t.key, StepText: t.step.Task.Text, File: "PLAN.md",
		Decision: decision, Text: text, Who: a.Who, At: a.Now(), Supersedes: t.supersedes}
	if err := a.Append(t.name, []byte(t.prefix+methodical.BoardEntry(answer))); err != nil {
		return refuse("DECISIONS.md cannot be written")
	}
	return nil
}

// AppendFile appends data to the file at the fs path name (relative to /) with one write, creating it if missing.
func AppendFile(name string, data []byte) error {
	file, err := os.OpenFile("/"+name, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	n, err := file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil && n != len(data) {
		err = os.ErrClosed
	}
	return err
}
