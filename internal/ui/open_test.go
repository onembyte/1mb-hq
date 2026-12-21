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

// sessionsTab opens the Sessions view on sessionFeed at the given width, with Alpha, session a, selected.
func sessionsTab(t *testing.T, jump JumpSession, width int) Model {
	t.Helper()
	f := sessionFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second).WithJump(jump)
	next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
	next, _ = next.(Model).Update(readMsg{feed: f, at: time.Now()})
	m, _ = press(next.(Model), "right")
	if m.tab != 1 {
		t.Fatal("Sessions tab absent")
	}
	return m
}

func shown(m Model) string { return ansi.Strip(m.View().Content) }

// o brings the selected session forward where it runs and says what happened, in the list at any width.
func TestOpenBringsTheSelectedSessionForward(t *testing.T) {
	for _, width := range []int{160, 80} {
		var got []board.LiveAgent
		jump := func(_ context.Context, a board.LiveAgent) (string, error) {
			got = append(got, a)
			return "Brought its Terminal tab to the front.", nil
		}
		m, cmd := press(sessionsTab(t, jump, width), "o")
		if cmd == nil {
			t.Fatalf("%d: o started nothing", width)
		}
		if !strings.Contains(shown(m), "Looking for its terminal.") {
			t.Fatalf("%d: no word while looking:\n%s", width, shown(m))
		}
		next, _ := m.Update(cmd())
		m = next.(Model)
		if len(got) != 1 || got[0].Session.Session != "a" || got[0].Session.PID != 48213 || got[0].Session.Host != "laptop" {
			t.Fatalf("%d: jump got %+v", width, got)
		}
		if view := shown(m); !strings.Contains(view, "Brought its Terminal tab to the front.") || strings.Contains(view, "Looking for its terminal.") {
			t.Fatalf("%d: result absent:\n%s", width, view)
		}
		if m.sessionQuestions || m.screen != overviewScreen {
			t.Fatalf("%d: o left the list", width)
		}
	}
}

func TestOpenFromTheQuestions(t *testing.T) {
	var got []string
	jump := func(_ context.Context, a board.LiveAgent) (string, error) {
		got = append(got, a.Session.Session)
		return "Opened it in a new Terminal window with claude attach.", nil
	}
	m, _ := press(sessionsTab(t, jump, 160), "enter")
	m, cmd := press(m, "o")
	if cmd == nil {
		t.Fatal("o in the questions started nothing")
	}
	next, _ := m.Update(cmd())
	m = next.(Model)
	if len(got) != 1 || got[0] != "a" || !m.sessionQuestions {
		t.Fatalf("jump got %v, questions %v", got, m.sessionQuestions)
	}
	if view := shown(m); !strings.Contains(view, "Opened it in a new Terminal window with claude attach.") || !strings.Contains(view, "o open") || !strings.Contains(view, "esc sessions") {
		t.Fatalf("result or bar absent:\n%s", view)
	}
}

func TestOpenErrorShowsItsSentence(t *testing.T) {
	jump := func(context.Context, board.LiveAgent) (string, error) {
		return "", errors.New("It runs on server, not on this computer.")
	}
	m, cmd := press(sessionsTab(t, jump, 80), "o")
	next, _ := m.Update(cmd())
	if view := shown(next.(Model)); !strings.Contains(view, "It runs on server, not on this computer.") {
		t.Fatalf("error sentence absent:\n%s", view)
	}
}

// The sentence belongs to the session it was asked for: moving away clears it, and a late answer never shows.
func TestOpenAnswerForAnotherSessionNeverShows(t *testing.T) {
	jump := func(context.Context, board.LiveAgent) (string, error) {
		return "Brought its Terminal tab to the front.", nil
	}
	m, cmd := press(sessionsTab(t, jump, 160), "o")
	m, _ = press(m, "down")
	if strings.Contains(shown(m), "Looking for its terminal.") {
		t.Fatalf("the word stayed on another session:\n%s", shown(m))
	}
	next, _ := m.Update(cmd())
	m = next.(Model)
	if strings.Contains(shown(m), "Brought its Terminal tab") {
		t.Fatalf("a late answer shows on another session:\n%s", shown(m))
	}
	m, _ = press(m, "up")
	if strings.Contains(shown(m), "Brought its Terminal tab") {
		t.Fatalf("a late answer shows back on its session:\n%s", shown(m))
	}
}

func TestOpenWithoutAJumpOrASessionDoesNothing(t *testing.T) {
	m := sessionsTab(t, nil, 160)
	before := shown(m)
	if m, cmd := press(m, "o"); cmd != nil || shown(m) != before {
		t.Fatalf("a board without a jump changed:\n%s", shown(m))
	}
	called := false
	jump := func(context.Context, board.LiveAgent) (string, error) { called = true; return "", nil }
	m = NewModel(func(context.Context) (board.Feed, error) { return board.Feed{}, nil }, time.Second).WithJump(jump)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 160, Height: 30})
	next, _ = next.(Model).Update(readMsg{feed: board.Feed{}, at: time.Now()})
	m, _ = press(next.(Model), "right")
	if m, cmd := press(m, "o"); cmd != nil || called || strings.Contains(shown(m), "Looking for its terminal.") {
		t.Fatal("o with no session did something")
	}
}

// The bar names o in both modes. Where it does not fit, one key gives way, never the arrows: a answer in the list
// (a works from every view, and Overview names it), o open in the questions (enter on a chat question jumps too).
func TestSessionsBarNamesOpen(t *testing.T) {
	for _, questions := range []bool{false, true} {
		wide := ansi.Strip(sessionStatus(160, "live", questions))
		for _, want := range []string{"o open", "left/right view", "q quit"} {
			if !strings.Contains(wide, want) {
				t.Errorf("questions %v, 160: %q missing from %q", questions, want, wide)
			}
		}
	}
	narrow := ansi.Strip(sessionStatus(80, "live", false))
	for _, want := range []string{"up/down session", "enter questions", "o open", "left/right view", "q quit"} {
		if !strings.Contains(narrow, want) {
			t.Errorf("80: %q missing from %q", want, narrow)
		}
	}
	if strings.Contains(narrow, "a answer") {
		t.Errorf("80: a answer did not give way in %q", narrow)
	}
	if wide := ansi.Strip(sessionStatus(160, "live", false)); !strings.Contains(wide, "a answer") {
		t.Errorf("160: a answer missing from %q", wide)
	}
}
