package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

type SearchSessions func(query string, limit int) board.SearchResult

func (m Model) WithSearch(s SearchSessions) Model {
	m.search = s
	return m
}

type searchTickMsg struct {
	seq  uint64
	poll bool
}

func (m Model) searchTick(after time.Duration, poll bool) tea.Cmd {
	seq := m.searchSeq
	return tea.Tick(after, func(time.Time) tea.Msg { return searchTickMsg{seq: seq, poll: poll} })
}

func (m *Model) runSearch() tea.Cmd {
	if m.search == nil {
		return nil
	}
	selected := ""
	if m.searchSelected < len(m.searchResult.Hits) {
		h := m.searchResult.Hits[m.searchSelected]
		selected = h.Folder + "/" + h.ID
	}
	m.searchResult = m.search(m.searchInput.Value(), 50)
	for i, h := range m.searchResult.Hits {
		if selected != "" && h.Folder+"/"+h.ID == selected {
			m.searchSelected = i
			break
		}
	}
	m.keepSearchVisible()
	if m.searchResult.Reading {
		return m.searchTick(500*time.Millisecond, true)
	}
	return nil
}

func (m *Model) keepSearchVisible() {
	page := max(1, (m.height-3)/2)
	m.searchSelected = max(0, min(m.searchSelected, len(m.searchResult.Hits)-1))
	if m.searchSelected < m.searchOffset {
		m.searchOffset = m.searchSelected
	}
	if m.searchSelected >= m.searchOffset+page {
		m.searchOffset = m.searchSelected - page + 1
	}
	m.searchOffset = max(0, min(m.searchOffset, len(m.searchResult.Hits)-page))
}

func (m *Model) searchKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		m.screen = overviewScreen
		m.searchSeq++
		m.searchResult = board.SearchResult{}
		return nil
	case "enter":
		m.openReader()
		return nil
	case "o":
		if m.resume != nil && m.searchChoosing { // otherwise o is a letter of the query
			if m.searchSelected >= 0 && m.searchSelected < len(m.searchResult.Hits) {
				h := m.searchResult.Hits[m.searchSelected]
				return m.resumeSession(h.ID, h.CWD)
			}
			return nil
		}
	case "up", "down":
		m.searchChoosing = true
		if msg.String() == "up" {
			m.searchSelected--
		} else {
			m.searchSelected++
		}
		m.keepSearchVisible()
		return nil
	}
	if m.search == nil {
		return nil
	}
	switch msg.String() {
	case "backspace", "ctrl+h", "delete":
		m.searchChoosing = false
	default:
		if msg.Text != "" {
			m.searchChoosing = false
		}
	}
	before := m.searchInput.Value()
	m.searchInput, _ = m.searchInput.Update(msg)
	if m.searchInput.Value() == before {
		return nil
	}
	m.searchSeq++
	m.searchNotice = ""
	m.searchSelected, m.searchOffset = 0, 0
	m.searchResult.Hits, m.searchResult.Matches = nil, 0
	return m.searchTick(150*time.Millisecond, false)
}

func (m Model) searchProgress() string {
	if note := m.resumeNotice(); note != "" {
		return note
	}
	if m.searchNotice != "" {
		return m.searchNotice
	}
	r := m.searchResult
	if r.Reading {
		return fmt.Sprintf("Reading this computer's sessions, %d of %d.", r.Read, r.Total)
	}
	if strings.TrimSpace(m.searchInput.Value()) == "" {
		return "Type words to find them in your prompts and Claude's replies."
	}
	if r.Matches == 0 {
		return "No session holds those words."
	}
	if r.Matches > len(r.Hits) {
		return fmt.Sprintf("Showing %d of %d sessions", len(r.Hits), r.Matches)
	}
	return count(r.Matches, "session")
}

func (m Model) searchStatus(width int) string {
	parts := line{{" HQ ", "tab_fg", "bar_key"}}
	keys := [][2]string{{"type", "search"}, {"up/down", "choose"}}
	if m.resume != nil && m.searchChoosing {
		keys = append(keys, [2]string{"o", "resume"})
	}
	return keyStatus(parts, append(keys, [2]string{"esc", "back"}), width)
}

func (m Model) renderSearch(width, height int) string {
	rows := []string{fit(line{seg("Search  ", "title"), seg(m.searchInput.View(), "text")}, width, "")}
	if m.search == nil {
		message := "Search reads this computer's Claude Code sessions, so it works when hq reads this computer, not a board's address."
		for _, s := range wrap(message, width, max(0, height-2)) {
			rows = append(rows, fit(line{seg(s, "muted")}, width, ""))
		}
	} else {
		rows = append(rows, fit(line{seg(visible(m.searchProgress()), "muted")}, width, ""))
		page := max(0, (height-3)/2)
		for i := m.searchOffset; i < min(len(m.searchResult.Hits), m.searchOffset+page); i++ {
			h := m.searchResult.Hits[i]
			background := ""
			if i == m.searchSelected {
				background = "sel_bg"
			}
			meta := visible(h.Project)
			if date := sessionLocal(h.Last); date != "" {
				meta += "  " + visible(date)
			}
			meta = ansi.Truncate(meta, max(0, width/2), "…")
			room := max(0, width-ansi.StringWidth(meta)-2)
			title := ansi.Truncate(visible(h.Title), room, "…")
			padding := strings.Repeat(" ", max(0, width-ansi.StringWidth(title)-ansi.StringWidth(meta)))
			rows = append(rows, fit(line{seg(title, "project"), seg(padding+meta, "faint")}, width, background))
			prefix := ""
			if h.Role == "prompt" {
				prefix = "You: "
			} else if h.Role == "reply" {
				prefix = "Claude: "
			}
			rows = append(rows, fit(line{seg(prefix+visible(h.Snippet), "muted")}, width, background))
		}
	}
	if len(rows) > height-1 {
		rows = rows[:max(0, height-1)]
	}
	for len(rows) < height-1 {
		rows = append(rows, fit(nil, width, ""))
	}
	rows = append(rows, m.searchStatus(width))
	return strings.Join(rows, "\n")
}
