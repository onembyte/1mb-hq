package site

import (
	"path"
	"strings"
	"testing"
)

// Every page names the site's icon, the word "hq" drawn as text, so a browser tab or a search result shows it
// instead of a blank page.
func TestEveryPageLinksTheIcon(t *testing.T) {
	files := build(t)
	icon, ok := files["favicon.svg"]
	if !ok {
		t.Fatal("the build has no favicon.svg")
	}
	svg := string(icon)
	if !strings.Contains(svg, "<svg") || !strings.Contains(svg, ">hq</text>") {
		t.Errorf("favicon.svg should draw the word hq as text:\n%s", svg)
	}
	for _, banned := range []string{"<image", "href=", "<script", "@import"} {
		if strings.Contains(svg, banned) {
			t.Errorf("favicon.svg holds %q: it must stand alone", banned)
		}
	}
	for name, p := range pages(t) {
		href := p.link("icon")
		if href == "" {
			t.Errorf("%s: no link rel=icon", name)
			continue
		}
		target := href
		if strings.HasPrefix(href, "/1mb-hq/") {
			target = strings.TrimPrefix(href, "/1mb-hq/")
		} else {
			target = path.Clean(path.Join(path.Dir(name), href))
		}
		if target != "favicon.svg" {
			t.Errorf("%s: the icon link %q leads to %q, not favicon.svg", name, href, target)
		}
		if p.match("link", "rel", "icon", "type") != "image/svg+xml" {
			t.Errorf("%s: the icon link should say type image/svg+xml", name)
		}
	}
}
