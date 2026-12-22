// Package site draws the project's website into docs/, which GitHub Pages serves, from the sources in site/.
package site

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/methodical"
)

const Base = "https://1mb-hq.francomichetti.com/" // where Cloudflare serves docs/, from the root of its own host
const Release = "v0.1.1"                          // the newest release the pages name

type navLink struct {
	Href, Label string
	Current     bool
}

type pageData struct {
	Root, Path, Canonical, Base, Release, Version string
	Entry, Title, Description                     string
	Nav, Guides                                   []navLink
	StructuredData                                template.JS
}

func links(root, current string, items [][2]string) []navLink {
	out := make([]navLink, 0, len(items))
	for _, item := range items {
		href := item[0]
		if !strings.HasPrefix(href, "https://") {
			href = root + href
		}
		out = append(out, navLink{Href: href, Label: item[1], Current: current == item[0]})
	}
	return out
}

func dataFor(name string) pageData {
	d := pageData{Base: Base, Release: Release, Version: strings.TrimPrefix(Release, "v")}
	switch name {
	case "index.html":
	case "404.html":
		d.Root, d.Path = "/", "404"
	default:
		d.Path = strings.TrimSuffix(name, ".html") + "/"
		d.Root = strings.Repeat("../", strings.Count(d.Path, "/"))
	}
	if d.Path != "404" {
		d.Canonical = Base + d.Path
	}
	d.Entry = methodical.BoardEntry(methodical.BoardAnswer{
		ID: "D-004", Step: "3", StepText: "Deploy to the staging box **(ask)**",
		File: "PLAN.md", Decision: "approve", Who: "Sam",
		At: time.Date(2026, 12, 5, 10, 41, 0, 0, time.UTC),
	})
	d.Nav = links(d.Root, d.Path, [][2]string{
		{"install/", "Install"}, {"guides/claude-code/", "Guides"}, {"privacy/", "Privacy"},
		{"compare/herdr/", "Compare"}, {"https://github.com/onembyte/1mb-hq", "GitHub"},
	})
	d.Guides = links(d.Root, d.Path, [][2]string{
		{"guides/claude-code/", "Claude Code"}, {"guides/codex/", "Codex"},
		{"guides/answering-a-step/", "Answering a step"},
	})
	return d
}

func structuredData(d pageData) (template.JS, error) {
	app := struct {
		Context             string `json:"@context"`
		Type                string `json:"@type"`
		Name                string `json:"name"`
		URL                 string `json:"url"`
		Description         string `json:"description"`
		ApplicationCategory string `json:"applicationCategory"`
		OperatingSystem     string `json:"operatingSystem"`
		SoftwareVersion     string `json:"softwareVersion"`
		License             string `json:"license"`
		DownloadURL         string `json:"downloadUrl"`
		CodeRepository      string `json:"codeRepository"`
		ProgrammingLanguage string `json:"programmingLanguage"`
	}{
		Context: "https://schema.org", Type: "SoftwareApplication", Name: "1mb-hq", URL: d.Base,
		Description: d.Description, ApplicationCategory: "DeveloperApplication", OperatingSystem: "macOS, Linux",
		SoftwareVersion: d.Version, License: "https://opensource.org/licenses/MIT",
		DownloadURL:    "https://github.com/onembyte/1mb-hq/releases/latest",
		CodeRepository: "https://github.com/onembyte/1mb-hq", ProgrammingLanguage: "Go",
	}
	encoded, err := json.Marshal(app)
	// Only JSON produced by encoding/json crosses the template's script boundary.
	return template.JS(encoded), err
}

// Build renders every page in pages/ through layout.html, and adds style.css, favicon.svg, sitemap.xml, robots.txt,
// Cloudflare's _headers and .nojekyll.
// The map's keys are paths under docs/, such as "index.html" and "install/index.html".
func Build(src fs.FS) (map[string][]byte, error) {
	layout, err := template.ParseFS(src, "layout.html")
	if err != nil {
		return nil, fmt.Errorf("layout.html: %w", err)
	}
	style, err := fs.ReadFile(src, "style.css")
	if err != nil {
		return nil, fmt.Errorf("style.css: %w", err)
	}
	icon, err := fs.ReadFile(src, "favicon.svg")
	if err != nil {
		return nil, fmt.Errorf("favicon.svg: %w", err)
	}
	headers, err := fs.ReadFile(src, "_headers")
	if err != nil {
		return nil, fmt.Errorf("_headers: %w", err)
	}
	var names []string
	err = fs.WalkDir(src, "pages", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if !entry.IsDir() && strings.HasSuffix(name, ".html") {
			names = append(names, name)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, fmt.Errorf("pages: no HTML pages")
	}
	out := map[string][]byte{"style.css": style, "favicon.svg": icon, "_headers": headers, ".nojekyll": {},
		"robots.txt": []byte("User-agent: *\nAllow: /\n\nSitemap: " + Base + "sitemap.xml\n")}
	type sitemapURL struct {
		Loc string `xml:"loc"`
	}
	sitemap := struct {
		XMLName xml.Name     `xml:"urlset"`
		NS      string       `xml:"xmlns,attr"`
		URLs    []sitemapURL `xml:"url"`
	}{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, name := range names {
		page, err := layout.Clone()
		if err != nil {
			return nil, fmt.Errorf("%s: clone layout.html: %w", name, err)
		}
		page, err = page.ParseFS(src, name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, required := range []string{"title", "description", "main"} {
			t := page.Lookup(required)
			if t == nil || t.Tree == nil || strings.TrimSpace(t.Tree.Root.String()) == "" {
				return nil, fmt.Errorf("%s: missing %s template", name, required)
			}
		}
		d := dataFor(strings.TrimPrefix(name, "pages/"))
		for _, field := range []struct {
			name string
			dest *string
		}{{"title", &d.Title}, {"description", &d.Description}} {
			var text bytes.Buffer
			if err := page.ExecuteTemplate(&text, field.name, d); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", name, field.name, err)
			}
			*field.dest = strings.TrimSpace(text.String())
		}
		d.StructuredData, err = structuredData(d)
		if err != nil {
			return nil, fmt.Errorf("%s: structured data: %w", name, err)
		}
		var rendered bytes.Buffer
		if err := page.ExecuteTemplate(&rendered, "layout", d); err != nil {
			return nil, fmt.Errorf("%s: layout: %w", name, err)
		}
		target := d.Path + "index.html"
		if d.Path == "404" {
			target = "404.html"
		} else {
			sitemap.URLs = append(sitemap.URLs, sitemapURL{Loc: d.Canonical})
		}
		out[target] = rendered.Bytes()
	}
	encoded, err := xml.MarshalIndent(sitemap, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("sitemap.xml: %w", err)
	}
	out["sitemap.xml"] = append([]byte(xml.Header), append(encoded, '\n')...)
	return out, nil
}
