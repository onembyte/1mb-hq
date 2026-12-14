package shot

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"
)

// body is what SVG draws for a frame inside its background: the lines between the background rectangle and the end.
func body(t *testing.T, frame string) string {
	t.Helper()
	lines := strings.SplitAfter(SVG(frame, style), "\n")
	if len(lines) < 3 || !strings.HasPrefix(lines[1], "<rect width=") || lines[len(lines)-1] != "" ||
		lines[len(lines)-2] != "</svg>\n" {
		t.Fatalf("SVG's layout changed:\n%s", SVG(frame, style))
	}
	return strings.Join(lines[2:len(lines)-2], "")
}

func TestTourShowsEachFrameInTurn(t *testing.T) {
	frames := []string{"one", "\x1b[38;2;255;0;0mtwo\x1b[m\nlines", "three"}
	got := Tour(frames, style, 3*time.Second)
	if err := xml.Unmarshal([]byte(got), new(struct{})); err != nil {
		t.Fatalf("not XML: %v\n%s", err, got)
	}
	// The picture is as wide as the widest frame and as tall as the tallest: 5 cells by 2 lines.
	header := `<svg xmlns="http://www.w3.org/2000/svg" width="69" height="60" viewBox="0 0 69 60" ` +
		`font-family="` + font + `" font-size="15" xml:space="preserve">` + "\n"
	if !strings.HasPrefix(got, header) {
		t.Errorf("the header is not\n%s", header)
	}
	if strings.Count(got, `<rect width="69" height="60" fill="#1a1724"/>`) != 1 {
		t.Error("not one background for the whole picture")
	}
	// Each frame is drawn as SVG draws it, in its own group, in order.
	at := 0
	for i, frame := range frames {
		group := `<g class="f f` + string(rune('0'+i)) + `">` + "\n" + body(t, frame) + "</g>\n"
		next := strings.Index(got, group)
		if next < at {
			t.Errorf("frame %d is not drawn after frame %d as\n%s", i, i-1, group)
			continue
		}
		at = next
	}
	// Every frame shows for 3 of 9 seconds; the first one stays where motion is reduced or nothing animates.
	style := "<style>\n" +
		".f{visibility:hidden}\n" +
		".f0{visibility:visible}\n" +
		"@keyframes tour{0%{visibility:visible}33.333%{visibility:hidden}100%{visibility:hidden}}\n" +
		"@media (prefers-reduced-motion:no-preference){.f{animation:tour 9s step-end infinite}" +
		".f0{animation-delay:-9.03s}.f1{animation-delay:-6.03s}.f2{animation-delay:-3.03s}}\n" +
		"</style>\n"
	if !strings.Contains(got, style) {
		t.Errorf("the style is not\n%s\nin\n%s", style, got)
	}
	if strings.Index(got, style) > strings.Index(got, `<g class="f f0">`) {
		t.Error("the style comes after the frames")
	}
	if !strings.HasSuffix(got, "</svg>\n") {
		t.Error("the picture does not end with </svg>")
	}
}

func TestTourShareOfEachFrame(t *testing.T) {
	for _, c := range []struct {
		frames  int
		hold    time.Duration
		share   string
		total   string
		lastDue string
	}{
		{2, 4 * time.Second, "50%", "8s", ".f1{animation-delay:-4.04s}"},
		{4, 2500 * time.Millisecond, "25%", "10s", ".f3{animation-delay:-2.525s}"},
		{7, 3 * time.Second, "14.286%", "21s", ".f6{animation-delay:-3.03s}"},
	} {
		frames := make([]string, c.frames)
		for i := range frames {
			frames[i] = "x"
		}
		got := Tour(frames, style, c.hold)
		for _, want := range []string{"}" + c.share + "{visibility:hidden}", "animation:tour " + c.total + " step-end infinite", c.lastDue} {
			if !strings.Contains(got, want) {
				t.Errorf("%d frames of %s: missing %q", c.frames, c.hold, want)
			}
		}
	}
}

func TestTourOfNothingIsEmpty(t *testing.T) {
	if got := Tour(nil, style, time.Second); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestTourIsTheSameEachTime(t *testing.T) {
	frames := []string{"a", "b"}
	if Tour(frames, style, time.Second) != Tour(frames, style, time.Second) {
		t.Error("two renders differ")
	}
}
