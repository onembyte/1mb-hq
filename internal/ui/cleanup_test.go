package ui

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func oldRows() []board.OldSession {
	at := time.Date(2026, 12, 1, 12, 34, 0, 0, time.UTC)
	return []board.OldSession{
		{ID: "12345678-1234-5678-9abc-123456789abc", LastUsed: at, Bytes: 12_400_000},
		{ID: "abcdef01-1234-5678-9abc-123456789abc", LastUsed: at.Add(time.Hour), Bytes: 299_600_000},
	}
}

func cleanupModel(t *testing.T, width int, list ListOld, move MoveOld) Model {
	t.Helper()
	m := projectsTab(t, nil, width).WithCleanup(list, move)
	m, _ = press(m, "enter")
	return m
}

func finishCleanupCmd(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("cleanup did not return a command")
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}

func TestCleanupOnlyOpensFromProjectDetailsWithBothFunctions(t *testing.T) {
	list := func(string) ([]board.OldSession, error) { t.Fatal("list ran in Update"); return nil, nil }
	move := func(context.Context, string, []string) board.Moved { t.Fatal("unexpected move"); return board.Moved{} }
	for _, m := range []Model{
		projectsTab(t, nil, 160).WithCleanup(list, move),
		cleanupModel(t, 160, nil, nil), cleanupModel(t, 160, list, nil), cleanupModel(t, 160, nil, move),
	} {
		m, cmd := press(m, "d")
		if cmd != nil || strings.Contains(plainView(m), "Looking for old sessions.") || strings.Contains(plainView(m), "d clean up") {
			t.Fatal("unavailable cleanup was offered or run")
		}
	}
	for tab := 0; tab < 6; tab++ {
		if tab == 4 {
			continue
		}
		m := cleanupModel(t, 160, list, move)
		m.tab = tab
		_, cmd := press(m, "d")
		if cmd != nil {
			t.Fatalf("tab %d started cleanup", tab)
		}
	}
}

func TestCleanupListsInACommandAndRendersRowsTotalPromptAndBars(t *testing.T) {
	for _, width := range []int{160, 80} {
		var calls int
		var folder string
		m := cleanupModel(t, width, func(project string) ([]board.OldSession, error) { calls++; folder = project; return oldRows(), nil },
			func(context.Context, string, []string) board.Moved {
				t.Fatal("move before confirmation")
				return board.Moved{}
			})
		project := selectedProject(m)
		if !strings.Contains(plainView(m), "d clean up") {
			t.Fatalf("%d: missing details key", width)
		}
		m, cmd := press(m, "d")
		if calls != 0 || cmd == nil || !strings.Contains(plainView(m), "Looking for old sessions.") {
			t.Fatal("list was not deferred")
		}
		for _, key := range []string{"d", "enter"} {
			var other tea.Cmd
			m, other = press(m, key)
			if other != nil {
				t.Fatal("second command while listing")
			}
		}
		m = finishCleanupCmd(t, m, cmd)
		if calls != 1 || folder != project.Folder {
			t.Fatalf("list got %q, %d calls", folder, calls)
		}
		view := plainView(m)
		for _, want := range []string{
			"Old Claude Code sessions in " + project.Project, "12345678", "abcdef01", "last used " + sessionLocal(oldRows()[0].LastUsed.Format(time.RFC3339)),
			"12.4 MB", "299.6 MB", "2 sessions, 312 MB", "Type delete and press Enter to move them to the Trash.", "Esc cancels.", "type delete", "enter move", "esc cancel",
		} {
			if !strings.Contains(view, want) {
				t.Errorf("%d: missing %q:\n%s", width, want, view)
			}
		}
		if strings.Contains(view, "Project details") {
			t.Fatal("cleanup did not replace details")
		}
		for _, row := range strings.Split(m.View().Content, "\n") {
			if ansi.StringWidth(row) != width {
				t.Fatalf("line width %d, want %d", ansi.StringWidth(row), width)
			}
		}
	}
}

func TestCleanupOnlyTheExactWordDeleteMovesOnce(t *testing.T) {
	for _, typed := range []string{"delete", "Delete", "delete ", " delete", "y", ""} {
		t.Run(fmt.Sprintf("word %q", typed), func(t *testing.T) {
			var calls int
			var gotIDs []string
			var gotFolder string
			m := cleanupModel(t, 160, func(string) ([]board.OldSession, error) { return oldRows(), nil },
				func(_ context.Context, folder string, ids []string) board.Moved {
					calls++
					gotFolder = folder
					gotIDs = append([]string(nil), ids...)
					return board.Moved{Sessions: 2, Bytes: 312_000_000}
				})
			folder := selectedProject(m).Folder
			m, cmd := press(m, "d")
			m = finishCleanupCmd(t, m, cmd)
			for _, r := range typed {
				m, _ = press(m, string(r))
			}
			if calls != 0 {
				t.Fatal("typing moved files")
			}
			if typed == "y" && !strings.Contains(plainView(m), "y|") {
				t.Fatal("y was not typed")
			}
			m, cmd = press(m, "enter")
			if typed != "delete" {
				if cmd != nil || calls != 0 || !strings.Contains(plainView(m), "Nothing was moved.") || strings.Contains(plainView(m), "type delete") {
					t.Fatalf("nonexact confirmation: %s", plainView(m))
				}
				return
			}
			if calls != 0 || !strings.Contains(plainView(m), "Moving them to the Trash.") {
				t.Fatal("move was not deferred")
			}
			for _, key := range []string{"d", "enter", "esc"} {
				var other tea.Cmd
				m, other = press(m, key)
				if other != nil {
					t.Fatal("second command while moving")
				}
			}
			m = finishCleanupCmd(t, m, cmd)
			if calls != 1 || gotFolder != folder || !reflect.DeepEqual(gotIDs, []string{oldRows()[0].ID, oldRows()[1].ID}) {
				t.Fatalf("move calls %d, folder %q, ids %v", calls, gotFolder, gotIDs)
			}
			if !strings.Contains(plainView(m), "Moved 2 sessions (312 MB) to the Trash.") {
				t.Fatalf("missing result: %s", plainView(m))
			}
		})
	}
}

func TestCleanupEscapeEmptyAndErrors(t *testing.T) {
	for _, empty := range []bool{false, true} {
		m := cleanupModel(t, 80, func(string) ([]board.OldSession, error) {
			if empty {
				return nil, nil
			}
			return oldRows(), nil
		},
			func(context.Context, string, []string) board.Moved { t.Fatal("unexpected move"); return board.Moved{} })
		m, cmd := press(m, "d")
		m = finishCleanupCmd(t, m, cmd)
		if empty && !strings.Contains(plainView(m), "No session here has gone 8 days unused.") {
			t.Fatal("missing empty message")
		}
		m, cmd = press(m, "esc")
		if cmd != nil || !strings.Contains(plainView(m), "Project details") || strings.Contains(plainView(m), "type delete") {
			t.Fatal("escape did not close panel")
		}
	}
	m := cleanupModel(t, 160, func(string) ([]board.OldSession, error) { return nil, errors.New("invented read failure\x1b[31m") },
		func(context.Context, string, []string) board.Moved { t.Fatal("unexpected move"); return board.Moved{} })
	m, cmd := press(m, "d")
	m = finishCleanupCmd(t, m, cmd)
	if !strings.Contains(plainView(m), "invented read failure") || strings.Contains(m.View().Content, "failure\x1b[31m") {
		t.Fatal("list error missing or unsanitized")
	}
}

func TestCleanupResultSentencesAndVisibleText(t *testing.T) {
	m := cleanupModel(t, 160, func(string) ([]board.OldSession, error) { return oldRows(), nil },
		func(context.Context, string, []string) board.Moved {
			return board.Moved{Sessions: 7, Bytes: 312_000_000, Kept: []string{"one", "two"}, Failed: []string{"invented failure\x1b[31m", "another failure\nnext"}}
		})
	m, cmd := press(m, "d")
	m = finishCleanupCmd(t, m, cmd)
	for _, r := range "delete" {
		m, _ = press(m, string(r))
	}
	m, cmd = press(m, "enter")
	m = finishCleanupCmd(t, m, cmd)
	view := plainView(m)
	for _, want := range []string{"Moved 7 sessions (312 MB) to the Trash.", "2 were used or started again, so they stayed.", "1 could not be moved: invented failure", "1 could not be moved: another failure"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q: %s", want, view)
		}
	}
	if strings.Contains(m.View().Content, "failure\x1b[31m") {
		t.Fatal("reason escaped into terminal")
	}
	m, _ = press(m, "enter")
	if strings.Contains(plainView(m), "Nothing was moved.") || !strings.Contains(plainView(m), "Project details") {
		t.Fatal("closing a successful result claimed that nothing moved")
	}
	// Even ids from a faulty reader must be made visible before being drawn.
	m = cleanupModel(t, 160, func(string) ([]board.OldSession, error) {
		return []board.OldSession{{ID: "\x1b[31mabc", LastUsed: oldRows()[0].LastUsed}}, nil
	}, func(context.Context, string, []string) board.Moved { return board.Moved{} })
	m, cmd = press(m, "d")
	m = finishCleanupCmd(t, m, cmd)
	if strings.Contains(m.View().Content, "\x1b[31mabc") {
		t.Fatal("id escaped into terminal")
	}
}

func TestCleanupCanceledListingCannotReopenANewerPanel(t *testing.T) {
	m := cleanupModel(t, 160, func(string) ([]board.OldSession, error) { return oldRows(), nil }, func(context.Context, string, []string) board.Moved { return board.Moved{} })
	m, old := press(m, "d")
	m, _ = press(m, "esc")
	m, _ = press(m, "down")
	m, current := press(m, "d")
	m = finishCleanupCmd(t, m, old)
	if !strings.Contains(plainView(m), "Looking for old sessions.") {
		t.Fatal("stale list replaced the current request")
	}
	m = finishCleanupCmd(t, m, current)
	if !strings.Contains(plainView(m), "12345678") {
		t.Fatal("current list was lost")
	}
}

func TestCleanupResultSaysOneKeptSessionInTheSingular(t *testing.T) {
	note := cleanupResult(board.Moved{Sessions: 1, Bytes: 2_000, Kept: []string{"one"}})
	if !strings.Contains(note, "Moved 1 session (2 KB) to the Trash.") || !strings.Contains(note, "\n1 was used or started again, so it stayed.") {
		t.Fatalf("result: %q", note)
	}
}

// The panel's bar names only the keys that do something in its state: Enter only closes once nothing can move.
func TestCleanupBarFollowsThePanelState(t *testing.T) {
	bar := func(m Model) string {
		lines := strings.Split(plainView(m), "\n")
		return lines[len(lines)-1]
	}
	listing := make(chan struct{})
	m := cleanupModel(t, 160, func(string) ([]board.OldSession, error) { <-listing; return nil, nil },
		func(context.Context, string, []string) board.Moved { return board.Moved{} })
	m, cmd := press(m, "d")
	if got := bar(m); !strings.Contains(got, "esc cancel") || strings.Contains(got, "type delete") || strings.Contains(got, "enter") {
		t.Fatalf("listing bar: %q", got)
	}
	close(listing)
	m = finishCleanupCmd(t, m, cmd)
	if got := bar(m); !strings.Contains(got, "enter close") || !strings.Contains(got, "esc close") || strings.Contains(got, "type delete") || strings.Contains(got, "move") {
		t.Fatalf("empty list bar: %q", got)
	}

	m = cleanupModel(t, 160, func(string) ([]board.OldSession, error) { return oldRows(), nil },
		func(context.Context, string, []string) board.Moved { return board.Moved{Sessions: 2, Bytes: 312_000_000} })
	m, cmd = press(m, "d")
	m = finishCleanupCmd(t, m, cmd)
	if got := bar(m); !strings.Contains(got, "type delete") || !strings.Contains(got, "enter move") || !strings.Contains(got, "esc cancel") {
		t.Fatalf("confirm bar: %q", got)
	}
	for _, r := range "delete" {
		m, _ = press(m, string(r))
	}
	m, cmd = press(m, "enter")
	if got := bar(m); strings.Contains(got, "type delete") || strings.Contains(got, "enter") || strings.Contains(got, "esc") {
		t.Fatalf("moving bar: %q", got)
	}
	m = finishCleanupCmd(t, m, cmd)
	if got := bar(m); !strings.Contains(got, "enter close") || !strings.Contains(got, "esc close") || strings.Contains(got, "type delete") || strings.Contains(got, "move") {
		t.Fatalf("result bar: %q", got)
	}
}
