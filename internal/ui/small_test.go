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

// Every screen draws at any terminal size, however small, without panicking and without
// more lines than the terminal has.
func TestEveryScreenDrawsAtAnySize(t *testing.T) {
	feed := answerFeed(t)
	screens := map[string][]string{
		"overview": nil, "sessions": {"tab"}, "sessions questions": {"tab", "enter"},
		"tasks": {"tab", "tab"}, "agents": {"tab", "tab", "tab"}, "projects": {"tab", "tab", "tab", "tab"},
		"usage": {"tab", "tab", "tab", "tab", "tab"}, "answer": {"a"}, "choices": {"a", "enter"}, "confirm": {"a", "a"},
		"agents details":   {"tab", "tab", "tab", "enter"},
		"projects details": {"tab", "tab", "tab", "tab", "enter"},
		"projects search":  {"tab", "tab", "tab", "tab", "/"},
		"projects query":   {"tab", "tab", "tab", "tab", "/", "s", "enter"},
	}
	for name, keys := range screens {
		for _, width := range []int{1, 5, 20, 40, 79, 100, 139, 160} {
			for height := 1; height <= 14; height++ {
				t.Run(fmt.Sprintf("%s-%dx%d", name, width, height), func(t *testing.T) {
					defer func() {
						if r := recover(); r != nil {
							t.Fatalf("panic: %v", r)
						}
					}()
					m := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Minute,
						func(context.Context, string, string, string) error { return nil })
					next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
					next, _ = next.(Model).Update(readMsg{feed: feed, at: time.Now()})
					mm := next.(Model)
					for _, k := range keys {
						mm, _ = press(mm, k)
					}
					if got := strings.Count(mm.View().Content, "\n") + 1; got > height || (strings.HasPrefix(name, "sessions") && got != height) {
						t.Fatalf("%d lines for a %d-line terminal", got, height)
					}
					if name == "choices" || name == "sessions" || name == "sessions questions" {
						for i, line := range strings.Split(mm.View().Content, "\n") {
							if got := ansi.StringWidth(line); got != width {
								t.Fatalf("line %d has width %d for a %d-column terminal", i, got, width)
							}
						}
					}
					if name == "usage" && width == 79 && height == 14 {
						plain := ansi.Strip(mm.View().Content)
						if !strings.Contains(plain, "read 2 min ago") || !strings.Contains(plain, "44%") {
							t.Fatalf("small Usage screen lacks Claude reading: %s", plain)
						}
					}
				})
			}
		}
	}
}
