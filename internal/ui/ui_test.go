package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func testData(t *testing.T) board.OverviewData {
	t.Helper()
	f, err := os.Open("../board/testdata/board.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	feed, err := board.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return board.Overview(feed)
}

func TestRenderOverview(t *testing.T) {
	d := testData(t)
	for _, tc := range []struct {
		width, height int
		words         []string
	}{
		{160, 46, []string{"Waiting on you", "Running now", "Health", "In progress", "shop-builder", "does not answer", "waits on you", "2 steps"}},
		{80, 24, []string{"Waiting on you", "Running now", "shop-builder", "2 steps"}},
	} {
		s := RenderOverview(d, tc.width, tc.height, "live")
		lines := strings.Split(s, "\n")
		if len(lines) != tc.height {
			t.Fatalf("%dx%d has %d lines", tc.width, tc.height, len(lines))
		}
		for i, line := range lines {
			if got := ansi.StringWidth(line); got != tc.width {
				t.Errorf("%dx%d line %d has width %d", tc.width, tc.height, i, got)
			}
			for _, r := range ansi.Strip(line) {
				if unicode.IsSymbol(r) && !(r >= 0x2500 && r <= 0x257f) && r != '━' {
					t.Errorf("symbol %q in line %d", r, i)
				}
				if unicode.IsControl(r) {
					t.Errorf("control %q in line %d", r, i)
				}
			}
		}
		for _, word := range tc.words {
			if !strings.Contains(ansi.Strip(s), word) {
				t.Errorf("%dx%d lacks %q", tc.width, tc.height, word)
			}
		}
	}
}

func TestFitKeepsOrdinarySymbols(t *testing.T) {
	want := "$99 + a > b = c | d ~ e"
	if got := ansi.Strip(fit(line{seg(want, "text")}, ansi.StringWidth(want), "")); got != want {
		t.Fatalf("fit = %q, want %q", got, want)
	}
}

func TestFitTurnsTabsAndNewlinesIntoSpaces(t *testing.T) {
	if got := ansi.Strip(fit(line{seg("a\tb\nc", "text")}, 5, "")); got != "a b c" {
		t.Fatalf("fit = %q, want %q", got, "a b c")
	}
}

func TestTilesHaveNoCutTextAt160(t *testing.T) {
	d := testData(t)
	lines := strings.Split(RenderOverview(d, 160, 46, "live"), "\n")
	big, sub := ansi.Strip(lines[3]), ansi.Strip(lines[4])
	for _, tile := range d.Tiles {
		if !strings.Contains(big, tile.Big) || !strings.Contains(sub, tile.Sub) {
			t.Errorf("%s tile cut: big %q, sub %q", tile.Name, big, sub)
		}
	}
	if strings.Contains(big+sub, "…") {
		t.Errorf("tile text cut: %q / %q", big, sub)
	}
}

func TestRenderRemovesFeedControlsAndVariationSelector(t *testing.T) {
	d := testData(t)
	d.Running[0].Name = "shop\x1b-builder\ufe0f"
	s := RenderOverview(d, 160, 46, "live")
	plain := ansi.Strip(s)
	if strings.Contains(plain, "\x1b") || strings.Contains(plain, "\ufe0f") || !strings.Contains(plain, "shop-builder") {
		t.Fatalf("unsafe display text: %q", plain)
	}
}

func TestModel(t *testing.T) {
	feedFn := func(context.Context) (board.Feed, error) { return board.Feed{}, nil }
	m := NewModel(feedFn, time.Second)
	if m.View().Content == "" || !strings.Contains(m.View().Content, "Reading the board") || !m.View().AltScreen {
		t.Fatal("initial view or alt screen missing")
	}
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(Model)
	if m.width != 80 || m.height != 24 {
		t.Fatalf("size %dx%d", m.width, m.height)
	}
	data := testData(t)
	m.data, m.hasData = data, true
	updated, _ = m.Update(readMsg{err: errors.New("offline")})
	m = updated.(Model)
	if !m.hasData || len(m.data.Tiles) != 5 || !strings.Contains(m.View().Content, "board not read: offline") {
		t.Fatal("failed read lost last good data or status")
	}
	updated, _ = m.Update(readMsg{feed: board.Feed{}, at: time.Date(2026, 12, 4, 13, 5, 9, 0, time.UTC)})
	m = updated.(Model)
	if !strings.Contains(m.View().Content, "updated 13:05:09") {
		t.Fatal("successful read lacks update time")
	}
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(Model)
	if m.tab != 1 || !strings.Contains(m.View().Content, "Sessions") {
		t.Fatal("tab did not move to Sessions")
	}
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(Model)
	if m.tab != 2 || !strings.Contains(m.View().Content, "No open steps in active projects.") {
		t.Fatal("tab did not move to Tasks")
	}
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(Model)
	if m.tab != 3 || !strings.Contains(m.View().Content, "Recent runs") {
		t.Fatal("tab did not move to Agents")
	}
	for range 3 {
		updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		m = updated.(Model)
	}
	if m.tab != 0 {
		t.Fatal("tab did not wrap")
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil || cmd() == nil {
		t.Fatal("q did not quit")
	}
}

func answerFeed(t *testing.T) board.Feed {
	t.Helper()
	f, err := os.Open("../board/testdata/board.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	feed, err := board.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return feed
}

func press(m Model, key string) (Model, tea.Cmd) {
	var msg tea.KeyPressMsg
	switch key {
	case "enter":
		msg.Code = tea.KeyEnter
	case "esc":
		msg.Code = tea.KeyEsc
	case "backspace":
		msg.Code = tea.KeyBackspace
	case "down":
		msg.Code = tea.KeyDown
	case "up":
		msg.Code = tea.KeyUp
	case "left":
		msg.Code = tea.KeyLeft
	case "right":
		msg.Code = tea.KeyRight
	case "pgdown":
		msg.Code = tea.KeyPgDown
	case "pgup":
		msg.Code = tea.KeyPgUp
	case "tab":
		msg.Code = tea.KeyTab
	case "shift+tab":
		msg.Code, msg.Mod = tea.KeyTab, tea.ModShift
	case "ctrl+d":
		msg.Code, msg.Mod = 'd', tea.ModCtrl
	case "ctrl+u":
		msg.Code, msg.Mod = 'u', tea.ModCtrl
	default:
		msg.Code, msg.Text = rune(key[0]), key
	}
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func TestAnswerScreenKeyPaths(t *testing.T) {
	feed := answerFeed(t)
	sends := 0
	sender := func(_ context.Context, item, decision, answer string) error {
		sends++
		if item != "web/shop|PLAN.md|S.4" || decision != "approve" || answer != "" {
			t.Errorf("send: %q %q %q", item, decision, answer)
		}
		return nil
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second, sender)
	next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
	m = next.(Model)
	if !strings.Contains(ansi.Strip(m.View().Content), "a answer") {
		t.Fatal("overview answer key missing")
	}
	m, _ = press(m, "a")
	if m.screen != answerScreen {
		t.Fatal("a did not open answer screen")
	}
	m, _ = press(m, "a")
	if m.mode != confirmMode || sends != 0 || !strings.Contains(ansi.Strip(m.View().Content), "Approve S.4 in web/shop?") {
		t.Fatal("approve confirmation missing")
	}
	m, _ = press(m, "n")
	if m.mode != browseMode || sends != 0 {
		t.Fatal("n did not cancel")
	}
	m, _ = press(m, "d")
	m, _ = press(m, "esc")
	if m.mode != browseMode || sends != 0 {
		t.Fatal("esc did not cancel")
	}
	m, _ = press(m, "a")
	m, cmd := press(m, "y")
	if m.mode != sendingMode || cmd == nil || sends != 0 || !strings.Contains(ansi.Strip(m.View().Content), "sending") {
		t.Fatal("y did not start send")
	}
	msg := cmd()
	if sends != 1 {
		t.Fatal("send command did not call sender")
	}
	next, _ = m.Update(msg)
	m = next.(Model)
	if m.mode != browseMode || !strings.Contains(ansi.Strip(m.View().Content), "sent · waiting on the agent") || !strings.Contains(ansi.Strip(m.View().Content), "approved") {
		t.Fatal("success was not shown")
	}
	m, _ = press(m, "esc")
	if m.screen != overviewScreen {
		t.Fatal("esc did not return to overview")
	}
	m, _ = press(m, "enter")
	if m.screen != answerScreen {
		t.Fatal("enter did not open answer screen")
	}
}

func TestTypedAnswerFailureKeepsText(t *testing.T) {
	feed := answerFeed(t)
	sends := 0
	sender := func(_ context.Context, _, decision, answer string) error {
		sends++
		if decision != "answer" || answer != "send this" {
			t.Errorf("answer: %q %q", decision, answer)
		}
		return errors.New("offline")
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second, sender)
	next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "enter")
	m, _ = press(m, "t")
	if m.mode != typingMode {
		t.Fatal("t did not open input")
	}
	m, _ = press(m, "enter")
	if m.mode != typingMode || sends != 0 {
		t.Fatal("empty answer advanced")
	}
	for _, r := range "send this" {
		m, _ = press(m, string(r))
	}
	m, _ = press(m, "enter")
	if m.mode != confirmMode || sends != 0 || !strings.Contains(ansi.Strip(m.View().Content), "Send this answer") {
		t.Fatal("typed confirmation missing")
	}
	m, cmd := press(m, "y")
	if cmd == nil {
		t.Fatal("no send command")
	}
	msg := cmd()
	next, _ = m.Update(msg)
	m = next.(Model)
	if sends != 1 || m.input.Value() != "send this" || !strings.Contains(ansi.Strip(m.View().Content), "Not sent: the board cannot be reached") {
		t.Fatal("failed answer text/status lost")
	}
}

func TestTypedAnswerCancelAndDisapproveSend(t *testing.T) {
	feed := answerFeed(t)
	sends := 0
	m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second,
		func(_ context.Context, item, decision, answer string) error {
			sends++
			if item != "web/shop|PLAN.md|S.4" || decision != "disapprove" || answer != "" {
				t.Errorf("unexpected send: %q %q %q", item, decision, answer)
			}
			return nil
		})
	next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "a")
	m, _ = press(m, "t")
	m, _ = press(m, "x")
	m, _ = press(m, "esc")
	if m.mode != browseMode || sends != 0 {
		t.Fatal("typing escape sent answer")
	}
	m, _ = press(m, "d")
	m, cmd := press(m, "y")
	if cmd == nil || sends != 0 {
		t.Fatal("disapprove confirmation did not stage send")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if sends != 1 || !strings.Contains(ansi.Strip(m.View().Content), "disapproved") {
		t.Fatal("disapproval not shown")
	}
}

func TestAnswerScreenSizesAndTokenPrivacy(t *testing.T) {
	feed := answerFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second, nil)
	next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "a")
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(Model)
		frame := m.View().Content
		lines := strings.Split(frame, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%v: %d lines", size, len(lines))
		}
		for i, l := range lines {
			if ansi.StringWidth(l) != size[0] {
				t.Errorf("%v line %d: width %d", size, i, ansi.StringWidth(l))
			}
		}
		plain := ansi.Strip(frame)
		for _, s := range []string{"Waiting on you", "The step", "Note", "two quotes in docs/"} {
			if !strings.Contains(plain, s) {
				t.Errorf("%v missing %q", size, s)
			}
		}
		if strings.Contains(frame, "secret-token") {
			t.Fatal("token leaked")
		}
	}
}

func TestWaitingSinceReadsAsWords(t *testing.T) {
	steps := []board.StepView{{Project: "web/shop", File: "PLAN.md", Text: "a", FullText: "a", Age: "today"},
		{Project: "web/shop", File: "PLAN.md", Text: "b", FullText: "b", Age: "3 days"}}
	for i, want := range []string{"waiting on you since today", "waiting on you for 3 days"} {
		frame := ansi.Strip(renderAnswer(steps, i, 0, "", "", "", "", 160, 46))
		if !strings.Contains(frame, want) {
			t.Fatalf("step %d: frame lacks %q", i, want)
		}
	}
}

func TestAnswerSelectionAndExistingAnswer(t *testing.T) {
	feed := answerFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 160, Height: 46})
	m = next.(Model)
	m, _ = press(m, "enter")
	m, _ = press(m, "j")
	if m.selected != 1 {
		t.Fatal("j did not move")
	}
	m, _ = press(m, "down")
	if m.selected != 2 {
		t.Fatal("down did not move")
	}
	plain := ansi.Strip(m.View().Content)
	for _, expected := range []string{"approved", "You answered: approve · 2026-12-03 10:00 UTC", "step 2.3b"} {
		if !strings.Contains(plain, expected) {
			t.Errorf("missing %q", expected)
		}
	}
	m, _ = press(m, "up")
	if m.selected != 1 {
		t.Fatal("up did not move")
	}
	m, _ = press(m, "k")
	if m.selected != 0 {
		t.Fatal("k did not move")
	}
	m, _ = press(m, "up")
	if m.selected != 0 {
		t.Fatal("moved above first step")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "d")
	if m.mode != confirmMode || !strings.Contains(ansi.Strip(m.View().Content), "Disapprove this step in web/shop?") {
		t.Fatal("empty id confirmation")
	}
	if m.selected != 1 {
		t.Fatal("selection changed")
	}
}

// testNoticeError is a refusal that words itself for the person, as the local answer writer's do.
type testNoticeError struct{ notice string }

func (e testNoticeError) Error() string  { return "secret-token: " + e.notice }
func (e testNoticeError) Notice() string { return e.notice }

func TestAnswerErrorsDoNotRenderSenderDetails(t *testing.T) {
	feed := answerFeed(t)
	for _, tc := range []struct {
		err     error
		message string
	}{
		{&testStatusError{400}, "Not sent (HTTP 400): the board did not accept it"},
		{&testStatusError{403}, "Not sent (HTTP 403): the board refused the token"},
		{errors.New("secret-token"), "Not sent: the board cannot be reached"},
		{testNoticeError{"that step is no longer waiting"}, "Not written: that step is no longer waiting"},
	} {
		m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second,
			func(context.Context, string, string, string) error { return tc.err })
		next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
		m = next.(Model)
		m, _ = press(m, "enter")
		m, _ = press(m, "a")
		m, cmd := press(m, "y")
		next, _ = m.Update(cmd())
		m = next.(Model)
		plain := ansi.Strip(m.View().Content)
		if !strings.Contains(plain, tc.message) || strings.Contains(plain, "secret-token") {
			t.Errorf("frame: %q", plain)
		}
	}
}

type testStatusError struct{ code int }

func (e *testStatusError) Error() string   { return "secret-token" }
func (e *testStatusError) StatusCode() int { return e.code }

func TestTheLocalSourceSaysLocalAndWhatItStillReads(t *testing.T) {
	feed := answerFeed(t)
	m := NewLiveModel(func(context.Context) (board.Feed, error) { return feed, nil }, nil, time.Second).WithLocal()
	pending := feed
	pending.Pending = "reading sessions and usage"
	next, _ := m.Update(readMsg{feed: pending, at: time.Date(2026, 12, 5, 2, 10, 5, 0, time.UTC)})
	m = next.(Model)
	frame := ansi.Strip(m.View().Content)
	if !strings.Contains(frame, "local · updated 02:10:05 · reading sessions and usage") || strings.Contains(frame, "offline") {
		t.Fatalf("frame:\n%s", frame)
	}
	next, _ = m.Update(readMsg{feed: feed, at: time.Date(2026, 12, 5, 2, 10, 15, 0, time.UTC)})
	m = next.(Model)
	if frame := ansi.Strip(m.View().Content); !strings.Contains(frame, "local · updated 02:10:15") || strings.Contains(frame, "reading sessions") {
		t.Fatalf("frame:\n%s", frame)
	}
}

func TestOneWaitingStepIsNotSteps(t *testing.T) {
	d := board.OverviewData{Waiting: []board.WaitingGroup{{Project: "tools/notes", Items: []board.WaitingItem{{Text: "Deploy"}}}}}
	got := ansi.Strip(fit(waitingLines(d, 80, 10, false)[0], 80, ""))
	if !strings.Contains(got, "tools/notes  1 step") || strings.Contains(got, "1 steps") {
		t.Errorf("got %q", got)
	}
}

func TestHealthNamesKeepTheirGap(t *testing.T) {
	d := board.OverviewData{Health: []board.HealthHost{{Name: "web/shop", Status: "5 uncommitted", Tone: "wait"}, {Name: "tools/notes", Status: "2 uncommitted", Tone: "wait"}}}
	var got []string
	for _, l := range healthLines(d, 6) {
		got = append(got, strings.TrimRight(ansi.Strip(fit(l, 40, "")), " "))
	}
	if len(got) != 2 || got[0] != "web/shop     5 uncommitted" || got[1] != "tools/notes  2 uncommitted" {
		t.Errorf("got %q", got)
	}
}

func TestHealthSaysHowManyItCannotShow(t *testing.T) {
	var d board.OverviewData
	for i := range 9 {
		d.Health = append(d.Health, board.HealthHost{Name: fmt.Sprintf("p/%d", i), Status: "1 uncommitted", Tone: "wait"})
	}
	lines := healthLines(d, 6)
	last := strings.TrimSpace(ansi.Strip(fit(lines[len(lines)-1], 40, "")))
	if len(lines) != 6 || last != "and 4 more" {
		t.Errorf("%d lines, last %q", len(lines), last)
	}
	if got := len(healthLines(d, 9)); got != 9 {
		t.Errorf("all fit: %d lines", got)
	}
}

// A first run that finds nothing says what the board looks for; a quiet one says nothing waits.
func TestOverviewSaysWhyItIsEmpty(t *testing.T) {
	for _, width := range []int{160, 100} {
		empty := ansi.Strip(RenderOverview(board.OverviewData{NoProjects: true}, width, 30, "local"))
		if !strings.Contains(empty, "No projects found") || !strings.Contains(empty, "-roots") {
			t.Errorf("%d columns, no projects:\n%s", width, empty)
		}
		quiet := ansi.Strip(RenderOverview(board.OverviewData{}, width, 30, "local"))
		if !strings.Contains(quiet, "Nothing waits on you") || strings.Contains(quiet, "No projects found") {
			t.Errorf("%d columns, nothing waiting:\n%s", width, quiet)
		}
	}
}

// The tabs keep their full names whenever the row fits, and shorten only when it does not.
func TestTabsKeepTheirNamesWhenTheyFit(t *testing.T) {
	if row := ansi.Strip(tabs(0, 100)[0]); !strings.Contains(row, "Overview") || !strings.Contains(row, "Projects") {
		t.Errorf("100 columns: %q", row)
	}
	if row := ansi.Strip(tabs(0, 60)[0]); !strings.Contains(row, " Over ") || strings.Contains(row, "Overview") {
		t.Errorf("60 columns: %q", row)
	}
}
