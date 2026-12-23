package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func TestRenderProjectsFixture(t *testing.T) {
	d := board.Projects(answerFeed(t))
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		frame := renderProjects(d, 0, 0, size[0], size[1], "live")
		lines := strings.Split(frame, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%v: %d lines", size, len(lines))
		}
		for i, line := range lines {
			if got := ansi.StringWidth(line); got != size[0] {
				t.Errorf("%v line %d width %d", size, i, got)
			}
		}
		plain := ansi.Strip(frame)
		commitHeader, barCells := "Last commit", 12
		if size[0] < 140 {
			commitHeader, barCells = "Committed", 6
		}
		for _, want := range []string{"Projects · 5 active, newest commit first", "Project", "Progress", commitHeader, "Changes", "sketchbook", "no checklist", "2 uncommitted · 1 unpushed", "up/down project", "pgdn/pgup page", "/ find", "f filter", "left/right view", "a answer", "q quit"} {
			if !strings.Contains(plain, want) {
				t.Errorf("%v lacks %q", size, want)
			}
		}
		if strings.Contains(plain, "archive/old") || strings.Contains(plain, "old  archive") {
			t.Errorf("%v showed archived project", size)
		}
		if size[0] == 160 && (!strings.Contains(plain, "Next step") || !strings.Contains(plain, "all done") || !strings.Contains(plain, "empty checklist") || !strings.Contains(plain, "Pick the payment provider (OK)")) {
			t.Error("wide view lacks next steps")
		}
		if size[0] == 80 && strings.Contains(plain, "Next step") {
			t.Error("narrow view retained Next step")
		}
		if !strings.Contains(lines[2], "Projects · 5 active") || !strings.Contains(ansi.Strip(lines[3]), "Project") {
			t.Errorf("%v title/header misplaced", size)
		}
		if strings.Count(ansi.Strip(lines[4]), "━") != barCells {
			t.Errorf("%v progress bar has %d cells", size, strings.Count(ansi.Strip(lines[4]), "━"))
		}
	}
}

func TestProjectsKeysAndScrolling(t *testing.T) {
	f := answerFeed(t)
	for i := 0; i < 50; i++ {
		f.ProjectsView.Rows = append(f.ProjectsView.Rows, board.ProjectRow{Project: fmt.Sprintf("web/extra%02d", i), Category: "web", Name: fmt.Sprintf("extra%02d", i), LastCommit: "2026-01-01"})
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	for range 4 {
		m, _ = press(m, "tab")
	}
	if m.tab != 4 || m.projectSelected != 0 {
		t.Fatal("Projects tab did not open")
	}
	m, _ = press(m, "pgdown")
	if m.projectSelected == 0 || m.projectOffset == 0 {
		t.Fatalf("page did not scroll: %d/%d", m.projectSelected, m.projectOffset)
	}
	before := m.projectSelected
	m, _ = press(m, "ctrl+d")
	if m.projectSelected <= before {
		t.Fatal("half page did not advance")
	}
	for range 100 {
		m, _ = press(m, "down")
	}
	if m.projectSelected != len(m.projectData.Rows)-1 || m.projectOffset == 0 || !strings.Contains(ansi.Strip(m.View().Content), "extra49") {
		t.Fatalf("bottom not visible: %d/%d", m.projectSelected, m.projectOffset)
	}
	m, _ = press(m, "f")
	if m.projectSelected != 0 || m.projectOffset != 0 {
		t.Fatal("filter change did not reset selection and scroll")
	}
	m, _ = press(m, "F")
	for range 100 {
		m, _ = press(m, "down")
	}
	m, _ = press(m, "j")
	if m.projectSelected != len(m.projectData.Rows)-1 {
		t.Fatal("selection passed bottom")
	}
	m, _ = press(m, "pgup")
	m, _ = press(m, "ctrl+u")
	for range 100 {
		m, _ = press(m, "up")
	}
	m, _ = press(m, "k")
	if m.projectSelected != 0 || m.projectOffset != 0 {
		t.Fatal("selection passed top")
	}
	m, _ = press(m, "a")
	if m.screen != answerScreen {
		t.Fatal("a did not open answer screen")
	}
	m, _ = press(m, "esc")
	if m.tab != 4 {
		t.Fatal("answer did not return to Projects")
	}
	m, _ = press(m, "tab")
	if m.tab != 5 || !strings.Contains(m.View().Content, "Claude Code limits") {
		t.Fatal("tab did not move to Usage")
	}
}

func TestProjectsEmptyStates(t *testing.T) {
	f := answerFeed(t)
	f.ProjectsView = nil
	plain := ansi.Strip(renderProjects(board.Projects(f), 0, 0, 80, 24, "live"))
	if !strings.Contains(plain, "This board does not send its project list yet.") {
		t.Fatal("missing field message absent")
	}
	f.ProjectsView = &board.ProjectsView{}
	plain = ansi.Strip(renderProjects(board.Projects(f), 0, 0, 80, 24, "live"))
	if !strings.Contains(plain, "No active projects.") || strings.Contains(plain, "does not send") {
		t.Fatal("empty project message absent")
	}
}

func TestProjectsSelectionAndResponsiveCutoff(t *testing.T) {
	d := board.Projects(answerFeed(t))
	selected := strings.Split(renderProjects(d, 0, 0, 160, 46, "live"), "\n")[4]
	unselected := strings.Split(renderProjects(d, 1, 0, 160, 46, "live"), "\n")[4]
	if selected == unselected || ansi.Strip(selected) != ansi.Strip(unselected) {
		t.Fatal("selection does not color the selected project line")
	}
	for _, tc := range []struct {
		width int
		next  bool
	}{{139, false}, {140, true}} {
		frame := ansi.Strip(renderProjects(d, 0, 0, tc.width, 24, "live"))
		if strings.Contains(frame, "Next step") != tc.next {
			t.Errorf("width %d: Next step presence differs from cutoff", tc.width)
		}
	}
}

func TestProjectsColumnsKeepTheirGapsAndRoom(t *testing.T) {
	d := board.ProjectsData{Known: true, Active: 1, Rows: []board.ProjectData{{
		Project: "lab/weather-forecast-panel", Name: "weather-forecast-panel", Category: "lab",
		HasChecklist: true, Done: 12, Total: 20, Next: "3.2 The map", LastCommit: "2026-12-04",
		Changes: "3 uncommitted · 2 unpushed"}}}
	for _, width := range []int{160, 80} {
		frame := ansi.Strip(renderProjects(d, 0, 0, width, 24, ""))
		if !strings.Contains(frame, "12/20 ") || strings.Contains(frame, "12/202026") {
			t.Fatalf("%d columns: the count runs into the date:\n%s", width, frame)
		}
		if !strings.Contains(frame, "weather-forecast-panel ") {
			t.Fatalf("%d columns: the name is cut:\n%s", width, frame)
		}
	}
	if frame := ansi.Strip(renderProjects(d, 0, 0, 160, 24, "")); !strings.Contains(frame, "3 uncommitted · 2 unpushed") {
		t.Fatalf("160 columns: the changes are cut:\n%s", frame)
	}
	if frame := ansi.Strip(renderProjects(board.ProjectsData{}, 0, 0, 160, 24, "")); strings.Contains(frame, "0 active") {
		t.Fatal("an unknown list shows a count")
	}
}

func projectsModel(t *testing.T) Model {
	t.Helper()
	f := answerFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Minute)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 160, Height: 46})
	m = next.(Model)
	for range 4 {
		m, _ = press(m, "tab")
	}
	return m
}

func TestProjectsFiltersAndSearch(t *testing.T) {
	m := projectsModel(t)
	for i, tc := range []struct {
		name, title string
		rows        []string
		absent      []string
	}{
		{"all", "Projects · 5 active, newest commit first", []string{"complete", "shop", "board", "sketchbook", "empty"}, nil},
		{"needs attention", "Projects · 3 of 5 · needs attention, newest commit first", []string{"complete", "shop", "board"}, []string{"sketchbook", "empty"}},
		{"your call", "Projects · 2 of 5 · your call, newest commit first", []string{"shop", "board"}, []string{"sketchbook", "complete", "empty"}},
		{"uncommitted", "Projects · 2 of 5 · uncommitted, newest commit first", []string{"complete", "board"}, []string{"sketchbook", "shop", "empty"}},
		{"unpushed", "Projects · 2 of 5 · unpushed, newest commit first", []string{"complete", "shop"}, []string{"sketchbook", "board", "empty"}},
		{"no manifest", "Projects · 1 of 5 · no manifest, newest commit first", []string{"sketchbook"}, []string{"complete", "shop", "board", "empty"}},
	} {
		if i > 0 {
			m, _ = press(m, "f")
		}
		plain := ansi.Strip(m.View().Content)
		if !strings.Contains(plain, tc.title) {
			t.Errorf("%s title: %s", tc.name, plain)
		}
		for _, name := range tc.rows {
			if !strings.Contains(plain, name) {
				t.Errorf("%s missing %s", tc.name, name)
			}
		}
		for _, name := range tc.absent {
			if strings.Contains(plain, "│ "+name+" ") {
				t.Errorf("%s contains %s", tc.name, name)
			}
		}
	}
	m, _ = press(m, "f")
	if m.projectFilter != 0 {
		t.Fatal("filter did not wrap")
	}
	m, _ = press(m, "F")
	if m.projectFilter != 5 {
		t.Fatal("reverse filter did not wrap")
	}
	m, _ = press(m, "F")
	m, _ = press(m, "/")
	searchLines := strings.Split(ansi.Strip(m.View().Content), "\n")
	if !strings.Contains(searchLines[3], "search  |") || !strings.Contains(searchLines[4], "Project") {
		t.Fatal("search line is not above the column header")
	}
	for _, key := range []string{"s", "h", "o", "p", "q", "a", "f", "/"} {
		m, _ = press(m, key)
	}
	if !m.projectSearching || m.projectInput.Value() != "shopqaf/" || !strings.Contains(ansi.Strip(m.View().Content), "0 of 5") {
		t.Fatalf("typing: %q", m.projectInput.Value())
	}
	for range 4 {
		m, _ = press(m, "backspace")
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "matching \"shop\"") {
		t.Fatal("search title did not narrow")
	}
	m, _ = press(m, "left")
	m, _ = press(m, "X")
	if m.projectInput.Value() != "shoXp" {
		t.Fatalf("cursor edit: %q", m.projectInput.Value())
	}
	m, _ = press(m, "right")
	m, _ = press(m, "backspace")
	if m.projectInput.Value() != "shoX" {
		t.Fatal("right/backspace edit failed")
	}
	m, _ = press(m, "enter")
	if m.projectSearching || !strings.Contains(ansi.Strip(m.View().Content), "search  shoX") {
		t.Fatal("enter did not keep search line")
	}
	m, _ = press(m, "/")
	m, _ = press(m, "esc")
	if m.projectSearching || m.projectInput.Value() != "" {
		t.Fatal("esc did not clear search")
	}
}

func TestProjectsSearchSelectionAndStatus(t *testing.T) {
	m := projectsModel(t)
	if !strings.Contains(ansi.Strip(m.View().Content), "/ find") || !strings.Contains(ansi.Strip(m.View().Content), "f filter") {
		t.Fatal("browse status keys missing")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "/")
	if m.projectSelected != 0 || m.projectOffset != 0 {
		t.Fatal("opening search did not reset selection")
	}
	m, _ = press(m, "down")
	if !m.projectSearching || m.projectSelected != 1 {
		t.Fatal("down left search mode or failed to move")
	}
	m, _ = press(m, "z")
	if m.projectSelected != 0 || m.projectOffset != 0 {
		t.Fatal("query change did not reset selection and scroll")
	}
	m, _ = press(m, "backspace")
	m, _ = press(m, "up")
	if m.projectSelected != 0 {
		t.Fatal("up failed while searching")
	}
	if plain := ansi.Strip(m.View().Content); !strings.Contains(plain, "type to find") || !strings.Contains(plain, "enter keep") || !strings.Contains(plain, "esc clear") {
		t.Fatal("typing status keys missing")
	}
	for _, key := range []string{"z", "z", "z"} {
		m, _ = press(m, key)
	}
	if plain := ansi.Strip(m.View().Content); !strings.Contains(plain, "No project matches.") || !strings.Contains(plain, "0 of 5") {
		t.Fatal("empty filtered result missing")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "f")
	m, _ = press(m, "right")
	m, _ = press(m, "left")
	if m.projectFilter != 1 || m.projectInput.Value() != "zzz" || !strings.Contains(ansi.Strip(m.View().Content), "No project matches.") {
		t.Fatal("view change lost filter or query")
	}
}

func TestProjectsBarSaysSearchOnlyForSessions(t *testing.T) {
	bar := ansi.Strip(projectStatus(200, "live"))
	if strings.Count(bar, "search") != 1 || !strings.Contains(bar, "s search") || !strings.Contains(bar, "/ find") {
		t.Errorf("the project filter and session Search need different words: %q", bar)
	}
}
