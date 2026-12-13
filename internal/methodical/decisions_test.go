package methodical

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

var at = time.Date(2026, 12, 5, 10, 41, 30, 0, time.FixedZone("", 2*3600))

const decisions = `# Decisions

Number decisions and never edit them away; a changed decision is a new entry that supersedes the old one.

## D-001: Use SQLite

- Who and when: Someone, 2026-12-01
- What: SQLite.
- Why: one file.
- Rejected: Postgres, a server to run.
- Supersedes: none

## D-012: Keep the CLI flags short

- Who and when: Someone, 2026-12-02
- What: short flags.
- Why: typing.
- Rejected: none.
- Supersedes: none
`

func TestNextDecision(t *testing.T) {
	for text, want := range map[string]string{
		decisions:                      "D-013",
		"":                             "D-001",
		"# Decisions\n":                "D-001",
		"## D-099 — HQ style\n":        "D-100",
		"## D-0999: wide\n## D-7: x\n": "D-1000",
		"text D-500 in a line\n":       "D-001",
	} {
		if got := NextDecision(text); got != want {
			t.Errorf("%q: got %s, want %s", text, got, want)
		}
	}
}

func TestBoardEntryApprove(t *testing.T) {
	got := BoardEntry(BoardAnswer{ID: "D-013", Step: "4", StepText: "Deploy to the **staging** box **(ask)**",
		File: "PLAN.md", Decision: "approve", Who: "Someone", At: at})
	want := `## D-013: Step 4 approved on the board

- Who and when: Someone, 2026-12-05 10:41 +0200, on the board.
- What: approve step 4 of PLAN.md, "Deploy to the staging box (ask)". An approval covers this step only.
- Why: not given on the board.
- Rejected: none.
- Supersedes: none.
`
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestBoardEntryDisapproveAndAnswer(t *testing.T) {
	got := BoardEntry(BoardAnswer{ID: "D-014", Step: "4", StepText: "Deploy (ask)", File: "PLAN.md",
		Decision: "disapprove", Who: "Someone", At: at, Supersedes: "D-013"})
	if !strings.HasPrefix(got, "## D-014: Step 4 disapproved on the board\n") ||
		!strings.Contains(got, `- What: disapprove step 4 of PLAN.md, "Deploy (ask)". The step is not done.`) ||
		!strings.Contains(got, "- Supersedes: D-013.") {
		t.Errorf("disapprove:\n%s", got)
	}
	got = BoardEntry(BoardAnswer{ID: "D-015", Step: "2.1", StepText: "Pick a box (ask)", File: "PLAN.md",
		Decision: "answer", Text: "  use   the\n smaller box ", Who: "Some\nOne", At: at})
	if !strings.HasPrefix(got, "## D-015: Step 2.1 answered on the board\n") ||
		!strings.Contains(got, "- Who and when: Some One, 2026-12-05 10:41 +0200, on the board.") ||
		!strings.Contains(got, `- What: the answer to step 2.1 of PLAN.md, "Pick a box (ask)", in the person's words: "use the smaller box". It is their instruction for that step.`) {
		t.Errorf("answer:\n%s", got)
	}
}

func TestBoardAnswersReadsTheNewestPerStep(t *testing.T) {
	text := decisions + "\n" +
		BoardEntry(BoardAnswer{ID: "D-013", Step: "4", StepText: "Deploy (ask)", File: "PLAN.md", Decision: "disapprove", Who: "Someone", At: at}) + "\n" +
		BoardEntry(BoardAnswer{ID: "D-014", Step: "2.1", StepText: "Pick (ask)", File: "PLAN.md", Decision: "answer", Text: `say "eu", then go`, Who: "Other", At: at.Add(time.Hour)}) + "\n" +
		BoardEntry(BoardAnswer{ID: "D-015", Step: "4", StepText: "Deploy (ask)", File: "PLAN.md", Decision: "approve", Who: "Someone", At: at.Add(2 * time.Hour), Supersedes: "D-013"})
	got := BoardAnswers(text)
	want := map[string]BoardAnswer{
		"4":   {ID: "D-015", Step: "4", Decision: "approve", Who: "Someone", At: at.Add(2 * time.Hour), Supersedes: "D-013"},
		"2.1": {ID: "D-014", Step: "2.1", Decision: "answer", Text: `say "eu", then go`, Who: "Other", At: at.Add(time.Hour)},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for step, w := range want {
		g := got[step]
		// The entry keeps the time to the minute, as a person writes it.
		if g.ID != w.ID || g.Decision != w.Decision || g.Text != w.Text || g.Who != w.Who || !g.At.Equal(w.At.Truncate(time.Minute)) || g.Supersedes != w.Supersedes {
			t.Errorf("step %s: got %+v", step, g)
		}
	}
	if !reflect.DeepEqual(BoardAnswers(decisions), map[string]BoardAnswer{}) {
		t.Error("decisions not made on the board were read as board answers")
	}
}

func TestDecisionIDs(t *testing.T) {
	got := DecisionIDs(decisions + "\n## D-013 — Late\n\ntext D-500 in a line\n")
	if !reflect.DeepEqual(got, []string{"D-001", "D-012", "D-013"}) {
		t.Errorf("got %v", got)
	}
	if got := DecisionIDs("# Decisions\n"); len(got) != 0 {
		t.Errorf("none: %v", got)
	}
}
