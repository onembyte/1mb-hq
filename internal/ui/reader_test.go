package ui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func readerConversation() board.SearchConversation {
	return board.SearchConversation{
		ID: "s-notes", Folder: "-w-tools-notes", Title: "Search ranking", Project: "notes",
		First: "2026-12-05T11:00:00", Last: "2026-12-06T12:01:00",
		Messages: []board.SearchMessage{
			{Role: "prompt", At: "2026-12-05T11:00:00", Text: "An invented question.\n  Keep this indentation.\n\nOne more line."},
			{Role: "reply", At: "2026-12-06T12:01:00", Text: "An invented reply."},
		},
	}
}

func readerSearch(t *testing.T, c board.SearchConversation, query string, message, width, height int) Model {
	t.Helper()
	r := board.SearchResult{Matches: 1, Hits: []board.SearchHit{{ID: c.ID, Folder: c.Folder, Title: c.Title, Project: c.Project, Message: message}}}
	m := navigationModel(t).WithSearch(func(string, int) board.SearchResult { return r }).
		WithConversation(func(folder, id string) (board.SearchConversation, bool) {
			if folder != c.Folder || id != c.ID {
				t.Error("reader opened a different session")
			}
			return c, true
		})
	m.width, m.height = width, height
	m, _ = press(m, "s")
	m.searchInput.SetValue(query)
	return m
}

func openReader(t *testing.T, c board.SearchConversation, query string, message, width, height int) Model {
	t.Helper()
	m, cmd := press(readerSearch(t, c, query, message, width, height), "enter")
	if m.screen != readerScreen || cmd != nil {
		t.Fatal("Enter did not open the in-memory reader")
	}
	return m
}

func readerKey(m Model, key string) (Model, tea.Cmd) {
	switch key {
	case "home":
		return searchUpdate(m, tea.KeyPressMsg{Code: tea.KeyHome})
	case "end":
		return searchUpdate(m, tea.KeyPressMsg{Code: tea.KeyEnd})
	case "ctrl+c":
		return searchUpdate(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	default:
		return press(m, key)
	}
}

func readerRows(m Model) []string {
	return strings.Split(ansi.Strip(m.View().Content), "\n")
}

func TestReaderOpensOnlyTheSelectedSearchHit(t *testing.T) {
	c := readerConversation()
	calls := 0
	m := readerSearch(t, c, "invented", -1, 100, 9).WithConversation(func(folder, id string) (board.SearchConversation, bool) {
		calls++
		if folder != c.Folder || id != c.ID {
			t.Error("Enter did not use the selected folder and id")
		}
		return c, true
	})
	m.searchResult.Hits = append([]board.SearchHit{{ID: "other", Folder: "other"}}, m.searchResult.Hits...)
	m.searchSelected = 1
	m, _ = press(m, "enter")
	if m.screen != readerScreen || calls != 1 || m.reader.conversation.ID != c.ID {
		t.Fatal("selected conversation was not opened")
	}
	for _, screen := range []screen{overviewScreen, answerScreen, readerScreen} {
		other := m
		other.screen = screen
		other, _ = press(other, "enter")
		if calls != 1 {
			t.Fatal("Enter outside Search called the conversation opener")
		}
	}
	for _, selected := range []int{-1, 2} {
		other := m
		other.screen, other.searchSelected = searchScreen, selected
		other, _ = press(other, "enter")
		if other.screen != searchScreen || calls != 1 {
			t.Fatal("invalid selection opened a reader")
		}
	}
	m.screen, m.searchSelected, m.openConversation = searchScreen, 1, nil
	m, _ = press(m, "enter")
	if m.screen != searchScreen {
		t.Fatal("reader opened without an opener")
	}
}

func TestReaderHeaderMessagesAndStatus(t *testing.T) {
	c := readerConversation()
	m := openReader(t, c, "invented", -1, 160, 18)
	rows := readerRows(m)
	meta := c.Project + "  " + sessionLocal(c.First) + "  " + sessionLocal(c.Last)
	if !strings.HasPrefix(rows[0], c.Title) || !strings.HasSuffix(rows[0], meta) {
		t.Fatal("title and right-aligned project/date range missing")
	}
	if !strings.HasPrefix(rows[1], "You") || !strings.HasSuffix(rows[1], sessionLocal(c.Messages[0].At)) {
		t.Fatal("prompt header or right-aligned time missing")
	}
	want := []string{"An invented question.", "  Keep this indentation.", "", "One more line.", ""}
	for i, text := range want {
		if strings.TrimRight(rows[i+2], " ") != text {
			t.Errorf("message row %d lost line breaks or indentation", i)
		}
	}
	if !strings.HasPrefix(rows[7], "Claude") || !strings.HasSuffix(rows[7], sessionLocal(c.Messages[1].At)) || strings.TrimSpace(rows[8]) != c.Messages[1].Text {
		t.Fatal("reply did not follow the prompt with a blank line")
	}
	status := rows[len(rows)-1]
	for _, words := range []string{"message 1 of 2", "up/down line", "pgdn/pgup page", "esc back"} {
		if !strings.Contains(status, words) {
			t.Errorf("status lacks %q", words)
		}
	}
	frame := m.View().Content
	if !strings.Contains(frame, paint(c.Title, "project", "")) || !strings.Contains(frame, paint(meta, "faint", "")) {
		t.Fatal("reader title or metadata uses the wrong palette entry")
	}
}

func TestReaderPreservesLinesSpacesTabsAndWrapsWholeText(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		width      int
		want       []string
	}{
		{"line breaks", "  one two\n\n    three\nlast\n", 12, []string{"  one two", "", "    three", "last", ""}},
		{"word wrapping", "  alpha beta gamma", 12, []string{"  alpha beta", "gamma"}},
		{"cut long word", "abcdefghijklmno", 6, []string{"abcdef", "ghijkl", "mno"}},
		{"tabs", "\tone\tz", 20, []string{"    one    z"}},
		{"spaces inside", "one  two   z", 20, []string{"one  two   z"}},
		{"carriage returns", "one\r\n  two\r\n\r\nthree", 12, []string{"one", "  two", "", "three"}},
		{"terminal cells", "界界界界 e\u0301lan", 6, []string{"界界界", "界", "e\u0301lan"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := readerConversation()
			c.Messages = []board.SearchMessage{{Role: "prompt", Text: tc.text}}
			m := openReader(t, c, "", -1, tc.width, len(tc.want)+5)
			rows := readerRows(m)
			for i, want := range tc.want {
				if got := strings.TrimRight(rows[i+2], " "); got != want {
					t.Errorf("row %d = %q, want %q", i, got, want)
				}
			}
			for _, row := range rows {
				if ansi.StringWidth(row) != tc.width {
					t.Fatal("wrapped frame changed the terminal width")
				}
			}
		})
	}
}

func TestReaderHeaderUsesAvailableWidthForBothDates(t *testing.T) {
	c := readerConversation()
	m := openReader(t, c, "", -1, 80, 18)
	meta := c.Project + "  " + sessionLocal(c.First) + "  " + sessionLocal(c.Last)
	if !strings.HasPrefix(readerRows(m)[0], c.Title) || !strings.HasSuffix(readerRows(m)[0], meta) {
		t.Fatal("header truncated dates even though the title and dates fit together")
	}
}

func TestReaderMarksQueryWordsAfterWrappingWithASCIICaseOnly(t *testing.T) {
	c := readerConversation()
	c.Messages = []board.SearchMessage{{Role: "reply", Text: "Alpha ALPHA alpha\nbeta BETA\ncafé CAFé CAFÉ\nabcdeALPHAz\nbanana"}}
	m := openReader(t, c, "  aLPha\tBETA CAFé ana nana ", -1, 12, 18)
	frame := m.View().Content
	if violet["match"] != "#d9c09a" {
		t.Fatal("query matches do not use the palette's soft sand")
	}
	for _, text := range []string{"Alpha", "ALPHA", "alpha", "beta", "BETA", "café", "CAFé", "anana"} {
		if !strings.Contains(frame, paint(text, "match", "")) {
			t.Errorf("query occurrence %q is not marked", text)
		}
	}
	if strings.Contains(frame, paint("CAFÉ", "match", "")) || strings.Contains(frame, "\x1b[1m") {
		t.Fatal("marking used Unicode case folding or bold")
	}
	unmarked := openReader(t, c, "", -1, 12, 18)
	if ansi.Strip(frame) != ansi.Strip(unmarked.View().Content) {
		t.Fatal("marking changed text, wrapping or line widths")
	}
	// A word cut across rows has no whole occurrence on either wrapped line.
	c.Messages[0].Text = "123456789ALPHA"
	m = openReader(t, c, "alpha", -1, 12, 7)
	if strings.Contains(m.View().Content, "38;2;217;192;154") {
		t.Fatal("query marking happened before wrapping")
	}
}

func TestReaderOpensAtHitMessageAndReportsTheMessageAtTheTop(t *testing.T) {
	c := readerConversation()
	c.Messages = nil
	for i := range 41 {
		c.Messages = append(c.Messages, board.SearchMessage{Role: "prompt", Text: fmt.Sprintf("message body %d\nnext line\nlast line", i+1)})
	}
	m := openReader(t, c, "body", 2, 100, 8)
	if m.reader.offset != 10 || !strings.HasPrefix(readerRows(m)[1], "You") || !strings.Contains(ansi.Strip(m.View().Content), "message 3 of 41") {
		t.Fatal("reader did not place the hit's message header below the title")
	}
	for range 4 {
		m, _ = press(m, "down")
		if !strings.Contains(ansi.Strip(m.View().Content), "message 3 of 41") {
			t.Fatal("text or trailing blank line lost its message number")
		}
	}
	m, _ = press(m, "down")
	if !strings.Contains(ansi.Strip(m.View().Content), "message 4 of 41") {
		t.Fatal("message number did not follow the top line")
	}
	m = openReader(t, c, "body", -1, 100, 8)
	if m.reader.offset != 0 {
		t.Fatal("non-message hit did not open at the top")
	}
}

func TestReaderKeysMoveLinesPagesAndClampAtTheLastPage(t *testing.T) {
	c := readerConversation()
	c.Messages = []board.SearchMessage{{Role: "reply", Text: strings.Repeat("invented line\n", 100)}}
	m := openReader(t, c, "", -1, 100, 10)
	for _, step := range []struct {
		key  string
		want int
	}{{"up", 0}, {"down", 1}, {"pgdown", 9}, {" ", 17}, {"pgup", 9}, {"home", 0}} {
		var cmd tea.Cmd
		m, cmd = readerKey(m, step.key)
		if cmd != nil || m.reader.offset != step.want {
			t.Errorf("%s offset = %d, want %d", step.key, m.reader.offset, step.want)
		}
	}
	m, _ = readerKey(m, "end")
	bottom := len(m.reader.lines) - 8
	if m.reader.offset != bottom {
		t.Fatal("End did not show the last full page")
	}
	for _, key := range []string{"down", "pgdown", " ", "end"} {
		m, _ = readerKey(m, key)
		if m.reader.offset != bottom {
			t.Fatal("scrolling went past the last page")
		}
	}
	for _, key := range []string{"q", "o", "s", "a", "tab", "enter"} {
		var cmd tea.Cmd
		m, cmd = readerKey(m, key)
		if cmd != nil || m.screen != readerScreen || m.reader.offset != bottom {
			t.Fatalf("%s acted outside the reader's keys", key)
		}
	}
	_, cmd := readerKey(m, "ctrl+c")
	if cmd == nil {
		t.Fatal("ctrl+c did not quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c returned a different command")
	}
	for _, size := range [][2]int{{80, 12}, {30, 6}, {1, 1}, {1, 2}, {1, 3}, {100, 200}} {
		m, _ = searchUpdate(m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		rows := strings.Split(m.View().Content, "\n")
		if len(rows) != size[1] {
			t.Fatal("wrong reader frame height")
		}
		for _, row := range rows {
			if ansi.StringWidth(row) != size[0] {
				t.Fatal("wrong reader frame width")
			}
		}
	}
}

func TestReaderEscapeReturnsSearchUnchangedAndDropsAllReaderText(t *testing.T) {
	c := readerConversation()
	m := readerSearch(t, c, "invented query", 1, 100, 9)
	for i := range 15 {
		m.searchResult.Hits = append(m.searchResult.Hits, board.SearchHit{ID: fmt.Sprint(i), Folder: c.Folder})
	}
	m.searchResult.Hits[7] = m.searchResult.Hits[0]
	m.searchSelected, m.searchOffset = 7, 5
	before := m
	m, _ = press(m, "enter")
	if m.screen != readerScreen || len(m.reader.lines) == 0 || len(m.reader.conversation.Messages) == 0 {
		t.Fatal("reader did not hold its own text while open")
	}
	m, _ = searchUpdate(m, searchTickMsg{seq: m.searchSeq, poll: true})
	m, _ = searchUpdate(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m, _ = searchUpdate(m, tea.WindowSizeMsg{Width: 100, Height: 9})
	m, _ = press(m, "down")
	m, _ = press(m, "esc")
	if m.screen != searchScreen || m.searchInput.Value() != before.searchInput.Value() || !reflect.DeepEqual(m.searchResult, before.searchResult) || m.searchSelected != before.searchSelected || m.searchOffset != before.searchOffset {
		t.Fatal("closing reader changed Search state")
	}
	if !reflect.ValueOf(m.reader).IsZero() {
		t.Fatal("closed reader still holds its conversation, wrapped lines or query text")
	}
	if m.View().Content != before.View().Content {
		t.Fatal("Search did not return to the same frame")
	}
	m, _ = press(m, "esc")
	if strings.Contains(m.View().Content, c.Messages[0].Text) {
		t.Fatal("conversation escaped to an ordinary board view")
	}
}

func TestReaderReturnsToAStillReadingSearchAndResumesItsPoll(t *testing.T) {
	c := readerConversation()
	calls := 0
	m := readerSearch(t, c, "invented", 0, 100, 12).WithSearch(func(string, int) board.SearchResult {
		calls++
		return board.SearchResult{}
	})
	m.searchResult.Reading = true
	m, _ = press(m, "enter")
	m, _ = searchUpdate(m, searchTickMsg{seq: m.searchSeq, poll: true})
	if calls != 0 {
		t.Fatal("Search polled while its reader was open")
	}
	m, cmd := press(m, "esc")
	if cmd == nil || !m.searchResult.Reading {
		t.Fatal("closing reader did not preserve progress and restart polling")
	}
	m, _ = searchUpdate(m, cmd())
	if calls != 1 || m.searchResult.Reading {
		t.Fatal("Search was left permanently reading after returning from the reader")
	}
}

func TestReaderQuitAlsoDropsItsText(t *testing.T) {
	m := openReader(t, readerConversation(), "invented", -1, 100, 12)
	m, cmd := readerKey(m, "ctrl+c")
	if cmd == nil || !reflect.ValueOf(m.reader).IsZero() {
		t.Fatal("quitting left reader text in the returned model")
	}
}

func TestReaderMarksDoNotChangeUnicodeCellWidths(t *testing.T) {
	c := readerConversation()
	c.Messages = []board.SearchMessage{{Role: "reply", Text: "e\u0301lan 界界\ne\u0301lan 界"}}
	plain := openReader(t, c, "", -1, 10, 8).View().Content
	for _, query := range []string{"e", "\u0301", "界"} {
		m := openReader(t, c, query, -1, 10, 8)
		if ansi.Strip(m.View().Content) != ansi.Strip(plain) {
			t.Fatal("marking changed Unicode text")
		}
		for _, row := range strings.Split(m.View().Content, "\n") {
			if ansi.StringWidth(row) != 10 {
				t.Fatal("marking changed a Unicode line's cell width")
			}
		}
	}
}

func TestReaderOpeningNearTheEndClampsToTheLastPage(t *testing.T) {
	c := readerConversation()
	c.Messages[0].Text = strings.Repeat("earlier line\n", 40)
	m := openReader(t, c, "", 1, 100, 10)
	if m.reader.offset != len(m.reader.lines)-8 || !strings.Contains(ansi.Strip(m.View().Content), "An invented reply.") {
		t.Fatal("opening near the end scrolled beyond the last page")
	}
}

func TestReaderRejectsTranscriptEscapeSequences(t *testing.T) {
	c := readerConversation()
	c.Title += "\x1b[2J"
	c.Project += "\x1b]0;title\a"
	c.Messages[0].Text = "safe\n  \x1b[31mred\x1b[0m\n\x1b]0;unsafe\a\n\x1b[2J"
	m := openReader(t, c, "red", -1, 160, 18)
	frame := m.View().Content
	for _, unsafe := range []string{"\x1b[2J", "\x1b[31m", "\x1b]0;"} {
		if strings.Contains(frame, unsafe) {
			t.Fatal("transcript escape sequence reached the frame")
		}
	}
	if !strings.Contains(ansi.Strip(frame), "  [31mred[0m") {
		t.Fatal("message was not cleaned line by line with visible")
	}
}

func TestReaderGoneSessionNoticeLastsUntilTheNextQuery(t *testing.T) {
	c := readerConversation()
	m := readerSearch(t, c, "invented", -1, 100, 10).
		WithConversation(func(string, string) (board.SearchConversation, bool) { return board.SearchConversation{}, false })
	m, cmd := press(m, "enter")
	const gone = "That session is no longer on this computer."
	if cmd != nil || m.screen != searchScreen || !strings.Contains(ansi.Strip(m.View().Content), gone) || !reflect.ValueOf(m.reader).IsZero() {
		t.Fatal("gone session opened a reader or has no notice")
	}
	m, _ = press(m, "up")
	m, _ = searchUpdate(m, searchTickMsg{seq: m.searchSeq})
	if !strings.Contains(ansi.Strip(m.View().Content), gone) {
		t.Fatal("notice disappeared without a new query")
	}
	m, _ = press(m, "x")
	if strings.Contains(ansi.Strip(m.View().Content), gone) {
		t.Fatal("new query retained the gone-session notice")
	}
}

func TestReaderWrapsTwoMegabytesOnlyOnOpenAndWidthChange(t *testing.T) {
	c := readerConversation()
	c.Messages = []board.SearchMessage{{Role: "reply", Text: strings.Repeat("invented long conversation words ", 65536)}}
	if len(c.Messages[0].Text) < 2*1024*1024 {
		t.Fatal("fixture must hold at least two megabytes")
	}
	m := openReader(t, c, "conversation", -1, 100, 24)
	if m.reader.wraps != 1 {
		t.Fatal("opening did not wrap exactly once")
	}
	first := &m.reader.lines[0]
	for range 8 {
		m, _ = press(m, "pgdown")
		m.View()
	}
	m, _ = searchUpdate(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m.View()
	if m.reader.wraps != 1 || first != &m.reader.lines[0] {
		t.Fatal("scrolling, drawing or a height change wrapped the conversation again")
	}
	m, _ = searchUpdate(m, tea.WindowSizeMsg{Width: 60, Height: 30})
	m.View()
	if m.reader.wraps != 2 || m.reader.width != 60 || first == &m.reader.lines[0] {
		t.Fatal("width change did not wrap exactly once")
	}
	m, _ = searchUpdate(m, tea.WindowSizeMsg{Width: 60, Height: 30})
	m.View()
	if m.reader.wraps != 2 {
		t.Fatal("repeated window size wrapped again")
	}
	// Drawing cost follows the page size, regardless of the number of off-screen lines.
	short := openReader(t, readerConversation(), "conversation", -1, 60, 30)
	longAllocs := testing.AllocsPerRun(3, func() { m.View() })
	shortAllocs := testing.AllocsPerRun(3, func() { short.View() })
	if longAllocs > shortAllocs*4+200 {
		t.Fatal("drawing allocated in proportion to the conversation instead of the page")
	}
}
