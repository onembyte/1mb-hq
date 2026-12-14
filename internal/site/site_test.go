package site

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flag"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The website: site/ is the source, docs/ what GitHub Pages serves. Rebuild docs/ with:
// go test ./internal/site -update
var update = flag.Bool("update", false, "rewrite the website in docs/ from site/")

const (
	source = "../../site"
	served = "../../docs"
)

func build(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := Build(os.DirFS(source))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// pages are the built HTML pages by their path under docs/.
func pages(t *testing.T) map[string]*page {
	t.Helper()
	out := map[string]*page{}
	for name, data := range build(t) {
		if strings.HasSuffix(name, ".html") {
			p, err := parse(data)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			out[name] = p
		}
	}
	if len(out) < 8 {
		t.Fatalf("only %d pages built", len(out))
	}
	return out
}

// address is where a page is served: index.html files by their folder.
func address(name string) string {
	return Base + strings.TrimSuffix(name, "index.html")
}

func TestDocsHoldTheBuiltSite(t *testing.T) {
	files := build(t)
	for name, want := range files {
		target := filepath.Join(served, filepath.FromSlash(name))
		if *update {
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(target, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, want) {
			t.Errorf("docs/%s is out of date: run go test ./internal/site -update", name)
		}
	}
	// A page that left site/ leaves docs/ too.
	err := fs.WalkDir(os.DirFS(served), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(name, ".html") {
			return err
		}
		if _, ok := files[name]; !ok {
			t.Errorf("docs/%s is not built from site/: remove it", name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// GitHub Pages serves the files as they are, with no Jekyll in between.
func TestNoJekyll(t *testing.T) {
	if _, ok := build(t)[".nojekyll"]; !ok {
		t.Error("no .nojekyll")
	}
}

func TestEveryPageHasItsHead(t *testing.T) {
	titles, descriptions := map[string]string{}, map[string]string{}
	for name, p := range pages(t) {
		if p.attr("html", "lang") != "en" {
			t.Errorf("%s: no lang=en", name)
		}
		if p.first("meta", "charset") == nil || p.meta("viewport") == "" {
			t.Errorf("%s: no charset or viewport", name)
		}
		title, description := p.text("title"), p.meta("description")
		if title == "" || len(title) > 70 {
			t.Errorf("%s: the title %q is empty or over 70 characters", name, title)
		}
		if n := len(description); n < 70 || n > 170 {
			t.Errorf("%s: the description is %d characters, not 70 to 170: %q", name, n, description)
		}
		if other, ok := titles[title]; ok {
			t.Errorf("%s and %s share the title %q", name, other, title)
		}
		if other, ok := descriptions[description]; ok {
			t.Errorf("%s and %s share a description", name, other)
		}
		titles[title], descriptions[description] = name, name
		if name == "404.html" {
			if !strings.Contains(p.meta("robots"), "noindex") {
				t.Errorf("%s: not marked noindex", name)
			}
			continue
		}
		if p.meta("robots") != "" {
			t.Errorf("%s: robots %q on a page meant to be found", name, p.meta("robots"))
		}
		canonical := p.link("canonical")
		if canonical != address(name) {
			t.Errorf("%s: canonical %q, want %q", name, canonical, address(name))
		}
		for property, want := range map[string]string{
			"og:url": canonical, "og:title": title, "og:description": description, "og:type": "website",
			"og:site_name": "1mb-hq", "og:image": Base + "social-preview.png", "og:image:width": "1280",
			"og:image:height": "640",
		} {
			if got := p.property(property); got != want {
				t.Errorf("%s: %s is %q, want %q", name, property, got, want)
			}
		}
		if p.property("og:image:alt") == "" || p.meta("twitter:card") != "summary_large_image" {
			t.Errorf("%s: no og:image:alt or large twitter card", name)
		}
	}
}

func TestOneH1AndNoSkippedHeading(t *testing.T) {
	for name, p := range pages(t) {
		last, h1 := 0, 0
		for _, e := range p.elems {
			if len(e.name) != 2 || e.name[0] != 'h' || e.name[1] < '1' || e.name[1] > '6' {
				continue
			}
			level := int(e.name[1] - '0')
			if level == 1 {
				h1++
			}
			if level > last+1 {
				t.Errorf("%s: <%s> %q follows an h%d", name, e.name, e.text, last)
			}
			last = level
		}
		if h1 != 1 {
			t.Errorf("%s: %d h1 headings", name, h1)
		}
	}
}

// Links and files: inside the site every link is relative (or under /1mb-hq/ on the 404 page, which is served at any
// depth) and leads to a page or a file in docs/; pictures, styles and the icon come from the site itself; links
// out are HTTPS; there are no in-page anchors.
func TestLinksAndFilesResolve(t *testing.T) {
	built := build(t)
	exists := func(name string) bool {
		if _, ok := built[name]; ok {
			return true
		}
		_, err := os.Stat(filepath.Join(served, filepath.FromSlash(name)))
		return err == nil
	}
	for name, p := range pages(t) {
		for _, e := range p.elems {
			for _, key := range []string{"href", "src"} {
				ref, ok := e.attrs[key]
				if !ok || (e.name == "link" && e.attrs["rel"] == "canonical") {
					continue
				}
				switch {
				case strings.HasPrefix(ref, "https://"):
					if e.name != "a" {
						t.Errorf("%s: <%s %s=%q> loads from elsewhere", name, e.name, key, ref)
					}
					continue
				case strings.Contains(ref, "#"), strings.HasPrefix(ref, "//"), strings.Contains(ref, "://"),
					strings.HasPrefix(ref, "mailto:"), strings.HasPrefix(ref, "javascript:"):
					t.Errorf("%s: %s=%q", name, key, ref)
					continue
				}
				var target string
				if strings.HasPrefix(ref, "/") {
					if name != "404.html" || !strings.HasPrefix(ref, "/1mb-hq/") {
						t.Errorf("%s: %s=%q is root-relative", name, key, ref)
						continue
					}
					target = strings.TrimPrefix(ref, "/1mb-hq/")
				} else {
					target = path.Clean(path.Join(path.Dir(name), ref))
					if strings.HasPrefix(target, "..") {
						t.Errorf("%s: %s=%q leaves the site", name, key, ref)
						continue
					}
				}
				if strings.HasSuffix(ref, "/") || target == "." || target == "" {
					target = strings.TrimPrefix(path.Join(target, "index.html"), "./")
				}
				if !exists(target) {
					t.Errorf("%s: %s=%q leads nowhere (%s)", name, key, ref, target)
				}
			}
		}
	}
}

func TestImagesHaveTextAndSize(t *testing.T) {
	for name, p := range pages(t) {
		for _, e := range p.elems {
			if e.name != "img" {
				continue
			}
			if strings.TrimSpace(e.attrs["alt"]) == "" || e.attrs["width"] == "" || e.attrs["height"] == "" {
				t.Errorf("%s: <img src=%q> lacks alt, width or height", name, e.attrs["src"])
			}
		}
	}
}

// No script runs on the site: the home page's structured data is the one script element, and it is data.
func TestNoScript(t *testing.T) {
	for name, p := range pages(t) {
		for _, e := range p.elems {
			if e.name == "script" && !(name == "index.html" && e.attrs["type"] == "application/ld+json") {
				t.Errorf("%s: a <script> element", name)
			}
			if e.name == "iframe" || e.name == "object" || e.name == "embed" {
				t.Errorf("%s: an <%s>", name, e.name)
			}
			for key := range e.attrs {
				if strings.HasPrefix(key, "on") {
					t.Errorf("%s: an %s handler on <%s>", name, key, e.name)
				}
			}
		}
	}
}

// The structured data says what the board is and nothing more: no ratings, reviews, prices or counts.
func TestStructuredData(t *testing.T) {
	p := pages(t)["index.html"]
	var text string
	for _, e := range p.elems {
		if e.name == "script" {
			text = e.text
		}
	}
	var app map[string]any
	if err := json.Unmarshal([]byte(text), &app); err != nil {
		t.Fatalf("the structured data is not JSON: %v", err)
	}
	for key, want := range map[string]string{"@context": "https://schema.org", "@type": "SoftwareApplication",
		"name": "1mb-hq", "url": Base, "applicationCategory": "DeveloperApplication",
		"softwareVersion": strings.TrimPrefix(Release, "v"), "license": "https://opensource.org/licenses/MIT"} {
		if app[key] != want {
			t.Errorf("%s is %v, want %q", key, app[key], want)
		}
	}
	for _, key := range []string{"aggregateRating", "review", "offers", "interactionStatistic"} {
		if _, ok := app[key]; ok {
			t.Errorf("the structured data claims %s", key)
		}
	}
}

func TestSitemapListsEveryPage(t *testing.T) {
	built := build(t)
	var sitemap struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []struct {
			Loc     string `xml:"loc"`
			LastMod string `xml:"lastmod"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(built["sitemap.xml"], &sitemap); err != nil {
		t.Fatal(err)
	}
	if sitemap.NS != "http://www.sitemaps.org/schemas/sitemap/0.9" {
		t.Errorf("namespace %q", sitemap.NS)
	}
	var got, want []string
	for _, u := range sitemap.URLs {
		got = append(got, u.Loc)
		if u.LastMod != "" {
			t.Errorf("%s: a lastmod the site cannot vouch for", u.Loc)
		}
	}
	for name := range pages(t) {
		if name != "404.html" {
			want = append(want, address(name))
		}
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the sitemap lists\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The pages name the newest release, so install lines and the structured data stay true.
func TestReleaseIsTheNewestTag(t *testing.T) {
	out, err := exec.Command("git", "-C", "../..", "tag", "--list", "v*", "--sort=-v:refname").Output()
	if err != nil {
		t.Skip("no git:", err)
	}
	for _, tag := range strings.Fields(string(out)) {
		if regexp.MustCompile(`^v\d+\.\d+\.\d+$`).MatchString(tag) {
			if tag != Release {
				t.Errorf("Release is %s, the newest tag %s", Release, tag)
			}
			return
		}
	}
	t.Skip("no release tag in this clone")
}

// The colours of the site come from the board's own palette.
func TestStyleUsesTheBoardPalette(t *testing.T) {
	style := string(build(t)["style.css"])
	for _, colour := range []string{"#1a1724", "#e6e3ee", "#a39fb3", "#c9bfe6", "#b4a7d6", "#d9c09a"} {
		if !strings.Contains(style, colour) {
			t.Errorf("style.css lacks the board's %s", colour)
		}
	}
	if regexp.MustCompile(`(?i)@import|url\(\s*["']?https?:|font-face`).MatchString(style) {
		t.Error("style.css loads something from elsewhere")
	}
	if regexp.MustCompile(`(?i)margin(-inline)?\s*:\s*0\s+auto|margin(-inline)?\s*:\s*auto`).MatchString(style) {
		t.Error("style.css centres a block with auto margins")
	}
}

// page is a parsed HTML page: its elements in order, each with its attributes and, for a few, its text.
type page struct{ elems []*elem }

type elem struct {
	name  string
	attrs map[string]string
	text  string
}

// textOf are the elements whose text the tests read.
var textOf = map[string]bool{"title": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"script": true}

func parse(data []byte) (*page, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	p := &page{}
	var open []*elem
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return p, nil
		}
		if err != nil {
			return nil, err
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			e := &elem{name: strings.ToLower(tok.Name.Local), attrs: map[string]string{}}
			for _, a := range tok.Attr {
				key := strings.ToLower(a.Name.Local)
				if a.Name.Space != "" {
					key = strings.ToLower(a.Name.Space) + ":" + key
				}
				e.attrs[key] = a.Value
			}
			p.elems = append(p.elems, e)
			if textOf[e.name] {
				open = append(open, e)
			}
		case xml.EndElement:
			if n := len(open); n > 0 && open[n-1].name == strings.ToLower(tok.Name.Local) {
				open[n-1].text = strings.Join(strings.Fields(open[n-1].text), " ")
				open = open[:n-1]
			}
		case xml.CharData:
			for _, e := range open {
				e.text += string(tok)
			}
		}
	}
}

func (p *page) first(name, key string) *elem {
	for _, e := range p.elems {
		if _, ok := e.attrs[key]; e.name == name && ok {
			return e
		}
	}
	return nil
}

func (p *page) attr(name, key string) string {
	if e := p.first(name, key); e != nil {
		return e.attrs[key]
	}
	return ""
}

func (p *page) text(name string) string {
	for _, e := range p.elems {
		if e.name == name {
			return e.text
		}
	}
	return ""
}

func (p *page) match(name, key, value, want string) string {
	for _, e := range p.elems {
		if e.name == name && e.attrs[key] == value {
			return e.attrs[want]
		}
	}
	return ""
}

func (p *page) meta(name string) string     { return p.match("meta", "name", name, "content") }
func (p *page) property(name string) string { return p.match("meta", "property", name, "content") }
func (p *page) link(rel string) string      { return p.match("link", "rel", rel, "href") }
