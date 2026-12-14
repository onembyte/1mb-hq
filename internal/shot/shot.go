// Package shot draws a terminal frame as an SVG image, for the README's screenshots. It reads the board's own
// frames: 24-bit colour codes (38;2 and 48;2), bold and resets; any other escape code is skipped. Each character is
// one cell of a fixed grid, and each word is stretched to its cells, so the boxes line up in any monospace font.
// Tour draws an animated SVG of several frames for the README and the website; where motion is reduced or the
// viewer does not animate, the first frame stays.
package shot

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Style is the frame's default colours: cells the frame leaves uncoloured.
type Style struct {
	Background, Foreground string
}

const (
	cellW, cellH = 9, 18
	margin       = 12
	baseline     = 14 // from the top of a cell
	font         = "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
)

type cell struct {
	r      rune
	fg, bg string
	bold   bool
}

type pen struct {
	fg, bg string
	bold   bool
}

// parse turns one line of the frame into cells.
func parse(line string, p *pen) []cell {
	var cells []cell
	for i := 0; i < len(line); {
		if line[i] == 0x1b && i+1 < len(line) && line[i+1] == '[' {
			j := i + 2
			for j < len(line) && (line[j] < 0x40 || line[j] > 0x7e) {
				j++
			}
			if j < len(line) && line[j] == 'm' {
				p.apply(line[i+2 : j])
			}
			i = j + 1
			continue
		}
		r, size := utf8.DecodeRuneInString(line[i:])
		cells = append(cells, cell{r, p.fg, p.bg, p.bold})
		i += size
	}
	return cells
}

func (p *pen) apply(params string) {
	codes := strings.Split(params, ";")
	for i := 0; i < len(codes); i++ {
		switch codes[i] {
		case "", "0":
			*p = pen{}
		case "1":
			p.bold = true
		case "22":
			p.bold = false
		case "39":
			p.fg = ""
		case "49":
			p.bg = ""
		case "38", "48":
			if i+1 < len(codes) && codes[i+1] == "5" {
				i += 2
			} else if i+4 < len(codes) && codes[i+1] == "2" {
				colour := hex(codes[i+2 : i+5])
				if codes[i] == "38" {
					p.fg = colour
				} else {
					p.bg = colour
				}
				i += 4
			}
		}
	}
}

func hex(rgb []string) string {
	out := "#"
	for _, c := range rgb {
		n, _ := strconv.Atoi(c)
		out += fmt.Sprintf("%02x", max(0, min(255, n)))
	}
	return out
}

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;").Replace(s)
}

// SVG draws the frame; lines are separated by newlines.
func SVG(frame string, style Style) string {
	width, height, body := draw(frame, style)
	return startSVG(width, height, style) + body + "</svg>\n"
}

// Tour draws each frame in turn, holding it for hold before showing the next.
func Tour(frames []string, style Style, hold time.Duration) string {
	if len(frames) == 0 {
		return ""
	}
	width, height := 0, 0
	bodies := make([]string, len(frames))
	for i, frame := range frames {
		w, h, body := draw(frame, style)
		width, height = max(width, w), max(height, h)
		bodies[i] = body
	}
	seconds := func(d time.Duration) string {
		return strconv.FormatFloat(d.Seconds(), 'f', -1, 64) + "s"
	}
	share := strings.TrimRight(strings.TrimRight(strconv.FormatFloat(100/float64(len(frames)), 'f', 3, 64), "0"), ".")
	var b strings.Builder
	b.WriteString(startSVG(width, height, style))
	b.WriteString("<style>\n.f{visibility:hidden}\n.f0{visibility:visible}\n")
	fmt.Fprintf(&b, "@keyframes tour{0%%{visibility:visible}%s%%{visibility:hidden}100%%{visibility:hidden}}\n", share)
	fmt.Fprintf(&b, "@media (prefers-reduced-motion:no-preference){.f{animation:tour %s step-end infinite}",
		seconds(time.Duration(len(frames))*hold))
	// Each frame starts a hundredth of its hold early, so the first instant, which a still rendering shows, falls inside
	// the first frame's turn and not on the edge where the last one, its share rounded up, still shows too.
	lead := hold / 100
	for i := range frames {
		fmt.Fprintf(&b, ".f%d{animation-delay:%s}", i, seconds(time.Duration(i-len(frames))*hold-lead))
	}
	b.WriteString("}\n</style>\n")
	for i, body := range bodies {
		fmt.Fprintf(&b, "<g class=\"f f%d\">\n%s</g>\n", i, body)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// startSVG opens the image and draws its full-size background.
func startSVG(width, height int, style Style) string {
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\" "+
		"font-family=\"%s\" font-size=\"15\" xml:space=\"preserve\">\n<rect width=\"%d\" height=\"%d\" fill=\"%s\"/>\n",
		width, height, width, height, font, width, height, style.Background)
}

// draw returns the frame's pixel size and drawing, with background colours before text.
func draw(frame string, style Style) (width, height int, body string) {
	var lines [][]cell
	var p pen
	cols := 0
	for _, line := range strings.Split(strings.TrimRight(frame, "\n"), "\n") {
		cells := parse(line, &p)
		cols = max(cols, len(cells))
		lines = append(lines, cells)
	}
	width, height = 2*margin+cols*cellW, 2*margin+len(lines)*cellH
	var rects, texts strings.Builder
	for row, cells := range lines {
		top := margin + row*cellH
		for i := 0; i < len(cells); {
			j := i + 1
			for j < len(cells) && cells[j].bg == cells[i].bg {
				j++
			}
			if cells[i].bg != "" {
				fmt.Fprintf(&rects, "<rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" fill=\"%s\"/>\n",
					margin+i*cellW, top, (j-i)*cellW, cellH, cells[i].bg)
			}
			i = j
		}
		for i := 0; i < len(cells); {
			if cells[i].r == ' ' {
				i++
				continue
			}
			j := i + 1
			for j < len(cells) && cells[j].r != ' ' && cells[j].fg == cells[i].fg && cells[j].bold == cells[i].bold {
				j++
			}
			word := make([]rune, 0, j-i)
			for _, c := range cells[i:j] {
				word = append(word, c.r)
			}
			fg := cells[i].fg
			if fg == "" {
				fg = style.Foreground
			}
			bold := ""
			if cells[i].bold {
				bold = ` font-weight="bold"`
			}
			fmt.Fprintf(&texts, "<text x=\"%d\" y=\"%d\" textLength=\"%d\" lengthAdjust=\"spacingAndGlyphs\" fill=\"%s\"%s>%s</text>\n",
				margin+i*cellW, top+baseline, (j-i)*cellW, fg, bold, escape(string(word)))
			i = j
		}
	}
	return width, height, rects.String() + texts.String()
}
