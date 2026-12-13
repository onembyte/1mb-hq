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

func navigationModel(t *testing.T) Model {
	t.Helper()
	feed := answerFeed(t)
	for i := 0; i < 50; i++ {
		feed.Budget.ByProject = append(feed.Budget.ByProject, board.UsageProjectFeed{
			Project: fmt.Sprintf("extra/project-%02d", i), Sessions: 1, Turns: 2,
		})
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return next.(Model)
}

func TestHorizontalViewNavigation(t *testing.T) {
	m := navigationModel(t)
	for want := 1; want <= 5; want++ {
		m, _ = press(m, "right")
		if m.tab != want {
			t.Fatalf("right: view = %d, want %d", m.tab, want)
		}
	}
	m, _ = press(m, "down")
	if m.usageOffset != 1 {
		t.Fatal("Usage did not scroll")
	}
	m, _ = press(m, "right")
	if m.tab != 0 {
		t.Fatalf("right from Usage = %d, want Overview", m.tab)
	}
	m, _ = press(m, "left")
	if m.tab != 5 || m.usageOffset != 0 {
		t.Fatalf("left from Overview = view %d, offset %d", m.tab, m.usageOffset)
	}
	for want := 4; want >= 0; want-- {
		m, _ = press(m, "left")
		if m.tab != want {
			t.Fatalf("left: view = %d, want %d", m.tab, want)
		}
	}
	m, _ = press(m, "shift+tab")
	if m.tab != 5 {
		t.Fatalf("shift+tab from Overview = %d", m.tab)
	}
	m, _ = press(m, "tab")
	if m.tab != 0 {
		t.Fatalf("tab from Usage = %d", m.tab)
	}
}

func TestUsageStartsAtTopFromEitherSide(t *testing.T) {
	m := navigationModel(t)
	m, _ = press(m, "left")
	m, _ = press(m, "down")
	if m.usageOffset != 1 {
		t.Fatal("Usage did not scroll")
	}
	m, _ = press(m, "right")
	m, _ = press(m, "left")
	if m.usageOffset != 0 {
		t.Fatalf("entered Usage from Overview at %d", m.usageOffset)
	}
	m, _ = press(m, "down")
	m, _ = press(m, "left")
	m, _ = press(m, "right")
	if m.tab != 5 || m.usageOffset != 0 {
		t.Fatalf("entered Usage from Projects at view %d offset %d", m.tab, m.usageOffset)
	}
}

func TestVerticalArrowsStayWithinViews(t *testing.T) {
	m := navigationModel(t)
	for _, tc := range []struct {
		view     int
		selected func(Model) int
	}{
		{1, func(m Model) int { return m.sessionSelected }},
		{2, func(m Model) int { return m.taskSelected }},
		{3, func(m Model) int { return m.agentSelected }},
		{4, func(m Model) int { return m.projectSelected }},
		{5, func(m Model) int { return m.usageOffset }},
	} {
		m, _ = press(m, "right")
		if m.tab != tc.view {
			t.Fatalf("view = %d, want %d", m.tab, tc.view)
		}
		m, _ = press(m, "down")
		if got := tc.selected(m); got != 1 {
			t.Fatalf("view %d down = %d", tc.view, got)
		}
		m, _ = press(m, "up")
		if got := tc.selected(m); got != 0 || m.tab != tc.view {
			t.Fatalf("view %d up = %d, current view %d", tc.view, got, m.tab)
		}
	}
}

func TestAnswerArrowsRespectModes(t *testing.T) {
	m := navigationModel(t)
	for range 4 {
		m, _ = press(m, "right")
	}
	m, _ = press(m, "a")
	if m.screen != answerScreen || m.tab != 4 {
		t.Fatal("answer did not open from Projects")
	}
	m, _ = press(m, "right")
	if m.screen != answerScreen || m.tab != 4 {
		t.Fatal("right left browse mode")
	}
	m, _ = press(m, "left")
	if m.screen != overviewScreen || m.tab != 4 {
		t.Fatal("left did not return to Projects")
	}
	m, _ = press(m, "a")
	m, _ = press(m, "t")
	for _, key := range []string{"a", "b", "left", "x"} {
		m, _ = press(m, key)
	}
	if m.screen != answerScreen || m.mode != typingMode || m.input.Value() != "axb" {
		t.Fatalf("typed input = %q, screen %d mode %d", m.input.Value(), m.screen, m.mode)
	}
	m, _ = press(m, "right")
	m, _ = press(m, "y")
	if m.input.Value() != "axby" || m.screen != answerScreen || m.mode != typingMode {
		t.Fatal("right did not stay with typed text")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "a")
	if m.mode != confirmMode {
		t.Fatal("confirmation did not open")
	}
	for _, key := range []string{"left", "right", "up", "down"} {
		m, _ = press(m, key)
		if m.screen != answerScreen || m.mode != confirmMode || m.tab != 4 || m.selected != 0 {
			t.Fatalf("%s changed confirmation state", key)
		}
	}
}

func TestStatusBarsNameArrowKeys(t *testing.T) {
	for _, want := range []string{"up/down question", "enter answer", "esc sessions", "left/right view", "q quit"} {
		if !strings.Contains(ansi.Strip(sessionStatus(80, "", true)), want) {
			t.Errorf("80-column Sessions questions bar lacks %q", want)
		}
	}
	for _, tc := range []struct {
		name string
		bar  string
		want []string
	}{
		{"Overview", status(160, "live", false), []string{"left/right view", "a answer", "r refresh", "q quit"}},
		{"Sessions", sessionStatus(160, "live", false), []string{"up/down session", "enter questions", "left/right view", "a answer", "q quit"}},
		{"Sessions questions", sessionStatus(160, "live", true), []string{"up/down question", "enter answer", "esc sessions", "left/right view", "q quit"}},
		{"Tasks", taskStatus(160, "live"), []string{"up/down project", "pgdn/pgup steps", "left/right view", "a answer", "q quit"}},
		{"Agents", agentStatus(160, "live"), []string{"up/down run", "enter details", "left/right view", "q quit"}},
		{"Projects", projectStatus(160, "live"), []string{"up/down project", "pgdn/pgup page", "/ search", "f filter", "left/right view", "a answer", "q quit"}},
		{"Usage", usageStatus(160, "live"), []string{"up/down scroll", "pgdn/pgup page", "left/right view", "a answer", "q quit"}},
		{"Answer", answerStatus(160), []string{"up/down step", "enter choose", "left back", "q quit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bar := ansi.Strip(tc.bar)
			last := -1
			for _, want := range tc.want {
				pos := strings.Index(bar, want)
				if pos <= last {
					t.Errorf("missing or out of order %q in %q", want, bar)
				}
				last = pos
			}
			for _, forbidden := range []string{"tab", "j/k", "←", "→", "↑", "↓"} {
				if strings.Contains(bar, forbidden) {
					t.Errorf("bar contains %q: %q", forbidden, bar)
				}
			}
		})
	}
}
