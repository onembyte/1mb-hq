package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func detailedAgentFeed(t *testing.T) board.Feed {
	t.Helper()
	f := answerFeed(t)
	f.Agents.Runs[0] = json.RawMessage(`{"engine":"claude","session":"12345678-main","title":"Checkout build","project":"web/shop","first":"2026-12-04T10:00:00","last":"2026-12-04T16:11:00","models":[["claude-opus-5-5",100],["claude-fable-5-2",20]],"turns":42,"subagent_turns":3,"api_errors":2,"tokens_in":2000000000,"tokens_out":4000000,"tokens_cached":1500000000,"tools":[["Bash",80],["Read",30],["Edit",20],["Write",40],["Search",12],["Grep",11],["Task",10]],"subagents":[["general-purpose",10],["fork",4]],"limit_hits":[["2026-11-01","five_hour",1]],"origin":"interactive"}`)
	f.Agents.Runs[1] = json.RawMessage(`{"engine":"claude","session":"abcdef01-child","title":"Map flows","agent":"Explore","parent":"12345678-main","project":"security/scanner","first":"2026-12-04T11:00:00","last":"2026-12-04T11:10:00","turns":2,"tokens_in":1200,"tokens_out":500}`)
	return f
}

func TestAgentDetailsAtWideAndNarrowSizes(t *testing.T) {
	d := board.Agents(detailedAgentFeed(t))
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		frame := renderAgents(d, 0, 0, size[0], size[1], "live", true)
		lines := strings.Split(frame, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%v: %d lines", size, len(lines))
		}
		for i, row := range lines {
			if w := ansi.StringWidth(row); w != size[0] {
				t.Errorf("%v line %d width %d", size, i, w)
			}
		}
		plain := ansi.Strip(frame)
		for _, want := range []string{"Run details", "Checkout build", "main · claude · web/shop", "first", "2026-12-04 10:00 UTC", "last", "2026-12-04 16:11 UTC", "models", "claude-opus-5-5 100", "origin", "interactive", "turns", "42 + 3 sub", "errors", "2", "tokens", "in 2.0B · out 4.0M · cached 1.5B", "tools", "Bash 80", "subagents", "general-purpose 10", "limits", "2026-11-01  5-hour  1 refused", "up/down run", "enter close", "left/right view", "q quit"} {
			if !strings.Contains(plain, want) {
				t.Errorf("%v lacks %q", size, want)
			}
		}
		if size[0] == 160 {
			if !strings.Contains(ansi.Strip(lines[7]), "Recent runs") || !strings.Contains(ansi.Strip(lines[7]), "Run details") || strings.Contains(ansi.Strip(lines[8]), "Tools") {
				t.Errorf("wide split: %q / %q", lines[7], lines[8])
			}
			if !strings.Contains(plain, "│ "+strings.Repeat(" ", detailLabelWidth)+"Grep 11 · Task 10") {
				t.Error("tools did not wrap under their first value")
			}
		} else if strings.Contains(plain, "Recent runs") {
			t.Error("narrow details did not replace runs")
		}
		parent := ansi.Strip(renderAgents(d, 1, 0, size[0], size[1], "live", true))
		if !strings.Contains(parent, "in") || !strings.Contains(parent, "Checkout build") || !strings.Contains(parent, "Explore · claude · security/scanner") {
			t.Errorf("%v parent details missing", size)
		}
	}
}

func TestAgentDetailsKeys(t *testing.T) {
	f := detailedAgentFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "right")
	m, _ = press(m, "right")
	m, _ = press(m, "right")
	m, _ = press(m, "enter")
	if !m.agentDetails || !strings.Contains(ansi.Strip(m.View().Content), "Run details") {
		t.Fatal("enter did not open details")
	}
	m, _ = press(m, "down")
	if m.agentSelected != 1 || !strings.Contains(ansi.Strip(m.View().Content), "Explore · claude · security/scanner") {
		t.Fatal("details did not follow selection")
	}
	m, _ = press(m, "up")
	if m.agentSelected != 0 {
		t.Fatal("up did not move selection")
	}
	m, _ = press(m, "esc")
	if m.agentDetails {
		t.Fatal("esc did not close details")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	if m.agentDetails {
		t.Fatal("enter did not close details")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "right")
	if m.agentDetails || m.tab != 4 {
		t.Fatal("right did not leave and close details")
	}
	m, _ = press(m, "left")
	m, _ = press(m, "enter")
	m, _ = press(m, "left")
	if m.agentDetails || m.tab != 2 {
		t.Fatal("left did not leave and close details")
	}
	m, _ = press(m, "right")
	m, _ = press(m, "enter")
	empty := f
	empty.Agents.Runs = nil
	next, _ = m.Update(readMsg{feed: empty, at: time.Now()})
	m = next.(Model)
	if m.agentDetails || strings.Contains(ansi.Strip(m.View().Content), "Run details") {
		t.Fatal("details remained open after runs disappeared")
	}
}

func TestAgentDetailsWrapBeforeCutting(t *testing.T) {
	run := board.AgentRun{Name: "Run", Where: "main · claude · test", Tools: "VeryLongToolNameThatNeedsMoreThanOneLine 12", TurnsText: "1", TokensIn: "1", TokensOut: "2", TokensCached: "3"}
	rows := agentDetailLines(run, 25, 20)
	var joined string
	for _, row := range rows {
		for _, part := range row {
			joined += part.text
		}
	}
	if strings.Contains(joined, "…") || !strings.Contains(strings.ReplaceAll(joined, " ", ""), "VeryLongToolNameThatNeedsMoreThanOneLine12") {
		t.Fatalf("long tool was cut before wrapping: %q", joined)
	}
	cut := agentDetailLines(run, 25, 3)
	if len(cut) != 3 || !strings.Contains(ansi.Strip(fit(cut[2], 25, "")), "more lines, pgdn") {
		t.Fatalf("vertical overflow does not say what is below: %+v", cut)
	}
}

func TestRenderAgentsFixture(t *testing.T) {
	d := board.Agents(answerFeed(t))
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		frame := renderAgents(d, 0, 0, size[0], size[1], "live")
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
		for _, want := range []string{"Running now", "Recent runs", "shop-builder", "Checkout build", "session abcdef01", "2.0B / 4.0M", "413.9k / 999", "up/down run", "enter details", "left/right view", "q quit"} {
			if !strings.Contains(plain, want) {
				t.Errorf("%v lacks %q", size, want)
			}
		}
		if !strings.Contains(lines[2], "Running now") || !strings.Contains(lines[7], "Recent runs") {
			t.Errorf("%v box heights differ: %q / %q", size, lines[2], lines[7])
		}
		if size[0] == 80 && (strings.Contains(plain, "Tools") || strings.Contains(plain, "What it is doing")) {
			t.Error("narrow view retained wide columns")
		}
		if size[0] == 160 && (!strings.Contains(plain, "Tools") || !strings.Contains(plain, "What it is doing") || !strings.Contains(plain, "Bash 80 · Read 30 · Edit 20")) {
			t.Error("wide view missing columns")
		}
	}
}

func TestAgentsKeysAndScrolling(t *testing.T) {
	f := answerFeed(t)
	for i := 0; i < 50; i++ {
		raw := fmt.Sprintf(`{"engine":"codex","session":"%08d-long","project":"~/src","last":"2026-12-04T12:00:00","turns":1}`, i)
		f.Agents.Runs = append(f.Agents.Runs, []byte(raw))
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	if m.tab != 3 || m.agentSelected != 0 {
		t.Fatal("Agents tab did not open")
	}
	m, _ = press(m, "pgdown")
	if m.agentSelected == 0 || m.agentOffset == 0 {
		t.Fatalf("page did not move selection and scroll: %d/%d", m.agentSelected, m.agentOffset)
	}
	m, _ = press(m, "ctrl+d")
	if m.agentSelected <= 1 {
		t.Fatal("half page did not move")
	}
	for range 100 {
		m, _ = press(m, "down")
	}
	if m.agentSelected != len(m.agentData.Runs)-1 || m.agentOffset == 0 || !strings.Contains(ansi.Strip(m.View().Content), "session 00000049") {
		t.Fatalf("bottom not visible: %d/%d", m.agentSelected, m.agentOffset)
	}
	m, _ = press(m, "j")
	if m.agentSelected != len(m.agentData.Runs)-1 {
		t.Fatal("selection passed bottom")
	}
	m, _ = press(m, "pgup")
	m, _ = press(m, "ctrl+u")
	if m.agentSelected >= len(m.agentData.Runs)-1 {
		t.Fatal("page up did not move")
	}
	for range 100 {
		m, _ = press(m, "up")
	}
	m, _ = press(m, "k")
	if m.agentSelected != 0 || m.agentOffset != 0 {
		t.Fatal("selection passed top")
	}
	m, _ = press(m, "a")
	if m.screen != answerScreen {
		t.Fatal("a did not open answer screen")
	}
	m, _ = press(m, "esc")
	if m.tab != 3 {
		t.Fatal("answer did not return to Agents")
	}
	m, _ = press(m, "tab")
	if m.tab != 4 || !strings.Contains(m.View().Content, "Projects · 5 active") {
		t.Fatal("tab did not move to Projects")
	}
}

func TestAgentsEmpty(t *testing.T) {
	f := answerFeed(t)
	f.Agents.LiveAgents = nil
	plain := ansi.Strip(renderAgents(board.Agents(f), 0, 0, 80, 24, "live"))
	if !strings.Contains(plain, "Nothing is running.") || strings.Contains(plain, "No runs this week.") {
		t.Fatal("empty live state missing or runs hidden")
	}
	f = answerFeed(t)
	f.Agents.Runs = nil
	plain = ansi.Strip(renderAgents(board.Agents(f), 0, 0, 80, 24, "live"))
	if !strings.Contains(plain, "No runs this week.") || strings.Contains(plain, "Nothing is running.") {
		t.Fatal("empty runs state missing or live sessions hidden")
	}
}

func TestAgentsWhileReading(t *testing.T) {
	m := NewModel(func(context.Context) (board.Feed, error) { return board.Feed{}, nil }, time.Second)
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	plain := ansi.Strip(m.View().Content)
	if !strings.Contains(plain, "Reading the board") || strings.Contains(plain, "This view comes later.") {
		t.Fatalf("Agents loading state: %q", plain)
	}
}

func TestAgentCellsKeepAGapWhenCut(t *testing.T) {
	if got := agentCell("lab/weather-forecast", 20, false); got != "lab/weather-foreca… " {
		t.Fatalf("cut cell = %q", got)
	}
	if got := agentCell("ops/board", 12, false); got != "ops/board   " {
		t.Fatalf("short cell = %q", got)
	}
	if got := agentCell("931", 6, true); got != "   931" {
		t.Fatalf("number cell = %q", got)
	}
}

func detailText(rows []line, width int) []string {
	var out []string
	for _, row := range rows {
		out = append(out, ansi.Strip(fit(row, width, "")))
	}
	return out
}

func TestRunDetailsValuesShareOneColumn(t *testing.T) {
	run := board.AgentRun{Name: "Run", Where: "main · claude · x", ParentName: "session 0a1b2c3d",
		First: "2026-11-01 09:00 UTC", Last: "2026-11-03 12:00 UTC", TurnsText: "80",
		TokensIn: "3.0B", TokensOut: "5.0M", TokensCached: "2.0B",
		Tools:     "Bash 100 · ScheduleWakeup 20 · Write 30 · Read 40 · Edit 20 · SendMessage 10",
		Subagents: "general-purpose 10 · fork 4", Limits: []string{"2026-11-01  5-hour  1 refused", "2026-11-03  5-hour  2 refused"}}
	rows := detailText(agentDetailLines(run, 54, 40), 50)
	column := -1
	for _, row := range rows[2:] {
		start := len(row) - len(strings.TrimLeft(row, " "))
		label := strings.Fields(row)[0]
		at := start
		if start == 0 {
			at = strings.Index(row, label) + len(label)
			at += len(row[at:]) - len(strings.TrimLeft(row[at:], " "))
		}
		if column == -1 {
			column = at
		}
		if at != column {
			t.Fatalf("a value starts at %d, not %d: %q\n%s", at, column, row, strings.Join(rows, "\n"))
		}
	}
	if !strings.HasPrefix(rows[len(rows)-2], "limits") || !strings.Contains(rows[len(rows)-2], "2026-11-01") {
		t.Fatalf("the first limit is not on the limits line:\n%s", strings.Join(rows, "\n"))
	}
}

func TestRunDetailsScrollWithPageKeys(t *testing.T) {
	f := answerFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Minute, func(context.Context, string, string, string) error { return nil })
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 16})
	next, _ = next.(Model).Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "right")
	m, _ = press(m, "right")
	m, _ = press(m, "right")
	long := m.agentData.Runs[0]
	long.Tools = strings.Repeat("ToolName 1 · ", 40) + "LastTool 9"
	m.agentData.Runs[0] = long
	m, _ = press(m, "enter")
	first := ansi.Strip(m.View().Content)
	if !strings.Contains(first, "more lines, pgdn") || strings.Contains(first, "LastTool 9") {
		t.Fatalf("the top of long details:\n%s", first)
	}
	if !strings.Contains(first, "pgdn/pgup details") {
		t.Fatalf("the status bar does not name the details scroll:\n%s", first)
	}
	for i := 0; i < 20; i++ {
		m, _ = press(m, "pgdown")
	}
	end := ansi.Strip(m.View().Content)
	if !strings.Contains(end, "LastTool 9") || strings.Contains(end, "more lines, pgdn") {
		t.Fatalf("the end of long details:\n%s", end)
	}
	if m.agentSelected != 0 {
		t.Fatal("pgdown moved the run selection while details were open")
	}
	m, _ = press(m, "pgup")
	if m.agentDetailOffset == 0 {
		t.Fatal("one pgup after the end went back to the top: the offset was not clamped")
	}
	m, _ = press(m, "down")
	if m.agentDetailOffset != 0 {
		t.Fatal("a new selection did not start its details at the top")
	}
}
