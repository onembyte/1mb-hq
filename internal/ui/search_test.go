package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func searchUpdate(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func TestSearchOpensFromEveryTabAndReturnsToItsState(t *testing.T) {
	for tab := range tabNames {
		m := navigationModel(t).WithSearch(func(string, int) board.SearchResult { return board.SearchResult{} })
		m.tab = tab
		m.sessionSelected, m.taskSelected, m.agentSelected, m.projectSelected, m.usageOffset = 1, 1, 1, 1, 1
		m.sessionOffset, m.projectOffset, m.agentOffset = 1, 1, 1
		m.sessionQuestions, m.agentDetails, m.projectDetails = true, true, true
		before := m
		m, _ = press(m, "s")
		if m.screen != searchScreen || !strings.Contains(ansi.Strip(m.View().Content), "Search") {
			t.Fatalf("tab %d did not open Search", tab)
		}
		m, _ = press(m, "esc")
		if m.screen != overviewScreen || m.tab != tab || m.sessionSelected != before.sessionSelected || m.taskSelected != before.taskSelected || m.agentSelected != before.agentSelected || m.projectSelected != before.projectSelected || m.usageOffset != before.usageOffset || m.sessionOffset != 1 || m.agentOffset != 1 || m.projectOffset != 1 || !m.sessionQuestions || !m.agentDetails || !m.projectDetails {
			t.Fatalf("tab %d state changed", tab)
		}
	}
}

func TestSearchDoesNotTakeKeysFromOtherInputs(t *testing.T) {
	for _, mode := range []string{"answer", "filter", "agent"} {
		m := navigationModel(t)
		switch mode {
		case "answer":
			m, _ = press(m, "a")
			m, _ = press(m, "t")
		case "filter":
			m.tab = 4
			m, _ = press(m, "/")
		case "agent":
			m.tab = 4
			m.projectChoosing = true
		}
		m, _ = press(m, "s")
		if m.screen == searchScreen {
			t.Fatalf("Search took %s input", mode)
		}
		if mode == "answer" && m.input.Value() != "s" {
			t.Fatal("answer lost s")
		}
		if mode == "filter" && m.projectInput.Value() != "s" {
			t.Fatal("filter lost s")
		}
	}
}

func TestSearchDebouncesEditingAndIgnoresOldTicks(t *testing.T) {
	var calls []string
	m := navigationModel(t).WithSearch(func(q string, limit int) board.SearchResult {
		if limit != 50 {
			t.Errorf("limit = %d", limit)
		}
		calls = append(calls, q)
		return board.SearchResult{}
	})
	m, _ = press(m, "s")
	if len(calls) != 1 || calls[0] != "" {
		t.Fatal("opening did not start the lazy index")
	}
	m, old := press(m, "a")
	oldTick := old()
	m, _ = press(m, "b")
	m, _ = searchUpdate(m, oldTick)
	if len(calls) != 1 {
		t.Fatal("older tick searched")
	}
	m, _ = press(m, "backspace")
	m, cmd := press(m, "q")
	if m.searchInput.Value() != "aq" || len(calls) != 1 {
		t.Fatal("typing searched immediately or q quit")
	}
	start := time.Now()
	tick := cmd()
	if time.Since(start) < 130*time.Millisecond {
		t.Fatal("query did not wait 150 ms")
	}
	m, _ = searchUpdate(m, tick)
	if len(calls) != 2 || calls[1] != "aq" {
		t.Fatalf("queries = %v", calls)
	}
	m, cmd = press(m, "enter")
	if cmd != nil || m.screen != searchScreen {
		t.Fatal("Enter changed Search")
	}
	_, cmd = searchUpdate(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("ctrl+c did not quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c returned a different command")
	}
}

func TestSearchPollsWhileReadingAndStopsOnCompletionOrClose(t *testing.T) {
	calls := 0
	m := navigationModel(t).WithSearch(func(string, int) board.SearchResult {
		calls++
		return board.SearchResult{Reading: calls < 3, Read: calls, Total: 3}
	})
	start := time.Now()
	m, cmd := press(m, "s")
	if cmd == nil {
		t.Fatal("reading did not schedule a poll")
	}
	tick := cmd()
	if time.Since(start) < 450*time.Millisecond {
		t.Fatal("poll did not wait 500 ms")
	}
	m, cmd = searchUpdate(m, tick)
	if calls != 2 || cmd == nil || m.searchResult.Read != 2 {
		t.Fatal("poll did not update progress")
	}
	stale := searchTickMsg{seq: m.searchSeq, poll: true}
	m, cmd = searchUpdate(m, stale)
	if calls != 3 || cmd != nil {
		t.Fatal("polling did not stop when reading finished")
	}
	m, _ = press(m, "esc")
	m, cmd = searchUpdate(m, stale)
	if calls != 3 || cmd != nil {
		t.Fatal("closed Search polled")
	}
	m, _ = press(m, "s")
	m, _ = searchUpdate(m, stale)
	if calls != 4 {
		t.Fatal("previous opening's tick polled")
	}
}

func TestSearchProgressAndHitText(t *testing.T) {
	for _, tc := range []struct {
		query  string
		result board.SearchResult
		want   string
	}{
		{"", board.SearchResult{}, "Type words to find them in your prompts and Claude's replies."},
		{"needle", board.SearchResult{Reading: true, Read: 40, Total: 150}, "Reading this computer's sessions, 40 of 150."},
		{"needle", board.SearchResult{}, "No session holds those words."},
		{"needle", board.SearchResult{Matches: 1, Hits: []board.SearchHit{{}}}, "1 session"},
		{"needle", board.SearchResult{Matches: 12, Hits: make([]board.SearchHit, 12)}, "12 sessions"},
		{"needle", board.SearchResult{Matches: 212, Hits: make([]board.SearchHit, 50)}, "Showing 50 of 212 sessions"},
	} {
		m := navigationModel(t).WithSearch(func(string, int) board.SearchResult { return tc.result })
		m.width = 180
		m, _ = press(m, "s")
		m.searchInput.SetValue(tc.query)
		if got := ansi.Strip(m.View().Content); !strings.Contains(got, tc.want) {
			t.Errorf("missing %q", tc.want)
		}
	}
	result := board.SearchResult{Matches: 2, Hits: []board.SearchHit{
		{Title: "Parser\x1b[31m", Project: "notes\x1b[2J", Last: "2026-12-05T11:00:00", Role: "prompt", Snippet: "one\x1b[2J\nline"},
		{Title: "Flags", Project: "cli", Role: "reply", Snippet: "two\x1b]0;unsafe\a"},
	}}
	m := navigationModel(t).WithSearch(func(string, int) board.SearchResult { return result })
	m.width = 180
	m, _ = press(m, "s")
	frame := m.View().Content
	for _, unsafe := range []string{"\x1b[31m", "\x1b[2J", "\x1b]0;unsafe"} {
		if strings.Contains(frame, unsafe) {
			t.Fatal("transcript escape sequence reached frame")
		}
	}
	plain := ansi.Strip(frame)
	for _, want := range []string{"Parser", "notes", sessionLocal("2026-12-05T11:00:00"), "You: one[2J line", "Claude: two]0;unsafe", "type search", "up/down choose", "esc back"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestSearchSelectionScrollAndFrameSizes(t *testing.T) {
	result := board.SearchResult{Matches: 15}
	for i := range 15 {
		result.Hits = append(result.Hits, board.SearchHit{ID: fmt.Sprint(i), Title: fmt.Sprintf("Title %02d", i), Role: "prompt", Snippet: fmt.Sprintf("Snippet %02d", i)})
	}
	m := navigationModel(t).WithSearch(func(string, int) board.SearchResult { return result })
	m.height = 9
	m, _ = press(m, "s")
	for range 7 {
		m, _ = press(m, "down")
	}
	if m.searchSelected != 7 || m.searchOffset == 0 {
		t.Fatal("selection did not scroll")
	}
	plain := ansi.Strip(m.View().Content)
	if !strings.Contains(plain, "Title 07") || !strings.Contains(plain, "Snippet 07") || strings.Contains(plain, "Title 00") {
		t.Fatal("selected hit is not visible")
	}
	selectedRow := ""
	for _, row := range strings.Split(m.View().Content, "\n") {
		if strings.Contains(ansi.Strip(row), "Title 07") {
			selectedRow = row
		}
	}
	if selectedRow == "" || !strings.Contains(selectedRow, "48;2;44;40;58") {
		t.Fatal("selection is unstyled")
	}
	for range 30 {
		m, _ = press(m, "up")
	}
	if m.searchSelected != 0 || m.searchOffset != 0 {
		t.Fatal("up did not clamp at first hit")
	}
	for _, size := range [][2]int{{180, 24}, {80, 12}, {30, 6}, {1, 1}} {
		m, _ = searchUpdate(m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		rows := strings.Split(m.View().Content, "\n")
		if len(rows) != size[1] {
			t.Fatalf("height = %d, want %d", len(rows), size[1])
		}
		for _, row := range rows {
			if ansi.StringWidth(row) != size[0] {
				t.Fatal("wrong frame width")
			}
		}
	}
}

func TestSearchWithoutLocalIndexAndFooterKeys(t *testing.T) {
	m := navigationModel(t)
	m.width = 220
	m, _ = press(m, "s")
	want := "Search reads this computer's Claude Code sessions, so it works when hq reads this computer, not a board's address."
	if !strings.Contains(ansi.Strip(m.View().Content), want) {
		t.Fatal("remote source explanation missing")
	}
	m, _ = press(m, "esc")
	if m.screen != overviewScreen {
		t.Fatal("remote Search did not close")
	}
	for tab := range tabNames {
		m.tab = tab
		if !strings.Contains(ansi.Strip(m.View().Content), "s search") {
			t.Errorf("tab %s lacks s search", tabNames[tab])
		}
	}
	for tab := range tabNames {
		m.tab, m.width = tab, 80
		if !strings.Contains(ansi.Strip(m.View().Content), "s search") {
			t.Errorf("narrow tab %s lacks s search", tabNames[tab])
		}
	}
}
