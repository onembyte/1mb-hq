package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

type started struct{ folder, engine string }

// projectsTab opens Projects on the fixture feed, every project with a folder on this computer, at the given width.
func projectsTab(t *testing.T, start StartSession, width int) Model {
	t.Helper()
	f := answerFeed(t)
	for i := range f.ProjectsView.Rows {
		f.ProjectsView.Rows[i].Folder = "/home/someone/src/" + f.ProjectsView.Rows[i].Name
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second).WithStart(start)
	next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
	next, _ = next.(Model).Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	for m.tab != 4 {
		m, _ = press(m, "right")
	}
	return m
}

func plainView(m Model) string { return ansi.Strip(m.View().Content) }

func selectedProject(m Model) board.ProjectData { return m.visibleProjects()[m.projectSelected] }

// o asks which agent to start; c starts Claude Code and x starts Codex in the project's folder, in a new window.
func TestOpenInProjectsAsksThenStarts(t *testing.T) {
	for _, width := range []int{160, 80} {
		for key, engine := range map[string]string{"c": "Claude Code", "x": "Codex"} {
			var got []started
			start := func(_ context.Context, folder, engine string) (string, error) {
				got = append(got, started{folder, engine})
				return "Opened " + engine + " in a new Terminal window.", nil
			}
			m := projectsTab(t, start, width)
			project := selectedProject(m)
			m, cmd := press(m, "o")
			if cmd != nil {
				t.Fatalf("%d: o started something before the choice", width)
			}
			view := plainView(m)
			for _, want := range []string{"Open a session in " + project.Project, "c Claude Code", "x Codex", "esc cancel"} {
				if !strings.Contains(view, want) {
					t.Fatalf("%d: the choice lacks %q:\n%s", width, want, view)
				}
			}
			m, cmd = press(m, key)
			if cmd == nil {
				t.Fatalf("%d %s: nothing started", width, key)
			}
			next, _ := m.Update(cmd())
			m = next.(Model)
			if len(got) != 1 || got[0] != (started{"/home/someone/src/" + project.Name, engine}) {
				t.Fatalf("%d %s: start got %+v", width, key, got)
			}
			view = plainView(m)
			if !strings.Contains(view, "Opened "+engine+" in a new Terminal window.") || strings.Contains(view, "esc cancel") {
				t.Fatalf("%d %s: result absent or the choice stayed:\n%s", width, key, view)
			}
		}
	}
}

// While the choice waits, esc cancels it and other keys do nothing: the selection stays where o found it.
func TestOpenInProjectsCancels(t *testing.T) {
	called := false
	start := func(context.Context, string, string) (string, error) { called = true; return "", nil }
	m := projectsTab(t, start, 160)
	before := plainView(m)
	selected := m.projectSelected
	m, _ = press(m, "o")
	m, cmd := press(m, "down")
	if cmd != nil || m.projectSelected != selected || !strings.Contains(plainView(m), "esc cancel") {
		t.Fatalf("down moved during the choice:\n%s", plainView(m))
	}
	m, cmd = press(m, "esc")
	if cmd != nil || called || plainView(m) != before {
		t.Fatalf("esc did not cancel:\n%s", plainView(m))
	}
}

func TestOpenInProjectsErrorShowsItsSentence(t *testing.T) {
	start := func(context.Context, string, string) (string, error) {
		return "", errors.New("Its folder is not on this computer.")
	}
	m, _ := press(projectsTab(t, start, 80), "o")
	m, cmd := press(m, "c")
	next, _ := m.Update(cmd())
	if view := plainView(next.(Model)); !strings.Contains(view, "Its folder is not on this computer.") {
		t.Fatalf("error sentence absent:\n%s", view)
	}
}

// The sentence belongs to the project it was asked for: moving away clears it, and a late answer never shows.
func TestOpenInProjectsAnswerForAnotherProjectNeverShows(t *testing.T) {
	start := func(context.Context, string, string) (string, error) {
		return "Opened Codex in a new Terminal window.", nil
	}
	m, _ := press(projectsTab(t, start, 160), "o")
	m, cmd := press(m, "x")
	m, _ = press(m, "down")
	next, _ := m.Update(cmd())
	m, _ = press(next.(Model), "up")
	if strings.Contains(plainView(m), "Opened Codex") {
		t.Fatalf("a late answer shows:\n%s", plainView(m))
	}
}

// o works with the details open; in the search box it is a letter; without a start it does nothing.
func TestOpenInProjectsElsewhere(t *testing.T) {
	start := func(context.Context, string, string) (string, error) {
		return "Opened Codex in a new Terminal window.", nil
	}
	m, _ := press(projectsTab(t, start, 160), "enter")
	if !m.projectDetails {
		t.Fatal("details did not open")
	}
	if m, _ = press(m, "o"); !strings.Contains(plainView(m), "x Codex") {
		t.Fatalf("o with the details open:\n%s", plainView(m))
	}
	m, _ = press(projectsTab(t, start, 160), "/")
	m, cmd := press(m, "o")
	if cmd != nil || strings.Contains(plainView(m), "x Codex") || m.projectInput.Value() != "o" {
		t.Fatalf("o in the search box: %q\n%s", m.projectInput.Value(), plainView(m))
	}
	m = projectsTab(t, nil, 160)
	before := plainView(m)
	if m, cmd := press(m, "o"); cmd != nil || plainView(m) != before {
		t.Fatalf("a board without a start changed:\n%s", plainView(m))
	}
}

// The bar names o at every width and with the details open.
func TestProjectsBarNamesOpen(t *testing.T) {
	for _, width := range []int{160, 80} {
		for _, key := range []string{"", "enter"} {
			m := projectsTab(t, nil, width)
			if key != "" {
				m, _ = press(m, key)
			}
			if view := plainView(m); !strings.Contains(view, "o open") || !strings.Contains(view, "q quit") {
				t.Errorf("%d %q: bar lacks o open or q quit:\n%s", width, key, view)
			}
		}
	}
}

// A project whose folder nobody named, as a board server may leave it: o says so at once instead of offering a choice.
func TestOpenInProjectsWithoutAFolder(t *testing.T) {
	called := false
	start := func(context.Context, string, string) (string, error) { called = true; return "", nil }
	f := answerFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second).WithStart(start)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	next, _ = next.(Model).Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	for m.tab != 4 {
		m, _ = press(m, "right")
	}
	m, cmd := press(m, "o")
	if view := plainView(m); cmd != nil || called || strings.Contains(view, "esc cancel") || !strings.Contains(view, "Its folder is not on this computer.") {
		t.Fatalf("o without a folder:\n%s", view)
	}
}

// A long project name gives way in the choice, never the keys.
func TestOpenInProjectsChoiceFitsALongName(t *testing.T) {
	f := answerFeed(t)
	for i := range f.ProjectsView.Rows {
		f.ProjectsView.Rows[i].Folder = "/home/someone/src/x"
		f.ProjectsView.Rows[i].Project = "research/a-very-long-project-name-that-keeps-going-" + f.ProjectsView.Rows[i].Name
	}
	start := func(context.Context, string, string) (string, error) { return "", nil }
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second).WithStart(start)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	next, _ = next.(Model).Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	for m.tab != 4 {
		m, _ = press(m, "right")
	}
	m, _ = press(m, "o")
	view := plainView(m)
	for _, want := range []string{"Open a session in research/a-very", "…", "c Claude Code", "x Codex", "esc cancel"} {
		if !strings.Contains(view, want) {
			t.Fatalf("the choice lacks %q:\n%s", want, view)
		}
	}
}
