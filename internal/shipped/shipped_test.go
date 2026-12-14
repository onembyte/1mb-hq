package shipped

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const root = "../.."

// files are the repo's files that ship: tracked, or new and not ignored. The author's working notes are ignored
// (TestWorkingNotesStayOff), so they are not among them.
func files(t *testing.T) map[string]string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Skip("not a git checkout:", err)
	}
	texts := map[string]string{}
	for _, name := range strings.Split(string(out), "\x00") {
		if name == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue // listed but deleted in the working tree
		}
		texts[name] = string(data)
	}
	if len(texts) < 50 {
		t.Fatalf("only %d files found", len(texts))
	}
	return texts
}

var (
	homePath = regexp.MustCompile(`(?:/Users|/home)/([A-Za-z0-9._-]+)`)
	network  = regexp.MustCompile(`\b(?:192\.168|10|172\.(?:1[6-9]|2\d|3[01])|100\.(?:6[4-9]|[7-9]\d|1[01]\d|12[0-7]))\.\d{1,3}\.\d{1,3}(?:\.\d{1,3})?\b|\.ts\.net\b`)
	email    = regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+)`)
)

func lineOf(text string, at int) int { return strings.Count(text[:at], "\n") + 1 }

// Anyone's: no home folder but the invented "someone", no private network address, no real e-mail address.
func TestNothingOfAnyonesWorkspace(t *testing.T) {
	for name, text := range files(t) {
		for _, m := range homePath.FindAllStringSubmatchIndex(text, -1) {
			if user := text[m[2]:m[3]]; user != "someone" {
				t.Errorf("%s:%d: a home folder other than someone's", name, lineOf(text, m[0]))
			}
		}
		for _, m := range network.FindAllStringIndex(text, -1) {
			t.Errorf("%s:%d: a private network address", name, lineOf(text, m[0]))
		}
		for _, m := range email.FindAllStringSubmatchIndex(text, -1) {
			domain := strings.ToLower(text[m[2]:m[3]])
			local := text[m[0] : strings.IndexByte(text[m[0]:], '@')+m[0]]
			userinfo := m[0] > 0 && text[m[0]-1] == ':' // https://user:secret@host
			if userinfo || local == "git" || domain == "example.com" || domain == "example.org" ||
				strings.HasSuffix(domain, ".example.com") || strings.HasSuffix(domain, ".example.org") {
				continue
			}
			t.Errorf("%s:%d: an e-mail address", name, lineOf(text, m[0]))
		}
	}
}

// ownRecords are the repo's own project files; a decision they cite in brackets is one of this repo's.
var ownRecords = map[string]bool{"PLAN.md": true, "DECISIONS.md": true, "BUILD-LOG.md": true, "MEMORY.md": true,
	"AGENTS.md": true}

// privatePlan are references a stranger cannot follow: a decision cited in brackets outside the repo's own records,
// a row of a plan this repo does not have, the author's own tools and modules.
var privatePlan = map[string]*regexp.Regexp{
	"a decision cited from another log": regexp.MustCompile(`\((?:[A-Za-z]+ )?D-\d{3}\b[^)]*\)|\b[A-Z]{2,} D-\d{3}\b`),
	"a plan row of another repo":        regexp.MustCompile(`\bT\.\d+(?:[a-z]\w*)?\b`),
	"a module of another repo":          regexp.MustCompile(`\bhqlib\b`),
	"the author's own tool by name":     regexp.MustCompile(`\bHQ's\b`),
}

// Strangers read the code: nothing points into the author's private plans, logs or tools.
func TestNothingPointsIntoPrivatePlans(t *testing.T) {
	for name, text := range files(t) {
		if strings.HasPrefix(name, "skill/") { // the skill is published from its own source
			continue
		}
		for what, pattern := range privatePlan {
			if what == "a decision cited from another log" && ownRecords[name] {
				continue
			}
			for _, m := range pattern.FindAllStringIndex(text, -1) {
				t.Errorf("%s:%d: %s: %q", name, lineOf(text, m[0]), what, text[m[0]:m[1]])
			}
		}
	}
}

// private are the author's own words, kept outside the repo: HQ_PRIVATE_WORDS names a file of words (names, hosts,
// projects; # starts a comment; + starts a phrase allowed to ship, such as the website's host), and HQ_PRIVATE_ROOTS
// names folders whose <category>/<project> labels count too.
func private(t *testing.T) (words, allowed []string) {
	if name := os.Getenv("HQ_PRIVATE_WORDS"); name != "" {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal("HQ_PRIVATE_WORDS:", err)
		}
		defer f.Close()
		lines := bufio.NewScanner(f)
		for lines.Scan() {
			switch w := strings.TrimSpace(lines.Text()); {
			case w == "" || strings.HasPrefix(w, "#"):
			case strings.HasPrefix(w, "+"):
				allowed = append(allowed, strings.ToLower(strings.TrimSpace(w[1:])))
			default:
				words = append(words, strings.ToLower(w))
			}
		}
	}
	for _, dir := range strings.Split(os.Getenv("HQ_PRIVATE_ROOTS"), ",") {
		if dir = strings.TrimSpace(dir); dir == "" {
			continue
		}
		categories, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal("HQ_PRIVATE_ROOTS:", err)
		}
		for _, c := range categories {
			projects, _ := os.ReadDir(filepath.Join(dir, c.Name()))
			for _, p := range projects {
				if c.IsDir() && p.IsDir() && !strings.HasPrefix(c.Name(), ".") && !strings.HasPrefix(p.Name(), ".") {
					words = append(words, strings.ToLower(c.Name()+"/"+p.Name()))
				}
			}
		}
	}
	return words, allowed
}

// hit is a private word found in a text: its number in the list and where it starts.
type hit struct{ word, at int }

// wholeAt are the places where w stands in lower as a whole word.
func wholeAt(lower, w string) [][2]int {
	var out [][2]int
	for from := 0; w != ""; {
		i := strings.Index(lower[from:], w)
		if i < 0 {
			break
		}
		i += from
		end := i + len(w)
		if (i == 0 || !isWordChar(lower[i-1])) && (end == len(lower) || !isWordChar(lower[end])) {
			out = append(out, [2]int{i, end})
		}
		from = end
	}
	return out
}

// hits are the private words standing whole in text, any case, outside the allowed phrases.
func hits(text string, words, allowed []string) []hit {
	lower := strings.ToLower(text)
	var excused [][2]int
	for _, a := range allowed {
		excused = append(excused, wholeAt(lower, a)...)
	}
	var out []hit
	for n, w := range words {
	next:
		for _, at := range wholeAt(lower, w) {
			for _, e := range excused {
				if e[0] <= at[0] && at[1] <= e[1] {
					continue next
				}
			}
			out = append(out, hit{word: n, at: at[0]})
		}
	}
	return out
}

func isWordChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

// The author's: none of the private words, as a whole word, outside a licence (which names its holder). A failure
// names the file, the line and the word's number in the list, never the word.
func TestNothingOfTheAuthorsWorkspace(t *testing.T) {
	words, allowed := private(t)
	if len(words) == 0 {
		t.Skip("no private words: set HQ_PRIVATE_WORDS or HQ_PRIVATE_ROOTS")
	}
	for name, text := range files(t) {
		if strings.HasPrefix(filepath.Base(name), "LICENSE") {
			continue
		}
		for _, h := range hits(text, words, allowed) {
			t.Errorf("%s:%d: private word #%d", name, lineOf(text, h.at), h.word+1)
		}
	}
}

// mitBody is the MIT License after its copyright line, word for word, as licence detectors match it.
const mitBody = `Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated
documentation files (the "Software"), to deal in the Software without restriction, including without limitation the
rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the
Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE
WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR
OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.`

// The board is under MIT, in a LICENSE.md that holds the MIT text alone so that pkg.go.dev and GitHub detect it, as
// decided in D-008 of DECISIONS.md; the skill keeps its own licence, which the README names.
func TestLicences(t *testing.T) {
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	words := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	board, skill, readme := read("LICENSE.md"), read("skill/methodical/LICENSE.md"), read("README.md")
	holder := regexp.MustCompile(`(?m)^Copyright \(c\) \d{4} \S.*$`)
	at := holder.FindStringIndex(board)
	if at == nil {
		t.Fatal("LICENSE.md names no holder")
	}
	if title := words(board[:at[0]]); title != "# MIT License" && title != "MIT License" {
		t.Errorf("LICENSE.md has more than a title before the copyright line: %q", title)
	}
	if words(board[at[1]:]) != words(mitBody) {
		t.Error("LICENSE.md after the copyright line is not the MIT License alone")
	}
	if !strings.Contains(skill, "CC BY 4.0") || !strings.Contains(skill, "CC0 1.0") {
		t.Error("the skill's own licence changed")
	}
	for _, want := range []string{"LICENSE.md", "`skill/methodical/LICENSE.md`", "CC BY 4.0", "CC0 1.0", "MIT License"} {
		if !strings.Contains(readme, want) {
			t.Errorf("the README's licence section lacks %q", want)
		}
	}
}
