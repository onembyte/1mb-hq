package board

import (
	"strings"
	"testing"
)

func TestProjectsFixture(t *testing.T) {
	f := fixture(t)
	if f.ProjectsView == nil || f.ProjectsView.Counts.Archived != 1 || f.ProjectsView.Counts.Uncommitted != 2 || f.ProjectsView.Counts.Unpushed != 2 || f.ProjectsView.Counts.NoManifest != 1 {
		t.Fatalf("project counts not decoded: %+v", f.ProjectsView)
	}
	d := Projects(f)
	if !d.Known || d.Active != 5 || len(d.Rows) != 5 {
		t.Fatalf("projects summary: %+v", d)
	}
	for i, name := range []string{"ai/complete", "web/shop", "ops/board", "lab/sketchbook", "research/empty"} {
		if d.Rows[i].Project != name {
			t.Errorf("row %d = %q, want %q", i, d.Rows[i].Project, name)
		}
	}
	complete := d.Rows[0]
	if complete.Name != "complete" || complete.Category != "ai" || !complete.HasChecklist || complete.Done != 2 || complete.Total != 2 || complete.Next != "all done" || complete.Changes != "2 uncommitted · 1 unpushed" {
		t.Errorf("complete: %+v", complete)
	}
	shop := d.Rows[1]
	if !shop.HasChecklist || shop.Done != 3 || shop.Total != 5 || shop.Next != "Pick the payment provider (OK)" || shop.Changes != "1 unpushed" || shop.LastCommit != "2026-12-04" {
		t.Errorf("shop: %+v", shop)
	}
	if d.Rows[2].Changes != "2 uncommitted" || d.Rows[3].HasChecklist || d.Rows[3].Next != "" || d.Rows[3].Changes != "" {
		t.Errorf("other rows: %+v", d.Rows)
	}
	if !d.Rows[4].HasChecklist || d.Rows[4].Next != "empty checklist" {
		t.Errorf("empty checklist row: %+v", d.Rows[4])
	}
}

func TestProjectsAbsentAndNull(t *testing.T) {
	for _, raw := range []string{`{}`, `{"projects_view":null}`} {
		f, err := Decode(strings.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		d := Projects(f)
		if d.Known || d.Active != 0 || len(d.Rows) != 0 {
			t.Fatalf("%s: %+v", raw, d)
		}
	}
}

func TestFilterProjects(t *testing.T) {
	rows := Projects(fixture(t)).Rows
	for _, tc := range []struct {
		filter, query string
		want          []string
	}{
		{"all", "", []string{"ai/complete", "web/shop", "ops/board", "lab/sketchbook", "research/empty"}},
		{"needs attention", "", []string{"ai/complete", "web/shop", "ops/board"}},
		{"your call", "", []string{"web/shop", "ops/board"}},
		{"uncommitted", "", []string{"ai/complete", "ops/board"}},
		{"unpushed", "", []string{"ai/complete", "web/shop"}},
		{"no manifest", "", []string{"lab/sketchbook"}},
		{"all", "  SHOP  ", []string{"web/shop"}},
		{"all", "  LAB/  ", []string{"lab/sketchbook"}},
		{"needs attention", "  WEB  ", []string{"web/shop"}},
	} {
		t.Run(tc.filter+"/"+tc.query, func(t *testing.T) {
			got := FilterProjects(rows, tc.filter, tc.query)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i].Project != tc.want[i] {
					t.Errorf("row %d = %q, want %q", i, got[i].Project, tc.want[i])
				}
			}
		})
	}
	if rows[0].WaitsOnYou != 0 || rows[1].WaitsOnYou != 2 || rows[2].WaitsOnYou != 1 {
		t.Fatalf("waiting counts: %+v", rows)
	}
	if len(rows[0].Flags) != 2 || len(rows[3].Flags) != 1 || rows[3].Flags[0] != "nomanifest" {
		t.Fatalf("flags: %+v", rows)
	}
}

func TestProjectsEmptyChecklist(t *testing.T) {
	f := fixture(t)
	f.Tasks.Projects = append(f.Tasks.Projects, TaskProject{Project: "lab/sketchbook"})
	d := Projects(f)
	if !d.Rows[3].HasChecklist || d.Rows[3].Next != "empty checklist" {
		t.Fatalf("empty checklist: %+v", d.Rows[3])
	}
}
