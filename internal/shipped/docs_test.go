package shipped

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// definedFlags reads the flags a command defines, from its source: flag.String("name", ...) and the like.
func definedFlags(t *testing.T, dir string) map[string]bool {
	t.Helper()
	sources, err := filepath.Glob(filepath.Join(root, dir, "*.go"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("no Go files in %s", dir)
	}
	define := regexp.MustCompile(`\bflags?\.(?:String|Bool|Duration|Int|Int64|Uint|Float64)\(\s*"([a-z][a-z-]*)"`)
	flags := map[string]bool{"h": true, "help": true}
	for _, name := range sources {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range define.FindAllStringSubmatch(string(data), -1) {
			flags[m[1]] = true
		}
	}
	return flags
}

// docs are the pages a stranger reads: the README, the website's sources and pages, and the launch kit.
func docs(t *testing.T) map[string]string {
	t.Helper()
	texts := map[string]string{}
	for name, text := range files(t) {
		if name == "README.md" || strings.HasPrefix(name, "docs/launch/") ||
			(strings.HasSuffix(name, ".html") && (strings.HasPrefix(name, "docs/") || strings.HasPrefix(name, "site/"))) {
			texts[name] = text
		}
	}
	if texts["README.md"] == "" {
		t.Fatal("no README.md")
	}
	return texts
}

var (
	// a code span that is a flag: `-roots`, <code>-roots</code>, or one with its value: `-every 5s`
	flagSpan = regexp.MustCompile("(?:`|<code>)-([a-z][a-z-]*)(?:[ =][^`<]*)?(?:`|</code>)")
	// a command line, in a code block or a code span: hq ..., or go run ./cmd/release ...
	hqLine      = regexp.MustCompile(`(?m)(?:^|[\x60>$]\s*|^\s+)hq((?:[ \t]+[^\s\x60<]+)*)`)
	releaseLine = regexp.MustCompile(`go run \./cmd/release((?:[ \t]+[^\s\x60<]+)*)`)
	flagWord    = regexp.MustCompile(`(?:^|\s)-([a-z][a-z-]*)`)
)

// The docs name only flags that exist: an `hq` command line uses hq's flags, a release command line the release
// command's, and a flag on its own may be either's.
func TestTheDocsNameOnlyRealFlags(t *testing.T) {
	hq, rel := definedFlags(t, "cmd/hq"), definedFlags(t, "cmd/release")
	for name, text := range docs(t) {
		for _, m := range flagSpan.FindAllStringSubmatchIndex(text, -1) {
			if flag := text[m[2]:m[3]]; !hq[flag] && !rel[flag] {
				t.Errorf("%s:%d: -%s is not a flag of hq or of the release command", name, lineOf(text, m[0]), flag)
			}
		}
		for _, line := range []struct {
			pattern *regexp.Regexp
			flags   map[string]bool
			command string
		}{{hqLine, hq, "hq"}, {releaseLine, rel, "go run ./cmd/release"}} {
			for _, m := range line.pattern.FindAllStringSubmatchIndex(text, -1) {
				for _, f := range flagWord.FindAllStringSubmatch(text[m[2]:m[3]], -1) {
					if !line.flags[f[1]] {
						t.Errorf("%s:%d: %s has no -%s", name, lineOf(text, m[0]), line.command, f[1])
					}
				}
			}
		}
	}
}

// Every flag of hq is in the README, so a new one cannot ship unexplained.
func TestTheReadmeNamesEveryFlag(t *testing.T) {
	readme := docs(t)["README.md"]
	var missing []string
	for flag := range definedFlags(t, "cmd/hq") {
		if flag == "h" || flag == "help" {
			continue
		}
		if !strings.Contains(readme, "`-"+flag) && !strings.Contains(readme, "hq -"+flag) {
			missing = append(missing, "-"+flag)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("the README does not name %s", strings.Join(missing, ", "))
	}
}

// The patterns themselves: a line that is not a command is left alone.
func TestFlagPatterns(t *testing.T) {
	text := "    hq -roots ~/code,~/work\n    tar -xzf 1mb-hq_0.1.0_darwin_arm64.tar.gz\nrun `hq -every 5s` or `-frame 160x42`; " +
		"pre-release and --strict are words.\n<pre>hq -bogus</pre>\n    go run ./cmd/release -version v0.1.0 -sign\n"
	var found []string
	for _, m := range hqLine.FindAllStringSubmatch(text, -1) {
		for _, f := range flagWord.FindAllStringSubmatch(m[1], -1) {
			found = append(found, "hq:"+f[1])
		}
	}
	for _, m := range releaseLine.FindAllStringSubmatch(text, -1) {
		for _, f := range flagWord.FindAllStringSubmatch(m[1], -1) {
			found = append(found, "release:"+f[1])
		}
	}
	for _, m := range flagSpan.FindAllStringSubmatch(text, -1) {
		found = append(found, "span:"+m[1])
	}
	sort.Strings(found)
	want := []string{"hq:bogus", "hq:every", "hq:roots", "release:sign", "release:version", "span:frame"}
	if strings.Join(found, " ") != strings.Join(want, " ") {
		t.Errorf("found %v, want %v", found, want)
	}
}

// The tap's cask is the shortest way in on a Mac, as D-009 decided, so every install path names it.
func TestTheInstallPathsNameHomebrew(t *testing.T) {
	const brew = "brew install onembyte/tap/1mb-hq"
	texts := docs(t)
	for _, name := range []string{"README.md", "site/pages/install.html", "docs/install/index.html"} {
		if !strings.Contains(texts[name], brew) {
			t.Errorf("%s does not say %q", name, brew)
		}
	}
}

// Since D-016, o on a project starts Claude Code or Codex in a new Terminal window, so no page may say the board
// starts no agent. It still never types into a session.
func TestTheDocsNeverSayItStartsNoAgent(t *testing.T) {
	wrong := regexp.MustCompile(`(?i)never starts? (?:an )?agents?|starts no agents?|does not start(?:, run)?(?: or host)? agents?|does not start, run`)
	for name, text := range docs(t) {
		if strings.HasPrefix(name, "docs/") && !strings.HasPrefix(name, "docs/launch/") {
			continue // the built pages follow site/, which is checked
		}
		for _, m := range wrong.FindAllString(text, -1) {
			t.Errorf("%s says %q", name, m)
		}
	}
}

// Since D-020, the board can also move old Claude Code sessions to the Trash after confirmation.
func TestTheDocsNeverSayAnAnswerIsItsOnlyWrite(t *testing.T) {
	tags := regexp.MustCompile(`<[^>]*>`)
	wrong := regexp.MustCompile(`(?i)\b(?:only write|writes? only|writes? one thing|read-only but for one file|one thing, when you answer)\b`)
	for name, text := range docs(t) {
		text = strings.Join(strings.Fields(tags.ReplaceAllString(text, " ")), " ")
		for _, claim := range wrong.FindAllString(text, -1) {
			t.Errorf("%s says %q", name, claim)
		}
	}
}
