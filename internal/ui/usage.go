package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/onembyte/1mb-hq/internal/board"
)

func (m *Model) clampUsage() {
	m.usageOffset = max(0, min(m.usageOffset, usageMaxOffset(m.usageData, m.width, m.height)))
}

func (m *Model) scrollUsage(delta int) {
	m.usageOffset += delta
	m.clampUsage()
}

func usageBar(value, peak float64, width int) line {
	filled := 0
	if peak > 0 {
		filled = max(0, min(width, int(math.Round(value/peak*float64(width)))))
	}
	return line{seg(strings.Repeat("━", filled), "fill"), seg(strings.Repeat("━", width-filled), "empty")}
}

func usageWindowLines(windows []board.UsageWindow) []line {
	var rows []line
	for _, window := range windows {
		one := line{seg(agentCell(window.Name, 14, false), "text")}
		used := window.Used
		if window.IsReset {
			used = 0
		}
		one = append(one, usageBar(used, 100, 39)...)
		tone := "text"
		if used >= 80 {
			tone = "wait"
		}
		if window.IsReset {
			one = append(one, seg(" reset", "muted"))
		} else {
			one = append(one, seg(fmt.Sprintf(" %.0f%%", used), tone))
		}
		if window.Reset != "" {
			resetTone := "faint"
			if window.IsReset {
				resetTone = "muted"
			}
			one = append(one, seg(" "+window.Reset, resetTone))
		}
		rows = append(rows, one)
	}
	return rows
}

func usageClaudeLines(d board.UsageData, maxRows int) []line {
	var rows []line
	if !d.HasClaude {
		rows = append(rows, line{seg("no reading yet", "muted")})
	} else {
		rows = usageWindowLines(d.ClaudeWindows)
		reading := "from the status line"
		if d.ClaudeReadAge != "" {
			reading = "read " + d.ClaudeReadAge
			if d.ClaudeReadAge != "now" {
				reading += " ago"
			}
			reading += " · from the status line"
		}
		rows = append(rows, line{seg(reading, "muted")})
	}
	rows = append(rows, nil)
	if len(d.Hits) == 0 {
		return append(rows, line{seg("No refusals this week.", "muted")})
	}
	rows = append(rows, line{seg(fmt.Sprintf("%d refusals this week", d.Refusals), "text")})
	dayLine := func(hit board.UsageHit) line {
		return line{seg(agentCell(hit.Day, 14, false), "muted"), seg(agentCell(hit.Limit, 12, false), "text"), seg(fmt.Sprintf("%d refused", hit.Refused), "wait")}
	}
	if maxRows <= 0 || len(rows)+1+len(d.Hits) <= maxRows {
		rows = append(rows, nil)
		for _, hit := range d.Hits {
			rows = append(rows, dayLine(hit))
		}
		return rows
	}
	available := max(0, maxRows-len(rows)-1)
	if available > 1 {
		rows = append(rows, nil)
		available--
	}
	shown := min(available, len(d.Hits)-1)
	for _, hit := range d.Hits[:shown] {
		rows = append(rows, dayLine(hit))
	}
	return append(rows, line{seg(fmt.Sprintf("%d more days", len(d.Hits)-shown), "muted")})
}

func usageCodexLines(d board.UsageData) []line {
	if !d.HasCodex {
		return []line{{seg("No Codex reading.", "muted")}}
	}
	rows := usageWindowLines(d.Windows)
	rows = append(rows, nil)
	reading := "plan " + d.Plan
	if d.ReadAge != "" {
		reading += " · read " + d.ReadAge
		if d.ReadAge != "now" {
			reading += " ago"
		}
	}
	rows = append(rows, line{seg(reading, "faint")})
	return rows
}

func usageDailyLines(d board.UsageData, width int) []line {
	if len(d.Daily) == 0 {
		return []line{{seg("No token use this week.", "muted")}}
	}
	barWidth := 30
	if width < 140 {
		barWidth = 10
	}
	var rows []line
	for _, day := range d.Daily {
		row := line{seg(agentCell(day.Day, 12, false), "muted"), seg("Claude ", "faint")}
		row = append(row, usageBar(float64(day.ClaudeOut), float64(d.Peak), barWidth)...)
		row = append(row, seg(" "+agentCell(day.ClaudeCount, 8, false), "text"), seg("Codex ", "faint"))
		row = append(row, usageBar(float64(day.CodexOut), float64(d.Peak), barWidth)...)
		row = append(row, seg(" "+day.CodexCount, "text"))
		rows = append(rows, row)
	}
	return rows
}

func usageProjectLines(d board.UsageData, width int) []line {
	wide := width >= 140
	inner := max(0, width-4)
	nameW, pairW := max(0, inner-44), 22
	if wide {
		nameW = max(0, inner-62)
	}
	header := line{seg(agentCell("Project", nameW, false), "faint"), seg(agentCell("Claude in / out", pairW, true), "faint"), seg(agentCell("Codex in / out", pairW, true), "faint")}
	if wide {
		header = append(header, seg(agentCell("Sessions", 10, true), "faint"), seg(agentCell("Turns", 8, true), "faint"))
	}
	rows := []line{header}
	if len(d.Projects) == 0 {
		return append(rows, line{seg("No project use this week.", "muted")})
	}
	for _, project := range d.Projects {
		row := line{seg(agentCell(project.Project, nameW, false), "project"),
			seg(agentCell(project.ClaudeIn+" / "+project.ClaudeOut, pairW, true), "text"),
			seg(agentCell(project.CodexIn+" / "+project.CodexOut, pairW, true), "text")}
		if wide {
			row = append(row, seg(agentCell(fmt.Sprint(project.Sessions), 10, true), "muted"), seg(agentCell(fmt.Sprint(project.Turns), 8, true), "muted"))
		}
		rows = append(rows, row)
	}
	return rows
}

func usageContent(d board.UsageData, width, height int) []string {
	if width <= 0 {
		return nil
	}
	claude, codex := usageClaudeLines(d, max(0, height-5)), usageCodexLines(d)
	var rows []string
	if width >= 140 {
		left := (width - 1) / 2
		boxHeight := max(len(claude), len(codex)) + 2
		rows = append(rows, join(box("Claude Code limits", claude, left, boxHeight), box("Codex limits", codex, width-left-1, boxHeight))...)
	} else {
		rows = append(rows, box("Claude Code limits", claude, width, len(claude)+2)...)
		rows = append(rows, box("Codex limits", codex, width, len(codex)+2)...)
	}
	daily := usageDailyLines(d, width)
	rows = append(rows, box("Tokens out per day", daily, width, len(daily)+2)...)
	projects := usageProjectLines(d, width)
	rows = append(rows, box("By project", projects, width, len(projects)+2)...)
	return rows
}

func usageMaxOffset(d board.UsageData, width, height int) int {
	return max(0, len(usageContent(d, width, height))-max(0, height-3))
}

func usageStatus(width int, note string) string {
	parts := line{{" HQ ", "tab_fg", "bar_key"}}
	if width >= 140 {
		parts = append(parts, segment{" " + note + "  ", "muted", "bar_bg"})
	}
	for _, pair := range [][2]string{{"up/down", "scroll"}, {"pgdn/pgup", "page"}, {"left/right", "view"}, {"a", "answer"}, {"q", "quit"}} {
		parts = append(parts, segment{" " + pair[0] + " ", "title", "bar_bg"}, segment{pair[1] + "  ", "muted", "bar_bg"})
	}
	return fit(parts, width, "bar_bg")
}

func renderUsage(d board.UsageData, offset, width, height int, note string) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	rows := tabs(5, width)
	if height <= 2 {
		return strings.Join(rows[:height], "\n")
	}
	content := usageContent(d, width, height)
	page := height - 3
	offset = max(0, min(offset, max(0, len(content)-page)))
	for i := offset; i < len(content) && len(rows) < height-1; i++ {
		rows = append(rows, content[i])
	}
	for len(rows) < height-1 {
		rows = append(rows, fit(nil, width, ""))
	}
	rows = append(rows, usageStatus(width, note))
	return strings.Join(rows, "\n")
}
