package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func sessionAt(d board.SessionsData, selected int) (board.SessionView, bool) {
	if selected < 0 {
		return board.SessionView{}, false
	}
	for _, g := range d.Groups {
		if selected < len(g.Sessions) {
			return g.Sessions[selected], true
		}
		selected -= len(g.Sessions)
	}
	return board.SessionView{}, false
}

func (m *Model) rebuildSessions() {
	id := ""
	if old, ok := sessionAt(m.sessionData, m.sessionSelected); ok {
		id = old.Agent.Session.Session
	}
	m.sessionData = board.Sessions(m.feed)
	m.sessionSelected = 0
	for i := 0; i < m.sessionData.Count; i++ {
		if s, ok := sessionAt(m.sessionData, i); ok && s.Agent.Session.Session == id && id != "" {
			m.sessionSelected = i
			break
		}
	}
	if m.sessionData.Count == 0 {
		m.sessionQuestions = false
		m.sessionQuote = false
	}
	if s, ok := sessionAt(m.sessionData, m.sessionSelected); ok && m.sessionQuestion >= s.Waiting() {
		m.sessionQuestion = max(0, s.Waiting()-1)
		m.sessionQuote = false
	}
	m.keepSessionVisible()
}

func (m *Model) keepSessionVisible() {
	_, positions := sessionListRows(m.sessionData, m.sessionListWidth())
	if m.sessionSelected < 0 || m.sessionSelected >= len(positions) {
		m.sessionOffset = 0
		return
	}
	page := max(1, m.height-6)
	if positions[m.sessionSelected] < m.sessionOffset {
		m.sessionOffset = positions[m.sessionSelected]
	}
	if positions[m.sessionSelected] >= m.sessionOffset+page {
		m.sessionOffset = positions[m.sessionSelected] - page + 1
	}
}

func (m Model) sessionListWidth() int {
	if m.width >= 140 {
		return (m.width - 1) * 40 / 100
	}
	return m.width
}

func (m *Model) moveSession(delta int) {
	if m.sessionData.Count == 0 {
		return
	}
	selected := max(0, min(m.sessionData.Count-1, m.sessionSelected+delta))
	if selected != m.sessionSelected {
		m.sessionOpen, m.sessionOpenFor = "", ""
	}
	m.sessionSelected = selected
	m.sessionQuestion = 0
	m.sessionDetailOffset = 0
	m.sessionQuote = false
	m.keepSessionVisible()
}

func (m *Model) moveSessionQuestion(delta int) {
	s, ok := sessionAt(m.sessionData, m.sessionSelected)
	if !ok || s.Waiting() == 0 {
		return
	}
	m.sessionQuestion = max(0, min(s.Waiting()-1, m.sessionQuestion+delta))
	m.sessionQuote = false
	m.keepSessionQuestionVisible()
}

func (m *Model) keepSessionQuestionVisible() {
	s, ok := sessionAt(m.sessionData, m.sessionSelected)
	if !ok {
		return
	}
	w := m.width
	if w >= 140 {
		w -= m.sessionListWidth() + 1
	}
	rows, positions := sessionDetailRows(s, m.sessionData.NowUTC, w)
	if m.sessionQuote {
		rows = sessionQuotedRows(rows, s, m.sessionQuestion, w, m.sessionJump)
	}
	limit := max(1, m.height-6)
	if m.sessionQuote {
		m.sessionDetailOffset = detailMaxOffset(rows, limit)
		return
	}
	if m.sessionQuestion < len(positions) {
		pos := positions[m.sessionQuestion]
		if pos < m.sessionDetailOffset {
			m.sessionDetailOffset = pos
		}
		if pos >= m.sessionDetailOffset+limit-1 {
			m.sessionDetailOffset = pos - limit + 2
		}
	}
	m.sessionDetailOffset = max(0, min(m.sessionDetailOffset, detailMaxOffset(rows, limit)))
}

func (m *Model) scrollSessionDetails(delta int) {
	s, ok := sessionAt(m.sessionData, m.sessionSelected)
	if !ok {
		return
	}
	w := m.width
	if w >= 140 {
		w -= m.sessionListWidth() + 1
	}
	rows, _ := sessionDetailRows(s, m.sessionData.NowUTC, w)
	if m.sessionQuote {
		rows = sessionQuotedRows(rows, s, m.sessionQuestion, w, m.sessionJump)
	}
	m.sessionDetailOffset = max(0, min(detailMaxOffset(rows, max(1, m.height-6)), m.sessionDetailOffset+delta))
}

func sessionListRows(d board.SessionsData, width int) ([]line, []int) {
	if d.Count == 0 {
		return []line{{seg("No session is running.", "muted")}}, nil
	}
	stateOf := func(s board.SessionView) string {
		if s.Agent.State.Label != "" {
			return s.Agent.State.Label
		}
		return s.Agent.State.State
	}
	waitingOf := func(s board.SessionView) string {
		if n := s.Waiting(); n > 0 {
			return fmt.Sprintf("%d waiting", n)
		}
		return ""
	}
	// Three columns that line up across every session: name, state, and the waiting count to the right.
	nameW, stateW, waitW := 0, 0, 0
	for _, g := range d.Groups {
		for _, s := range g.Sessions {
			nameW = max(nameW, ansi.StringWidth(visible(s.Agent.Session.Name)))
			stateW = max(stateW, ansi.StringWidth(stateOf(s)))
			waitW = max(waitW, ansi.StringWidth(waitingOf(s)))
		}
	}
	nameW = max(1, min(nameW, width-4-2-stateW-2-waitW-2))
	pad := func(text string, w int) string { return text + strings.Repeat(" ", max(0, w-ansi.StringWidth(text))) }
	var rows []line
	var positions []int
	for _, g := range d.Groups {
		rows = append(rows, line{seg(g.Project, "title")})
		for _, s := range g.Sessions {
			positions = append(positions, len(rows))
			name := pad(ansi.Truncate(visible(s.Agent.Session.Name), nameW, "…"), nameW)
			waiting := waitingOf(s)
			rows = append(rows, line{seg("  "+name+"  ", "text"), seg(pad(stateOf(s), stateW), agentTone(s.Agent.State.Tone)),
				seg("  "+strings.Repeat(" ", max(0, waitW-ansi.StringWidth(waiting)))+waiting, "wait")})
		}
	}
	return rows, positions
}

func sessionLocal(value string) string {
	if value == "" {
		return ""
	}
	var at time.Time
	var err error
	at, err = time.Parse(time.RFC3339, value)
	if err != nil {
		at, err = time.Parse("2006-01-02T15:04:05", value)
	}
	if err != nil {
		return ""
	}
	return at.In(time.Local).Format("2006-01-02 15:04")
}

// sessionTime reads a feed time: RFC 3339, or ISO without a zone meaning UTC.
func sessionTime(text string) (time.Time, bool) {
	if at, err := time.Parse(time.RFC3339, text); err == nil {
		return at, true
	}
	at, err := time.Parse("2006-01-02T15:04:05", text)
	return at, err == nil
}

// sessionAfter says whether value is later than now; either unreadable means no.
func sessionAfter(value, now string) bool {
	at, ok := sessionTime(value)
	current, okNow := sessionTime(now)
	return ok && okNow && at.After(current)
}

func sessionFolder(cwd string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		if cwd == home {
			return "~"
		}
		if strings.HasPrefix(cwd, home+"/") {
			return "~" + strings.TrimPrefix(cwd, home)
		}
	}
	return cwd
}

func sessionDetailRows(s board.SessionView, now string, width int) ([]line, []int) {
	inner := max(1, width-4)
	var rows []line
	summary := s.Card.Summary
	if summary == "" && s.Agent.Facts != nil {
		summary = s.Agent.Facts.Recap
	}
	detailField(&rows, "summary", board.Plain(summary), "muted", inner)
	detailField(&rows, "folder", sessionFolder(s.Agent.Session.CWD), "text", inner)
	detailField(&rows, "project", s.Agent.Session.Project, "project", inner)
	state := s.Agent.State.Label
	if state == "" {
		state = s.Agent.State.State
	}
	// The server's detail is either a time in UTC (the next wake) or words (subagents running).
	detail := s.Agent.State.Detail
	if at, ok := sessionTime(detail); ok {
		state += " " + at.In(time.Local).Format("15:04")
		detail = ""
	}
	if age := board.Age(s.Agent.State.Since, now); age != "" && age != "now" {
		state += " · for " + age
	}
	if detail != "" {
		state += " · " + detail
	}
	detailField(&rows, "state", state, agentTone(s.Agent.State.Tone), inner)
	host := s.Agent.Session.Host
	if s.Agent.Session.PID != 0 {
		if host != "" {
			host += " · "
		}
		host += fmt.Sprintf("pid %d", s.Agent.Session.PID)
	}
	detailField(&rows, "host", host, "text", inner)
	model := s.Agent.Model
	if s.Agent.Facts != nil && s.Agent.Facts.Model != "" {
		model = s.Agent.Facts.Model
	}
	detailField(&rows, "model", model, "text", inner)
	detailField(&rows, "started", sessionLocal(s.Agent.Session.Started), "text", inner)
	if f := s.Agent.Facts; f != nil {
		active := board.Age(f.LastActivity, now)
		if active != "" && active != "now" {
			active += " ago"
		}
		detailField(&rows, "active", active, "text", inner)
		open := f.OpenTool
		if f.OpenSubagents > 0 {
			if open != "" {
				open += " · "
			}
			open += fmt.Sprintf("%d subagents", f.OpenSubagents)
		}
		detailField(&rows, "now", open, "text", inner)
		if sessionAfter(f.NextWake, now) {
			detailField(&rows, "next wake", sessionLocal(f.NextWake), "text", inner)
		}
		if f.LinesAdded != 0 || f.LinesRemoved != 0 {
			detailField(&rows, "changed", fmt.Sprintf("+%d -%d lines", f.LinesAdded, f.LinesRemoved), "text", inner)
		}
	}
	rows = append(rows, nil, line{seg(fmt.Sprintf("Waiting on you · %d", s.Waiting()), "title")})
	var positions []int
	for _, step := range s.Steps {
		positions = append(positions, len(rows))
		rows = append(rows, line{seg(detailLabel("step"), "muted"), seg(ansi.Truncate(visible(step.Text), max(0, inner-detailLabelWidth), "…"), "text")})
	}
	for _, decision := range s.Card.Decisions {
		positions = append(positions, len(rows))
		text := board.Plain(decision.Text)
		room := max(0, inner-detailLabelWidth)
		if ansi.StringWidth(text)+ansi.StringWidth("  in its chat") <= room {
			rows = append(rows, line{seg(detailLabel("asked"), "muted"), seg(text, "text"), seg("  in its chat", "muted")})
		} else {
			rows = append(rows, line{seg(detailLabel("asked"), "muted"), seg(ansi.Truncate(text, room, "…"), "text")})
		}
	}
	if len(positions) == 0 {
		rows = append(rows, line{seg("Nothing waits on you here.", "muted")})
	}
	return rows, positions
}

// sessionQuotedRows adds the asked question's quote, then what the jump did, or the chat words without one.
func sessionQuotedRows(rows []line, s board.SessionView, selected, width int, jump string) []line {
	i := selected - len(s.Steps)
	if i < 0 || i >= len(s.Card.Decisions) {
		return rows
	}
	rows = append(rows, nil)
	for _, text := range wrap(board.Plain(s.Card.Decisions[i].Quote), max(1, width-4), 1000) {
		rows = append(rows, line{seg(text, "muted")})
	}
	if jump == "" {
		jump = "Answer it in its chat for now."
	}
	for _, text := range wrap(jump, max(1, width-4), 3) {
		rows = append(rows, line{seg(text, "text")})
	}
	return rows
}

func sessionStatus(width int, note string, questions bool) string {
	parts := line{{" HQ ", "tab_fg", "bar_key"}}
	if width >= 140 {
		parts = append(parts, segment{" " + note + "  ", "muted", "bar_bg"})
	}
	// Where the bar does not fit, one key gives way, never the arrows: a in the list, since it works from every view and
	// Overview names it; o in the questions, since enter on a chat question makes the same jump.
	keys := [][2]string{{"up/down", "session"}, {"enter", "questions"}, {"o", "open"}, {"left/right", "view"}, {"a", "answer"}, {"q", "quit"}}
	optional := "a"
	if questions {
		keys = [][2]string{{"up/down", "question"}, {"enter", "answer"}, {"o", "open"}, {"esc", "sessions"}, {"left/right", "view"}, {"q", "quit"}}
		optional = "o"
	}
	barWidth := lineWidth(parts)
	for _, pair := range keys {
		barWidth += ansi.StringWidth(pair[0]) + ansi.StringWidth(pair[1]) + 4
	}
	for _, pair := range keys {
		if barWidth > width && pair[0] == optional {
			continue
		}
		parts = append(parts, segment{" " + pair[0] + " ", "title", "bar_bg"}, segment{pair[1] + "  ", "muted", "bar_bg"})
	}
	return fit(parts, width, "bar_bg")
}

func renderSessions(d board.SessionsData, selected, offset int, questions bool, question, detailOffset int, quote bool, jump, opened string, width, height int, note string) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	rows := tabs(1, width)
	mainH := max(0, height-4)
	listW := width
	if width >= 140 {
		listW = (width - 1) * 40 / 100
	}
	list, positions := sessionListRows(d, listW)
	listPage := max(0, mainH-2)
	if selected >= 0 && selected < len(positions) && listPage > 0 {
		if positions[selected] < offset {
			offset = positions[selected]
		}
		if positions[selected] >= offset+listPage {
			offset = positions[selected] - listPage + 1
		}
	}
	offset = max(0, min(offset, max(0, len(list)-listPage)))
	selectedRow := -1
	if selected >= 0 && selected < len(positions) && !questions {
		selectedRow = positions[selected] - offset
	}
	listRows := list
	if offset < len(list) {
		listRows = list[offset:]
	} else {
		listRows = nil
	}
	if len(listRows) > listPage {
		listRows = listRows[:listPage]
	}
	leftBox := boxSelected(fmt.Sprintf("Sessions · %d live", d.Count), listRows, listW, mainH, selectedRow)
	s, ok := sessionAt(d, selected)
	if width >= 140 {
		rightW := width - listW - 1
		var detail []line
		var qpos []int
		title := ""
		if ok {
			detail, qpos = sessionDetailRows(s, d.NowUTC, rightW)
			if quote {
				detail = sessionQuotedRows(detail, s, question, rightW, jump)
			}
			title = s.Agent.Session.Name
			if s.Agent.Facts != nil && s.Agent.Facts.AITitle != "" {
				title = s.Agent.Facts.AITitle
			}
		}
		limit := max(0, mainH-2)
		if questions && question >= 0 && question < len(qpos) && qpos[question] >= detailOffset+limit-1 {
			detailOffset = qpos[question] - limit + 2
		}
		detailOffset = max(0, min(detailOffset, detailMaxOffset(detail, limit)))
		highlight := -1
		if questions && question >= 0 && question < len(qpos) {
			highlight = qpos[question] - detailOffset
		}
		rows = append(rows, join(leftBox, boxSelected(title, detailLinesAt(detail, limit, detailOffset), rightW, mainH, highlight))...)
	} else if questions && ok {
		detail, qpos := sessionDetailRows(s, d.NowUTC, width)
		if quote {
			detail = sessionQuotedRows(detail, s, question, width, jump)
		}
		limit := max(0, mainH-2)
		if question >= 0 && question < len(qpos) && qpos[question] >= detailOffset+limit-1 {
			detailOffset = qpos[question] - limit + 2
		}
		detailOffset = max(0, min(detailOffset, detailMaxOffset(detail, limit)))
		highlight := -1
		if question >= 0 && question < len(qpos) {
			highlight = qpos[question] - detailOffset
		}
		title := s.Agent.Session.Name
		if s.Agent.Facts != nil && s.Agent.Facts.AITitle != "" {
			title = s.Agent.Facts.AITitle
		}
		rows = append(rows, boxSelected(title, detailLinesAt(detail, limit, detailOffset), width, mainH, highlight)...)
	} else {
		rows = append(rows, leftBox...)
	}
	var openedRow line
	if opened != "" {
		openedRow = line{seg(" "+opened, "muted")}
	}
	rows = append(rows, fit(openedRow, width, ""), sessionStatus(width, note, questions))
	if len(rows) > height {
		rows = rows[:height]
	}
	for len(rows) < height {
		rows = append(rows[:len(rows)-1], fit(nil, width, ""), rows[len(rows)-1])
	}
	return strings.Join(rows, "\n")
}
