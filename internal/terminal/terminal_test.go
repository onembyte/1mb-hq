package terminal

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

type call struct {
	name string
	args []string
}

// fake answers each program by name and records every call; nothing real runs.
type fake struct {
	calls   []call
	replies map[string]string
	fails   map[string]error
}

func (f *fake) run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, call{name, args})
	if err := f.fails[name]; err != nil {
		return nil, err
	}
	return []byte(f.replies[name]), nil
}

func (f *fake) ran(name string) []call {
	var out []call
	for _, c := range f.calls {
		if c.name == name {
			out = append(out, c)
		}
	}
	return out
}

func jumper(f *fake) Jumper { return Jumper{Host: "laptop", Run: f.run} }

func TestJumpBringsTheSessionsTabForward(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "ttys009\n", "osascript": "found\n"}}
	text, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 4936, ID: "abc"})
	if err != nil || text != "Brought its Terminal tab to the front." {
		t.Fatalf("got %q, %v", text, err)
	}
	ps := f.ran("ps")
	if len(ps) != 1 || strings.Join(ps[0].args, " ") != "-o tty= -p 4936" {
		t.Fatalf("ps calls %v", ps)
	}
	osa := f.ran("osascript")
	if len(osa) != 1 {
		t.Fatalf("osascript calls %v", osa)
	}
	args := osa[0].args
	if args[len(args)-1] != "/dev/ttys009" {
		t.Errorf("the tty is not the script's argument: %v", args)
	}
	script := strings.Join(args[:len(args)-1], "\n")
	if strings.Contains(script, "ttys009") {
		t.Errorf("the tty was pasted into the script:\n%s", script)
	}
	for _, want := range []string{"on run argv", "tty of t is ttyPath", "try", "exit repeat", "selected tab", "activate"} {
		if !strings.Contains(script, want) {
			t.Errorf("script lacks %q:\n%s", want, script)
		}
	}
	if strings.Contains(script, "do script") || strings.Contains(script, "keystroke") {
		t.Errorf("the focus script types into the session:\n%s", script)
	}
}

func TestJumpEmptyHostIsThisMac(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "ttys001", "osascript": "found"}}
	if _, err := jumper(f).Jump(context.Background(), Session{Host: "", PID: 7, ID: "abc"}); err != nil {
		t.Fatal(err)
	}
}

func TestJumpRefusesWithoutRunningAnything(t *testing.T) {
	for name, tc := range map[string]struct {
		host string
		pid  int
		want string
	}{
		"another host": {"server", 4936, "It runs on server, not on this computer."},
		"no pid":       {"laptop", 0, "It has no process on this computer to find."},
	} {
		f := &fake{}
		text, err := jumper(f).Jump(context.Background(), Session{Host: tc.host, PID: tc.pid, ID: "abc"})
		if err == nil || err.Error() != tc.want || text != "" || len(f.calls) != 0 {
			t.Errorf("%s: got %q, %v, calls %v", name, text, err, f.calls)
		}
	}
}

func TestJumpWhenTheProcessIsGone(t *testing.T) {
	f := &fake{fails: map[string]error{"ps": errors.New("exit status 1")}}
	_, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 4936, ID: "abc"})
	if err == nil || err.Error() != "It is no longer running." || len(f.ran("osascript")) != 0 {
		t.Fatalf("got %v, calls %v", err, f.calls)
	}
}

func TestJumpOutsideTerminal(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "ttys012", "osascript": "missing"}}
	_, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 8724, ID: "abc"})
	if err == nil || err.Error() != "It is not in a Terminal tab (it runs on ttys012)." {
		t.Fatalf("got %v", err)
	}
}

func TestJumpRefusesAnOddTTY(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "ttys009; say hi"}}
	_, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 4936, ID: "abc"})
	if err == nil || len(f.ran("osascript")) != 0 {
		t.Fatalf("got %v, calls %v", err, f.calls)
	}
}

func TestJumpWhenTerminalRefuses(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "ttys009"}, fails: map[string]error{"osascript": errors.New("execution error: Not authorized to send Apple events to Terminal. (-1743)")}}
	_, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 4936, ID: "abc"})
	if err == nil || err.Error() != "Terminal did not answer: macOS may need you to allow Automation for Terminal." {
		t.Fatalf("got %v", err)
	}
}

const agents = `[{"id":"k3x9q2","sessionId":"abc","pid":0,"kind":"background","name":"Build","cwd":"/x","state":"blocked"},
{"id":"zz1","sessionId":"other","pid":4936,"kind":"interactive","status":"idle"}]`

func TestJumpOpensABackgroundSessionWithAttach(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "??\n", "claude": agents, "osascript": ""}}
	text, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 51234, ID: "abc"})
	if err != nil || text != "Opened it in a new Terminal window with claude attach." {
		t.Fatalf("got %q, %v", text, err)
	}
	if c := f.ran("claude"); len(c) != 1 || strings.Join(c[0].args, " ") != "agents --json" {
		t.Fatalf("claude calls %v", c)
	}
	osa := f.ran("osascript")
	if len(osa) != 1 {
		t.Fatalf("osascript calls %v", osa)
	}
	args := osa[0].args
	script := strings.Join(args[:len(args)-1], "\n")
	if args[len(args)-1] != "k3x9q2" || strings.Contains(script, "k3x9q2") || !strings.Contains(script, "quoted form of") {
		t.Fatalf("attach script %v", args)
	}
}

func TestJumpFindsABackgroundSessionByPID(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "??", "claude": agents}}
	if _, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 4936, ID: "not-listed"}); err != nil {
		t.Fatal(err)
	}
	osa := f.ran("osascript")
	if len(osa) != 1 || osa[0].args[len(osa[0].args)-1] != "zz1" {
		t.Fatalf("osascript calls %v", osa)
	}
}

func TestJumpRefusesABackgroundSessionItCannotName(t *testing.T) {
	for name, list := range map[string]string{
		"not listed":   `[{"id":"k3x9q2","sessionId":"x","pid":1}]`,
		"odd id":       `[{"id":"k3; rm -rf ~","sessionId":"abc"}]`,
		"not json":     `claude: unknown option`,
		"empty answer": ``,
	} {
		f := &fake{replies: map[string]string{"ps": "??", "claude": list}}
		_, err := jumper(f).Jump(context.Background(), Session{Host: "laptop", PID: 51234, ID: "abc"})
		if err == nil || err.Error() != "It runs in the background and Claude Code does not list it: open it with claude attach." || len(f.ran("osascript")) != 0 {
			t.Errorf("%s: got %v, calls %v", name, err, f.calls)
		}
	}
}

func TestJumpBringsACodexTabForward(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "ttys004\n", "osascript": "found\n"}}
	text, err := jumper(f).Jump(context.Background(), Session{Engine: "Codex", Host: "laptop", PID: 5058, ID: "th-1"})
	if err != nil || text != "Brought its Terminal tab to the front." {
		t.Fatalf("got %q, %v", text, err)
	}
	if osa := f.ran("osascript"); len(osa) != 1 || osa[0].args[len(osa[0].args)-1] != "/dev/ttys004" {
		t.Fatalf("osascript calls %v", osa)
	}
}

const serverRun = `[{"id":null,"sessionId":"abc","pid":51234,"kind":"interactive","status":"idle"}]`

func withPage(f *fake, page string) Jumper {
	j := jumper(f)
	j.Page = func(pid int) string {
		if pid != 51234 {
			return ""
		}
		return page
	}
	return j
}

// A session a Remote Control server runs has no terminal and no id to attach to; it is used on claude.ai.
func TestJumpOpensTheClaudePageOfASessionRunByRemoteControl(t *testing.T) {
	const page = "https://claude.ai/code/session_01AbC"
	for name, claude := range map[string]string{"listed without an id": serverRun, "not listed": `[]`, "no answer": ``} {
		f := &fake{replies: map[string]string{"ps": "??\n", "claude": claude}}
		text, err := withPage(f, page).Jump(context.Background(), Session{Host: "laptop", PID: 51234, ID: "abc"})
		if err != nil || text != "It has no terminal, so its page on claude.ai was opened." {
			t.Fatalf("%s: got %q, %v", name, text, err)
		}
		if c := f.ran("open"); len(c) != 1 || strings.Join(c[0].args, " ") != page || len(f.ran("osascript")) != 0 {
			t.Fatalf("%s: calls %v", name, f.calls)
		}
	}
}

func TestJumpPrefersAttachToTheClaudePage(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "??", "claude": `[{"id":"k3x9q2","sessionId":"abc","pid":51234}]`}}
	text, err := withPage(f, "https://claude.ai/code/session_01AbC").Jump(context.Background(), Session{Host: "laptop", PID: 51234, ID: "abc"})
	if err != nil || text != "Opened it in a new Terminal window with claude attach." || len(f.ran("open")) != 0 {
		t.Fatalf("got %q, %v, calls %v", text, err, f.calls)
	}
}

func TestJumpNamesTheClaudePageItCannotOpen(t *testing.T) {
	const page = "https://claude.ai/code/session_01AbC"
	for name, fail := range map[string]error{"no open command": notInstalled(t), "open refuses": errors.New("exit status 1")} {
		f := &fake{replies: map[string]string{"ps": "?", "claude": serverRun}, fails: map[string]error{"open": fail}}
		text, err := withPage(f, page).Jump(context.Background(), Session{Host: "laptop", PID: 51234, ID: "abc"})
		if err == nil || err.Error() != "It has no terminal: open "+page+" in a browser." || text != "" {
			t.Errorf("%s: got %q, %v", name, text, err)
		}
	}
}

func TestJumpNeverAsksForAPageWhenTheSessionHasATerminal(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "ttys009", "osascript": "found"}}
	if _, err := withPage(f, "https://claude.ai/code/session_01AbC").Jump(context.Background(), Session{Host: "laptop", PID: 51234, ID: "abc"}); err != nil || len(f.ran("open")) != 0 {
		t.Fatalf("got %v, calls %v", err, f.calls)
	}
}

// Codex has no attach: a thread whose process has no terminal says so, and Claude Code is never asked about it.
func TestJumpTellsACodexSessionWithoutATerminal(t *testing.T) {
	f := &fake{replies: map[string]string{"ps": "??", "claude": agents}}
	_, err := jumper(f).Jump(context.Background(), Session{Engine: "Codex", Host: "laptop", PID: 5058, ID: "abc"})
	if err == nil || err.Error() != "It runs without a terminal, so there is no tab to bring forward." ||
		len(f.ran("claude")) != 0 || len(f.ran("osascript")) != 0 {
		t.Fatalf("got %v, calls %v", err, f.calls)
	}
}

// Start opens a new Terminal window in the folder and starts the agent there. The folder reaches the script as an
// argument, quoted by AppleScript; the program is one of two fixed names, never text from outside.
func TestStartOpensANewWindowInTheFolder(t *testing.T) {
	for engine, program := range map[string]string{"Claude Code": "claude", "Codex": "codex"} {
		f := &fake{}
		folder := "/home/someone/src/it's notes"
		text, err := jumper(f).Start(context.Background(), folder, engine)
		if err != nil || text != "Opened "+engine+" in a new Terminal window." {
			t.Fatalf("%s: got %q, %v", engine, text, err)
		}
		osa := f.ran("osascript")
		if len(f.calls) != 1 || len(osa) != 1 {
			t.Fatalf("%s: calls %v", engine, f.calls)
		}
		args := osa[0].args
		if len(args) < 2 || args[len(args)-2] != folder || args[len(args)-1] != program {
			t.Fatalf("%s: the folder and program are not the arguments: %v", engine, args)
		}
		script := strings.Join(args[:len(args)-2], "\n")
		if strings.Contains(script, "someone") || strings.Contains(script, program+`"`) {
			t.Errorf("%s: a value was pasted into the script:\n%s", engine, script)
		}
		for _, want := range []string{"on run argv", "do script", "quoted form of (item 1 of argv)", "item 2 of argv", "activate"} {
			if !strings.Contains(script, want) {
				t.Errorf("%s: script lacks %q:\n%s", engine, want, script)
			}
		}
	}
}

func TestStartRefusesWithoutRunningAnything(t *testing.T) {
	for name, tc := range map[string]struct{ folder, engine, want string }{
		"no folder":       {"", "Claude Code", "Its folder is not on this computer."},
		"relative folder": {"src/notes", "Codex", "Its folder is not on this computer."},
		"other engine":    {"/home/someone/src/notes", "rm -rf", "It starts Claude Code or Codex only."},
	} {
		f := &fake{}
		text, err := jumper(f).Start(context.Background(), tc.folder, tc.engine)
		if err == nil || err.Error() != tc.want || text != "" || len(f.calls) != 0 {
			t.Errorf("%s: got %q, %v, calls %v", name, text, err, f.calls)
		}
	}
}

func TestStartWhenTerminalRefuses(t *testing.T) {
	f := &fake{fails: map[string]error{"osascript": errors.New("execution error: Not authorized to send Apple events to Terminal. (-1743)")}}
	_, err := jumper(f).Start(context.Background(), "/home/someone/src/notes", "Codex")
	if err == nil || err.Error() != "Terminal did not answer: macOS may need you to allow Automation for Terminal." {
		t.Fatalf("got %v", err)
	}
}

// notInstalled is the error os/exec gives for a program this computer does not have, as Linux has no osascript.
func notInstalled(t *testing.T) error {
	t.Helper()
	_, err := exec.Command("no-such-program-1mb-hq").Output()
	if err == nil {
		t.Fatal("no-such-program-1mb-hq ran")
	}
	return err
}

const macOnly = "The board opens and finds Terminal windows on macOS only."

// The archives and the cask install on Linux too, where there is no Terminal app: o says so, and never sends the
// person to a macOS permission.
func TestStartWithoutTheTerminalAppSaysSo(t *testing.T) {
	f := &fake{fails: map[string]error{"osascript": notInstalled(t)}}
	text, err := jumper(f).Start(context.Background(), "/home/someone/src/notes", "Claude Code")
	if err == nil || err.Error() != macOnly || text != "" {
		t.Fatalf("got %q, %v", text, err)
	}
}

// Linux's ps names a terminal pts/3 or tty1, and prints one question mark for a process without one.
func TestJumpWithoutTheTerminalAppSaysSo(t *testing.T) {
	for name, tc := range map[string]struct{ engine, tty, want string }{
		"a terminal window":            {"Claude Code", "pts/3\n", macOnly},
		"a Codex terminal window":      {"Codex", "pts/12\n", macOnly},
		"the console":                  {"Claude Code", "tty1\n", macOnly},
		"a background session":         {"Claude Code", "?\n", macOnly},
		"a Codex without a terminal":   {"Codex", "?\n", "It runs without a terminal, so there is no tab to bring forward."},
		"a terminal with an odd name":  {"Claude Code", "pts/3; say hi\n", "Its terminal is not one the board can find."},
		"a terminal outside its place": {"Claude Code", "pts/../3\n", "Its terminal is not one the board can find."},
	} {
		f := &fake{replies: map[string]string{"ps": tc.tty, "claude": agents}, fails: map[string]error{"osascript": notInstalled(t)}}
		text, err := jumper(f).Jump(context.Background(), Session{Engine: tc.engine, Host: "laptop", PID: 4936, ID: "abc"})
		if err == nil || err.Error() != tc.want || text != "" {
			t.Errorf("%s: got %q, %v, want %q", name, text, err, tc.want)
		}
	}
}
