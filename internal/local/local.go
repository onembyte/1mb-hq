// Package local reads methodical projects from the computer the board runs on into the same
// feed sections a board server fills, so the views need no second shape. A project is a folder holding PLAN.md or
// project.yaml: a root itself, a folder straight in a root (its category is the root's name), or
// <root>/<category>/<project>; folders starting with a dot are skipped.
// It reads through an fs.FS and a git function, so tests use an in-memory workspace and never the real disk.
package local

import (
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/methodical"
)

// Git returns a project's git state and its remote's short name; ok is false outside a repository.
type Git func(dir string) (health board.CodeHealth, remote string, ok bool)

type project struct {
	dir, category, name string
}

func (p project) label() string {
	if p.category == "" {
		return p.name
	}
	return p.category + "/" + p.name
}

// Read builds a feed from the projects under roots, given as fs paths without a leading slash.
func Read(fsys fs.FS, roots []string, git Git, now time.Time) board.Feed {
	var f board.Feed
	f.NowUTC = now.UTC().Format("2006-01-02T15:04:05")
	f.ProjectsView = &board.ProjectsView{}
	f.CodeHealth = map[string]board.CodeHealth{}
	for _, p := range find(fsys, roots) {
		readProject(fsys, p, git, &f)
	}
	sort.SliceStable(f.Decisions, func(i, j int) bool { return f.Decisions[i].At.Before(f.Decisions[j].At) })
	return f
}

func isProject(fsys fs.FS, dir string) bool {
	for _, name := range []string{"PLAN.md", "project.yaml"} {
		if info, err := fs.Stat(fsys, path.Join(dir, name)); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func subdirs(fsys fs.FS, dir string) []string {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, e.Name())
		}
	}
	return out
}

func find(fsys fs.FS, roots []string) []project {
	seen := map[string]bool{}
	var out []project
	add := func(p project) {
		if !seen[p.dir] {
			seen[p.dir] = true
			out = append(out, p)
		}
	}
	for _, root := range roots {
		root = path.Clean(strings.TrimPrefix(root, "/"))
		if isProject(fsys, root) {
			category := path.Base(path.Dir(root))
			if category == "." || category == "/" {
				category = ""
			}
			add(project{dir: root, category: category, name: path.Base(root)})
			continue
		}
		parent := path.Base(root)
		if parent == "." || parent == "/" {
			parent = ""
		}
		for _, category := range subdirs(fsys, root) {
			// A project kept straight in the root, as in ~/code/shop, takes the root's name as its category.
			if dir := path.Join(root, category); isProject(fsys, dir) {
				add(project{dir: dir, category: parent, name: category})
			}
			for _, name := range subdirs(fsys, path.Join(root, category)) {
				if dir := path.Join(root, category, name); isProject(fsys, dir) {
					add(project{dir: dir, category: category, name: name})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].label() < out[j].label() })
	return out
}

func readProject(fsys fs.FS, p project, git Git, f *board.Feed) {
	label := p.label()
	var manifest methodical.Manifest
	if data, err := fs.ReadFile(fsys, path.Join(p.dir, "project.yaml")); err == nil {
		manifest = methodical.ParseManifest(string(data))
	}
	var steps []methodical.Step
	if data, err := fs.ReadFile(fsys, path.Join(p.dir, "PLAN.md")); err == nil {
		steps = methodical.ParsePlan(string(data))
	}
	archived := manifest.Status == "archived" || p.category == "archive"
	// A project without a manifest still has a plan, so it counts as active, flagged "nomanifest".
	active := !archived && (manifest.Status == "active" || !manifest.OK)

	health, remote, isGit := git(p.dir)
	counts := &f.ProjectsView.Counts
	row := board.ProjectRow{Project: label, Category: p.category, Name: p.name, LastCommit: health.LastCommit,
		Folder: "/" + p.dir, Dirty: health.Dirty, Unpushed: health.Ahead}
	if archived {
		row.Archived = "archived"
		counts.Archived++
	} else {
		counts.Active++
	}
	if !manifest.OK {
		row.Flags = append(row.Flags, "nomanifest")
		counts.NoManifest++
	}
	if health.Dirty > 0 {
		row.Flags = append(row.Flags, "uncommitted")
		counts.Uncommitted++
	}
	if health.Ahead > 0 {
		row.Flags = append(row.Flags, "unpushed")
		counts.Unpushed++
	}
	f.ProjectsView.Rows = append(f.ProjectsView.Rows, row)
	f.Outside.Projects.Rows = append(f.Outside.Projects.Rows, board.OutsideProject{Category: p.category, Name: p.name,
		Status: manifest.Status, Git: isGit, GitHub: remote})
	if isGit {
		f.CodeHealth[label] = health
	}

	tasks := board.TaskProject{Project: label, Active: active}
	for _, s := range steps {
		switch s.State {
		case "done":
			tasks.Done++
			continue
		case "dropped":
			continue
		case "doing":
			tasks.Doing++
		default:
			tasks.Todo++
		}
		note := s.DoneWhen
		if s.State == "blocked" {
			note = s.Status
		}
		tasks.Open = append(tasks.Open, board.TaskOpen{Line: s.Line, ID: s.ID, Text: s.Text, Status: s.State,
			Note: note, Section: s.Section})
	}
	if len(tasks.Open) > 0 {
		next := tasks.Open[0]
		tasks.Next = &next
	}
	f.Tasks.Projects = append(f.Tasks.Projects, tasks)
	if !active {
		return
	}
	decisionsName := path.Join(p.dir, "DECISIONS.md")
	decisions, decisionsErr := fs.ReadFile(fsys, decisionsName)
	if decisionsErr == nil {
		var changed time.Time
		if info, err := fs.Stat(fsys, decisionsName); err == nil {
			changed = info.ModTime()
		}
		for _, id := range methodical.DecisionIDs(string(decisions)) {
			f.Decisions = append(f.Decisions, board.Decision{ID: id, Project: label, At: changed})
		}
	}
	f.Tasks.Open += len(tasks.Open)
	f.Tasks.Doing += tasks.Doing
	if w, ok := gate(label, steps); ok {
		f.YourCall = append(f.YourCall, w)
		// An answer given on the board shows on its step until the agent acts on it.
		item := board.ItemID(w)
		if answer, ok := methodical.BoardAnswers(string(decisions))[stepKey(item)]; decisionsErr == nil && ok {
			if f.Answers == nil {
				f.Answers = map[string]board.AnswerRecord{}
			}
			f.Answers[item] = board.AnswerRecord{Answer: &board.Answer{Item: item, Decision: answer.Decision,
				Text: answer.Text, At: answer.At.UTC().Format("2006-01-02T15:04:05"), By: answer.Who}}
		}
	}
}
