package shot

import (
	"math"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// shown plays the tour's own CSS: which frames are visible t seconds in. A frame shows while its phase, the time
// since its animation began modulo the cycle, is under the share its keyframes give it.
func shown(t *testing.T, svg string, at float64) []int {
	t.Helper()
	num := func(s string) float64 {
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	share := regexp.MustCompile(`0%\{visibility:visible\}([\d.]+)%\{visibility:hidden\}`).FindStringSubmatch(svg)
	cycle := regexp.MustCompile(`animation:tour ([\d.]+)s`).FindStringSubmatch(svg)
	if share == nil || cycle == nil {
		t.Fatalf("no keyframes or cycle in\n%s", svg)
	}
	limit, total := num(share[1])/100, num(cycle[1])
	var on []int
	for _, d := range regexp.MustCompile(`\.f(\d+)\{animation-delay:(-?[\d.]+)s\}`).FindAllStringSubmatch(svg, -1) {
		phase := math.Mod(at-num(d[2]), total)
		if phase < 0 {
			phase += total
		}
		if phase/total < limit {
			n, _ := strconv.Atoi(d[1])
			on = append(on, n)
		}
	}
	return on
}

// One frame at a time: at the very start, which a still rendering of the picture shows, a millisecond either side
// of every change, and in the middle of every turn.
func TestTourShowsOneFrameAtATime(t *testing.T) {
	for _, n := range []int{2, 3, 6, 7} {
		frames := make([]string, n)
		for i := range frames {
			frames[i] = "x"
		}
		hold := 3 * time.Second
		svg := Tour(frames, style, hold)
		h := hold.Seconds()
		if got := shown(t, svg, 0); len(got) != 1 || got[0] != 0 {
			t.Errorf("%d frames: at the start %v show, want only frame 0", n, got)
		}
		for k := 0; k < 2*n; k++ {
			mid := float64(k)*h + h/2
			if got := shown(t, svg, mid); len(got) != 1 || got[0] != k%n {
				t.Errorf("%d frames: at %.3fs %v show, want only frame %d", n, mid, got, k%n)
			}
			for _, edge := range []float64{float64(k+1)*h - 0.1 - 0.001, float64(k+1)*h - 0.001, float64(k+1)*h + 0.001} {
				if got := shown(t, svg, edge); len(got) != 1 {
					t.Errorf("%d frames: at %.3fs %v show, want one", n, edge, got)
				}
			}
		}
	}
}
