package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func taskHeights(width, height int) (int, int) {
	if width >= 140 {
		return max(0, height-4), max(0, height-4)
	}
	main := max(0, height-3)
	projects := main / 3
	return projects, main - projects
}

func taskStepPage(width, height int) int {
	_, steps := taskHeights(width, height)
	return max(1, steps-2)
}

func (m *Model) keepTaskProjectVisible() {
	projects, _ := taskHeights(m.width, m.height)
	visible := max(1, projects-2)
	if m.taskSelected < m.taskProjectOffset {
		m.taskProjectOffset = m.taskSelected
	}
	if m.taskSelected >= m.taskProjectOffset+visible {
		m.taskProjectOffset = m.taskSelected - visible + 1
	}
	m.taskProjectOffset = max(0, min(m.taskProjectOffset, max(0, len(m.taskData.Projects)-visible)))
}

func (m *Model) moveTaskProject(delta int) {
	if len(m.taskData.Projects) == 0 {
		return
	}
	next := max(0, min(len(m.taskData.Projects)-1, m.taskSelected+delta))
	if next != m.taskSelected {
		m.taskSelected = next
		m.taskStepOffset = 0
		m.keepTaskProjectVisible()
	}
}

func (m *Model) clampTaskSteps() {
	if m.taskSelected >= len(m.taskData.Projects) {
		m.taskStepOffset = 0
		return
	}
	rows := taskStepLines(m.taskData.Projects[m.taskSelected])
	m.taskStepOffset = max(0, min(m.taskStepOffset, max(0, len(rows)-taskStepPage(m.width, m.height))))
}

func (m *Model) scrollTaskSteps(delta int) {
	m.taskStepOffset += delta
	m.clampTaskSteps()
}

func taskProjectLines(d board.TasksData, width int) []line {
	out := make([]line, 0, len(d.Projects))
	inner := max(0, width-4)
	totalWidth, openWidth := 0, 0
	for _, p := range d.Projects {
		totalWidth = max(totalWidth, len(fmt.Sprintf("%d/%d", p.Done, p.Total)))
		openWidth = max(openWidth, len(fmt.Sprintf("%d open", p.Open)))
	}
	nameWidth := max(0, inner-1-10-1-totalWidth-2-openWidth)
	for _, p := range d.Projects {
		name := ansi.Truncate(visible(p.Name), nameWidth, "…")
		name += strings.Repeat(" ", max(0, nameWidth-ansi.StringWidth(name)))
		filled := 0
		if p.Total > 0 {
			filled = int(math.Round(float64(10*p.Done) / float64(p.Total)))
		}
		total := fmt.Sprintf(" %-*s  ", totalWidth, fmt.Sprintf("%d/%d", p.Done, p.Total))
		open := fmt.Sprintf("%*s", openWidth, fmt.Sprintf("%d open", p.Open))
		out = append(out, line{seg(name+" ", "project"), seg(strings.Repeat("━", filled), "fill"),
			seg(strings.Repeat("━", 10-filled), "empty"), seg(total, "faint"), seg(open, "muted")})
	}
	return out
}

func taskStepLines(project board.TaskProjectData) []line {
	idWidth := 0
	for _, step := range project.Steps {
		idWidth = max(idWidth, min(8, ansi.StringWidth(visible(step.ID))))
	}
	var rows []line
	previous := ""
	for _, step := range project.Steps {
		if step.Section != previous && step.Section != "" {
			rows = append(rows, line{seg(step.Section, "faint")})
		}
		previous = step.Section
		row := line{}
		if idWidth > 0 {
			id := ansi.Truncate(visible(step.ID), idWidth, "…")
			row = append(row, seg(id+strings.Repeat(" ", max(0, idWidth-ansi.StringWidth(id)))+" ", "faint"))
		}
		tone := "muted"
		if step.State == "your call" {
			tone = "wait"
		} else if step.State == "in progress" {
			tone = "work"
		}
		rows = append(rows, append(row, seg(fmt.Sprintf("%-13s", step.State), tone), seg(step.Text, "text")))
	}
	return rows
}

func taskStatus(width int, note string) string {
	parts := line{{" HQ ", "tab_fg", "bar_key"}}
	if width >= 140 {
		parts = append(parts, segment{" " + note + "  ", "muted", "bar_bg"})
	}
	for _, pair := range [][2]string{{"up/down", "project"}, {"pgdn/pgup", "steps"}, {"left/right", "view"}, {"a", "answer"}, {"q", "quit"}} {
		parts = append(parts, segment{" " + pair[0] + " ", "title", "bar_bg"}, segment{pair[1] + "  ", "muted", "bar_bg"})
	}
	return fit(parts, width, "bar_bg")
}

func renderTasks(d board.TasksData, selected, projectOffset, stepOffset, width, height int, note string) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	projectHeight, stepHeight := taskHeights(width, height)
	rows := tabs(2, width)
	projectWidth := width
	if width >= 140 {
		projectWidth = int(math.Round(float64(width) * .36))
	}
	projectLines := taskProjectLines(d, projectWidth)
	projectOffset = max(0, min(projectOffset, len(projectLines)))
	projectLines = projectLines[projectOffset:]
	var stepLines []line
	title := "Steps"
	selectedRow := selected - projectOffset
	if len(d.Projects) == 0 {
		projectLines = []line{{seg("No open steps in active projects.", "muted")}}
		selectedRow = -1
	} else if selected >= 0 && selected < len(d.Projects) {
		project := d.Projects[selected]
		title = project.Name
		stepLines = taskStepLines(project)
		stepOffset = max(0, min(stepOffset, max(0, len(stepLines)-max(0, stepHeight-2))))
		stepLines = stepLines[stepOffset:]
	}
	projectBox := boxSelected("Projects with open steps", projectLines, projectWidth, projectHeight, selectedRow)
	if width >= 140 {
		stepWidth := width - projectWidth - 1
		rows = append(rows, join(projectBox, box(title, stepLines, stepWidth, stepHeight))...)
		rows = append(rows, fit(nil, width, ""))
	} else {
		rows = append(rows, projectBox...)
		rows = append(rows, box(title, stepLines, width, stepHeight)...)
	}
	rows = append(rows, taskStatus(width, note))
	if len(rows) > height {
		rows = rows[:height]
	}
	for len(rows) < height {
		rows = append(rows[:len(rows)-1], fit(nil, width, ""), rows[len(rows)-1])
	}
	return strings.Join(rows, "\n")
}
