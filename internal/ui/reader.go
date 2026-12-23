package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

type OpenConversation func(folder, id string) (board.SearchConversation, bool)

func (m Model) WithConversation(open OpenConversation) Model {
	m.openConversation = open
	return m
}

type readerLine struct {
	text, at string
	message  int
	header   bool
}

type readerState struct {
	conversation         board.SearchConversation
	lines                []readerLine
	headers              []int
	words                []string
	offset, width, wraps int
}

func (m *Model) openReader() {
	if m.openConversation == nil || m.searchSelected < 0 || m.searchSelected >= len(m.searchResult.Hits) {
		return
	}
	hit := m.searchResult.Hits[m.searchSelected]
	c, ok := m.openConversation(hit.Folder, hit.ID)
	if !ok {
		m.searchNotice = "That session is no longer on this computer."
		return
	}
	m.reader = readerState{conversation: c, words: strings.Fields(m.searchInput.Value())}
	m.reader.wrap(m.readerWidth())
	if hit.Message >= 0 && hit.Message < len(m.reader.headers) {
		m.reader.offset = m.reader.headers[hit.Message]
	}
	m.clampReader()
	m.searchSeq++
	m.screen = readerScreen
}

func (m Model) readerWidth() int {
	if m.width <= 0 {
		return 80
	}
	return m.width
}

func (m Model) readerPage() int {
	height := m.height
	if height <= 0 {
		height = 24
	}
	return max(1, height-2)
}

func (m *Model) clampReader() {
	m.reader.offset = max(0, min(m.reader.offset, len(m.reader.lines)-m.readerPage()))
}

func (m *Model) resizeReader() {
	width := m.readerWidth()
	if m.reader.width != width {
		// Keep the same message at the top when wrapping changes its line numbers.
		message, within := 0, 0
		if m.reader.offset < len(m.reader.lines) {
			message = m.reader.lines[m.reader.offset].message
			within = m.reader.offset - m.reader.headers[message]
		}
		m.reader.wrap(width)
		if message < len(m.reader.headers) {
			start := m.reader.headers[message]
			end := len(m.reader.lines)
			if message+1 < len(m.reader.headers) {
				end = m.reader.headers[message+1]
			}
			m.reader.offset = min(start+within, end-1)
		}
	}
	m.clampReader()
}

func (r *readerState) wrap(width int) {
	r.width = width
	r.wraps++
	r.lines = nil
	r.headers = make([]int, len(r.conversation.Messages))
	for i, message := range r.conversation.Messages {
		r.headers[i] = len(r.lines)
		label := "You"
		if message.Role == "reply" {
			label = "Claude"
		}
		r.lines = append(r.lines, readerLine{text: label, at: sessionLocal(message.At), message: i, header: true})
		for _, raw := range strings.Split(strings.ReplaceAll(message.Text, "\r\n", "\n"), "\n") {
			clean := visible(strings.ReplaceAll(raw, "\t", "    "))
			for _, text := range wrapReaderLine(clean, width) {
				r.lines = append(r.lines, readerLine{text: text, message: i})
			}
		}
		r.lines = append(r.lines, readerLine{message: i})
	}
}

// wrapReaderLine preserves a source line's spaces, breaking at spaces when possible and cutting longer words.
// Input has already passed through visible, so terminal escape codes cannot affect its measured width.
func wrapReaderLine(text string, width int) []string {
	if ansi.StringWidth(text) <= width {
		return []string{text}
	}
	var lines []string
	var current strings.Builder
	used, hasWord := 0, false
	flush := func() {
		lines = append(lines, current.String())
		current.Reset()
		used, hasWord = 0, false
	}
	write := func(s string) {
		for s != "" {
			cluster, cells := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
			if used > 0 && used+cells > width {
				flush()
			}
			current.WriteString(cluster)
			used += cells
			s = s[len(cluster):]
		}
	}
	for at := 0; at < len(text); {
		start := at
		for at < len(text) && text[at] == ' ' {
			at++
		}
		spaces := text[start:at]
		start = at
		for at < len(text) && text[at] != ' ' {
			at++
		}
		word := text[start:at]
		cells := ansi.StringWidth(word)
		if hasWord && used+len(spaces)+cells > width {
			flush()
			spaces = ""
		}
		write(spaces)
		if used > 0 && cells <= width && used+cells > width {
			flush()
		}
		write(word)
		hasWord = word != ""
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

func (m *Model) readerKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c":
		m.reader = readerState{}
		return tea.Quit
	case "esc":
		m.reader = readerState{}
		m.screen = searchScreen
		if m.searchResult.Reading {
			return m.searchTick(500*time.Millisecond, true)
		}
		return nil
	case "o":
		c := m.reader.conversation
		return m.resumeSession(c.ID, c.CWD)
	case "up":
		m.reader.offset--
	case "down":
		m.reader.offset++
	case "pgdown", "space", " ":
		m.reader.offset += m.readerPage()
	case "pgup":
		m.reader.offset -= m.readerPage()
	case "home":
		m.reader.offset = 0
	case "end":
		m.reader.offset = len(m.reader.lines)
	}
	m.clampReader()
	return nil
}

func readerHeading(left, right, tone string, width int) string {
	left = visible(left)
	rightRoom := max(0, width-min(ansi.StringWidth(left), width/2)-2)
	right = ansi.Truncate(visible(right), rightRoom, "…")
	room := max(0, width-ansi.StringWidth(right)-2)
	left = ansi.Truncate(left, room, "…")
	padding := strings.Repeat(" ", max(0, width-ansi.StringWidth(left)-ansi.StringWidth(right)))
	return fit(line{seg(left, tone), seg(padding, "text"), seg(right, "faint")}, width, "")
}

// readerMatches folds only ASCII letters, exactly as Search does, and unions overlapping occurrences.
func readerMatches(text string, words []string) line {
	marked := make([]bool, len(text))
	lower := func(b byte) byte {
		if b >= 'A' && b <= 'Z' {
			return b + ('a' - 'A')
		}
		return b
	}
	for _, word := range words {
		if word == "" {
			continue
		}
		for at := 0; at+len(word) <= len(text); at++ {
			j := 0
			for j < len(word) && lower(text[at+j]) == lower(word[j]) {
				j++
			}
			if j == len(word) {
				for i := at; i < at+j; i++ {
					marked[i] = true
				}
			}
		}
	}
	var parts line
	for start := 0; start < len(text); {
		end := start + 1
		for end < len(text) && marked[end] == marked[start] {
			end++
		}
		tone := "text"
		if marked[start] {
			tone = "match"
		}
		parts = append(parts, seg(text[start:end], tone))
		start = end
	}
	return parts
}

func (m Model) renderReader(width, height int) string {
	r := m.reader
	c := r.conversation
	meta := visible(c.Project)
	for _, at := range []string{c.First, c.Last} {
		if date := sessionLocal(at); date != "" {
			meta += "  " + date
		}
	}
	rows := make([]string, 0, height)
	if height > 1 {
		rows = append(rows, readerHeading(c.Title, meta, "project", width))
	}
	page := max(0, height-2)
	for i := r.offset; i < min(len(r.lines), r.offset+page); i++ {
		one := r.lines[i]
		if one.header {
			rows = append(rows, readerHeading(one.text, one.at, "muted", width))
		} else {
			rows = append(rows, fit(readerMatches(one.text, r.words), width, ""))
		}
	}
	for len(rows) < height-1 {
		rows = append(rows, fit(nil, width, ""))
	}
	message := 0
	if r.offset < len(r.lines) {
		message = r.lines[r.offset].message + 1
	}
	note := fmt.Sprintf(" message %d of %d ", message, len(c.Messages))
	if notice := m.resumeNotice(); notice != "" {
		note = " " + visible(notice) + " "
	}
	parts := line{{" HQ ", "tab_fg", "bar_key"}, seg(note, "muted")}
	keys := [][2]string{{"up/down", "line"}, {"pgdn/pgup", "page"}}
	if m.resume != nil {
		keys = append(keys, [2]string{"o", "resume"})
	}
	rows = append(rows, keyStatus(parts, append(keys, [2]string{"esc", "back"}), width))
	return strings.Join(rows, "\n")
}
