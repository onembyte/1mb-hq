package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/onembyte/1mb-hq/internal/board"
)

func TestCleanupKeepsItsConfirmationVisibleWithManyWrappedRows(t *testing.T) {
	var old []board.OldSession
	for n := range 50 {
		s := oldRows()[0]
		s.ID = fmt.Sprintf("%08x-1234-5678-9abc-123456789abc", n)
		old = append(old, s)
	}
	m := cleanupModel(t, 40, func(string) ([]board.OldSession, error) { return old, nil }, func(context.Context, string, []string) board.Moved { return board.Moved{} })
	m.height = 24
	m, cmd := press(m, "d")
	m = finishCleanupCmd(t, m, cmd)
	for _, want := range []string{"50 sessions, 620 MB", "Esc cancels.", "|"} {
		if !strings.Contains(plainView(m), want) {
			t.Fatalf("missing %q at a narrow width:\n%s", want, plainView(m))
		}
	}
	first := plainView(m)
	for range 60 {
		m, _ = press(m, "down")
	}
	if plainView(m) == first || !strings.Contains(plainView(m), "00000031") || !strings.Contains(plainView(m), "Esc cancels.") {
		t.Fatalf("last sessions cannot be reviewed:\n%s", plainView(m))
	}
}

func TestCleanupCanShowEveryFailureInALongResult(t *testing.T) {
	var failures []string
	for n := range 40 {
		failures = append(failures, fmt.Sprintf("invented failure %02d", n))
	}
	m := cleanupModel(t, 80, func(string) ([]board.OldSession, error) { return oldRows(), nil }, func(context.Context, string, []string) board.Moved { return board.Moved{Failed: failures} })
	m.height = 24
	m, cmd := press(m, "d")
	m = finishCleanupCmd(t, m, cmd)
	for _, r := range "delete" {
		m, _ = press(m, string(r))
	}
	m, cmd = press(m, "enter")
	m = finishCleanupCmd(t, m, cmd)
	for range 50 {
		m, _ = press(m, "down")
	}
	if !strings.Contains(plainView(m), "invented failure 39") {
		t.Fatal("last failure cannot be reviewed")
	}
}
