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

func sessionFeed(t *testing.T) board.Feed {
	t.Helper()
	const raw = `{"now_utc":"2026-12-04T13:00:00","agents":{"live_agents":[{"session":{"session":"a","name":"Alpha","project":"home/recipes","cwd":"/home/someone/src/recipes","host":"laptop","pid":48213,"started":"2026-12-04T10:00:00"},"state":{"state":"working","label":"Working","tone":"doing","since":"2026-12-04T12:30:00","detail":"sketching a page"},"facts":{"ai_title":"Sketch the layout","recap":"Old recap","open_tool":"Edit","open_subagents":2,"last_activity":"2026-12-04T12:59:00","next_wake":"2026-12-04T14:00:00","lines_added":412,"lines_removed":88,"model":"gpt-6-sol"}},{"session":{"session":"b","name":"Beta","project":"garden","cwd":"/tmp/beta"},"state":{"label":"Idle","tone":"ok"}},{"session":{"session":"c","name":"Gamma","project":"~/src"},"state":{"label":"Shell","tone":"wait"}}]},"your_call":[{"project":"home/recipes","file":"PLAN.md","since":"2026-12-04","task":{"id":"S.1","text":"Choose the page size"}},{"project":"garden/beds","file":"PLAN.md","since":"2026-12-04","task":{"id":"D.1","text":"Review the form"}},{"project":"home/recipes-extra","file":"PLAN.md","task":{"text":"Wrong step"}}]}`
	f, err := board.Decode(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	f.Cards = map[string]board.SessionCard{"a": {Summary: "A concise card summary about sketching the layout.", Decisions: []board.SessionDecision{{Text: "Should the page have a border?", Quote: "A longer quote about where the border should go and why."}}}, "c": {Summary: "Home card"}}
	return f
}

func TestSessionFramesAndFacts(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	d := board.Sessions(sessionFeed(t))
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		frame := renderSessions(d, 0, 0, false, 0, 0, false, "", "", size[0], size[1], "live")
		rows := strings.Split(frame, "\n")
		if len(rows) != size[1] {
			t.Fatalf("%v height %d", size, len(rows))
		}
		for i, row := range rows {
			if ansi.StringWidth(row) != size[0] {
				t.Fatalf("%v row %d width %d", size, i, ansi.StringWidth(row))
			}
		}
		plain := ansi.Strip(frame)
		for _, want := range []string{"Sessions · 3 live", "Alpha", "2 waiting", "garden", "1 waiting", "up/down session", "enter questions", "o open", "left/right view", "q quit"} {
			if !strings.Contains(plain, want) {
				t.Errorf("%v missing %q", size, want)
			}
		}
		if size[0] == 160 {
			for _, want := range []string{"a answer", "Sketch the layout", "A concise card summary", "folder", "~/src/recipes", "project", "state", "sketching a page", "host", "laptop · pid 48213", "model", "gpt-6-sol", "started", "active", "now", "Edit", "2 subagents", "next wake", "changed", "+412 -88 lines", "Waiting on you · 2", "Choose the page size", "Should the page have a border?"} {
				if !strings.Contains(plain, want) {
					t.Errorf("wide missing %q", want)
				}
			}
		} else if strings.Contains(plain, "A concise card summary") {
			t.Error("narrow list showed details")
		}
	}
}

func TestSessionQuestionFlow(t *testing.T) {
	f := sessionFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "right")
	if m.tab != 1 {
		t.Fatal("Sessions tab absent")
	}
	m, _ = press(m, "enter")
	if !m.sessionQuestions || m.sessionQuestion != 0 {
		t.Fatalf("questions not focused: %+v", m)
	}
	m, _ = press(m, "enter")
	if m.screen != answerScreen || m.mode != choicesMode || m.steps[m.selected].ID != "S.1" {
		t.Fatal("step did not open its choices")
	}
	m, _ = press(m, "esc")
	if m.screen != overviewScreen || !m.sessionQuestions || m.sessionQuestion != 0 {
		t.Fatal("did not return to question")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "left")
	if m.screen != overviewScreen || !m.sessionQuestions || m.sessionQuestion != 0 {
		t.Fatal("left did not return to question")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.screen != overviewScreen || !m.sessionQuote || !strings.Contains(ansi.Strip(m.View().Content), "Answer it in its chat for now.") {
		t.Fatal("asked quote absent")
	}
	m, _ = press(m, "right")
	if m.tab != 2 || m.sessionQuestions {
		t.Fatal("right from questions did not switch views")
	}
	m, _ = press(m, "left")
	m, _ = press(m, "enter")
	if !m.sessionQuestions {
		t.Fatal("questions did not reopen")
	}
	m, _ = press(m, "esc")
	if m.sessionQuestions {
		t.Fatal("esc did not leave questions")
	}
	m, _ = press(m, "right")
	if m.tab != 2 {
		t.Fatal("right did not switch view")
	}
}

func TestSessionSparseAndEmptyStates(t *testing.T) {
	f := sessionFeed(t)
	d := board.Sessions(f)
	var beta board.SessionView
	for _, g := range d.Groups {
		for _, s := range g.Sessions {
			if s.Agent.Session.Name == "Beta" {
				beta = s
			}
		}
	}
	rows, _ := sessionDetailRows(beta, d.NowUTC, 80)
	var plain string
	for _, row := range rows {
		for _, part := range row {
			plain += part.text
		}
		plain += "\n"
	}
	for _, want := range []string{"folder", "/tmp/beta", "project", "garden", "state", "Idle", "Review the form"} {
		if !strings.Contains(plain, want) {
			t.Errorf("sparse missing %q", want)
		}
	}
	for _, absent := range []string{"summary", "host", "model", "started", "active", "next wake", "changed", "Wrong step"} {
		if strings.Contains(plain, absent) {
			t.Errorf("sparse has %q", absent)
		}
	}
	f.Cards = nil
	d = board.Sessions(f)
	var alpha board.SessionView
	for _, g := range d.Groups {
		for _, s := range g.Sessions {
			if s.Agent.Session.Name == "Alpha" {
				alpha = s
			}
		}
	}
	if alpha.Agent.Session.Name == "" || alpha.Waiting() != 1 {
		t.Fatalf("cardless session: %+v", alpha)
	}
	fallback, _ := sessionDetailRows(alpha, d.NowUTC, 80)
	plain = ""
	for _, row := range fallback {
		for _, part := range row {
			plain += part.text
		}
		plain += "\n"
	}
	if !strings.Contains(plain, "Old recap") || strings.Contains(plain, "asked") {
		t.Fatalf("cardless details: %s", plain)
	}
	f.Agents.LiveAgents = nil
	f.Cards = nil
	for _, width := range []int{80, 160} {
		frame := ansi.Strip(renderSessions(board.Sessions(f), 0, 0, false, 0, 0, false, "", "", width, 24, "live"))
		if !strings.Contains(frame, "Sessions · 0 live") || !strings.Contains(frame, "No session is running.") || strings.Contains(frame, "Waiting on you ·") {
			t.Errorf("empty %d: %s", width, frame)
		}
	}
}

func TestSessionAnswerSendReturnsToQuestion(t *testing.T) {
	f := sessionFeed(t)
	step := board.WaitingStep{Project: "home/recipes", File: "PLAN.md", Since: "2026-12-03"}
	step.Task.ID = "S.2"
	step.Task.Text = "Pick the hinge"
	f.YourCall = append(f.YourCall, step)
	sends := 0
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second, func(_ context.Context, item, decision, answer string) error {
		sends++
		if item != "home/recipes|PLAN.md|S.2" || decision != "approve" || answer != "" {
			t.Errorf("send %q %q %q", item, decision, answer)
		}
		return nil
	})
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	for _, key := range []string{"right", "enter", "down", "enter", "enter", "y"} {
		var cmd tea.Cmd
		m, cmd = press(m, key)
		if key == "y" {
			if cmd == nil {
				t.Fatal("no send command")
			}
			next, _ = m.Update(cmd())
			m = next.(Model)
		}
	}
	if sends != 1 || m.screen != overviewScreen || m.tab != 1 || !m.sessionQuestions || m.sessionQuestion != 1 || m.sessionSelected != 0 {
		t.Fatalf("return state sends %d tab %d screen %d question %d", sends, m.tab, m.screen, m.sessionQuestion)
	}
}

func TestSessionPagesAndLongQuestionDetails(t *testing.T) {
	f := sessionFeed(t)
	f.Cards["a"] = board.SessionCard{Summary: strings.Repeat("Long summary about a printed enclosure. ", 40), Decisions: []board.SessionDecision{{Text: "Should the page have a border?", Quote: "The lid should be removable."}}}
	for i := 0; i < 30; i++ {
		a := f.Agents.LiveAgents[0]
		a.Session.Session = fmt.Sprintf("extra-%02d", i)
		a.Session.Name = fmt.Sprintf("Extra %02d", i)
		a.Session.Project = "other"
		f.Agents.LiveAgents = append(f.Agents.LiveAgents, a)
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	m, _ = press(m, "right")
	m, _ = press(m, "pgdown")
	if m.sessionSelected == 0 || m.sessionOffset == 0 {
		t.Fatalf("list page: selected %d offset %d", m.sessionSelected, m.sessionOffset)
	}
	m, _ = press(m, "pgup")
	for m.sessionSelected > 0 {
		m, _ = press(m, "up")
	}
	m, _ = press(m, "enter")
	if !m.sessionQuestions || m.sessionDetailOffset == 0 {
		t.Fatalf("long details did not scroll to first question: %d", m.sessionDetailOffset)
	}
	before := m.sessionDetailOffset
	m, _ = press(m, "pgdown")
	bottom := m.sessionDetailOffset
	if bottom < before {
		t.Fatal("pgdown moved upward")
	}
	m, _ = press(m, "pgdown")
	if m.sessionDetailOffset != bottom {
		t.Fatalf("pgdown passed detail bottom: %d want %d", m.sessionDetailOffset, bottom)
	}
	m, _ = press(m, "pgup")
	if m.sessionDetailOffset >= before {
		t.Fatal("pgup did not scroll detail")
	}
	m, _ = press(m, "pgdown")
	if m.sessionDetailOffset != bottom {
		t.Fatalf("pgdown did not return to bottom: %d want %d", m.sessionDetailOffset, bottom)
	}
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if !strings.Contains(ansi.Strip(m.View().Content), "Answer it in its chat for now.") {
		t.Fatal("asked quote hidden below long details")
	}
}

func sessionPlain(rows []line) []string {
	var out []string
	for _, row := range rows {
		text := ""
		for _, s := range row {
			text += s.text
		}
		out = append(out, text)
	}
	return out
}

func TestSessionListColumnsLineUp(t *testing.T) {
	f := sessionFeed(t)
	f.Agents.LiveAgents[1].Session.Name = "a-much-longer-session-name"
	rows, positions := sessionListRows(board.Sessions(f), 70)
	plain := sessionPlain(rows)
	stateCol, waitCol := -1, -1
	for _, at := range positions {
		row := plain[at]
		trimmed := strings.TrimLeft(row, " ")
		name := strings.SplitN(trimmed, "  ", 2)[0]
		rest := strings.TrimLeft(trimmed[len(name):], " ")
		col := len([]rune(row)) - len([]rune(rest))
		if stateCol == -1 {
			stateCol = col
		} else if col != stateCol {
			t.Errorf("state column %d, want %d: %q", col, stateCol, row)
		}
		if i := strings.Index(row, "waiting"); i >= 0 {
			end := len([]rune(row[:i])) + len("waiting")
			if waitCol == -1 {
				waitCol = end
			} else if end != waitCol {
				t.Errorf("waiting ends at %d, want %d: %q", end, waitCol, row)
			}
		}
	}
}

func TestSessionTimesReadAsAgesAndOnlyAWakeAhead(t *testing.T) {
	f := sessionFeed(t)
	d := board.Sessions(f)
	s, _ := sessionAt(d, 0)
	rows, _ := sessionDetailRows(s, f.NowUTC, 120)
	text := strings.Join(sessionPlain(rows), "\n")
	for _, want := range []string{"Working · for 30 min", "1 min ago", "next wake"} {
		if !strings.Contains(text, want) {
			t.Errorf("details lack %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "since") {
		t.Errorf("state still says since:\n%s", text)
	}
	f.Agents.LiveAgents[0].Facts.NextWake = "2026-12-04T12:00:00"
	s, _ = sessionAt(board.Sessions(f), 0)
	rows, _ = sessionDetailRows(s, f.NowUTC, 120)
	if text := strings.Join(sessionPlain(rows), "\n"); strings.Contains(text, "next wake") {
		t.Errorf("a wake in the past still shows:\n%s", text)
	}
}

func TestSessionStateDetailTimeReadsLocal(t *testing.T) {
	f := sessionFeed(t)
	f.Agents.LiveAgents[0].State.Label = "looping · next wake"
	f.Agents.LiveAgents[0].State.Detail = "2026-12-04T14:00:00"
	s, _ := sessionAt(board.Sessions(f), 0)
	rows, _ := sessionDetailRows(s, f.NowUTC, 120)
	text := strings.Join(sessionPlain(rows), "\n")
	local := time.Date(2026, 12, 4, 14, 0, 0, 0, time.UTC).In(time.Local).Format("15:04")
	if !strings.Contains(text, "looping · next wake "+local+" · for 30 min") || strings.Contains(text, "2026-12-04T14:00:00") {
		t.Errorf("state line wrong:\n%s", text)
	}
	f = sessionFeed(t)
	s, _ = sessionAt(board.Sessions(f), 0)
	rows, _ = sessionDetailRows(s, f.NowUTC, 120)
	if text := strings.Join(sessionPlain(rows), "\n"); !strings.Contains(text, "Working · for 30 min · sketching a page") {
		t.Errorf("a text detail moved:\n%s", text)
	}
}

// askedQuestion opens the Sessions tab on Alpha's chat question (after its one step) and presses enter on it.
func askedQuestion(t *testing.T, jump JumpSession) (Model, tea.Cmd) {
	t.Helper()
	f := sessionFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second).WithJump(jump)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	next, _ = next.(Model).Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	for _, key := range []string{"right", "enter", "down"} {
		m, _ = press(m, key)
	}
	return press(m, "enter")
}

func TestSessionAskedQuestionJumpsToItsTab(t *testing.T) {
	var asked []string
	jump := func(_ context.Context, a board.LiveAgent) (string, error) {
		asked = append(asked, fmt.Sprintf("%s %d %s", a.Session.Host, a.Session.PID, a.Session.Session))
		return "Brought its Terminal tab to the front.", nil
	}
	m, cmd := askedQuestion(t, jump)
	if cmd == nil {
		t.Fatal("enter on an asked question started no jump")
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Looking for its Terminal tab.") || strings.Contains(view, "Answer it in its chat for now.") {
		t.Fatalf("no word while looking:\n%s", view)
	}
	next, _ := m.Update(cmd())
	m = next.(Model)
	if len(asked) != 1 || asked[0] != "laptop 48213 a" {
		t.Fatalf("jump got %v", asked)
	}
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Brought its Terminal tab to the front.") || !strings.Contains(view, "A longer quote about where the border") {
		t.Fatalf("result or quote absent:\n%s", view)
	}
}

func TestSessionJumpErrorShowsItsSentence(t *testing.T) {
	jump := func(context.Context, board.LiveAgent) (string, error) {
		return "", fmt.Errorf("It runs on server: answer it there.")
	}
	m, cmd := askedQuestion(t, jump)
	next, _ := m.Update(cmd())
	if view := ansi.Strip(next.(Model).View().Content); !strings.Contains(view, "It runs on server: answer it there.") {
		t.Fatalf("error sentence absent:\n%s", view)
	}
}

func TestSessionJumpResultForAnotherQuestionIsDropped(t *testing.T) {
	jump := func(context.Context, board.LiveAgent) (string, error) {
		return "Brought its Terminal tab to the front.", nil
	}
	m, cmd := askedQuestion(t, jump)
	m, _ = press(m, "up")
	next, _ := m.Update(cmd())
	m = next.(Model)
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if view := ansi.Strip(m.View().Content); strings.Contains(view, "Brought its Terminal tab") {
		t.Fatalf("a stale result shows:\n%s", view)
	}
}

func TestSessionWithoutJumpKeepsTheChatWords(t *testing.T) {
	m, cmd := askedQuestion(t, nil)
	if cmd != nil || !strings.Contains(ansi.Strip(m.View().Content), "Answer it in its chat for now.") {
		t.Fatal("a board without a jump changed")
	}
}
