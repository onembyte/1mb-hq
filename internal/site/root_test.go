package site

import (
	"net/url"
	"strings"
	"testing"
)

// The site is served from the root of its own host, on Cloudflare, as D-014 of DECISIONS.md decides: the 404 page's
// links from "/" and the two files below rely on that.
func TestTheSiteHasAHostOfItsOwn(t *testing.T) {
	u, err := url.Parse(Base)
	if err != nil || u.Scheme != "https" || u.Path != "/" || u.RawQuery != "" {
		t.Fatalf("Base %q should be https://host/", Base)
	}
	if u.Host != "1mb-hq.francomichetti.com" {
		t.Errorf("Base is on %s, want 1mb-hq.francomichetti.com", u.Host)
	}
	for name, p := range pages(t) {
		if name != "404.html" {
			continue
		}
		for _, e := range p.elems {
			if href := e.attrs["href"]; e.name == "a" && strings.HasPrefix(href, "/1mb-hq/") {
				t.Errorf("404.html still links %q, the GitHub Pages path", href)
			}
		}
	}
}

func TestRobotsNamesTheSitemap(t *testing.T) {
	got := string(build(t)["robots.txt"])
	want := "User-agent: *\nAllow: /\n\nSitemap: " + Base + "sitemap.xml\n"
	if got != want {
		t.Errorf("robots.txt =\n%s\nwant\n%s", got, want)
	}
}

// _headers is Cloudflare's: a strict policy for every page, and the board's pictures, which carry their own
// <style>, allowed that and nothing else.
func TestHeadersLockThePagesDown(t *testing.T) {
	h := string(build(t)["_headers"])
	blocks := map[string]string{}
	var current string
	for _, line := range strings.Split(h, "\n") {
		switch {
		case strings.HasPrefix(line, "/"):
			current = strings.TrimSpace(line)
		case strings.TrimSpace(line) != "" && current != "":
			blocks[current] += strings.TrimSpace(line) + "\n"
		}
	}
	all := blocks["/*"]
	for _, want := range []string{
		"Content-Security-Policy: default-src 'none'; img-src 'self'; style-src 'self'; base-uri 'none'; " +
			"form-action 'none'; frame-ancestors 'none'; upgrade-insecure-requests",
		"X-Content-Type-Options: nosniff",
		"Referrer-Policy: no-referrer",
		"Strict-Transport-Security: max-age=31536000",
	} {
		if !strings.Contains(all, want+"\n") {
			t.Errorf("/* lacks %q in:\n%s", want, all)
		}
	}
	if strings.Contains(h, "unsafe-eval") || strings.Contains(all, "unsafe-inline") {
		t.Errorf("_headers loosens the page policy:\n%s", h)
	}
	screens := blocks["/screens/*"]
	if !strings.Contains(screens, "! Content-Security-Policy\n") ||
		!strings.Contains(screens, "Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'\n") {
		t.Errorf("/screens/* should swap the policy for one that allows the pictures' own style:\n%s", screens)
	}
}
