package methodical

import (
	"reflect"
	"testing"
)

const plan = `# Plan: notes

## Goal

A notes app.

## Steps

Mark gates **(ask)**; use ` + "`todo`" + `, ` + "`doing`" + ` for status.

| # | Step | Done when | Status |
|---|---|---|---|
| 1 | Write the parser | ` + "`TestParse`" + ` passes | done 2026-12-01 |
| 2 | Add search | search finds a note by word | doing |
| 3 | Deploy to the shared box **(ask)** | the box serves /health | todo |
| 4 | Split a \| pipe | rows match | blocked: waits on the vendor |
| 5 | Drop the old importer | nothing imports it | dropped: D-002 |

## Risks

| # | Not | A | Step |
|---|---|---|---|
| 9 | a risk table | is not | read |
`

func TestParsePlanReadsTheStepsTable(t *testing.T) {
	got := ParsePlan(plan)
	want := []Step{
		{Line: 13, ID: "1", Text: "Write the parser", DoneWhen: "`TestParse` passes", Status: "done 2026-12-01", State: "done", Done: "2026-12-01", Section: "Steps"},
		{Line: 14, ID: "2", Text: "Add search", DoneWhen: "search finds a note by word", Status: "doing", State: "doing", Section: "Steps"},
		{Line: 15, ID: "3", Text: "Deploy to the shared box", DoneWhen: "the box serves /health", Status: "todo", State: "todo", Gate: true, Section: "Steps"},
		{Line: 16, ID: "4", Text: "Split a | pipe", DoneWhen: "rows match", Status: "blocked: waits on the vendor", State: "blocked", Section: "Steps"},
		{Line: 17, ID: "5", Text: "Drop the old importer", DoneWhen: "nothing imports it", Status: "dropped: D-002", State: "dropped", Section: "Steps"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestParsePlanStatesAndGates(t *testing.T) {
	text := "## Steps\n\n| # | Step | Done when | Status |\n|:-:|---|---|---|\n" +
		"| 1 | Plain (ask) gate | x | Doing |\n" +
		"| 2 | Odd status | x | someday |\n" +
		"| 3 | Done without a date | x | done |\n" +
		"| 4 | Short row |\n"
	got := ParsePlan(text)
	if len(got) != 4 {
		t.Fatalf("got %d steps: %+v", len(got), got)
	}
	if !got[0].Gate || got[0].Text != "Plain gate" || got[0].State != "doing" {
		t.Errorf("step 1: %+v", got[0])
	}
	if got[1].State != "todo" || got[1].Status != "someday" {
		t.Errorf("an unknown status is still open: %+v", got[1])
	}
	if got[2].State != "done" || got[2].Done != "" {
		t.Errorf("step 3: %+v", got[2])
	}
	if got[3].ID != "4" || got[3].Text != "Short row" || got[3].State != "todo" {
		t.Errorf("a short row: %+v", got[3])
	}
}

func TestParsePlanWithoutATable(t *testing.T) {
	if got := ParsePlan("# Plan\n\n- [ ] a checklist line\n"); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestWaitingIsTheFirstOpenStepWhenItIsAGate(t *testing.T) {
	steps := ParsePlan(plan)
	if _, ok := Waiting(steps); ok {
		t.Fatal("step 2 is in progress, so the gate after it does not wait yet")
	}
	steps[1].State = "done"
	steps[1].Done = "2026-12-02"
	got, ok := Waiting(steps)
	if !ok || got.ID != "3" {
		t.Fatalf("got %+v, %v", got, ok)
	}
	if since := WaitingSince(steps, got); since != "2026-12-02" {
		t.Fatalf("since %q", since)
	}
	if since := WaitingSince(steps[2:], steps[2]); since != "" {
		t.Fatalf("a first step waits since %q", since)
	}
}

func TestParseManifest(t *testing.T) {
	got := ParseManifest("# the manifest\nname: notes\ncategory: tools\nstatus: active\nsummary: \"A notes app: small\"\ntest: go test ./...\n")
	want := Manifest{Name: "notes", Category: "tools", Status: "active", Summary: "A notes app: small", Test: "go test ./...", OK: true}
	if got != want {
		t.Fatalf("got %+v", got)
	}
	if m := ParseManifest("name: x\n"); m.OK {
		t.Fatalf("a manifest without category and status passed: %+v", m)
	}
}
