package ui

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func (m *Model) projectPage() int {
	page := m.height - 7
	if m.width < 140 {
		page--
	}
	if m.projectSearching || m.projectInput.Value() != "" {
		page--
	}
	return max(1, page)
}

func (m *Model) visibleProjects() []board.ProjectData {
	return board.FilterProjects(m.projectData.Rows, board.ProjectFilters[m.projectFilter], m.projectInput.Value())
}

func (m *Model) resetProjects() {
	m.clearProjectOpen()
	m.projectSelected, m.projectOffset = 0, 0
}

func (m *Model) clearProjectOpen() {
	m.projectChoosing = false
	m.projectOpen, m.projectOpenFor = "", ""
}

func (m *Model) chooseProject() {
	rows := m.visibleProjects()
	if m.start == nil || m.projectSelected < 0 || m.projectSelected >= len(rows) {
		return
	}
	p := rows[m.projectSelected]
	if p.Folder == "" {
		m.projectOpenFor, m.projectOpen = p.Project, "Its folder is not on this computer."
		return
	}
	m.projectChoosing = true
}

func (m *Model) startProject(engine string) tea.Cmd {
	m.projectChoosing = false
	rows := m.visibleProjects()
	if m.start == nil || m.projectSelected < 0 || m.projectSelected >= len(rows) {
		return nil
	}
	p, start := rows[m.projectSelected], m.start
	m.projectOpenFor, m.projectOpen = p.Project, "Opening "+engine+"."
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		text, err := start(ctx, p.Folder, engine)
		return startMsg{key: p.Project, text: text, err: err}
	}
}

func (m *Model) projectOpenLine() line {
	rows := m.visibleProjects()
	if m.projectSelected < 0 || m.projectSelected >= len(rows) {
		return nil
	}
	p := rows[m.projectSelected]
	if m.projectChoosing {
		// A long project name gives way, never the keys.
		var keys line
		for _, pair := range [][2]string{{"c", "Claude Code"}, {"x", "Codex"}, {"esc", "cancel"}} {
			keys = append(keys, seg(" "+pair[0]+" ", "title"), seg(pair[1]+"  ", "muted"))
		}
		const lead = " Open a session in "
		room := max(1, m.width-ansi.StringWidth(lead)-2-lineWidth(keys))
		return append(line{seg(lead+ansi.Truncate(p.Project, room, "…")+"  ", "muted")}, keys...)
	}
	if p.Project == m.projectOpenFor && m.projectOpen != "" {
		return line{seg(" "+m.projectOpen, "muted")}
	}
	return nil
}

func (m *Model) projectSearchKey(msg tea.KeyPressMsg) {
	switch msg.String() {
	case "esc":
		m.projectSearching = false
		if m.projectInput.Value() != "" {
			m.projectInput.SetValue("")
			m.resetProjects()
		}
	case "enter":
		m.projectSearching = false
	case "up":
		m.moveProject(-1)
	case "down":
		m.moveProject(1)
	default:
		before := m.projectInput.Value()
		m.projectInput, _ = m.projectInput.Update(msg)
		if m.projectInput.Value() != before {
			m.resetProjects()
		}
	}
}

func (m *Model) keepProjectVisible() {
	page := m.projectPage()
	rows := m.visibleProjects()
	m.projectSelected = max(0, min(m.projectSelected, max(0, len(rows)-1)))
	if m.projectSelected < m.projectOffset {
		m.projectOffset = m.projectSelected
	}
	if m.projectSelected >= m.projectOffset+page {
		m.projectOffset = m.projectSelected - page + 1
	}
	m.projectOffset = max(0, min(m.projectOffset, max(0, len(rows)-page)))
}

func (m *Model) moveProject(delta int) {
	rows := m.visibleProjects()
	if len(rows) == 0 {
		return
	}
	selected := max(0, min(len(rows)-1, m.projectSelected+delta))
	if selected != m.projectSelected {
		m.clearProjectOpen()
	}
	m.projectSelected = selected
	m.projectDetailOffset = 0
	m.keepProjectVisible()
}

func projectDetailBox(width, height int) (int, int) {
	boxHeight := max(0, height-4)
	if width < 140 {
		boxHeight = max(0, boxHeight-1)
	}
	if width >= 140 {
		return detailPaneWidth(width), boxHeight - 2
	}
	return width, boxHeight - 2
}

func (m *Model) projectDetailPage() int {
	_, limit := projectDetailBox(m.width, m.height)
	return max(1, limit-1)
}

func (m *Model) scrollProjectDetails(delta int) {
	rows := m.visibleProjects()
	if m.projectSelected < 0 || m.projectSelected >= len(rows) {
		return
	}
	width, limit := projectDetailBox(m.width, m.height)
	most := detailMaxOffset(projectDetailRows(rows[m.projectSelected], width), limit)
	m.projectDetailOffset = max(0, min(most, m.projectDetailOffset+delta))
}

func projectDetailRows(p board.ProjectData, width int) []line {
	inner := max(0, width-4)
	rows := []line{{seg(p.Name, "title")}}
	context := p.Category
	if p.Status != "" {
		context += " · " + p.Status
	}
	rows = append(rows, line{seg(context, "muted")})
	for _, field := range []struct{ label, value, tone string }{
		{"owner", p.Owner, "text"}, {"repo", p.Repo, "text"}, {"branch", p.Branch, "text"},
		{"head", p.Head, "text"}, {"committed", p.LastCommit, "text"}, {"changes", p.Changes, "wait"},
		{"your call", p.YourCall, "wait"}, {"progress", p.Progress, "text"}, {"next", p.Next, "text"},
		{"deploys", p.Deploys, "text"},
	} {
		if field.value != "" {
			detailField(&rows, field.label, field.value, field.tone, inner)
		}
	}
	for i, railway := range p.Railway {
		label := ""
		if i == 0 {
			label = "railway"
		}
		detailWrap(&rows, label, []string{railway}, "", "text", inner)
	}
	if p.Doctor != "" {
		detailField(&rows, "doctor", p.Doctor, p.DoctorSeverity, inner)
	}
	for i, finding := range p.DoctorLines {
		tone := "muted"
		if i < len(p.DoctorLineTones) {
			tone = p.DoctorLineTones[i]
		}
		detailWrap(&rows, "", []string{finding}, "", tone, inner)
	}
	return rows
}

func projectLines(d board.ProjectsData, width, offset, limit int, filtered ...bool) []line {
	inner := max(0, width-4)
	wide := width >= 140
	nameW, categoryW, barW, progressW, nextW, commitW := 23, 11, 12, 24, 52, 13
	if !wide {
		nameW, categoryW, barW, progressW, nextW, commitW = 23, 0, 6, 15, 0, 11
	}
	changesW := max(0, inner-nameW-categoryW-progressW-nextW-commitW)
	header := line{seg(agentCell("Project", nameW+categoryW, false), "faint"), seg(agentCell("Progress", progressW, false), "faint")}
	if wide {
		header = append(header, seg(agentCell("Next step", nextW, false), "faint"))
	}
	commitHeader := "Last commit"
	if !wide {
		commitHeader = "Committed"
	}
	header = append(header, seg(agentCell(commitHeader, commitW, false), "faint"), seg(agentCell("Changes", changesW, false), "faint"))
	lines := []line{header}
	if !d.Known {
		return append(lines, line{seg("This board does not send its project list yet.", "muted")})
	}
	if len(d.Rows) == 0 {
		message := "No project matches."
		if d.Active == 0 && (len(filtered) == 0 || !filtered[0]) {
			message = "No active projects."
		}
		return append(lines, line{seg(message, "muted")})
	}
	for i := offset; i < len(d.Rows) && i < offset+limit; i++ {
		p := d.Rows[i]
		row := line{seg(agentCell(p.Name, nameW, false), "title")}
		if categoryW > 0 {
			row = append(row, seg(agentCell(p.Category, categoryW, false), "faint"))
		}
		if p.HasChecklist {
			filled := 0
			if p.Total > 0 {
				filled = int(math.Round(float64(barW*p.Done) / float64(p.Total)))
			}
			label := " " + agentCell(fmt.Sprintf("%d/%d", p.Done, p.Total), progressW-barW-1, false)
			row = append(row, seg(strings.Repeat("━", filled), "fill"), seg(strings.Repeat("━", barW-filled), "empty"), seg(label, "faint"))
		} else {
			row = append(row, seg(agentCell("no checklist", progressW, false), "faint"))
		}
		if wide {
			row = append(row, seg(agentCell(p.Next, nextW, false), "text"))
		}
		row = append(row, seg(agentCell(p.LastCommit, commitW, false), "muted"), seg(agentCell(p.Changes, changesW, false), "wait"))
		lines = append(lines, row)
	}
	return lines
}

func projectStatus(width int, note string, searchMode ...bool) string {
	searching := len(searchMode) > 0 && searchMode[0]
	open := len(searchMode) > 1 && searchMode[1]
	cleanup := len(searchMode) > 2 && searchMode[2]
	parts := line{{" HQ ", "tab_fg", "bar_key"}}
	if width >= 140 && !searching {
		parts = append(parts, segment{" " + note + "  ", "muted", "bar_bg"})
	}
	keys := [][2]string{{"up/down", "project"}, {"enter", "details"}, {"pgdn/pgup", "page"}, {"/", "find"}, {"f", "filter"}, {"o", "open"}, {"left/right", "view"}, {"a", "answer"}, {"s", "search"}, {"q", "quit"}}
	if open {
		keys = [][2]string{{"up/down", "project"}, {"pgdn/pgup", "details"}, {"enter", "close"}, {"o", "open"}, {"left/right", "view"}, {"s", "search"}, {"q", "quit"}}
	}
	if width < 140 {
		if open {
			keys = keys[:3]
		} else {
			keys = [][2]string{{"up/down", "project"}, {"enter", "details"}, {"pgdn/pgup", "page"}, {"/", "find"}}
		}
	}
	if searching {
		keys = [][2]string{{"type to", "find"}, {"enter", "keep"}, {"esc", "clear"}, {"up/down", "project"}}
	}
	if open && cleanup && width >= 140 {
		keys = append(keys[:3:3], append([][2]string{{"d", "clean up"}}, keys[3:]...)...)
	}
	return keyStatus(parts, keys, width)
}

func projectStatusMore(width int, details ...bool) string {
	parts := line{{"    ", "muted", "bar_bg"}}
	keys := [][2]string{{"f", "filter"}, {"o", "open"}, {"left/right", "view"}, {"a", "answer"}, {"s", "search"}, {"q", "quit"}}
	if len(details) > 0 && details[0] {
		keys = [][2]string{{"o", "open"}, {"left/right", "view"}, {"s", "search"}, {"q", "quit"}}
		if len(details) > 1 && details[1] {
			keys = append([][2]string{{"d", "clean up"}}, keys...)
		}
	}
	return keyStatus(parts, keys, width)
}

func renderProjects(d board.ProjectsData, selected, offset, width, height int, note string) string {
	return renderProjectsState(d, selected, offset, width, height, note, "all", answerInput{}, false)
}

func renderProjectsState(d board.ProjectsData, selected, offset, width, height int, note, filter string, input answerInput, searching bool) string {
	return renderProjectsStateAt(d, selected, offset, 0, width, height, note, filter, input, searching, false, nil)
}

func renderProjectsStateAt(d board.ProjectsData, selected, offset, detailOffset, width, height int, note, filter string, input answerInput, searching, details bool, aboveBar line, cleanup ...projectCleanupView) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	rows := tabs(4, width)
	boxHeight := max(0, height-4)
	if width < 140 {
		boxHeight = max(0, boxHeight-1)
	}
	query := input.Value()
	showSearch := searching || query != ""
	page := max(0, boxHeight-3)
	if showSearch {
		page = max(0, page-1)
	}
	displayed := d
	displayed.Rows = board.FilterProjects(d.Rows, filter, query)
	open := details && selected >= 0 && selected < len(displayed.Rows)
	var clean projectCleanupView
	if len(cleanup) > 0 {
		clean = cleanup[0]
	}
	panel := clean.state != nil && clean.state.phase != cleanupClosed
	if panel {
		open = true
	}
	offset = max(0, min(offset, max(0, len(displayed.Rows)-page)))
	selectedRow := selected - offset + 1
	if showSearch && (!open || width >= 140) {
		selectedRow++
	}
	if selected < 0 || selected >= len(displayed.Rows) || selectedRow >= boxHeight-2 {
		selectedRow = -1
	}
	title := "Projects"
	if d.Known {
		if filter == "all" && strings.TrimSpace(query) == "" {
			title = fmt.Sprintf("Projects · %d active, newest commit first", d.Active)
		} else {
			title = fmt.Sprintf("Projects · %d of %d", len(displayed.Rows), d.Active)
			if filter != "all" {
				title += " · " + filter
			}
			if strings.TrimSpace(query) != "" {
				title += " · matching \"" + strings.TrimSpace(query) + "\""
			}
			title += ", newest commit first"
		}
	}
	listWidth := width
	if open && width >= 140 {
		listWidth = (width - 1) * 58 / 100
	}
	body := projectLines(displayed, listWidth, offset, page, filter != "all" || strings.TrimSpace(query) != "")
	if showSearch && (!open || width >= 140) {
		text := query
		if searching {
			text = input.View()
		}
		body = append([]line{{seg("search  ", "faint"), seg(text, "text")}}, body...)
	}
	if open && width >= 140 {
		detailWidth := detailPaneWidth(width)
		list := boxSelected(title, body, listWidth, boxHeight, selectedRow)
		var detail []string
		if panel {
			detail = box("Old Claude Code sessions in "+visible(clean.state.project), clean.state.rows(detailWidth, boxHeight-2), detailWidth, boxHeight)
		} else {
			detail = box("Project details", detailLinesAt(projectDetailRows(displayed.Rows[selected], detailWidth), boxHeight-2, detailOffset), detailWidth, boxHeight)
		}
		rows = append(rows, join(list, detail)...)
	} else if open {
		if panel {
			rows = append(rows, box("Old Claude Code sessions in "+visible(clean.state.project), clean.state.rows(width, boxHeight-2), width, boxHeight)...)
		} else {
			rows = append(rows, box("Project details", detailLinesAt(projectDetailRows(displayed.Rows[selected], width), boxHeight-2, detailOffset), width, boxHeight)...)
		}
	} else {
		rows = append(rows, boxSelected(title, body, width, boxHeight, selectedRow)...)
	}
	rows = append(rows, fit(aboveBar, width, ""))
	if panel {
		if width < 140 {
			rows = append(rows, fit(nil, width, "bar_bg"))
		}
		rows = append(rows, cleanupStatus(width, *clean.state))
	} else if width < 140 {
		if searching {
			rows = append(rows, fit(nil, width, "bar_bg"), projectStatus(width, note, true))
		} else {
			rows = append(rows, projectStatus(width, note, false, open, clean.enabled), projectStatusMore(width, open, clean.enabled))
		}
	} else {
		rows = append(rows, projectStatus(width, note, searching, open, clean.enabled))
	}
	if len(rows) > height {
		rows = rows[:height]
	}
	for len(rows) < height {
		rows = append(rows[:len(rows)-1], fit(nil, width, ""), rows[len(rows)-1])
	}
	return strings.Join(rows, "\n")
}
