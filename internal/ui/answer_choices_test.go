package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func choicesModel(t *testing.T, send SendAnswer) Model {
	t.Helper()
	feed := answerFeed(t)
	m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Second, send)
	next, _ := m.Update(readMsg{feed: feed, at: time.Now()})
	m = next.(Model)
	m, _ = press(m, "a")
	return m
}

func TestAnswerChoicesNavigationAndBack(t *testing.T) {
	for _, back := range []string{"esc", "left"} {
		t.Run(back, func(t *testing.T) {
			m := choicesModel(t, nil)
			m, _ = press(m, "down")
			m, _ = press(m, "enter")
			if m.mode != choicesMode || m.selected != 1 || m.choiceSelected != 0 {
				t.Fatalf("opening choices: mode %d, step %d, choice %d", m.mode, m.selected, m.choiceSelected)
			}
			plain := ansi.Strip(m.View().Content)
			for _, label := range []string{"Approve", "Disapprove", "Write an answer"} {
				if !strings.Contains(plain, label) {
					t.Errorf("missing choice %q", label)
				}
			}
			m, _ = press(m, "up")
			if m.choiceSelected != 0 {
				t.Fatal("choices wrapped above first")
			}
			for _, key := range []string{"j", "down", "down", "down"} {
				m, _ = press(m, key)
			}
			if m.choiceSelected != 2 || m.selected != 1 {
				t.Fatal("choices did not stop at last or changed step")
			}
			m, _ = press(m, "k")
			if m.choiceSelected != 1 {
				t.Fatal("k did not move choice")
			}
			m, _ = press(m, back)
			if m.mode != browseMode || m.selected != 1 || m.screen != answerScreen {
				t.Fatal("back did not preserve selected step")
			}
		})
	}
}

func TestAnswerChoicesEnterUsesExistingActions(t *testing.T) {
	for _, tc := range []struct {
		choice   int
		decision string
	}{
		{0, "approve"}, {1, "disapprove"},
	} {
		t.Run(tc.decision, func(t *testing.T) {
			calls := 0
			m := choicesModel(t, func(_ context.Context, item, decision, answer string) error {
				calls++
				if item != "web/shop|PLAN.md|S.4" || decision != tc.decision || answer != "" {
					t.Errorf("sent %q %q %q", item, decision, answer)
				}
				return nil
			})
			m, _ = press(m, "enter")
			for range tc.choice {
				m, _ = press(m, "down")
			}
			m, _ = press(m, "enter")
			if m.mode != confirmMode || calls != 0 || !strings.Contains(ansi.Strip(m.View().Content), "y yes") {
				t.Fatal("choice did not reach confirmation")
			}
			m, cmd := press(m, "y")
			if cmd == nil || calls != 0 {
				t.Fatal("answer sent before command ran")
			}
			cmd()
			if calls != 1 {
				t.Fatal("answer was not sent")
			}
		})
	}
	m := choicesModel(t, nil)
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.mode != typingMode || !strings.Contains(ansi.Strip(m.View().Content), "answer >") {
		t.Fatal("Write an answer did not open text line")
	}
}

func TestAnswerLetterKeysWorkInChoices(t *testing.T) {
	for _, tc := range []struct {
		key      string
		mode     answerMode
		decision string
	}{
		{"a", confirmMode, "approve"}, {"d", confirmMode, "disapprove"}, {"t", typingMode, ""},
	} {
		m := choicesModel(t, nil)
		m, _ = press(m, "enter")
		m, _ = press(m, tc.key)
		if m.mode != tc.mode || m.decision != tc.decision {
			t.Errorf("%s: mode %d decision %q", tc.key, m.mode, m.decision)
		}
	}
}

func TestAnswerChoiceStatusAndSizes(t *testing.T) {
	m := choicesModel(t, nil)
	for _, want := range []string{"up/down step", "enter choose", "left back", "q quit"} {
		if !strings.Contains(ansi.Strip(m.View().Content), want) {
			t.Errorf("browse status lacks %q", want)
		}
	}
	m, _ = press(m, "enter")
	for _, want := range []string{"up/down choose", "enter send", "esc back"} {
		if !strings.Contains(ansi.Strip(m.View().Content), want) {
			t.Errorf("choice status lacks %q", want)
		}
	}
	for _, forbidden := range []string{"a approve", "d disapprove", "t type an answer"} {
		if strings.Contains(ansi.Strip(m.View().Content), forbidden) {
			t.Errorf("choice status names shortcut %q", forbidden)
		}
	}
	for _, size := range [][2]int{{160, 46}, {80, 24}, {79, 14}, {40, 10}, {20, 5}, {5, 2}, {1, 1}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(Model)
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) != size[1] {
			t.Errorf("%v has %d lines", size, len(lines))
		}
		for i, line := range lines {
			if got := ansi.StringWidth(line); got != size[0] {
				t.Errorf("%v line %d width %d", size, i, got)
			}
		}
		if size[0] >= 80 && size[1] >= 24 {
			plain := ansi.Strip(m.View().Content)
			if !strings.Contains(plain, m.steps[0].FullText) || !strings.Contains(plain, "Write an answer") ||
				strings.Index(plain, m.steps[0].FullText) >= strings.Index(plain, "│ Approve") {
				t.Errorf("%v lost step text or choices", size)
			}
		}
	}
}

func TestAnswerBrowseQuitKey(t *testing.T) {
	m := choicesModel(t, nil)
	_, cmd := press(m, "q")
	if cmd == nil || cmd() == nil {
		t.Fatal("q did not quit from answer browsing")
	}
}

func TestAnswerChoiceHighlightMovesWithoutChangingText(t *testing.T) {
	m := choicesModel(t, nil)
	m, _ = press(m, "enter")
	first := strings.Split(m.View().Content, "\n")
	m, _ = press(m, "down")
	second := strings.Split(m.View().Content, "\n")
	for _, label := range []string{"Approve", "Disapprove"} {
		var before, after string
		for i := range first {
			if strings.Contains(ansi.Strip(first[i]), "│ "+label) {
				before, after = first[i], second[i]
				break
			}
		}
		if before == "" || before == after || ansi.Strip(before) != ansi.Strip(after) {
			t.Errorf("choice %q did not change highlight alone: before %q after %q", label, before, after)
		}
	}
}

func TestAnswerChoicesStandApartFromTheStepText(t *testing.T) {
	m := choicesModel(t, nil)
	m, _ = press(m, "enter")
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, l := range lines {
		if at := strings.Index(l, "│ Approve"); at >= 0 && i > 0 {
			col := len([]rune(l[:at])) + 1
			above := []rune(lines[i-1])
			if strings.TrimSpace(string(above[col:min(len(above), col+20)])) != "" {
				t.Fatalf("no blank line above the choices: %q", lines[i-1])
			}
			return
		}
	}
	t.Fatal("no choices drawn")
}

func TestTheBarNamesTheEntryBeforeYes(t *testing.T) {
	var asked []string
	preview := func(_ context.Context, item, decision string) string {
		asked = append(asked, decision)
		return "adds D-013 to DECISIONS.md, superseding D-012"
	}
	m := choicesModel(t, func(context.Context, string, string, string) error { return nil }).WithPreview(preview)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 160, Height: 46})
	m = next.(Model)
	m, cmd := press(m, "a")
	if m.mode != confirmMode || cmd == nil {
		t.Fatal("approve asked for no preview")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	bar := ansi.Strip(m.View().Content)
	if !strings.Contains(bar, "y yes   n no   adds D-013 to DECISIONS.md, superseding D-012") || len(asked) != 1 || asked[0] != "approve" {
		t.Fatalf("asked %v, frame:\n%s", asked, bar)
	}
	// A preview that arrives after the choice changed is not shown.
	m, _ = press(m, "n")
	m, cmd = press(m, "d")
	stale := previewMsg{item: m.steps[m.selected].ItemID, decision: "approve", text: "adds D-099 to DECISIONS.md"}
	next, _ = m.Update(stale)
	m = next.(Model)
	if strings.Contains(ansi.Strip(m.View().Content), "D-099") || cmd == nil {
		t.Fatal("a stale preview was shown")
	}
	// On a narrow screen the keys stay and the preview is cut.
	next, _ = m.Update(cmd())
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 60, Height: 30})
	m = next.(Model)
	if frame := ansi.Strip(m.View().Content); !strings.Contains(frame, "y yes   n no") {
		t.Fatalf("keys cut:\n%s", frame)
	}
}

func TestWithoutAPreviewTheBarIsUnchanged(t *testing.T) {
	m := choicesModel(t, func(context.Context, string, string, string) error { return nil })
	m, cmd := press(m, "a")
	if m.mode != confirmMode || cmd != nil || !strings.HasSuffix(strings.TrimRight(barLine(m), " "), "y yes   n no") {
		t.Fatalf("bar %q", barLine(m))
	}
}

func barLine(m Model) string {
	for _, l := range strings.Split(ansi.Strip(m.View().Content), "\n") {
		if strings.Contains(l, "y yes") {
			return l
		}
	}
	return ""
}
