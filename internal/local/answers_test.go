package local

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

const gatePlan = `# Plan

| # | Step | Done when | Status |
|---|---|---|---|
| 1 | Build it | tests pass | done 2026-12-04 |
| 2 | Deploy to staging **(ask)** | it answers | todo |
| 3 | Tell people | a note | todo |
`

const someDecisions = `# Decisions

## D-001: Use SQLite

- Who and when: Someone, 2026-12-01
- What: SQLite.
- Why: one file.
- Rejected: none.
- Supersedes: none
`

// gateWorkspace is an invented root with one project waiting at its gate.
func gateWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"w/tools/notes/PLAN.md":      file(gatePlan),
		"w/tools/notes/DECISIONS.md": file(someDecisions),
	}
}

// appendTo appends into the map, as one write, and counts the writes.
func appendTo(fsys fstest.MapFS, writes *int) func(string, []byte) error {
	return func(name string, data []byte) error {
		*writes++
		if fsys[name] == nil {
			fsys[name] = &fstest.MapFile{}
		}
		fsys[name].Data = append(fsys[name].Data, data...)
		return nil
	}
}

var answeredAt = time.Date(2026, 12, 5, 10, 41, 0, 0, time.FixedZone("", 2*3600))

func answers(fsys fstest.MapFS, writes *int) Answers {
	return Answers{FS: fsys, Roots: []string{"w"}, Append: appendTo(fsys, writes), Who: "Someone",
		Now: func() time.Time { return answeredAt }}
}

func waitingItem(t *testing.T, fsys fstest.MapFS) string {
	t.Helper()
	f := Read(fsys, []string{"w"}, git, now)
	if len(f.YourCall) != 1 {
		t.Fatalf("waiting %+v", f.YourCall)
	}
	return board.ItemID(f.YourCall[0])
}

func TestAnApprovalIsAppendedAsTheNextDecision(t *testing.T) {
	fsys, writes := gateWorkspace(), 0
	item := waitingItem(t, fsys)
	if err := answers(fsys, &writes).Send(context.Background(), item, "approve", ""); err != nil {
		t.Fatal(err)
	}
	got := string(fsys["w/tools/notes/DECISIONS.md"].Data)
	want := someDecisions + `
## D-002: Step 2 approved on the board

- Who and when: Someone, 2026-12-05 10:41 +0200, on the board.
- What: approve step 2 of PLAN.md, "Deploy to staging". An approval covers this step only.
- Why: not given on the board.
- Rejected: none.
- Supersedes: none.
`
	if got != want || writes != 1 {
		t.Fatalf("%d writes, file:\n%s", writes, got)
	}
	if string(fsys["w/tools/notes/PLAN.md"].Data) != gatePlan {
		t.Error("the plan changed")
	}
}

func TestTheBoardShowsTheAnswerAndALaterOneSupersedesIt(t *testing.T) {
	fsys, writes := gateWorkspace(), 0
	item := waitingItem(t, fsys)
	a := answers(fsys, &writes)
	if err := a.Send(context.Background(), item, "disapprove", ""); err != nil {
		t.Fatal(err)
	}
	if err := a.Send(context.Background(), item, "answer", "go, but  use the small box"); err != nil {
		t.Fatal(err)
	}
	text := string(fsys["w/tools/notes/DECISIONS.md"].Data)
	if !strings.Contains(text, "## D-003: Step 2 answered on the board") || !strings.Contains(text, "- Supersedes: D-002.") {
		t.Errorf("decisions:\n%s", text)
	}
	f := Read(fsys, []string{"w"}, git, now)
	record, ok := f.Answers[item]
	if !ok || record.Answer == nil || record.Answer.Decision != "answer" || record.Answer.Text != "go, but use the small box" ||
		record.Answer.By != "Someone" || record.Answer.At != "2026-12-05T08:41:00" || record.Answer.Item != item {
		t.Fatalf("answers %+v", f.Answers)
	}
	if steps := board.Steps(f); len(steps) != 1 || steps[0].Answer == nil {
		t.Errorf("the step does not show its answer: %+v", steps)
	}
}

func TestAProjectWithoutDecisionsGetsTheFile(t *testing.T) {
	fsys, writes := gateWorkspace(), 0
	delete(fsys, "w/tools/notes/DECISIONS.md")
	if err := answers(fsys, &writes).Send(context.Background(), waitingItem(t, fsys), "approve", ""); err != nil {
		t.Fatal(err)
	}
	if got := string(fsys["w/tools/notes/DECISIONS.md"].Data); !strings.HasPrefix(got, "# Decisions\n\n## D-001: Step 2 approved on the board\n") || writes != 1 {
		t.Fatalf("%d writes:\n%s", writes, got)
	}
}

func TestNothingIsWrittenForAStepNoLongerWaiting(t *testing.T) {
	for name, tc := range map[string]struct {
		change           func(fstest.MapFS)
		decision, answer string
		item             string
	}{
		"step done": {change: func(f fstest.MapFS) {
			f["w/tools/notes/PLAN.md"] = file(strings.Replace(gatePlan, "| it answers | todo |", "| it answers | done 2026-12-05 |", 1))
		}, decision: "approve"},
		"project gone":   {change: func(f fstest.MapFS) { delete(f, "w/tools/notes/PLAN.md") }, decision: "approve"},
		"unknown item":   {item: "tools/notes|PLAN.md|9", decision: "approve"},
		"another file":   {item: "tools/notes|BUILD.md|2", decision: "approve"},
		"bad decision":   {decision: "maybe"},
		"empty answer":   {decision: "answer", answer: "   "},
		"malformed item": {item: "tools/notes", decision: "approve"},
		"outside a root": {item: "other/place|PLAN.md|2", decision: "approve"},
	} {
		fsys, writes := gateWorkspace(), 0
		item := waitingItem(t, fsys)
		if tc.item != "" {
			item = tc.item
		}
		if tc.change != nil {
			tc.change(fsys)
		}
		err := answers(fsys, &writes).Send(context.Background(), item, tc.decision, tc.answer)
		var notice interface{ Notice() string }
		if err == nil || !errors.As(err, &notice) || notice.Notice() == "" || writes != 0 {
			t.Errorf("%s: err %v, %d writes", name, err, writes)
		}
	}
}

func TestPreviewNamesTheEntryWithoutWriting(t *testing.T) {
	fsys, writes := gateWorkspace(), 0
	item := waitingItem(t, fsys)
	a := answers(fsys, &writes)
	ctx := context.Background()
	if got := a.Preview(ctx, item, "approve"); got != "adds D-002 to DECISIONS.md" || writes != 0 {
		t.Fatalf("got %q, %d writes", got, writes)
	}
	if err := a.Send(ctx, item, "approve", ""); err != nil {
		t.Fatal(err)
	}
	if got := a.Preview(ctx, item, "answer"); got != "adds D-003 to DECISIONS.md, superseding D-002" {
		t.Errorf("got %q", got)
	}
	delete(fsys, "w/tools/notes/DECISIONS.md")
	if got := a.Preview(ctx, item, "disapprove"); got != "creates DECISIONS.md with D-001" {
		t.Errorf("got %q", got)
	}
	for _, refused := range []struct{ item, decision string }{{item, "maybe"}, {"tools/notes|PLAN.md|9", "approve"}} {
		if got := a.Preview(ctx, refused.item, refused.decision); got != "" {
			t.Errorf("%v: got %q", refused, got)
		}
	}
	if writes != 1 {
		t.Errorf("%d writes", writes)
	}
}
