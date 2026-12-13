package ui

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func detailedProjectsModel(t *testing.T, width, height int) Model {
	t.Helper()
	f := answerFeed(t)
	f.Outside.Projects.Rows = []board.OutsideProject{{Category: "ai", Name: "complete", Status: "active", Owner: "Sam", Git: true, GitHub: "team/complete", Head: "abc123"}}
	f.CodeHealth = map[string]board.CodeHealth{"ai/complete": {Branch: "main", Ahead: 2, Behind: 1, LastCommit: "2026-12-04"}}
	f.DeployTargets = map[string][]string{"ai/complete": {"server"}}
	f.Railway = map[string][][]json.RawMessage{"ai/complete": {{json.RawMessage(`{"service":"front","status":"SUCCESS"}`), json.RawMessage(`0`)}}}
	f.Doctor = &map[string][]board.DoctorFinding{"ai/complete": {{Rule: "S7", Severity: "error", Message: "no CLAUDE.md or AGENTS.md"}, {Rule: "S8", Severity: "warn", Message: "check the project owner"}}}
	f.Tasks.Projects = append(f.Tasks.Projects, board.TaskProject{Project: "ai/complete", Done: 247, Doing: 3, Todo: 20, Next: &board.TaskOpen{Text: "Complete this long next step with a careful review of every deployment and finding before the release can proceed"}})
	f.YourCall = append(f.YourCall, board.WaitingStep{Project: "ai/complete"})
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Minute)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	m = next.(Model)
	for range 4 {
		m, _ = press(m, "tab")
	}
	return m
}

func TestProjectDetailsRenderAtBothWidths(t *testing.T) {
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		m := detailedProjectsModel(t, size[0], size[1])
		m, _ = press(m, "enter")
		if !m.projectDetails {
			t.Fatalf("%v: details did not open", size)
		}
		frame := m.View().Content
		lines := strings.Split(frame, "\n")
		plain := ansi.Strip(frame)
		if len(lines) != size[1] {
			t.Fatalf("%v: %d lines", size, len(lines))
		}
		for i, line := range lines {
			if ansi.StringWidth(line) != size[0] {
				t.Errorf("%v line %d width %d", size, i, ansi.StringWidth(line))
			}
		}
		for _, want := range []string{"Project details", "complete", "ai · active", "owner", "Sam", "repo", "team/complete", "branch", "main · ahead 2 · behind 1", "head", "abc123", "committed", "changes", "2 uncommitted", "your call", "progress", "247 of 270 done · 3 in progress", "next", "deploys", "server", "railway", "front  deployed = latest", "doctor", "1 error · 1 warning", "S7  no CLAUDE.md or AGENTS.md", "S8  check the project owner", "pgdn/pgup details", "enter close"} {
			if !strings.Contains(plain, want) {
				t.Errorf("%v missing %q", size, want)
			}
		}
		if size[0] == 160 {
			if !strings.Contains(plain, "Projects ·") || strings.Contains(plain, "Next step") {
				t.Errorf("wide list layout: %s", plain)
			}
		} else if strings.Contains(plain, "Progress") || strings.Contains(plain, "Project  ") {
			t.Errorf("narrow list remained: %s", plain)
		}
	}
}

func TestProjectDetailsKeysAndScroll(t *testing.T) {
	m := detailedProjectsModel(t, 80, 24)
	m, _ = press(m, "/")
	m, _ = press(m, "s")
	m, _ = press(m, "enter")
	if m.projectDetails || m.projectSearching || m.projectInput.Value() != "s" {
		t.Fatal("enter while searching opened details or lost query")
	}
	m, _ = press(m, "/")
	m, _ = press(m, "esc")
	m, _ = press(m, "enter")
	if !m.projectDetails {
		t.Fatal("enter did not open details")
	}
	m.projectData.Rows[0].Next = strings.Repeat("long next step ", 80)
	first := ansi.Strip(m.View().Content)
	if !strings.Contains(first, "more lines, pgdn") {
		t.Fatal("long details lack more line")
	}
	m, _ = press(m, "pgdown")
	if m.projectDetailOffset == 0 || m.projectSelected != 0 {
		t.Fatal("pgdown did not scroll details")
	}
	for range 50 {
		m, _ = press(m, "ctrl+d")
	}
	if strings.Contains(ansi.Strip(m.View().Content), "more lines, pgdn") {
		t.Fatal("details did not reach end")
	}
	atEnd := m.projectDetailOffset
	m, _ = press(m, "pgdown")
	if m.projectDetailOffset != atEnd {
		t.Fatal("details scrolled past end")
	}
	m, _ = press(m, "ctrl+u")
	if m.projectDetailOffset >= atEnd {
		t.Fatal("ctrl+u did not scroll")
	}
	m, _ = press(m, "pgup")
	if m.projectDetailOffset != 0 {
		t.Fatal("pgup did not return to the top")
	}
	m, _ = press(m, "down")
	if m.projectSelected != 1 || m.projectDetailOffset != 0 || !strings.Contains(ansi.Strip(m.View().Content), "shop") {
		t.Fatal("selection did not follow from top")
	}
	m, _ = press(m, "esc")
	if m.projectDetails {
		t.Fatal("esc did not close")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	if m.projectDetails {
		t.Fatal("enter did not close")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "right")
	if m.projectDetails || m.tab != 5 {
		t.Fatal("leaving view did not close details")
	}
}

func TestProjectDetailWrapAndColours(t *testing.T) {
	m := detailedProjectsModel(t, 80, 24)
	rows := projectDetailRows(m.projectData.Rows[0], 80)
	find := func(label string) int {
		for i, row := range rows {
			if len(row) > 0 && row[0].text == detailLabel(label) {
				return i
			}
		}
		return -1
	}
	next := find("next")
	if next < 0 || next+1 >= len(rows) || rows[next+1][0].text != strings.Repeat(" ", detailLabelWidth) {
		t.Fatal("next step did not wrap into the value column")
	}
	doctor := find("doctor")
	if doctor < 0 || rows[doctor][1].fg != "bad" || rows[doctor+1][1].fg != "bad" || rows[doctor+2][1].fg != "wait" {
		t.Fatalf("doctor tones: %+v", rows)
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "a")
	if m.projectDetails || m.screen != answerScreen {
		t.Fatal("answer screen did not close details")
	}
}

func TestProjectStatusSecondLineHasNoSecondLabel(t *testing.T) {
	if got := ansi.Strip(projectStatusMore(80)); strings.Contains(got, "HQ") {
		t.Fatalf("the second status line repeats the HQ label: %q", got)
	}
}
