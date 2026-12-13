package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func answerLabel(decision string) string {
	switch decision {
	case "approve":
		return "approved"
	case "disapprove":
		return "disapproved"
	case "answer":
		return "answered"
	}
	return decision
}

func answerStatus(width int, modes ...answerMode) string {
	parts := line{{" HQ ", "tab_fg", "bar_key"}, {" answer ", "muted", "bar_bg"}}
	keys := [][2]string{{"up/down", "step"}, {"enter", "choose"}, {"left", "back"}, {"q", "quit"}}
	if len(modes) > 0 && modes[0] == choicesMode {
		keys = [][2]string{{"up/down", "choose"}, {"enter", "send"}, {"esc", "back"}}
	}
	for _, pair := range keys {
		parts = append(parts, segment{" " + pair[0] + " ", "title", "bar_bg"}, segment{pair[1] + "  ", "muted", "bar_bg"})
	}
	return fit(parts, width, "bar_bg")
}

func answerPrompt(steps []board.StepView, selected int, mode answerMode, decision, input, notice, preview string, width int) string {
	message := notice
	if selected >= 0 && selected < len(steps) {
		step := steps[selected]
		switch mode {
		case typingMode:
			message = "answer > " + ansi.Strip(input)
		case confirmMode:
			if decision == "answer" {
				message = fmt.Sprintf("Send this answer to %s?  y yes   n no", step.Project)
			} else {
				verb := "Approve"
				if decision == "disapprove" {
					verb = "Disapprove"
				}
				id := step.ID
				if id == "" {
					id = "this step"
				}
				message = fmt.Sprintf("%s %s in %s?  y yes   n no", verb, id, step.Project)
			}
			if preview != "" { // after the keys, so a narrow bar cuts the preview first
				message += "   " + preview
			}
		case sendingMode:
			message = "sending…"
		}
	}
	return fit(line{{" " + message, "text", "bar_bg"}}, width, "bar_bg")
}

func renderAnswer(steps []board.StepView, selected int, mode answerMode, decision, input, notice, preview string, width, height int, choices ...int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	left := int(math.Round(float64(width) * 0.4375))
	left = min(max(0, width-1), max(25, left))
	right := width - left - 1
	mainH := max(0, height-5)
	rows := tabs(0, width)
	var listing []line
	visibleRows := max(0, mainH-2)
	start := 0
	if selected >= visibleRows && visibleRows > 0 {
		start = selected - visibleRows + 1
	}
	for i := start; i < len(steps) && len(listing) < visibleRows; i++ {
		step := steps[i]
		projectWidth := min(24, max(9, left/3))
		project := ansi.Truncate(step.Project, projectWidth, "…")
		project += strings.Repeat(" ", max(0, projectWidth-ansi.StringWidth(project)))
		suffix := step.Age
		if step.Answer != nil {
			suffix = answerLabel(step.Answer.Decision) + " " + suffix
		}
		room := max(0, left-4-projectWidth-1-ansi.StringWidth(suffix)-1)
		content := ansi.Truncate(step.Text, room, "…")
		content += strings.Repeat(" ", max(0, room-ansi.StringWidth(content)))
		listing = append(listing, line{seg(project+" ", "project"), seg(content+" ", "text"), seg(suffix, "faint")})
	}
	var detail []line
	selectedChoiceRow := -1
	if selected >= 0 && selected < len(steps) {
		step := steps[selected]
		location := step.File
		if step.ID != "" {
			location += "  step " + step.ID
		}
		detail = append(detail, line{seg(step.Project, "project"), seg("  "+location, "faint")})
		waiting := "waiting on you for " + step.Age
		if step.Age == "today" {
			waiting = "waiting on you since today"
		}
		detail = append(detail, line{seg(waiting, "wait")}, nil)
		var answered []line
		if step.Answer != nil {
			at := step.Answer.At
			if len(at) >= 16 {
				at = strings.Replace(at[:16], "T", " ", 1) + " UTC"
			}
			answered = append(answered, nil)
			for _, content := range wrap("You answered: "+step.Answer.Decision+" · "+at, right-6, 3) {
				answered = append(answered, line{seg(content, "muted")})
			}
		}
		reserve := len(answered)
		if step.Note != "" {
			reserve += 3
		}
		if mode == choicesMode {
			reserve += 4
		}
		textLimit := max(1, mainH-2-len(detail)-reserve)
		for _, content := range wrap(step.FullText, right-6, textLimit) {
			detail = append(detail, line{seg(content, "text")})
		}
		if mode == choicesMode {
			detail = append(detail, nil)
			selectedChoiceRow = len(detail)
			choice := 0
			if len(choices) > 0 {
				choice = choices[0]
			}
			selectedChoiceRow += max(0, min(2, choice))
			for _, label := range []string{"Approve", "Disapprove", "Write an answer"} {
				detail = append(detail, line{seg(label, "text")})
			}
		}
		if step.Note != "" {
			detail = append(detail, nil, line{seg("Note", "muted")})
			for _, content := range wrap(step.Note, right-6, max(1, mainH-2-len(detail)-len(answered))) {
				detail = append(detail, line{seg(content, "muted")})
			}
		}
		detail = append(detail, answered...)
	}
	selectedRow := selected - start
	if selectedRow < 0 || selectedRow >= visibleRows {
		selectedRow = -1
	}
	rows = append(rows, join(boxSelected("Waiting on you", listing, left, mainH, selectedRow), boxSelected("The step", detail, right, mainH, selectedChoiceRow))...)
	rows = append(rows, answerPrompt(steps, selected, mode, decision, input, notice, preview, width))
	rows = append(rows, fit(nil, width, ""), answerStatus(width, mode))
	if len(rows) > height {
		rows = rows[:height]
	}
	for len(rows) < height {
		rows = append(rows[:len(rows)-1], fit(nil, width, ""), rows[len(rows)-1])
	}
	return strings.Join(rows, "\n")
}
