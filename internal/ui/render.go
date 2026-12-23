package ui

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

var violet = map[string]string{
	"border": "#5b5472", "title": "#c9bfe6", "text": "#e6e3ee", "muted": "#a39fb3",
	"faint": "#6f6a80", "project": "#b4a7d6", "wait": "#d9c09a", "ok": "#a8c5ae",
	"bad": "#dba8a0", "work": "#a7b8d9", "tab_bg": "#3a3450", "tab_fg": "#ece8f7",
	"sel_bg": "#2c283a", "bar_bg": "#241f30", "bar_key": "#4a4263", "fill": "#b4a7d6",
	"empty": "#3a3450", "match": "#d9c09a",
}

type segment struct{ text, fg, bg string }
type line []segment

func seg(s, fg string) segment { return segment{s, fg, ""} }

func paint(s, fg, bg string) string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(violet[fg]))
	if bg != "" {
		style = style.Background(lipgloss.Color(violet[bg]))
	}
	return style.Render(s)
}

func visible(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || r == 0xfe0f {
			return -1
		}
		return r
	}, s)
}

// fit truncates each segment by terminal cell width, then pads to exactly width.
func fit(parts line, width int, bg string) string {
	if width <= 0 {
		return ""
	}
	var out strings.Builder
	used := 0
	for _, p := range parts {
		room := width - used
		if room <= 0 {
			break
		}
		clean := visible(p.text)
		s := ansi.Truncate(clean, room, "…")
		if s == "" {
			continue
		}
		colorBg := p.bg
		if colorBg == "" {
			colorBg = bg
		}
		out.WriteString(paint(s, p.fg, colorBg))
		used += ansi.StringWidth(s)
	}
	if used < width {
		out.WriteString(paint(strings.Repeat(" ", width-used), "text", bg))
	}
	return out.String()
}

func box(title string, body []line, width, height int) []string {
	return boxSelected(title, body, width, height, -1)
}

func boxSelected(title string, body []line, width, height, selected int) []string {
	if height <= 0 {
		return nil
	}
	if width < 2 {
		return repeatFit(width, height)
	}
	inner := width - 4
	if inner < 0 {
		inner = 0
	}
	title = ansi.Truncate(visible(title), max(0, width-5), "…")
	out := make([]string, 0, height)
	out = append(out, fit(line{seg("╭─ ", "border"), seg(title, "title"), seg(" "+strings.Repeat("─", max(0, width-5-ansi.StringWidth(title)))+"╮", "border")}, width, ""))
	for i := 0; i < height-2; i++ {
		row := line{seg("│ ", "border")}
		if i < len(body) {
			row = append(row, body[i]...)
		}
		background := ""
		if i == selected {
			background = "sel_bg"
		}
		content := fit(row, width-2, background)
		out = append(out, content+paint(" │", "border", ""))
	}
	if height > 1 {
		out = append(out, paint("╰"+strings.Repeat("─", width-2)+"╯", "border", ""))
	}
	return out
}

func repeatFit(width, height int) []string {
	out := make([]string, height)
	for i := range out {
		out[i] = fit(nil, width, "")
	}
	return out
}

func join(blocks ...[]string) []string {
	h := 0
	for _, b := range blocks {
		if len(b) > h {
			h = len(b)
		}
	}
	out := make([]string, h)
	for i := 0; i < h; i++ {
		var s strings.Builder
		for j, b := range blocks {
			if j > 0 {
				s.WriteByte(' ')
			}
			if i < len(b) {
				s.WriteString(b[i])
			} else if len(b) > 0 {
				s.WriteString(strings.Repeat(" ", ansi.StringWidth(b[0])))
			}
		}
		out[i] = s.String()
	}
	return out
}

var tabNames = []string{"Overview", "Sessions", "Tasks", "Agents", "Projects", "Usage"}

var shortTabNames = []string{"Over", "Sessions", "Tasks", "Agents", "Proj", "Usage"}

// tabs draws the view names, shortened only when the full names do not fit the width.
func tabs(active, width int) []string {
	parts := tabRow(active, tabNames)
	if lineWidth(parts) > width {
		parts = tabRow(active, shortTabNames)
	}
	return []string{fit(parts, width, ""), paint(strings.Repeat("─", width), "border", "")}
}

func tabRow(active int, names []string) line {
	parts := line{{" HQ ", "tab_fg", "bar_key"}, seg(" ", "text")}
	for i, name := range names {
		p := segment{" " + name + " ", "muted", ""}
		if i == active {
			p.fg, p.bg = "tab_fg", "tab_bg"
		}
		parts = append(parts, p, seg(" ", "text"))
	}
	return parts
}

func lineWidth(l line) int {
	n := 0
	for _, s := range l {
		n += ansi.StringWidth(s.text)
	}
	return n
}

func status(width int, note string, _ bool) string {
	parts := line{{" HQ ", "tab_fg", "bar_key"}, {" " + note + " ", "muted", "bar_bg"}}
	keys := [][2]string{{"left/right", "view"}, {"a", "answer"}, {"s", "search"}, {"r", "refresh"}, {"q", "quit"}}
	// A long source status takes precedence over optional navigation and refresh hints.
	for _, optional := range []string{"r", "left/right", "q"} {
		compactWidth := lineWidth(parts)
		for _, pair := range keys {
			compactWidth += ansi.StringWidth(pair[0]) + ansi.StringWidth(pair[1]) + 2
		}
		if compactWidth <= width {
			break
		}
		for i, pair := range keys {
			if pair[0] == optional {
				keys = append(keys[:i], keys[i+1:]...)
				break
			}
		}
	}
	return keyStatus(parts, keys, width)
}

// keyStatus tightens key spacing, then shortens the source note, so actions remain visible.
func keyStatus(parts line, keys [][2]string, width int) string {
	keyWidth := 0
	for _, pair := range keys {
		keyWidth += ansi.StringWidth(pair[0]) + ansi.StringWidth(pair[1]) + 4
	}
	compact := lineWidth(parts)+keyWidth > width
	if compact {
		keyWidth -= len(keys) * 2
		if len(parts) > 1 {
			parts[1].text = ansi.Truncate(visible(parts[1].text), max(0, width-lineWidth(parts[:1])-keyWidth), "…")
		}
	}
	for _, pair := range keys {
		key, label := " "+pair[0]+" ", pair[1]+"  "
		if compact {
			key, label = pair[0]+" ", pair[1]+" "
		}
		parts = append(parts, segment{key, "title", "bar_bg"}, segment{label, "muted", "bar_bg"})
	}
	return fit(parts, width, "bar_bg")
}

// count says n things: "1 step", "2 steps".
func count(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// noProjects is what a first run that found nothing shows, so the person knows what the board looks for.
const noProjects = "No projects found. A project is a folder with a PLAN.md or a project.yaml. Start hq in the " +
	"folder that holds your projects, or name them with -roots."

func waitingLines(d board.OverviewData, width, limit int, detail bool) []line {
	var out []line
	if len(d.Waiting) == 0 {
		text := "Nothing waits on you."
		if d.NoProjects {
			text = noProjects
		}
		for _, s := range wrap(text, width-4, limit) {
			out = append(out, line{seg(s, "muted")})
		}
		return out
	}
	perGroup := 2
	if detail {
		perGroup = 3
	}
	for _, g := range d.Waiting {
		out = append(out, line{seg(g.Project, "project"), seg("  "+count(len(g.Items), "step"), "faint")})
		for i, item := range g.Items {
			if i >= perGroup {
				break
			}
			room := max(0, width-8-ansi.StringWidth(item.Age))
			content := ansi.Truncate(visible(item.Text), room, "…")
			padding := max(0, room-ansi.StringWidth(content))
			out = append(out, line{seg("  "+content+strings.Repeat(" ", padding), "text"), seg("  "+item.Age, "faint")})
		}
		if len(out) >= limit {
			break
		}
	}
	if len(out) > max(0, limit) {
		out = out[:max(0, limit)]
	}
	return out
}

func wrap(s string, width, limit int) []string {
	if width < 1 || limit <= 0 {
		return nil
	}
	s = visible(s)
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		candidate := word
		if cur != "" {
			candidate = cur + " " + word
		}
		if ansi.StringWidth(candidate) > width && cur != "" {
			lines = append(lines, cur)
			cur = word
		} else {
			cur = candidate
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) > limit {
		lines = lines[:max(0, limit)]
		lines[len(lines)-1] = ansi.Truncate(lines[len(lines)-1]+"…", width, "…")
	}
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], width, "…")
	}
	return lines
}

func runningLines(d board.OverviewData, width, limit int, recap bool) []line {
	var out []line
	for _, a := range d.Running {
		out = append(out, line{seg(a.Name, "title"), seg("  "+a.Project, "project")})
		tone := map[string]string{"doing": "work", "wait": "wait", "ok": "ok"}[a.Tone]
		if tone == "" {
			tone = "muted"
		}
		out = append(out, line{seg("  "+a.Label, tone), seg(" · "+a.Age, "faint")})
		if recap && a.Recap != "" {
			for _, r := range wrap(a.Recap, width-8, 2) {
				out = append(out, line{seg("  "+r, "muted")})
			}
		}
		if len(out) >= limit {
			break
		}
	}
	if len(out) > max(0, limit) {
		out = out[:max(0, limit)]
	}
	return out
}

// healthLines fills at most limit lines; when the hosts or projects do not fit, the last says how many are left out.
func healthLines(d board.OverviewData, limit int) []line {
	shown := d.Health
	if len(shown) > limit {
		shown = shown[:max(0, limit-1)]
	}
	width := 8
	for _, h := range shown {
		width = max(width, ansi.StringWidth(h.Name))
	}
	var out []line
	for _, h := range shown {
		out = append(out, line{seg(h.Name+strings.Repeat(" ", width-ansi.StringWidth(h.Name)+2), "text"), seg(h.Status, h.Tone)})
	}
	if left := len(d.Health) - len(shown); left > 0 && limit > 0 {
		out = append(out, line{seg(fmt.Sprintf("and %d more", left), "faint")})
	}
	return out
}

func progressLines(d board.OverviewData) []line {
	var out []line
	for _, p := range d.Phases {
		out = append(out, line{seg(p.Title, "text")})
		filled := 0
		if p.Total > 0 {
			filled = int(math.Round(float64(16*p.Done) / float64(p.Total)))
		}
		out = append(out, line{seg("  ", "text"), seg(strings.Repeat("━", filled), "fill"), seg(strings.Repeat("━", 16-filled), "empty"), seg(fmt.Sprintf(" %d/%d", p.Done, p.Total), "faint")})
		one := line{seg("  next "+p.Next, "muted")}
		if p.WaitsOnYou {
			one = line{seg("  next "+p.Next, "wait")}
		}
		out = append(out, one)
		if p.WaitsOnYou {
			out = append(out, line{seg("  waits on you", "wait")})
		}
	}
	return out
}

// RenderOverview draws one Overview frame; note is the status bar's word for the source, such as live or local.
func RenderOverview(data board.OverviewData, width, height int, note string) string {
	return renderOverview(data, width, height, note)
}

func renderOverview(d board.OverviewData, width, height int, note string) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	var rows []string
	if width >= 140 {
		rows = tabs(0, width)
		tileWidth := (width - 4) / 5
		var tiles [][]string
		for i, t := range d.Tiles {
			w := tileWidth
			if i == 4 {
				w = width - (tileWidth+1)*4
			}
			tiles = append(tiles, box(t.Name, []line{{seg(t.Big, "title")}, {seg(t.Sub, "muted")}}, w, 4))
		}
		for _, row := range join(tiles...) {
			rows = append(rows, row)
		}
		mainH := max(0, height-len(rows)-2)
		left := int(math.Round(float64(width) * 0.3875))
		mid := int(math.Round(float64(width) * 0.3375))
		right := width - left - mid - 2
		leftBox := box("Waiting on you", waitingLines(d, left, mainH-2, true), left, mainH)
		midBox := box("Running now", runningLines(d, mid, mainH-2, true), mid, mainH)
		healthH := min(8, mainH/2)
		rightBox := append(box("Health", healthLines(d, healthH-2), right, healthH), box("In progress", progressLines(d), right, mainH-healthH)...)
		rows = append(rows, join(leftBox, midBox, rightBox)...)
		rows = append(rows, fit(nil, width, ""))
	} else {
		rows = tabs(0, width)
		parts := line{}
		for i, t := range d.Tiles {
			if i > 0 {
				parts = append(parts, seg("  ·  ", "muted"))
			}
			parts = append(parts, seg(t.Name+" "+t.Big, "muted"))
		}
		rows = append(rows, fit(parts, width, ""))
		mainH := max(0, height-len(rows)-1)
		waitH := mainH / 2
		rows = append(rows, box("Waiting on you", waitingLines(d, width, waitH-2, false), width, waitH)...)
		rows = append(rows, box("Running now", runningLines(d, width, mainH-waitH-2, false), width, mainH-waitH)...)
	}
	rows = append(rows, status(width, note, width < 140))
	if len(rows) > height {
		rows = rows[: height-1 : height-1]
		rows = append(rows, status(width, note, width < 140))
	}
	for len(rows) < height {
		rows = append(rows[:len(rows)-1], fit(nil, width, ""), rows[len(rows)-1])
	}
	return strings.Join(rows, "\n")
}
