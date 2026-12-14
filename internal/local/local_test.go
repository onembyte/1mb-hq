package local

import (
	"reflect"
	"sort"
	"testing"
	"testing/fstest"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

func file(text string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(text)} }

const table = "## Steps\n\n| # | Step | Done when | Status |\n|---|---|---|---|\n"

// workspace is an invented methodical workspace: two projects with gates, one without a manifest, one archived,
// a folder that is not a project and a hidden one.
func workspace() fstest.MapFS {
	return fstest.MapFS{
		"work/tools/notes/project.yaml": file("name: notes\ncategory: tools\nstatus: active\nsummary: A notes app\ntest: none\n"),
		"work/tools/notes/PLAN.md": file("# Plan: notes\n\n" + table +
			"| 1 | Write the parser | it parses | done 2026-12-01 |\n" +
			"| 2 | Add search | it finds | done 2026-12-02 |\n" +
			"| 3 | Deploy to the shared box **(ask)** | the box serves /health | todo |\n"),
		"work/tools/cli/project.yaml": file("name: cli\ncategory: tools\nstatus: active\nsummary: A CLI\ntest: none\n"),
		"work/tools/cli/PLAN.md": file(table +
			"| 1 | Back up the data **(ask)** | a dated copy exists | todo |\n" +
			"| 2 | Migrate | rows match | blocked: waits on the vendor |\n" +
			"| 3 | Tidy | lint passes | doing |\n"),
		"work/tools/scratch/PLAN.md":    file(table + "| 1 | Try it | it runs | todo |\n"),
		"work/archive/old/project.yaml": file("name: old\ncategory: archive\nstatus: archived\nsummary: Old\ntest: none\n"),
		"work/archive/old/PLAN.md":      file(table + "| 1 | Delete it **(ask)** | gone | todo |\n"),
		"work/tools/vendor/README.md":   file("not a project\n"),
		"work/.hidden/x/PLAN.md":        file(table + "| 1 | Hidden **(ask)** | x | todo |\n"),
	}
}

func git(dir string) (board.CodeHealth, string, bool) {
	switch dir {
	case "work/tools/notes":
		return board.CodeHealth{Branch: "main", Dirty: 2, Ahead: 1, Upstream: true, Remote: true, LastCommit: "2026-12-03"}, "github.com/someone/notes", true
	case "work/tools/cli", "work/archive/old":
		return board.CodeHealth{Branch: "main", LastCommit: "2026-11-30"}, "", true
	}
	return board.CodeHealth{}, "", false
}

var now = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

func TestReadFillsTheProjectsView(t *testing.T) {
	f := Read(workspace(), []string{"work"}, git, now)
	if f.NowUTC != "2026-12-05T12:00:00" {
		t.Errorf("now %q", f.NowUTC)
	}
	if f.ProjectsView == nil {
		t.Fatal("no projects view")
	}
	var names []string
	for _, r := range f.ProjectsView.Rows {
		names = append(names, r.Project)
	}
	if want := []string{"archive/old", "tools/cli", "tools/notes", "tools/scratch"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("rows %v", names)
	}
	want := board.ProjectCounts{Active: 3, Archived: 1, Uncommitted: 1, Unpushed: 1, NoManifest: 1}
	if f.ProjectsView.Counts != want {
		t.Errorf("counts %+v", f.ProjectsView.Counts)
	}
	notes := f.ProjectsView.Rows[2]
	if notes.Dirty != 2 || notes.Unpushed != 1 || notes.LastCommit != "2026-12-03" || !reflect.DeepEqual(notes.Flags, []string{"uncommitted", "unpushed"}) ||
		notes.Folder != "/work/tools/notes" {
		t.Errorf("notes row %+v", notes)
	}
	if scratch := f.ProjectsView.Rows[3]; !reflect.DeepEqual(scratch.Flags, []string{"nomanifest"}) {
		t.Errorf("scratch row %+v", scratch)
	}
	if old := f.ProjectsView.Rows[0]; old.Archived == "" {
		t.Errorf("old row %+v", old)
	}

	d := board.Projects(f)
	repos := map[string]string{}
	for _, p := range d.Rows {
		repos[p.Project] = p.Repo
	}
	if repos["tools/notes"] != "github.com/someone/notes" || repos["tools/cli"] != "no remote" || repos["tools/scratch"] != "not git" {
		t.Errorf("repos %v", repos)
	}
}

func TestReadFillsTasksAndWhatWaitsOnYou(t *testing.T) {
	f := Read(workspace(), []string{"work"}, git, now)
	if f.Tasks.Open != 5 || f.Tasks.Doing != 1 {
		t.Errorf("tasks open %d doing %d", f.Tasks.Open, f.Tasks.Doing)
	}
	byName := map[string]board.TaskProject{}
	for _, p := range f.Tasks.Projects {
		byName[p.Project] = p
	}
	cli := byName["tools/cli"]
	if !cli.Active || cli.Done != 0 || cli.Doing != 1 || cli.Todo != 2 || len(cli.Open) != 3 || cli.Next == nil || cli.Next.ID != "1" {
		t.Errorf("cli %+v", cli)
	}
	if cli.Open[1].Status != "blocked" || cli.Open[1].Note != "blocked: waits on the vendor" || cli.Open[1].Line != 6 {
		t.Errorf("blocked step %+v", cli.Open[1])
	}
	if notes := byName["tools/notes"]; notes.Done != 2 || notes.Todo != 1 || notes.Open[0].Note != "the box serves /health" {
		t.Errorf("notes %+v", notes)
	}
	if old := byName["archive/old"]; old.Active {
		t.Errorf("an archived project is active: %+v", old)
	}

	var items []string
	for _, s := range board.Steps(f) {
		items = append(items, s.ItemID+" "+s.Text)
	}
	sort.Strings(items)
	want := []string{"tools/cli|PLAN.md|1 Back up the data", "tools/notes|PLAN.md|3 Deploy to the shared box"}
	if !reflect.DeepEqual(items, want) {
		t.Fatalf("waiting %v", items)
	}
	for _, w := range f.YourCall {
		if w.Project == "tools/notes" && w.Since != "2026-12-02" {
			t.Errorf("notes waits since %q", w.Since)
		}
	}
	if len(board.Tasks(f).Projects) != 3 {
		t.Errorf("the Tasks view shows %+v", board.Tasks(f).Projects)
	}
}

func TestReadAProjectFolderAsTheRoot(t *testing.T) {
	f := Read(workspace(), []string{"work/tools/notes"}, git, now)
	if len(f.ProjectsView.Rows) != 1 || f.ProjectsView.Rows[0].Project != "tools/notes" {
		t.Fatalf("rows %+v", f.ProjectsView.Rows)
	}
}

func TestReadSeveralRootsKeepsEachProjectOnce(t *testing.T) {
	f := Read(workspace(), []string{"work", "work/tools/notes", "missing"}, git, now)
	if len(f.ProjectsView.Rows) != 4 {
		t.Fatalf("rows %+v", f.ProjectsView.Rows)
	}
}

// The overview's Decisions tile counts every active project's DECISIONS.md, the newest file's last entry last.
func TestReadCountsTheDecisions(t *testing.T) {
	at := func(text string, day int) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(text), ModTime: time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)}
	}
	fsys := fstest.MapFS{
		"work/tools/notes/PLAN.md":      file(table + "| 1 | Build | tests pass | todo |\n"),
		"work/tools/notes/DECISIONS.md": at("# Decisions\n\n## D-001: One\n\n## D-002: Two\n", 4),
		"work/tools/cli/PLAN.md":        file(table + "| 1 | Build | tests pass | todo |\n"),
		"work/tools/cli/DECISIONS.md":   at("# Decisions\n\n## D-001: Flags\n", 5),
		"work/web/site/PLAN.md":         file(table + "| 1 | Build | tests pass | todo |\n"),
		"work/old/thing/project.yaml":   file("name: thing\nstatus: archived\n"),
		"work/old/thing/DECISIONS.md":   at("## D-001: Old\n", 6),
	}
	var got []string
	for _, d := range Read(fsys, []string{"work"}, git, now).Decisions {
		got = append(got, d.Project+" "+d.ID)
	}
	want := []string{"tools/notes D-001", "tools/notes D-002", "tools/cli D-001"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Projects kept straight in a folder, as in ~/code/shop, count too, labelled with that folder's name; a folder that
// is a project is still searched for projects below it.
func TestReadProjectsOneLevelDown(t *testing.T) {
	plan := file(table + "| 1 | Build | tests pass | todo |\n")
	fsys := fstest.MapFS{
		"code/shop/PLAN.md":         plan,
		"code/notes/project.yaml":   file("name: notes\nstatus: active\n"),
		"code/web/site/PLAN.md":     plan,
		"code/tools/PLAN.md":        plan,
		"code/tools/cli/PLAN.md":    plan,
		"code/empty/README.md":      file("nothing here\n"),
		"code/shop/src/app/PLAN.md": plan,
	}
	var got []string
	for _, row := range Read(fsys, []string{"code"}, git, now).ProjectsView.Rows {
		got = append(got, row.Project)
	}
	want := []string{"code/notes", "code/shop", "code/tools", "tools/cli", "web/site"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
