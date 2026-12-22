package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func env(vars map[string]string) func(string) string { return func(k string) string { return vars[k] } }

func TestSettingsPickTheSource(t *testing.T) {
	const cwd, home = "/work/here", "/home/someone"
	for name, tc := range map[string]struct {
		args []string
		env  map[string]string
		want settings
	}{
		"a first run with no settings reads this computer": {nil, nil,
			settings{roots: []string{cwd}, every: 10 * time.Second}},
		"-url reads a board server": {[]string{"-url", "http://localhost:8080"}, nil,
			settings{url: "http://localhost:8080", every: 30 * time.Second}},
		"HQ_URL reads a board server": {nil, map[string]string{"HQ_URL": "http://box:8080"},
			settings{url: "http://box:8080", every: 30 * time.Second}},
		"-url comes before HQ_URL": {[]string{"-url", "http://a:1"}, map[string]string{"HQ_URL": "http://b:2"},
			settings{url: "http://a:1", every: 30 * time.Second}},
		"an empty -url reads this computer": {[]string{"-url="}, map[string]string{"HQ_URL": "http://b:2"},
			settings{roots: []string{cwd}, every: 10 * time.Second}},
		"-roots, relative, from home and absolute": {[]string{"-roots", "a, ~/b,/c/d/,,~"}, nil,
			settings{roots: []string{"/work/here/a", "/home/someone/b", "/c/d", "/home/someone"}, every: 10 * time.Second}},
		"-every": {[]string{"-every", "5s"}, nil, settings{roots: []string{cwd}, every: 5 * time.Second}},
		"-frame": {[]string{"-frame", "100x30", "-url", "http://a:1"}, nil,
			settings{url: "http://a:1", every: 30 * time.Second, frame: "100x30"}},
		"-host names this computer's sessions": {[]string{"-url", "http://a:1", "-host", "studio"}, nil,
			settings{url: "http://a:1", every: 30 * time.Second, host: "studio"}},
		"HQ_HOST names them too": {[]string{"-url", "http://a:1"}, map[string]string{"HQ_HOST": " studio "},
			settings{url: "http://a:1", every: 30 * time.Second, host: "studio"}},
	} {
		got, err := parseSettings(tc.args, env(tc.env), cwd, home, io.Discard)
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}
}

func TestSettingsRefuseWhatCannotWork(t *testing.T) {
	for name, args := range map[string][]string{
		"-roots with a server": {"-roots", "a", "-url", "http://a:1"},
		"no roots":             {"-roots", " , "},
		"a zero refresh":       {"-every", "0s"},
		"a negative refresh":   {"-every", "-5s"},
		"an unknown flag":      {"-colour"},
		"a word":               {"notes"},
	} {
		var out bytes.Buffer
		if _, err := parseSettings(args, env(nil), "/w", "/h", &out); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestFsPath(t *testing.T) {
	for abs, want := range map[string]string{"/Users/someone/dev": "Users/someone/dev", "/a/b/": "a/b", "/": "."} {
		if got := fsPath(abs); got != want {
			t.Errorf("%q: got %q, want %q", abs, got, want)
		}
	}
}

// exitError is a command that ran and exited with code.
type exitError int

func (e exitError) Error() string { return "exit" }
func (e exitError) ExitCode() int { return int(e) }

func TestOpenThreadsReadsTheHeldLocks(t *testing.T) {
	locks := t.TempDir()
	var called []string
	reply := func(out string, err error) runner {
		return func(_ context.Context, name string, args ...string) ([]byte, error) {
			called = append([]string{name}, args...)
			return []byte(out), err
		}
	}
	got := openThreads(context.Background(), reply("p42\nn"+locks+"/th-1.lock\n", nil), locks)
	if !reflect.DeepEqual(got, map[string]int{"th-1": 42}) || strings.Join(called, " ") != "lsof -nP -Fpn +d "+locks {
		t.Errorf("got %v from %v", got, called)
	}
	if got := openThreads(context.Background(), reply("", exitError(1)), locks); got == nil || len(got) != 0 {
		t.Errorf("nothing open: %v", got)
	}
	if got := openThreads(context.Background(), reply("", exitError(2)), locks); got != nil {
		t.Errorf("lsof failed: %v", got)
	}
	if got := openThreads(context.Background(), reply("", errors.New("no lsof")), locks); got != nil {
		t.Errorf("no lsof: %v", got)
	}
	called = nil
	if got := openThreads(context.Background(), reply("", nil), filepath.Join(locks, "missing")); got != nil || called != nil {
		t.Errorf("a missing folder: %v, ran %v", got, called)
	}
}

func TestWhoAnswered(t *testing.T) {
	name := func(out string, err error) runner {
		return func(context.Context, string, ...string) ([]byte, error) { return []byte(out), err }
	}
	for _, tc := range []struct {
		run  runner
		user string
		want string
	}{
		{name("Some One\n", nil), "someone", "Some One"},
		{name("", exitError(1)), "someone", "someone"},
		{name("  \n", nil), "", "someone"},
	} {
		if got := who(context.Background(), tc.run, env(map[string]string{"USER": tc.user}), "/h"); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestProcessAlive(t *testing.T) {
	if !processAlive(os.Getpid()) || processAlive(0) || processAlive(-1) || processAlive(999999) {
		t.Error("wrong answer")
	}
}

func TestHostName(t *testing.T) {
	if got := hostName(func() (string, error) { return "Someones-Laptop.local", nil }); got != "someones-laptop" {
		t.Errorf("got %q", got)
	}
	if got := hostName(func() (string, error) { return "", errors.New("none") }); got != "this computer" {
		t.Errorf("got %q", got)
	}
}

func TestAgentHomesFollowTheirTools(t *testing.T) {
	claude, codex := agentHomes(env(nil), "/h")
	if claude != "/h/.claude" || codex != "/h/.codex" {
		t.Errorf("defaults %q %q", claude, codex)
	}
	claude, codex = agentHomes(env(map[string]string{"CLAUDE_CONFIG_DIR": "/c", "CODEX_HOME": "/x"}), "/h")
	if claude != "/c" || codex != "/x" {
		t.Errorf("overrides %q %q", claude, codex)
	}
}

// A first run: someone runs hq in their project, with no agent folders yet. The board shows the gate waiting.
func TestAFirstRunShowsTheProjectItStartsIn(t *testing.T) {
	home := t.TempDir()
	cwd := filepath.Join(home, "notes")
	plan := "# Plan\n\n| # | Step | Done when | Status |\n|---|---|---|---|\n" +
		"| 1 | Build it | tests pass | done 2026-12-04 |\n| 2 | Deploy to staging **(ask)** | it answers | todo |\n"
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "PLAN.md"), []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := parseSettings(nil, env(nil), cwd, home, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	notGit := func(context.Context, string, ...string) ([]byte, error) { return nil, exitError(128) }
	src, answers := newLocal(s, env(nil), home, notGit)
	var out, errOut bytes.Buffer
	if code := runFrame(context.Background(), src.Read, "local", 160, 46, &out, &errOut); code != 0 || errOut.Len() != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut.String())
	}
	if frame := ansi.Strip(out.String()); !strings.Contains(frame, "Deploy to staging") {
		t.Fatalf("the waiting step is missing:\n%s", frame)
	}
	if answers.Who != "someone" {
		t.Errorf("who %q", answers.Who)
	}
	feed, err := src.Read(context.Background())
	if err != nil || len(feed.YourCall) != 1 {
		t.Fatalf("waiting %+v, %v", feed.YourCall, err)
	}
	item := board.ItemID(feed.YourCall[0])
	if got := answers.Preview(context.Background(), item, "approve"); got != "creates DECISIONS.md with D-001" {
		t.Errorf("preview %q", got)
	}
	if err := answers.Send(context.Background(), item, "approve", ""); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(filepath.Join(cwd, "DECISIONS.md"))
	if err != nil || !strings.HasPrefix(string(written), "# Decisions\n\n## D-001: Step 2 approved on the board\n") {
		t.Fatalf("DECISIONS.md: %v\n%s", err, written)
	}
}

func TestWireLocal(t *testing.T) {
	home := t.TempDir()
	notGit := func(context.Context, string, ...string) ([]byte, error) { return nil, exitError(128) }
	opened, err := parseSettings(nil, env(nil), home, home, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	w := wire(context.Background(), opened, env(nil), home, notGit)
	if !w.local || w.events == nil || w.preview == nil || w.send == nil || w.jump == nil {
		t.Errorf("the board: %+v", w)
	}
	frame, _ := parseSettings([]string{"-frame", "80x24"}, env(nil), home, home, io.Discard)
	if w := wire(context.Background(), frame, env(nil), home, notGit); !w.local || w.events != nil {
		t.Errorf("a frame waits for the whole read: %+v", w)
	}
}

// A board server names each computer's sessions; the jump finds the ones named as this computer, by -host or HQ_HOST,
// else by this computer's own name. No name is built in.
func TestWireNamesThisComputer(t *testing.T) {
	notGit := func(context.Context, string, ...string) ([]byte, error) { return nil, exitError(128) }
	named := settings{url: "http://a:1", every: time.Minute, frame: "80x24", host: "studio"}
	if w := wire(context.Background(), named, env(nil), t.TempDir(), notGit); w.host != "studio" {
		t.Errorf("-host: %q", w.host)
	}
	unnamed := named
	unnamed.host = ""
	if w := wire(context.Background(), unnamed, env(nil), t.TempDir(), notGit); w.host != hostName(os.Hostname) {
		t.Errorf("no -host: %q, want this computer's name %q", w.host, hostName(os.Hostname))
	}
	local := settings{roots: []string{t.TempDir()}, every: time.Minute, frame: "80x24", host: "studio"}
	if w := wire(context.Background(), local, env(nil), t.TempDir(), notGit); w.host != "studio" {
		t.Errorf("-host on this computer's files: %q", w.host)
	}
}

func TestWireHostReachesLocalSessionsAndJump(t *testing.T) {
	home := t.TempDir()
	sessions := filepath.Join(home, ".claude", "sessions")
	if err := os.MkdirAll(sessions, 0o755); err != nil {
		t.Fatal(err)
	}
	record := fmt.Sprintf(`{"pid":%d,"sessionId":"test-session","status":"idle"}`, os.Getpid())
	if err := os.WriteFile(filepath.Join(sessions, "session.json"), []byte(record), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, url := range []string{"", "http://a:1"} {
		for _, host := range []string{"", "studio"} {
			t.Run(url+"/"+host, func(t *testing.T) {
				run := func(_ context.Context, name string, _ ...string) ([]byte, error) {
					switch name {
					case "ps":
						return []byte("ttys001"), nil
					case "osascript":
						return []byte("found"), nil
					default:
						return nil, exitError(128)
					}
				}
				w := wire(context.Background(), settings{url: url, host: host, roots: []string{home}, frame: "80x24"}, env(nil), home, run)
				want := host
				if want == "" {
					want = hostName(os.Hostname)
				}
				if url == "" {
					feed, err := w.read(context.Background())
					if err != nil || len(feed.Agents.LiveAgents) != 1 {
						t.Fatalf("local sessions: %+v, %v", feed.Agents.LiveAgents, err)
					}
					if got := feed.Agents.LiveAgents[0].Session.Host; got != want {
						t.Fatalf("session host %q, want %q", got, want)
					}
				}
				live := func(host string) board.LiveAgent {
					var a board.LiveAgent
					a.Engine, a.Session.Host, a.Session.PID, a.Session.Session = "Claude Code", host, 42, "test-session"
					return a
				}
				if got, err := w.jump(context.Background(), live(want)); err != nil || got != "Brought its Terminal tab to the front." {
					t.Errorf("jump: %q, %v", got, err)
				}
				if _, err := w.jump(context.Background(), live("another-computer")); err == nil || err.Error() != "It runs on another-computer, not on this computer." {
					t.Errorf("another computer: %v", err)
				}
			})
		}
	}
}

// The start opens only a folder that is on this computer; the terminal package does the rest.
func TestWireStartsInAFolderOnThisComputer(t *testing.T) {
	var ran []string
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name == "osascript" {
			ran = append(ran, args[len(args)-2:]...)
			return nil, nil
		}
		return nil, exitError(128)
	}
	home := t.TempDir()
	w := wire(context.Background(), settings{roots: []string{home}, frame: "80x24"}, env(nil), home, run)
	if w.start == nil {
		t.Fatal("no start")
	}
	if got, err := w.start(context.Background(), home, "Codex"); err != nil || got != "Opened Codex in a new Terminal window." ||
		strings.Join(ran, " ") != home+" codex" {
		t.Fatalf("start: %q, %v, ran %v", got, err, ran)
	}
	ran = nil
	if _, err := w.start(context.Background(), filepath.Join(home, "gone"), "Claude Code"); err == nil ||
		err.Error() != "Its folder is not on this computer." || ran != nil {
		t.Fatalf("a missing folder: %v, ran %v", err, ran)
	}
}

func TestVersionText(t *testing.T) {
	built := func(main string, settings ...string) *debug.BuildInfo {
		info := &debug.BuildInfo{Main: debug.Module{Version: main}}
		for i := 0; i+1 < len(settings); i += 2 {
			info.Settings = append(info.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
		}
		return info
	}
	for _, tc := range []struct {
		stamped string
		info    *debug.BuildInfo
		want    string
	}{
		{"v0.2.0", built("(devel)", "vcs.revision", "0123456789abcdef0123", "vcs.modified", "false"), "hq v0.2.0 (0123456789ab)"},
		{"", built("v0.1.0"), "hq v0.1.0"},
		{"", built("(devel)", "vcs.revision", "0123456789abcdef0123", "vcs.modified", "true"), "hq dev (0123456789ab, modified)"},
		{"", built("(devel)"), "hq dev"},
		{"", built("v0.0.0-20260101000000-0123456789ab+dirty", "vcs.revision", "0123456789abaa", "vcs.modified", "true"), "hq dev (0123456789ab, modified)"},
		{"", built("v0.1.1-0.20260101000000-0123456789ab", "vcs.revision", "0123456789abaa"), "hq dev (0123456789ab)"},
		{"", built("v0.0.0-20260101000000-0123456789ab"), "hq v0.0.0-20260101000000-0123456789ab"},
		{"", nil, "hq dev"},
	} {
		if got := versionText(tc.stamped, tc.info); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestSettingsVersion(t *testing.T) {
	s, err := parseSettings([]string{"-version"}, env(nil), "/w", "/h", io.Discard)
	if err != nil || !s.version {
		t.Errorf("%+v, %v", s, err)
	}
}

// The jump reads the page of a session without a terminal from Claude Code's own record, with either source.
func TestWireOpensTheClaudePageOfASessionWithoutATerminal(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude", "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	record := `{"pid":4936,"sessionId":"abc","bridgeSessionId":"session_01AbC"}`
	if err := os.WriteFile(filepath.Join(home, ".claude", "sessions", "4936.json"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]settings{"a board server": {url: "http://127.0.0.1:1", host: "laptop", frame: "80x24"}, "this computer": {host: "laptop", frame: "80x24"}} {
		opened := ""
		run := func(_ context.Context, name string, args ...string) ([]byte, error) {
			switch name {
			case "ps":
				return []byte("??\n"), nil
			case "open":
				opened = strings.Join(args, " ")
			}
			return nil, nil
		}
		w := wire(context.Background(), s, func(string) string { return "" }, home, run)
		a := board.LiveAgent{Engine: "Claude Code"}
		a.Session.Host, a.Session.PID, a.Session.Session = "laptop", 4936, "abc"
		if _, err := w.jump(context.Background(), a); err != nil || opened != "https://claude.ai/code/session_01AbC" {
			t.Errorf("%s: opened %q, %v", name, opened, err)
		}
	}
}
