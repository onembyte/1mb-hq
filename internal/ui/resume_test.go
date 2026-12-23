package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/onembyte/1mb-hq/internal/board"
)

func resumeSearch(t *testing.T, resume ResumeSession) Model {
	t.Helper()
	c := readerConversation()
	c.ID, c.CWD = "01234567-89ab-cdef-0123-456789abcdef", "/w/tools/notes"
	m := readerSearch(t, c, "invented", 0, 160, 12).WithResume(resume)
	m.searchResult.Hits[0].CWD = c.CWD
	return m
}

func resumeBar(m Model) string {
	rows := strings.Split(shown(m), "\n")
	return rows[len(rows)-1]
}

func TestResumeFromSearchAndReaderRunsInACommandWithATimeout(t *testing.T) {
	for _, reader := range []bool{false, true} {
		calls := 0
		var resumeCtx context.Context
		m := resumeSearch(t, func(ctx context.Context, id, cwd string) (string, error) {
			calls++
			resumeCtx = ctx
			if id != "01234567-89ab-cdef-0123-456789abcdef" || cwd != "/w/tools/notes" {
				t.Errorf("resume got %q, %q", id, cwd)
			}
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) > 15*time.Second || time.Until(deadline) < 14*time.Second {
				t.Error("resume did not get a 15 second timeout")
			}
			return "Opened it in a new Terminal window.", nil
		})
		if reader {
			m, _ = press(m, "enter")
		} else {
			m, _ = press(m, "down")
		}
		m, cmd := press(m, "o")
		if cmd == nil || calls != 0 || !strings.Contains(shown(m), "Looking for it.") {
			t.Fatalf("reader %v: resume did not defer its work or show progress", reader)
		}
		var second tea.Cmd
		m, second = press(m, "o")
		if second != nil || calls != 0 {
			t.Fatal("a second o started another command")
		}
		m, _ = searchUpdate(m, cmd())
		if calls != 1 || !strings.Contains(shown(m), "Opened it in a new Terminal window.") || strings.Contains(shown(m), "Looking for it.") {
			t.Fatalf("reader %v: result missing, calls %d", reader, calls)
		}
		if !errors.Is(resumeCtx.Err(), context.Canceled) {
			t.Fatal("command did not release the timeout")
		}
		_, next := press(m, "o")
		if next == nil {
			t.Fatal("a completed resume blocked the next request")
		}
	}
}

func TestResumeShowsAnErrorsSentenceInSearchAndReader(t *testing.T) {
	for _, reader := range []bool{false, true} {
		m := resumeSearch(t, func(context.Context, string, string) (string, error) {
			return "", errors.New("Its folder is gone: /w/tools/notes")
		})
		if reader {
			m, _ = press(m, "enter")
		} else {
			m, _ = press(m, "up")
		}
		m, cmd := press(m, "o")
		if cmd == nil {
			t.Fatal("resume command missing")
		}
		m, _ = searchUpdate(m, cmd())
		if !strings.Contains(shown(m), "Its folder is gone: /w/tools/notes") || strings.Contains(shown(m), "Looking for it.") {
			t.Fatal("error sentence missing")
		}
	}
}

func TestSearchTypesOUntilSelectionMovesAfterEditing(t *testing.T) {
	for _, arrow := range []string{"up", "down"} {
		calls := 0
		m := resumeSearch(t, func(context.Context, string, string) (string, error) { calls++; return "Found it.", nil })
		if strings.Contains(resumeBar(m), "o resume") {
			t.Fatal("Search advertises resume before choosing")
		}
		m, _ = press(m, "x")
		m, _ = press(m, "o")
		if m.searchInput.Value() != "inventedxo" || calls != 0 || strings.Contains(resumeBar(m), "o resume") {
			t.Fatal("o was not typed after a keystroke")
		}
		m, _ = searchUpdate(m, searchTickMsg{seq: m.searchSeq})
		m, _ = press(m, arrow)
		if !strings.Contains(resumeBar(m), "o resume") {
			t.Fatal("Search did not advertise resume after choosing")
		}
		before := m.searchInput.Value()
		m, cmd := press(m, "o")
		if cmd == nil || m.searchInput.Value() != before || calls != 0 {
			t.Fatal("o after choosing was not a deferred resume")
		}
		m, _ = searchUpdate(m, cmd())
		if calls != 1 {
			t.Fatal("resume not called once")
		}
	}
}

func TestEveryQueryEditEndsSearchResumeSelection(t *testing.T) {
	for _, key := range []string{"x", "backspace", "delete", "ctrl+h"} {
		m := resumeSearch(t, func(context.Context, string, string) (string, error) {
			t.Fatal("an edit resumed a session")
			return "", nil
		})
		m, _ = press(m, "down")
		var msg tea.KeyPressMsg
		switch key {
		case "delete":
			msg = tea.KeyPressMsg{Code: tea.KeyDelete}
		case "ctrl+h":
			msg = tea.KeyPressMsg{Code: 'h', Mod: tea.ModCtrl}
		default:
			m, _ = press(m, key)
		}
		if key == "delete" || key == "ctrl+h" {
			m, _ = searchUpdate(m, msg)
		}
		if strings.Contains(resumeBar(m), "o resume") {
			t.Fatalf("%s left resume in the bar", key)
		}
		before := m.searchInput.Value()
		m, _ = press(m, "o")
		if m.searchInput.Value() != before+"o" {
			t.Fatalf("%s did not restore typing", key)
		}
	}
}

func TestResumeIsAbsentWithoutTheFunctionOrASelectedHit(t *testing.T) {
	m := resumeSearch(t, nil)
	for _, reader := range []bool{false, true} {
		if reader {
			m, _ = press(m, "enter")
		} else {
			m, _ = press(m, "down")
		}
		before, query := shown(m), m.searchInput.Value()
		m, cmd := press(m, "o")
		if strings.Contains(resumeBar(m), "o resume") {
			t.Fatal("resume is named without its function")
		}
		if reader && (cmd != nil || shown(m) != before) {
			t.Fatal("o in the reader did something without a resume function")
		}
		if !reader && m.searchInput.Value() != query+"o" {
			t.Fatalf("o in Search without a resume function must be typed, got %q", m.searchInput.Value())
		}
	}
	m = resumeSearch(t, func(context.Context, string, string) (string, error) {
		t.Fatal("resumed without a hit")
		return "", nil
	})
	m.searchResult = board.SearchResult{}
	m, _ = press(m, "down")
	if _, cmd := press(m, "o"); cmd != nil {
		t.Fatal("o without a hit started a command")
	}
}

func TestReaderAlwaysNamesResumeWhenAvailable(t *testing.T) {
	m := resumeSearch(t, func(context.Context, string, string) (string, error) { return "Found it.", nil })
	m, _ = press(m, "enter")
	if !strings.Contains(resumeBar(m), "o resume") {
		t.Fatal("reader bar has no resume")
	}
}

func TestSearchTypesOWithoutAResumeFunction(t *testing.T) {
	m := readerSearch(t, readerConversation(), "n", 0, 160, 12)
	m, _ = press(m, "down")
	m, _ = press(m, "o")
	if got := m.searchInput.Value(); got != "no" {
		t.Errorf("o must be typed into the query when nothing can resume, got %q", got)
	}
}
