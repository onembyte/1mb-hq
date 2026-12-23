package ui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/onembyte/1mb-hq/internal/board"
)

type ListOld func(projectFolder string) ([]board.OldSession, error)
type MoveOld func(ctx context.Context, projectFolder string, ids []string) board.Moved

type cleanupPhase int

const (
	cleanupClosed cleanupPhase = iota
	cleanupListing
	cleanupConfirm
	cleanupMoving
	cleanupDone
)

type cleanupState struct {
	phase           cleanupPhase
	seq             uint64
	project, folder string
	sessions        []board.OldSession
	input           answerInput
	note            string
	offset          int
}

type oldListedMsg struct {
	seq      uint64
	sessions []board.OldSession
	err      error
}

type oldMovedMsg struct {
	seq    uint64
	result board.Moved
}

func (m Model) WithCleanup(list ListOld, move MoveOld) Model {
	m.listOld, m.moveOld = list, move
	return m
}

func (m Model) hasCleanup() bool { return m.listOld != nil && m.moveOld != nil }

func (m *Model) listOldSessions() tea.Cmd {
	rows := m.visibleProjects()
	if !m.hasCleanup() || !m.projectDetails || m.projectSelected < 0 || m.projectSelected >= len(rows) {
		return nil
	}
	p := rows[m.projectSelected]
	if p.Folder == "" {
		return nil
	}
	m.clearProjectOpen()
	m.cleanup = cleanupState{phase: cleanupListing, seq: m.cleanup.seq + 1, project: p.Project, folder: p.Folder}
	list, seq, folder := m.listOld, m.cleanup.seq, p.Folder
	return func() tea.Msg {
		sessions, err := list(folder)
		return oldListedMsg{seq: seq, sessions: sessions, err: err}
	}
}

func (m *Model) closeCleanup() {
	m.cleanup = cleanupState{seq: m.cleanup.seq + 1}
}

func (m *Model) cleanupKey(msg tea.KeyPressMsg) tea.Cmd {
	c := &m.cleanup
	if msg.String() == "ctrl+c" {
		return tea.Quit
	}
	if c.phase == cleanupMoving {
		return nil
	}
	if msg.String() == "esc" {
		m.closeCleanup()
		return nil
	}
	if c.phase == cleanupListing {
		return nil
	}
	switch msg.String() {
	case "enter":
		if c.phase == cleanupDone {
			m.closeCleanup()
			return nil
		}
		if c.phase != cleanupConfirm || len(c.sessions) == 0 || c.input.Value() != "delete" {
			project := c.project
			m.closeCleanup()
			m.projectOpenFor, m.projectOpen = project, "Nothing was moved."
			return nil
		}
		ids := make([]string, len(c.sessions))
		for i, s := range c.sessions {
			ids[i] = s.ID
		}
		c.phase = cleanupMoving
		move, seq, folder := m.moveOld, c.seq, c.folder
		return func() tea.Msg { return oldMovedMsg{seq: seq, result: move(context.Background(), folder, ids)} }
	case "up", "pgup":
		c.offset = max(0, c.offset-1)
	case "down", "pgdown":
		most := max(0, len(c.sessions)-1)
		if c.phase == cleanupDone {
			width, height := projectDetailBox(m.width, m.height)
			most = detailMaxOffset(cleanupTextRows(c.note, width), height)
		}
		c.offset = min(most, c.offset+1)
	default:
		if c.phase == cleanupConfirm {
			c.input, _ = c.input.Update(msg)
		}
	}
	return nil
}

func cleanupTextRows(text string, width int) []line {
	var rows []line
	for _, sentence := range strings.Split(text, "\n") {
		for _, part := range wrap(visible(sentence), max(1, width-4), max(1, len(sentence))) {
			rows = append(rows, line{seg(part, "text")})
		}
	}
	return rows
}

func cleanupBytes(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d B", n)
	}
	value := float64(n)
	unit := "B"
	for _, next := range []string{"KB", "MB", "GB", "TB"} {
		value /= 1000
		unit = next
		if value < 1000 {
			break
		}
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", value), ".0") + " " + unit
}

func cleanupResult(r board.Moved) string {
	note := fmt.Sprintf("Moved %s (%s) to the Trash.", count(r.Sessions, "session"), cleanupBytes(r.Bytes))
	if len(r.Kept) == 1 {
		note += "\n1 was used or started again, so it stayed."
	} else if len(r.Kept) > 1 {
		note += fmt.Sprintf("\n%d were used or started again, so they stayed.", len(r.Kept))
	}
	for _, reason := range r.Failed {
		note += "\n1 could not be moved: " + visible(reason)
	}
	return note
}

func (c cleanupState) rows(width, height int) []line {
	inner := max(1, width-4)
	var rows []line
	add := func(text string) {
		for _, part := range wrap(visible(text), inner, max(1, height)) {
			rows = append(rows, line{seg(part, "text")})
		}
	}
	switch c.phase {
	case cleanupListing:
		add("Looking for old sessions.")
	case cleanupMoving:
		add("Moving them to the Trash.")
	case cleanupDone:
		return detailLinesAt(cleanupTextRows(c.note, width), height, c.offset)
	default:
		if len(c.sessions) == 0 {
			add("No session here has gone 8 days unused.")
			return rows
		}
		var total int64
		for _, s := range c.sessions {
			total += s.Bytes
		}
		var bottom []line
		add(fmt.Sprintf("%s, %s", count(len(c.sessions), "session"), cleanupBytes(total)))
		add("Type delete and press Enter to move them to the Trash.")
		add("Esc cancels.")
		add(c.input.View())
		bottom, rows = rows, nil
		room := max(0, height-len(bottom))
		offset := min(c.offset, len(c.sessions)-1)
		for _, s := range c.sessions[offset:] {
			id := []rune(visible(s.ID))
			id = id[:min(8, len(id))]
			date := visible(sessionLocal(s.LastUsed.Format("2006-01-02T15:04:05Z07:00")))
			parts := cleanupTextRows(string(id)+"  last used "+date+"  "+cleanupBytes(s.Bytes), width)
			if len(rows)+len(parts) > room {
				break
			}
			rows = append(rows, parts...)
		}
		rows = append(rows, bottom...)
	}
	return rows
}

// cleanupStatus names only the keys that act in the panel's state.
func cleanupStatus(width int, c cleanupState) string {
	var keys [][2]string
	switch {
	case c.phase == cleanupListing:
		keys = [][2]string{{"esc", "cancel"}}
	case c.phase == cleanupMoving:
	case c.phase == cleanupConfirm && len(c.sessions) > 0:
		keys = [][2]string{{"type", "delete"}, {"enter", "move"}, {"esc", "cancel"}}
	default:
		keys = [][2]string{{"enter", "close"}, {"esc", "close"}}
	}
	return keyStatus(line{{" HQ ", "tab_fg", "bar_key"}}, keys, width)
}

type projectCleanupView struct {
	enabled bool
	state   *cleanupState
}
