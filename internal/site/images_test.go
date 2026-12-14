package site

import (
	"bytes"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// bin/images draws these two from the site's card and the board's pictures; the test holds their shape.

func TestTheSocialCardIsTheSizeThePagesClaim(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "social-preview.png"))
	if err != nil {
		t.Fatalf("no social card: run bin/images (%v)", err)
	}
	card, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("docs/social-preview.png is not a PNG: %v", err)
	}
	if card.Width != 1280 || card.Height != 640 {
		t.Errorf("the card is %dx%d; the pages' og:image tags say 1280x640", card.Width, card.Height)
	}
	if len(raw) > 1<<20 {
		t.Errorf("the card is %d bytes; keep it under 1 MiB for link previews", len(raw))
	}
}

func TestTheDemoGIFHoldsTheTour(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "demo.gif"))
	if err != nil {
		t.Fatalf("no demo GIF: run bin/images (%v)", err)
	}
	if len(raw) > 2<<20 {
		t.Errorf("the GIF is %d bytes; keep it under 2 MiB", len(raw))
	}
	g, err := gif.DecodeAll(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("docs/demo.gif is not a GIF: %v", err)
	}
	// The same six views as the tour, three seconds each, over and over.
	if len(g.Image) != 6 {
		t.Errorf("%d frames, want the tour's 6", len(g.Image))
	}
	for i, d := range g.Delay {
		if d != 300 {
			t.Errorf("frame %d lasts %d hundredths of a second, want 300", i, d)
		}
	}
	if g.LoopCount != 0 {
		t.Errorf("loop count %d, want 0 (for ever)", g.LoopCount)
	}
	if g.Config.Width != 1280 {
		t.Errorf("the GIF is %d wide, want 1280", g.Config.Width)
	}
}
