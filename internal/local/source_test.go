package local

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// sourceDisk is one invented computer: local_test's workspace moved to w/, where agentHome's sessions work.
func sourceDisk() fstest.MapFS {
	disk := agentHome()
	for name, f := range workspace() {
		disk["w/"+strings.TrimPrefix(name, "work/")] = f
	}
	return disk
}

func source(disk fstest.MapFS) Source {
	return Source{FS: disk, Roots: []string{"w"}, Git: git,
		Agents: Agents{ClaudeHome: "h/.claude", CodexHome: "h/.codex", Alive: alive, Host: "laptop", Days: 7},
		Now:    func() time.Time { return now }}
}

func TestSourceReadsTheWholeFeed(t *testing.T) {
	f, err := source(sourceDisk()).Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if f.NowUTC != "2026-12-05T12:00:00" || f.ProjectsView == nil || len(f.ProjectsView.Rows) != 4 || len(f.YourCall) == 0 {
		t.Fatalf("projects %+v, waiting %+v", f.ProjectsView, f.YourCall)
	}
	live := f.Agents.LiveAgents
	if len(live) != 3 || live[0].Session.Project != "tools/notes" || live[2].Engine != "Codex" || live[2].Session.Project != "tools/cli" {
		t.Fatalf("live %+v", live)
	}
	if len(f.Agents.Runs) == 0 || len(f.Budget.Daily) == 0 || len(f.Budget.ClaudeRate) != 8 {
		t.Errorf("runs %d, budget %+v", len(f.Agents.Runs), f.Budget)
	}
}

func TestPlaceNamesTheProjectAFolderIsIn(t *testing.T) {
	place := placeIn(find(sourceDisk(), []string{"w"}))
	for cwd, want := range map[string]string{
		"/w/tools/notes":          "tools/notes",
		"/w/tools/notes/":         "tools/notes",
		"/w/tools/notes/src/deep": "tools/notes",
		"/w/tools/notesbook":      "notesbook",
		"/elsewhere/scratch":      "scratch",
		"/":                       "",
		"":                        "",
	} {
		if got := place(cwd); got != want {
			t.Errorf("%q: got %q, want %q", cwd, got, want)
		}
	}
}

func TestAFirstRunWithNothingOnDisk(t *testing.T) {
	s := Source{FS: fstest.MapFS{}, Roots: []string{"home/someone/somewhere"}, Git: git,
		Agents: Agents{ClaudeHome: "home/someone/.claude", CodexHome: "home/someone/.codex", Alive: alive, Days: 7},
		Now:    func() time.Time { return now }}
	f, err := s.Read(context.Background())
	if err != nil || f.NowUTC == "" || f.ProjectsView == nil || len(f.ProjectsView.Rows) != 0 || len(f.Agents.LiveAgents) != 0 {
		t.Fatalf("err %v, feed %+v", err, f)
	}
}

func TestSourceStopsWhenAskedTo(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := source(sourceDisk()).Read(ctx); err == nil {
		t.Error("a cancelled read returned a feed")
	}
}
