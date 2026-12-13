package board

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func fixture(t *testing.T) Feed {
	t.Helper()
	f, err := os.Open("testdata/board.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	feed, err := Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return feed
}

func TestOverviewFixture(t *testing.T) {
	d := Overview(fixture(t))
	wantTiles := []Tile{
		{"Waiting", "3 steps", "on your call"},
		{"Tasks", "42 open", "5 in progress"},
		{"Agents", "2 running", "4 runs this week"},
		{"Limits", "3 Claude refusals", "Codex week at 63%"},
		{"Decisions", "2", "latest D-002"},
	}
	if len(d.Tiles) != len(wantTiles) {
		t.Fatalf("tiles: %+v", d.Tiles)
	}
	for i, want := range wantTiles {
		if d.Tiles[i] != want {
			t.Errorf("tile %d: got %+v, want %+v", i, d.Tiles[i], want)
		}
	}
	if len(d.Waiting) != 2 || d.Waiting[0].Project != "web/shop" || len(d.Waiting[0].Items) != 2 || d.Waiting[0].Items[0].Text != "Pick the payment provider (OK)" || d.Waiting[0].Items[0].Age != "today" || d.Waiting[0].Items[1].Age != "2 days" || d.Waiting[1].Items[0].Age != "18 days" {
		t.Errorf("waiting: %+v", d.Waiting)
	}
	if len(d.Running) != 2 || d.Running[0].Name != "shop-builder" || d.Running[0].Age != "3 min" || d.Running[1].Age != "2 h" || d.Running[1].Recap != "" {
		t.Errorf("running: %+v", d.Running)
	}
	if len(d.Health) != 2 || d.Health[0].Status != "answers" || d.Health[0].Tone != "ok" || d.Health[1].Status != "does not answer" || d.Health[1].Tone != "wait" {
		t.Errorf("health: %+v", d.Health)
	}
	if len(d.Phases) != 2 || d.Phases[0].Title != "Phase 2 — Storage" || d.Phases[0].Done != 1 || d.Phases[0].Total != 2 || d.Phases[0].Next != "2.3b Backups (OK)" || !d.Phases[0].WaitsOnYou || d.Phases[1].Next != "B.3 Routing" {
		t.Errorf("phases: %+v", d.Phases)
	}
}

func TestNullAndEmptyFeed(t *testing.T) {
	f, err := Decode(strings.NewReader(`{"now_utc":"2026-12-04T13:00:00","agents":{"live_agents":[{"session":{"name":"one","since":"2026-12-04T12:59:00"},"state":{"label":"working","tone":"doing"},"facts":null}]},"budget":{"codex_rate":null}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := Overview(f)
	if len(d.Waiting) != 0 || len(d.Health) != 0 || len(d.Phases) != 0 || d.Tiles[3].Sub != "no Codex reading" || d.Tiles[4].Sub != "none" || d.Running[0].Recap != "" || d.Running[0].Age != "1 min" {
		t.Fatalf("null feed: %+v", d)
	}
	if _, err := Decode(strings.NewReader("{")); err == nil {
		t.Fatal("bad JSON accepted")
	}
}

func TestPlainAndAge(t *testing.T) {
	if got := Plain("  **Read** [the docs](https://example.com) `now` ➜  "); got != "Read the docs now" {
		t.Fatalf("plain: %q", got)
	}
	for _, tc := range []struct{ since, want string }{{"2026-12-04", "today"}, {"2026-12-03", "1 day"}, {"2026-12-02", "2 days"}, {"2026-12-04T12:59:00", "1 min"}, {"2026-12-04T11:00:00", "2 h"}, {"2026-12-02T13:00:00", "2 days"}, {"bad", ""}} {
		if got := Age(tc.since, "2026-12-04T13:00:00"); got != tc.want {
			t.Errorf("Age(%q) = %q, want %q", tc.since, got, tc.want)
		}
	}
}

func TestWaitingOrderUsesGroupSizeThenProjectAndNewestFirst(t *testing.T) {
	f, err := Decode(strings.NewReader(`{"now_utc":"2026-12-04T13:00:00","your_call":[{"project":"b","since":"2026-12-01T13:00:00","task":{"text":"old"}},{"project":"a","since":"2026-12-02T13:00:00","task":{"text":"middle"}},{"project":"b","since":"2026-12-04T13:00:00","task":{"text":"new"}},{"project":"a","since":"2026-12-03T13:00:00","task":{"text":"recent"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	d := Overview(f)
	if len(d.Waiting) != 2 || d.Waiting[0].Project != "a" || d.Waiting[0].Items[0].Text != "recent" || d.Waiting[1].Project != "b" || d.Waiting[1].Items[0].Text != "new" {
		t.Fatalf("waiting order: %+v", d.Waiting)
	}
}

func TestStepsAndItemIDs(t *testing.T) {
	f := fixture(t)
	steps := Steps(f)
	if len(steps) != 3 {
		t.Fatalf("steps: %+v", steps)
	}
	if steps[0].Project != "web/shop" || steps[0].ID != "S.4" || steps[0].ItemID != "web/shop|PLAN.md|S.4" || steps[0].Text != "Pick the payment provider (OK)" || steps[0].Note != "two quotes in docs/" || steps[0].Age != "today" {
		t.Errorf("first step: %+v", steps[0])
	}
	if steps[1].ID != "" || steps[1].ItemID != "web/shop|PLAN.md|he2093034b7aa" || steps[1].Text != "Approve the launch copy" || steps[1].Age != "2 days" {
		t.Errorf("empty-id step: %+v", steps[1])
	}
	if steps[2].Answer == nil || steps[2].Answer.Decision != "approve" || steps[2].Answer.At != "2026-12-03T10:00:00" || steps[2].Answer.By != "laptop" {
		t.Errorf("answer: %+v", steps[2])
	}
	if ItemID(f.YourCall[1]) != steps[1].ItemID || steps[0].FullText != steps[0].Text {
		t.Fatal("item ID or full text mismatch")
	}
}

func TestStepsNewestFirst(t *testing.T) {
	f := fixture(t)
	f.YourCall[0].Since = "2026-12-01"
	steps := Steps(f)
	if steps[0].ID != "" || steps[1].ID != "S.4" {
		t.Fatalf("order: %+v", steps)
	}
}

func TestTasksFixture(t *testing.T) {
	d := Tasks(fixture(t))
	if len(d.Projects) != 3 {
		t.Fatalf("projects: %+v", d.Projects)
	}
	for i, name := range []string{"ops/board", "infra/relay", "web/shop"} {
		if d.Projects[i].Name != name {
			t.Errorf("project %d = %q, want %q", i, d.Projects[i].Name, name)
		}
	}
	hq := d.Projects[0]
	if hq.Done != 5 || hq.Total != 9 || hq.Open != 4 || hq.InProgress != 1 || len(hq.Steps) != 4 {
		t.Fatalf("hq totals: %+v", hq)
	}
	if hq.Steps[0].ID != "2.3b" || hq.Steps[0].Text != "Backups to the spare disk (OK)" || hq.Steps[0].Note != "Ask Sam before syncing" || hq.Steps[0].Section != "Phase 2 — Storage" || hq.Steps[0].State != "your call" {
		t.Errorf("waiting step: %+v", hq.Steps[0])
	}
	if hq.Steps[1].State != "in progress" || hq.Steps[1].Section != "Phase 2 — Storage" || hq.Steps[2].State != "to do" || hq.Steps[2].Section != "Phase 3 — Screens" || hq.Steps[3].State != "to do" || hq.Steps[3].Section != "" {
		t.Errorf("states/sections: %+v", hq.Steps)
	}
	if d.Projects[1].Done != 1 || d.Projects[1].Total != 3 || d.Projects[1].Open != 2 || d.Projects[1].InProgress != 0 {
		t.Errorf("relay totals: %+v", d.Projects[1])
	}
	if d.Projects[2].Steps[0].State != "your call" || d.Projects[2].Steps[1].State != "your call" {
		t.Errorf("shop states: %+v", d.Projects[2].Steps)
	}
}

func TestTasksMatchesRawLineAndText(t *testing.T) {
	f := fixture(t)
	f.YourCall[2].Task.Text = "Different text (OK)"
	d := Tasks(f)
	if d.Projects[0].Steps[0].State != "to do" {
		t.Fatalf("text mismatch matched: %+v", d.Projects[0].Steps[0])
	}
	f = fixture(t)
	f.YourCall[2].Task.Line++
	d = Tasks(f)
	if d.Projects[0].Steps[0].State != "to do" {
		t.Fatalf("line mismatch matched: %+v", d.Projects[0].Steps[0])
	}
}

// Without a board server (the local source), the overview's boxes come from the projects themselves.
func TestOverviewWithoutServer(t *testing.T) {
	raw := func(v any) json.RawMessage { data, _ := json.Marshal(v); return data }
	var f Feed
	f.NowUTC = "2026-12-05T10:41:00"
	f.CodeHealth = map[string]CodeHealth{
		"tools/notes": {Dirty: 2, Ahead: 1, LastCommit: "2026-12-05"},
		"tools/cli":   {LastCommit: "2026-12-04"},
		"web/shop":    {Dirty: 5, LastCommit: "2026-12-03"},
		"ops/backups": {Ahead: 3, LastCommit: "2026-11-20"},
	}
	open := func(line int, id, text string) *TaskOpen {
		return &TaskOpen{Line: line, ID: id, Text: text, Status: "todo"}
	}
	f.Tasks.Projects = []TaskProject{
		{Project: "ops/backups", Active: true, Done: 1, Todo: 1, Next: open(9, "2", "Restore drill")},
		{Project: "tools/cli", Active: true, Done: 1, Todo: 2, Next: open(7, "2", "Drop the old config format **(ask)**")},
		{Project: "tools/notes", Active: true, Done: 2, Todo: 2, Next: open(8, "3", "Deploy to staging")},
		{Project: "web/shop", Active: true, Done: 1, Doing: 1, Todo: 1, Next: open(6, "2", "Checkout flow")},
		{Project: "archive/old", Todo: 1, Next: open(5, "1", "Old work")},
		{Project: "tools/finished", Active: true, Done: 3},
	}
	var gate WaitingStep
	gate.Project, gate.File, gate.Since = "tools/cli", "PLAN.md", "2026-12-02"
	gate.Task.Line, gate.Task.ID, gate.Task.Text = 7, "2", "Drop the old config format **(ask)**"
	f.YourCall = []WaitingStep{gate}
	f.Budget.CodexRate = []json.RawMessage{raw("2026-12-05T10:30:00"), raw("plus"), raw(12.0), raw(300), raw(1765000000), raw(nil), raw(nil), raw(nil)}
	f.Decisions = append(f.Decisions, Decision{ID: "D-002", Project: "tools/cli"}, Decision{ID: "D-003", Project: "tools/notes"})

	d := Overview(f)
	wantTiles := []Tile{
		{"Waiting", "1 step", "on your call"},
		{"Tasks", "0 open", "0 in progress"},
		{"Agents", "0 running", "0 runs this week"},
		{"Limits", "0 Claude refusals", "Codex 5-hour at 12%"},
		{"Decisions", "2", "latest D-003 in tools/notes"},
	}
	for i, want := range wantTiles {
		if d.Tiles[i] != want {
			t.Errorf("tile %d: got %+v, want %+v", i, d.Tiles[i], want)
		}
	}
	wantHealth := []HealthHost{{"web/shop", "5 uncommitted", "wait"}, {"ops/backups", "3 unpushed", "wait"}, {"tools/notes", "2 uncommitted · 1 unpushed", "wait"}}
	if !reflect.DeepEqual(d.Health, wantHealth) {
		t.Errorf("health:\n got %+v\nwant %+v", d.Health, wantHealth)
	}
	wantPhases := []PhaseProgress{
		{"web/shop", 1, 3, "2 Checkout flow", false},
		{"tools/notes", 2, 4, "3 Deploy to staging", false},
		{"tools/cli", 1, 3, "2 Drop the old config format (ask)", true},
		{"ops/backups", 1, 2, "2 Restore drill", false},
	}
	if !reflect.DeepEqual(d.Phases, wantPhases) {
		t.Errorf("in progress:\n got %+v\nwant %+v", d.Phases, wantPhases)
	}

	f.CodeHealth = map[string]CodeHealth{"tools/cli": {LastCommit: "2026-12-04"}}
	if got := Overview(f).Health; !reflect.DeepEqual(got, []HealthHost{{"code", "all committed and pushed", "ok"}}) {
		t.Errorf("clean: %+v", got)
	}
	f.Budget.CodexRate[5], f.Budget.CodexRate[6] = raw(21.0), raw(10080)
	if got := Overview(f).Tiles[3].Sub; got != "Codex week at 21%" {
		t.Errorf("week: %q", got)
	}
}

// The overview knows when the source found no projects at all, so a first run can say what it looks for.
func TestOverviewKnowsWhenNoProjectsWereFound(t *testing.T) {
	f := Feed{ProjectsView: &ProjectsView{}}
	if !Overview(f).NoProjects {
		t.Error("an empty projects view")
	}
	if Overview(Feed{}).NoProjects {
		t.Error("a server that sends no projects view")
	}
	f.ProjectsView.Rows = []ProjectRow{{Project: "tools/notes"}}
	if Overview(f).NoProjects {
		t.Error("one project")
	}
}
