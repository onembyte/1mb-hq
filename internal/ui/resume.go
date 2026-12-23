package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
)

type ResumeSession func(ctx context.Context, id, cwd string) (string, error)

func (m Model) WithResume(r ResumeSession) Model {
	m.resume = r
	return m
}

type resumeState struct {
	busy      bool
	at        screen
	seq       uint64
	key, note string
}

type resumeMsg struct {
	text string
	err  error
}

func (m Model) resumeKey() string {
	if m.screen == readerScreen {
		c := m.reader.conversation
		return c.Folder + "/" + c.ID
	}
	if m.screen == searchScreen && m.searchSelected >= 0 && m.searchSelected < len(m.searchResult.Hits) {
		h := m.searchResult.Hits[m.searchSelected]
		return h.Folder + "/" + h.ID
	}
	return ""
}

func (m Model) resumeNotice() string {
	r := m.resuming
	if r.at == m.screen && r.seq == m.searchSeq && r.key != "" && r.key == m.resumeKey() {
		return r.note
	}
	return ""
}

func (m *Model) resumeSession(id, cwd string) tea.Cmd {
	if m.resume == nil || m.resuming.busy {
		return nil
	}
	m.resuming = resumeState{busy: true, at: m.screen, seq: m.searchSeq, key: m.resumeKey(), note: "Looking for it."}
	resume := m.resume
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		text, err := resume(ctx, id, cwd)
		return resumeMsg{text: text, err: err}
	}
}
