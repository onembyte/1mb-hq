package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func agentHeights(liveCount, height int) (int, int) {
	main := max(0, height-4)
	rows := max(1, liveCount)
	live := min(rows+3, main/2)
	return live, main - live
}

func (m *Model) agentPage() int {
	_, runs := agentHeights(len(m.agentData.Live), m.height)
	return max(1, runs-3)
}

func (m *Model) keepAgentVisible() {
	page := m.agentPage()
	if m.agentSelected < m.agentOffset {
		m.agentOffset = m.agentSelected
	}
	if m.agentSelected >= m.agentOffset+page {
		m.agentOffset = m.agentSelected - page + 1
	}
	m.agentOffset = max(0, min(m.agentOffset, max(0, len(m.agentData.Runs)-page)))
}

func (m *Model) moveAgent(delta int) {
	if len(m.agentData.Runs) == 0 {
		return
	}
	m.agentSelected = max(0, min(len(m.agentData.Runs)-1, m.agentSelected+delta))
	m.agentDetailOffset = 0
	m.keepAgentVisible()
}

// scrollAgentDetails moves the open details by lines, clamped so their last line stops at the box's bottom.
func (m *Model) scrollAgentDetails(delta int) {
	if m.agentSelected < 0 || m.agentSelected >= len(m.agentData.Runs) {
		return
	}
	width, limit := agentDetailBox(m.agentData, m.width, m.height)
	most := detailMaxOffset(agentDetailRows(m.agentData.Runs[m.agentSelected], width), limit)
	m.agentDetailOffset = max(0, min(most, m.agentDetailOffset+delta))
}

func (m *Model) agentDetailPage() int {
	_, limit := agentDetailBox(m.agentData, m.width, m.height)
	return max(1, limit-1)
}

func agentCell(value string, width int, right bool) string {
	if width <= 0 {
		return ""
	}
	room := width
	if !right {
		room = width - 1
	}
	value = ansi.Truncate(visible(value), max(0, room), "…")
	space := strings.Repeat(" ", max(0, width-ansi.StringWidth(value)))
	if right {
		return space + value
	}
	return value + space
}

func agentTone(tone string) string {
	switch tone {
	case "doing":
		return "work"
	case "wait", "ok", "bad":
		return tone
	default:
		return "muted"
	}
}

func agentLiveLines(d board.AgentsData, width int) []line {
	inner := max(0, width-4)
	nameW, projectW, stateW := 30, 32, 28
	wide := width >= 140
	if !wide {
		nameW, projectW, stateW = 25, 26, max(0, inner-51)
	}
	if wide {
		stateW = min(stateW, max(0, inner-nameW-projectW))
	}
	header := line{seg(agentCell("Session", nameW, false), "faint"), seg(agentCell("Project", projectW, false), "faint"), seg(agentCell("State", stateW, false), "faint")}
	if wide {
		header = append(header, seg("What it is doing", "faint"))
	}
	lines := []line{header}
	if len(d.Live) == 0 {
		return append(lines, line{seg("Nothing is running.", "muted")})
	}
	for _, a := range d.Live {
		state := a.Label
		if a.Age != "" {
			state += " · " + a.Age
		}
		row := line{seg(agentCell(a.Name, nameW, false), "title"), seg(agentCell(a.Project, projectW, false), "project"), seg(agentCell(state, stateW, false), agentTone(a.Tone))}
		if wide {
			row = append(row, seg(ansi.Truncate(visible(a.Recap), max(0, inner-nameW-projectW-stateW), "…"), "muted"))
		}
		lines = append(lines, row)
	}
	return lines
}

func agentRunLines(d board.AgentsData, width, offset, limit int) []line {
	inner := max(0, width-4)
	nameW, engineW, projectW, turnsW, tokensW := 30, 8, 32, 7, 22
	wide := width >= 140
	if !wide {
		nameW, engineW, projectW, turnsW = 22, 8, 20, 6
		tokensW = max(0, inner-nameW-engineW-projectW-turnsW)
	}
	header := line{seg(agentCell("Run", nameW, false), "faint"), seg(agentCell("Engine", engineW, false), "faint"), seg(agentCell("Project", projectW, false), "faint"), seg(agentCell("Turns", turnsW, true), "faint"), seg(agentCell("Tokens in / out", tokensW, true), "faint")}
	if wide {
		header = append(header, seg("   Tools", "faint"))
	}
	lines := []line{header}
	if len(d.Runs) == 0 {
		return append(lines, line{seg("No runs this week.", "muted")})
	}
	for i := offset; i < len(d.Runs) && i < offset+limit; i++ {
		r := d.Runs[i]
		row := line{seg(agentCell(r.Name, nameW, false), "text"), seg(agentCell(r.Engine, engineW, false), "muted"), seg(agentCell(r.Project, projectW, false), "project"), seg(agentCell(fmt.Sprint(r.Turns), turnsW, true), "text"), seg(agentCell(r.TokensIn+" / "+r.TokensOut, tokensW, true), "text")}
		if wide {
			row = append(row, seg("   "+r.Tools, "muted"))
		}
		lines = append(lines, row)
	}
	return lines
}

func agentSplitRunLines(d board.AgentsData, width, offset, limit int) []line {
	inner := max(0, width-4)
	nameW, engineW, turnsW, tokensW := 23, 8, 6, 18
	projectW := max(0, inner-nameW-engineW-turnsW-tokensW)
	rows := []line{{seg(agentCell("Run", nameW, false), "faint"), seg(agentCell("Engine", engineW, false), "faint"), seg(agentCell("Project", projectW, false), "faint"), seg(agentCell("Turns", turnsW, true), "faint"), seg(agentCell("Tokens in / out", tokensW, true), "faint")}}
	if len(d.Runs) == 0 {
		return append(rows, line{seg("No runs this week.", "muted")})
	}
	for i := offset; i < len(d.Runs) && i < offset+limit; i++ {
		r := d.Runs[i]
		rows = append(rows, line{seg(agentCell(r.Name, nameW, false), "text"), seg(agentCell(r.Engine, engineW, false), "muted"), seg(agentCell(r.Project, projectW, false), "project"), seg(agentCell(fmt.Sprint(r.Turns), turnsW, true), "text"), seg(agentCell(r.TokensIn+" / "+r.TokensOut, tokensW, true), "text")})
	}
	return rows
}

func agentTakeCells(value string, width int) (string, string) {
	used := 0
	for i, r := range value {
		cellWidth := ansi.StringWidth(string(r))
		if used+cellWidth > width {
			if i == 0 {
				return "…", value[len(string(r)):]
			}
			return value[:i], value[i:]
		}
		used += cellWidth
	}
	return value, ""
}

func agentWrapContent(candidate string, room *int, current *string, flush func()) {
	for ansi.StringWidth(candidate) > *room {
		head, tail := agentTakeCells(candidate, *room)
		*current = head
		flush()
		candidate = tail
	}
	*current = candidate
}

// The details' labels share one column, so every value (and every wrapped line of one) starts at the same place.
const detailLabelWidth = 11

func detailLabel(label string) string {
	return label + strings.Repeat(" ", max(2, detailLabelWidth-ansi.StringWidth(label)))
}

func detailWrap(rows *[]line, label string, items []string, join, tone string, width int) {
	if len(items) == 0 {
		return
	}
	prefix, indent := detailLabel(label), strings.Repeat(" ", detailLabelWidth)
	current, room := "", max(1, width-ansi.StringWidth(prefix))
	first := true
	flush := func() {
		lead := indent
		if first {
			lead, first = prefix, false
		}
		*rows = append(*rows, line{seg(lead, "faint"), seg(current, tone)})
		current, room = "", max(1, width-detailLabelWidth)
	}
	for _, item := range items {
		candidate := item
		if current != "" {
			candidate = current + join + item
		}
		if ansi.StringWidth(candidate) > room && current != "" {
			flush()
			candidate = item
		}
		agentWrapContent(candidate, &room, &current, flush)
	}
	if current != "" {
		flush()
	}
}

func detailField(rows *[]line, label, value, tone string, width int) {
	detailWrap(rows, label, strings.Fields(visible(value)), " ", tone, width)
}

func detailPairs(rows *[]line, label, value string, width int) {
	if value == "" {
		return
	}
	detailWrap(rows, label, strings.Split(visible(value), " · "), " · ", "text", width)
}

// agentDetailRows are all of a run's detail lines for a box this wide, before any scrolling.
func agentDetailRows(r board.AgentRun, width int) []line {
	inner := max(0, width-4)
	rows := []line{{seg(r.Name, "title")}, {seg(r.Where, "muted")}}
	detailField(&rows, "in", r.ParentName, "text", inner)
	detailField(&rows, "first", r.First, "text", inner)
	detailField(&rows, "last", r.Last, "text", inner)
	detailField(&rows, "models", r.Models, "text", inner)
	detailField(&rows, "origin", r.Origin, "text", inner)
	detailField(&rows, "turns", r.TurnsText, "text", inner)
	if r.APIErrors > 0 {
		detailField(&rows, "errors", fmt.Sprint(r.APIErrors), "bad", inner)
	}
	detailField(&rows, "tokens", "in "+r.TokensIn+" · out "+r.TokensOut+" · cached "+r.TokensCached, "text", inner)
	detailPairs(&rows, "tools", r.Tools, inner)
	detailPairs(&rows, "subagents", r.Subagents, inner)
	for i, hit := range r.Limits {
		lead := strings.Repeat(" ", detailLabelWidth)
		if i == 0 {
			lead = detailLabel("limits")
		}
		rows = append(rows, line{seg(lead, "faint"), seg(hit, "text")})
	}
	return rows
}

// agentDetailMaxOffset is how far the details scroll: until their last line reaches the box's bottom.
func agentDetailMaxOffset(r board.AgentRun, width, limit int) int {
	return detailMaxOffset(agentDetailRows(r, width), limit)
}

func detailMaxOffset(rows []line, limit int) int { return max(0, len(rows)-limit) }

func agentDetailLines(r board.AgentRun, width, limit int) []line {
	return agentDetailLinesAt(r, width, limit, 0)
}

// agentDetailLinesAt shows the details from line `offset`; while more lines are below, the last line says how many.
func agentDetailLinesAt(r board.AgentRun, width, limit, offset int) []line {
	return detailLinesAt(agentDetailRows(r, width), limit, offset)
}

func detailLinesAt(rows []line, limit, offset int) []line {
	if limit <= 0 {
		return nil
	}
	if len(rows) <= limit {
		return rows
	}
	offset = max(0, min(offset, len(rows)-limit))
	if offset == len(rows)-limit {
		return rows[offset:]
	}
	shown := rows[offset : offset+limit-1]
	more := len(rows) - offset - len(shown)
	return append(append([]line{}, shown...), line{seg(fmt.Sprintf("%d more lines, pgdn", more), "muted")})
}

// agentDetailBox is the open details box's width and its room for lines, as renderAgents lays them out.
func agentDetailBox(d board.AgentsData, width, height int) (int, int) {
	liveH, runsH := agentHeights(len(d.Live), height)
	if width < 140 && liveH > 4 {
		runsH += liveH - 4
	}
	if width >= 140 {
		return detailPaneWidth(width), runsH - 2
	}
	return width, runsH - 2
}

func detailPaneWidth(width int) int { return width - (width-1)*58/100 - 1 }

func agentStatus(width int, note string, details ...bool) string {
	parts := line{{" HQ ", "tab_fg", "bar_key"}}
	if width >= 140 {
		parts = append(parts, segment{" " + note + "  ", "muted", "bar_bg"})
	}
	open := len(details) > 0 && details[0]
	verb := "details"
	if open {
		verb = "close"
	}
	pairs := [][2]string{{"up/down", "run"}, {"enter", verb}, {"left/right", "view"}, {"q", "quit"}}
	if open {
		pairs = [][2]string{{"up/down", "run"}, {"pgdn/pgup", "details"}, {"enter", verb}, {"left/right", "view"}, {"q", "quit"}}
	}
	for _, pair := range pairs {
		parts = append(parts, segment{" " + pair[0] + " ", "title", "bar_bg"}, segment{pair[1] + "  ", "muted", "bar_bg"})
	}
	return fit(parts, width, "bar_bg")
}

func renderAgents(d board.AgentsData, selected, offset, width, height int, note string, details ...bool) string {
	return renderAgentsAt(d, selected, offset, 0, width, height, note, len(details) > 0 && details[0])
}

func renderAgentsAt(d board.AgentsData, selected, offset, detailOffset, width, height int, note string, details bool) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	liveH, runsH := agentHeights(len(d.Live), height)
	open := details && selected >= 0 && selected < len(d.Runs)
	if open && width < 140 && liveH > 4 {
		runsH += liveH - 4
		liveH = 4
	}
	rows := tabs(3, width)
	rows = append(rows, box("Running now", agentLiveLines(d, width), width, liveH)...)
	page := max(0, runsH-3)
	offset = max(0, min(offset, max(0, len(d.Runs)-page)))
	selectedRow := selected - offset + 1
	if selected < 0 || selected >= len(d.Runs) || selectedRow >= runsH-2 {
		selectedRow = -1
	}
	if open && width >= 140 {
		listW := (width - 1) * 58 / 100
		detailW := width - listW - 1
		list := boxSelected("Recent runs", agentSplitRunLines(d, listW, offset, page), listW, runsH, selectedRow)
		detail := box("Run details", agentDetailLinesAt(d.Runs[selected], detailW, runsH-2, detailOffset), detailW, runsH)
		rows = append(rows, join(list, detail)...)
	} else if open {
		rows = append(rows, box("Run details", agentDetailLinesAt(d.Runs[selected], width, runsH-2, detailOffset), width, runsH)...)
	} else {
		rows = append(rows, boxSelected("Recent runs", agentRunLines(d, width, offset, page), width, runsH, selectedRow)...)
	}
	rows = append(rows, fit(nil, width, ""), agentStatus(width, note, open))
	if len(rows) > height {
		rows = rows[:height]
	}
	for len(rows) < height {
		rows = append(rows[:len(rows)-1], fit(nil, width, ""), rows[len(rows)-1])
	}
	return strings.Join(rows, "\n")
}
