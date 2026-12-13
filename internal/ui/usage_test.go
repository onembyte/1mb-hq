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

func TestRenderUsageFixture(t *testing.T) {
	d := board.Usage(answerFeed(t), time.UTC)
	for _, size := range [][2]int{{160, 46}, {80, 24}} {
		frame := renderUsage(d, 0, size[0], size[1], "live")
		lines := strings.Split(frame, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%v: %d lines", size, len(lines))
		}
		for i, row := range lines {
			if got := ansi.StringWidth(row); got != size[0] {
				t.Errorf("%v line %d width %d", size, i, got)
			}
		}
		plain := ansi.Strip(frame)
		if !strings.Contains(plain, "read 2 min ago · from the status line") || !strings.Contains(plain, "3 refusals this week") || !strings.Contains(plain, "44%") || !strings.Contains(plain, "60%") {
			t.Errorf("%v lacks Claude limits or refusals", size)
		}
		if size[0] == 160 {
			if !strings.Contains(ansi.Strip(lines[3]), "5-hour window") || strings.Count(ansi.Strip(lines[3]), "5-hour window") != 2 {
				t.Errorf("%v limits are not side by side: %q", size, ansi.Strip(lines[3]))
			}
			if strings.Count(ansi.Strip(lines[11]), "╯") != 2 {
				t.Errorf("%v limit boxes have different heights", size)
			}
		} else if strings.Count(plain, "5-hour window") != 2 || strings.Index(plain, "Codex limits") < strings.Index(plain, "3 refusals this week") {
			t.Errorf("%v limits are not stacked: %q", size, plain)
		}
		if strings.Count(plain, "7-day window") != 2 {
			t.Errorf("%v lacks a 7-day window in one box", size)
		}
		if !strings.Contains(plain, d.Windows[0].Reset) || !strings.Contains(plain, d.Windows[1].Reset) {
			t.Errorf("%v cuts a reset time", size)
		}
		if !strings.Contains(plain, d.ClaudeWindows[0].Reset) || !strings.Contains(plain, d.ClaudeWindows[1].Reset) {
			t.Errorf("%v cuts a Claude reset time", size)
		}
		for _, want := range []string{"Claude Code limits", "Codex limits", "5-hour", "7-day window", "resets", "up/down scroll", "pgdn/pgup page", "left/right view", "a answer", "q quit"} {
			if !strings.Contains(plain, want) {
				t.Errorf("%v lacks %q", size, want)
			}
		}
		// At 80x24 both limit boxes fill the first screen; the tokens and projects are a scroll away.
		scrolled := ansi.Strip(renderUsage(d, 100, size[0], size[1], "live"))
		for _, want := range []string{"Tokens out per day", "4.0M", "By project", "50.0k"} {
			if !strings.Contains(plain+scrolled, want) {
				t.Errorf("%v lacks %q, scrolled or not", size, want)
			}
		}
		if size[0] == 160 && !strings.Contains(plain, "By project") {
			t.Error("wide view lacks By project on its first screen")
		}
		if size[0] == 80 && strings.Contains(strings.Join(strings.Split(plain, "\n")[2:], "\n"), "Sessions") {
			t.Error("narrow view shows Sessions header")
		}
		if size[0] == 160 && (!strings.Contains(plain, "Sessions") || !strings.Contains(plain, "Turns")) {
			t.Error("wide view lacks project columns")
		}
	}
}

func TestUsageScrollAndKeys(t *testing.T) {
	f := answerFeed(t)
	for i := 0; i < 45; i++ {
		f.Budget.ByProject = append(f.Budget.ByProject, board.UsageProjectFeed{Project: fmt.Sprintf("extra/project-%02d", i), Sessions: 1, Turns: 2})
	}
	m := NewModel(func(context.Context) (board.Feed, error) { return f, nil }, time.Second)
	next, _ := m.Update(readMsg{feed: f, at: time.Now()})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	for range 5 {
		m, _ = press(m, "tab")
	}
	if m.tab != 5 || m.usageOffset != 0 {
		t.Fatal("Usage tab did not open at top")
	}
	m, _ = press(m, "j")
	if m.usageOffset != 1 {
		t.Fatal("j did not scroll one line")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "pgdown")
	m, _ = press(m, "ctrl+d")
	if m.usageOffset <= 2 {
		t.Fatal("page keys did not scroll")
	}
	for range 200 {
		m, _ = press(m, "down")
	}
	bottom := m.usageOffset
	if bottom != usageMaxOffset(m.usageData, 80, 24) || !strings.Contains(ansi.Strip(m.View().Content), "extra/project-44") {
		t.Fatalf("bottom clamp: %d", bottom)
	}
	m, _ = press(m, "j")
	if m.usageOffset != bottom {
		t.Fatal("scrolled past bottom")
	}
	m, _ = press(m, "pgup")
	m, _ = press(m, "ctrl+u")
	for range 200 {
		m, _ = press(m, "up")
	}
	m, _ = press(m, "k")
	if m.usageOffset != 0 {
		t.Fatal("scrolled past top")
	}
	m, _ = press(m, "a")
	if m.screen != answerScreen {
		t.Fatal("a did not open answers")
	}
	m, _ = press(m, "esc")
	if m.tab != 5 {
		t.Fatal("answers did not return to Usage")
	}
	m, _ = press(m, "j")
	m, _ = press(m, "tab")
	if m.tab != 0 || !strings.Contains(m.View().Content, "Waiting on you") {
		t.Fatal("tab did not wrap to Overview")
	}
	for range 5 {
		m, _ = press(m, "tab")
	}
	if m.usageOffset != 0 {
		t.Fatal("Usage did not reset on re-entry")
	}
}

func TestUsageEmpty(t *testing.T) {
	f := answerFeed(t)
	f.Budget.ClaudeHits = nil
	f.Budget.ClaudeRate = nil
	f.Budget.CodexRate = nil
	f.Budget.Daily = nil
	f.Budget.ByProject = nil
	plain := ansi.Strip(renderUsage(board.Usage(f, time.UTC), 0, 80, 24, "live"))
	for _, want := range []string{"no reading yet", "No refusals this week.", "No Codex reading.", "No token use this week.", "No project use this week."} {
		if !strings.Contains(plain, want) {
			t.Errorf("empty view lacks %q", want)
		}
	}
}

func TestUsageResetWindows(t *testing.T) {
	d := board.Usage(answerFeed(t), time.UTC)
	d.ClaudeWindows[0].IsReset, d.ClaudeWindows[0].Reset = true, "at Fri 13:00"
	d.Windows[0].IsReset, d.Windows[0].Reset = true, "at Fri 13:00"
	for _, row := range []line{usageClaudeLines(d, 20)[0], usageCodexLines(d)[0]} {
		if row[1].text != "" || len([]rune(row[2].text)) != 39 || row[3].text != " reset" || row[3].fg != "muted" || row[4].text != " at Fri 13:00" || row[4].fg != "muted" {
			t.Fatalf("reset bar or tone: %+v", row)
		}
	}
	plain := ansi.Strip(renderUsage(d, 0, 160, 46, "live"))
	if strings.Count(plain, "reset at Fri 13:00") != 2 || strings.Contains(plain, "44%") || strings.Contains(plain, "10%") {
		t.Fatalf("reset windows not drawn in both boxes:\n%s", plain)
	}
}

func TestUsageShortHeightCutsRefusalDaysFirst(t *testing.T) {
	d := board.Usage(answerFeed(t), time.UTC)
	for _, width := range []int{160, 80} {
		frame := renderUsage(d, 0, width, 11, "live")
		plain := ansi.Strip(frame)
		if len(strings.Split(frame, "\n")) != 11 || !strings.Contains(plain, "44%") || !strings.Contains(plain, "60%") || !strings.Contains(plain, "read 2 min ago · from the status line") || !strings.Contains(plain, "3 refusals this week") || !strings.Contains(plain, "2 more days") || strings.Contains(plain, "2 refused") {
			t.Fatalf("%d-column short Usage view dropped limits before refusal days:\n%s", width, plain)
		}
	}
}

func TestUsageCodexLinesReadAsWords(t *testing.T) {
	d := board.UsageData{HasCodex: true, Plan: "plus", ReadAge: "now",
		Windows: []board.UsageWindow{{Name: "5-hour window", Used: 29, Reset: "resets Fri 17:30"}}}
	text := ""
	for _, l := range usageCodexLines(d) {
		text += ansi.Strip(fit(l, 80, "")) + "\n"
	}
	if !strings.Contains(text, "━ 29% ") || !strings.Contains(text, "plan plus · read now") || strings.Contains(text, "now ago") {
		t.Fatalf("codex lines:\n%s", text)
	}
	d.ReadAge = "3 min"
	text = ""
	for _, l := range usageCodexLines(d) {
		text += ansi.Strip(fit(l, 80, "")) + "\n"
	}
	if !strings.Contains(text, "read 3 min ago") {
		t.Fatalf("codex lines:\n%s", text)
	}
}
