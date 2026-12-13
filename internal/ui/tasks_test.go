package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func TestRenderTasksFixture(t *testing.T) {
	d := board.Tasks(answerFeed(t))
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		frame := renderTasks(d, 0, 0, 0, size[0], size[1], "live")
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
		for _, want := range []string{"Projects with open steps", "ops/board", "Phase 2 — Storage", "your call", "in progress", "to do", "up/down project", "pgdn/pgup steps", "left/right view", "a answer", "q quit"} {
			if !strings.Contains(plain, want) {
				t.Errorf("%v lacks %q", size, want)
			}
		}
		if strings.Contains(plain, "Hidden inactive") || strings.Contains(plain, "Hidden archive") {
			t.Errorf("%v showed filtered steps", size)
		}
	}
	wide := strings.Split(ansi.Strip(renderTasks(d, 0, 0, 0, 160, 46, "live")), "\n")
	if !strings.Contains(wide[2], "Projects with open steps") || !strings.Contains(wide[2], "ops/board") || !strings.Contains(wide[2], " ") {
		t.Errorf("wide boxes missing: %q", wide[2])
	}
	if strings.Count(wide[3], "━") != 10 {
		t.Errorf("progress bar has %d cells", strings.Count(wide[3], "━"))
	}
	narrow := strings.Split(ansi.Strip(renderTasks(d, 0, 0, 0, 80, 24, "live")), "\n")
	if !strings.Contains(narrow[2], "Projects with open steps") || !strings.Contains(narrow[9], "ops/board") {
		t.Errorf("stacked boxes missing: %q / %q", narrow[2], narrow[9])
	}
}

func TestTasksLongTextTruncates(t *testing.T) {
	d := board.Tasks(answerFeed(t))
	d.Projects[0].Steps[0].Text = strings.Repeat("long text ", 30)
	plain := ansi.Strip(renderTasks(d, 0, 0, 0, 80, 24, "live"))
	if !strings.Contains(plain, "long text") || !strings.Contains(plain, "…") {
		t.Fatal("long step was not truncated with an ellipsis")
	}
}

func TestTasksKeysAndScrolling(t *testing.T) {
	f := answerFeed(t)
	for i := 0; i < 60; i++ {
		f.Tasks.Projects[1].Open = append(f.Tasks.Projects[1].Open, board.TaskOpen{Line: 100 + i, Text: "Long step", Status: "todo", Section: "Phase 3 — Screens"})
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	if m.tab != 2 || m.taskSelected != 0 {
		t.Fatal("Tasks tab did not open")
	}
	m, _ = press(m, "pgdown")
	if m.taskStepOffset == 0 || !strings.Contains(ansi.Strip(m.View().Content), "Long step") {
		t.Fatal("page down did not scroll")
	}
	for range 30 {
		m, _ = press(m, "pgdown")
	}
	maxOffset := m.taskStepOffset
	m, _ = press(m, "ctrl+d")
	if m.taskStepOffset != maxOffset {
		t.Fatal("step scroll did not clamp")
	}
	m, _ = press(m, "pgup")
	if m.taskStepOffset >= maxOffset {
		t.Fatal("page up did not scroll")
	}
	m, _ = press(m, "ctrl+u")
	for range 30 {
		m, _ = press(m, "pgup")
	}
	if m.taskStepOffset != 0 {
		t.Fatal("scroll passed top")
	}
	m, _ = press(m, "pgdown")
	m, _ = press(m, "j")
	if m.taskSelected != 1 || m.taskStepOffset != 0 {
		t.Fatal("j did not change project and reset steps")
	}
	m, _ = press(m, "down")
	if m.taskSelected != 2 {
		t.Fatal("down did not change project")
	}
	m, _ = press(m, "down")
	if m.taskSelected != 2 {
		t.Fatal("project selection passed bottom")
	}
	m, _ = press(m, "up")
	m, _ = press(m, "k")
	m, _ = press(m, "k")
	if m.taskSelected != 0 {
		t.Fatal("project selection passed top")
	}
	m, _ = press(m, "a")
	if m.screen != answerScreen {
		t.Fatal("a did not open answer screen")
	}
	m, _ = press(m, "esc")
	if m.screen != overviewScreen || m.tab != 2 {
		t.Fatal("answer did not return to Tasks tab")
	}
	m, _ = press(m, "tab")
	if m.tab != 3 || !strings.Contains(m.View().Content, "Recent runs") {
		t.Fatal("tab did not move to Agents")
	}
}

func TestTasksProjectListScrollsToSelection(t *testing.T) {
	f := answerFeed(t)
	for i := 0; i < 12; i++ {
		f.Tasks.Projects = append(f.Tasks.Projects, board.TaskProject{Project: "web/extra" + string(rune('a'+i)), Active: true, Todo: 1, Open: []board.TaskOpen{{Text: "Extra step", Status: "todo"}}})
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	for range 14 {
		m, _ = press(m, "j")
	}
	if m.taskSelected != 14 || m.taskProjectOffset == 0 {
		t.Fatalf("selection/offset: %d/%d", m.taskSelected, m.taskProjectOffset)
	}
	plain := ansi.Strip(m.View().Content)
	if !strings.Contains(plain, m.taskData.Projects[14].Name) || strings.Contains(plain, "ops/board  ") {
		t.Fatal("selected project not visible after scrolling")
	}
}

func TestTasksEmpty(t *testing.T) {
	f := board.Feed{}
	d := board.Tasks(f)
	frame := ansi.Strip(renderTasks(d, 0, 0, 0, 80, 24, "live"))
	if !strings.Contains(frame, "No open steps in active projects.") {
		t.Fatal("empty message missing")
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "tab")
	m, _ = press(m, "j")
	m, _ = press(m, "pgdown")
	if m.taskSelected != 0 || m.taskStepOffset != 0 {
		t.Fatal("empty view moved")
	}
}

func TestTasksColumnsLineUpAndSectionsAreWords(t *testing.T) {
	d := board.TasksData{Projects: []board.TaskProjectData{
		{Name: "web/a-long-project-name", Done: 120, Total: 166, Open: 52,
			Steps: []board.TaskStepData{{Text: "S.1 first", Section: "Phase 0: arrival", State: "to do"},
				{Text: "S.2 second", Section: "Phase 0: arrival", State: "your call"}}},
		{Name: "ai/x", Done: 0, Total: 9, Open: 9, Steps: []board.TaskStepData{{ID: "2.3b", Text: "with an id", State: "to do"}}},
	}}
	columns := map[int]bool{}
	for _, row := range taskProjectLines(d, 60) {
		plain := ansi.Strip(fit(row, 56, ""))
		columns[strings.Index(plain, "━")] = true
	}
	if len(columns) != 1 {
		t.Fatalf("bars start in %d different columns", len(columns))
	}
	steps := taskStepLines(d.Projects[0])
	if got := ansi.Strip(fit(steps[0], 40, "")); !strings.HasPrefix(got, "Phase 0: arrival") {
		t.Fatalf("section line = %q", got)
	}
	if got := ansi.Strip(fit(steps[1], 40, "")); !strings.HasPrefix(got, "to do") {
		t.Fatalf("a project with no ids still pads an id column: %q", got)
	}
	if got := ansi.Strip(fit(taskStepLines(d.Projects[1])[0], 40, "")); !strings.HasPrefix(got, "2.3b ") {
		t.Fatalf("an id is not first: %q", got)
	}
}
