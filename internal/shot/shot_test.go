package shot

import (
	"encoding/xml"
	"strings"
	"testing"
)

var style = Style{Background: "#1a1724", Foreground: "#e6e3ee"}

func TestSVGPlacesEachRunOnTheGrid(t *testing.T) {
	frame := "\x1b[38;2;255;0;0mab\x1b[m cd\n\x1b[38;2;1;2;3;48;2;10;20;30mx<&>\x1b[0m  \x1b[1;38;2;0;0;0mok\x1b[22m"
	got := SVG(frame, style)
	for _, want := range []string{
		// 8 cells by 2 lines, 9 by 18 pixels each, inside a 12 pixel margin
		`width="96" height="60" viewBox="0 0 96 60"`,
		`<rect width="96" height="60" fill="#1a1724"/>`,
		`<text x="12" y="26" textLength="18" lengthAdjust="spacingAndGlyphs" fill="#ff0000">ab</text>`,
		`<text x="39" y="26" textLength="18" lengthAdjust="spacingAndGlyphs" fill="#e6e3ee">cd</text>`,
		`<rect x="12" y="30" width="36" height="18" fill="#0a141e"/>`,
		`<text x="12" y="44" textLength="36" lengthAdjust="spacingAndGlyphs" fill="#010203">x&lt;&amp;&gt;</text>`,
		`<text x="66" y="44" textLength="18" lengthAdjust="spacingAndGlyphs" fill="#000000" font-weight="bold">ok</text>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b") {
		t.Error("an escape code was drawn")
	}
	if err := xml.Unmarshal([]byte(got), new(struct{})); err != nil {
		t.Fatalf("not XML: %v", err)
	}
}

func TestSVGIgnoresCodesItDoesNotDraw(t *testing.T) {
	got := SVG("\x1b[2J\x1b[38;5;12ma\x1b[4mb\x1b[39mc", style)
	if !strings.Contains(got, `textLength="27" lengthAdjust="spacingAndGlyphs" fill="#e6e3ee">abc</text>`) {
		t.Errorf("got\n%s", got)
	}
}

func TestSVGKeepsBoxDrawingOneCellWide(t *testing.T) {
	got := SVG("╭──╮ ·…", style)
	if !strings.Contains(got, `<text x="12" y="26" textLength="36" lengthAdjust="spacingAndGlyphs" fill="#e6e3ee">╭──╮</text>`) ||
		!strings.Contains(got, `<text x="57" y="26" textLength="18"`) || !strings.Contains(got, `width="87"`) {
		t.Errorf("got\n%s", got)
	}
}

func TestSVGIsTheSameEachTime(t *testing.T) {
	frame := "\x1b[38;2;9;9;9;48;2;1;1;1m a b \x1b[m\nend"
	if SVG(frame, style) != SVG(frame, style) {
		t.Error("two renders differ")
	}
}
