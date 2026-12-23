// Package terminal brings a live session's Terminal tab to the front, or opens the claude.ai page of one without a
// terminal.
// When the person asks, it also opens a new Terminal window that starts Claude Code or Codex in a project's folder.
// It never types into a running session or sends one a message. Every value reaches AppleScript as an argument,
// never pasted into a script.
package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Run runs a program and returns its standard output; cmd/hq passes os/exec, tests pass a fake.
type Run func(ctx context.Context, name string, args ...string) ([]byte, error)

// Session identifies where a session runs. Engine is the board's engine name, "Claude Code" or "Codex"; ID is the
// session or thread id.
type Session struct {
	Engine, Host, ID string
	PID              int
}

// Jumper finds sessions on this computer; Host is the name the board gives this computer's sessions. Page gives the
// claude.ai address of the Claude Code session with that pid, empty when it has none; it may be nil.
type Jumper struct {
	Host string
	Run  Run
	Page func(pid int) string
}

var (
	ttyName         = regexp.MustCompile(`^(ttys?|pts/)[0-9]+$`) // ttys009 on macOS; pts/3 or tty1 on Linux
	attachID        = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	resumeIDPattern = regexp.MustCompile(`\A[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\z`)
)

// focusScript selects the tab whose tty is argv 1, raises its window and brings Terminal forward. Some Terminal
// windows have no tabs (asking for them errors), so the search skips those and selects only after.
var focusScript = []string{
	`on run argv`,
	`set ttyPath to item 1 of argv`,
	`tell application "Terminal"`,
	`set winID to missing value`,
	`set n to 0`,
	`repeat with w in windows`,
	`try`,
	`set k to 0`,
	`repeat with t in tabs of w`,
	`set k to k + 1`,
	`if tty of t is ttyPath then`,
	`set winID to id of w`,
	`set n to k`,
	`exit repeat`,
	`end if`,
	`end repeat`,
	`end try`,
	`if winID is not missing value then exit repeat`,
	`end repeat`,
	`if winID is missing value then return "missing"`,
	`set win to window id winID`,
	`set miniaturized of win to false`,
	`set selected tab of win to tab n of win`,
	`set index of win to 1`,
	`activate`,
	`return "found"`,
	`end tell`,
	`end run`,
}

// attachScript opens a new Terminal window running `claude attach` on the short id in argv 1.
var attachScript = []string{
	`on run argv`,
	`tell application "Terminal"`,
	`do script "claude attach " & quoted form of (item 1 of argv)`,
	`activate`,
	`end tell`,
	`end run`,
}

// startScript opens a new Terminal window in the folder in argv 1, running the program in argv 2.
// The program is safe to join because Start takes it only from a fixed map.
var startScript = []string{
	`on run argv`,
	`tell application "Terminal"`,
	`do script "cd " & quoted form of (item 1 of argv) & " && " & (item 2 of argv)`,
	`activate`,
	`end tell`,
	`end run`,
}

var resumeScript = []string{
	`on run argv`,
	`tell application "Terminal"`,
	`do script "cd " & quoted form of (item 1 of argv) & " && claude --resume " & quoted form of (item 2 of argv)`,
	`activate`,
	`end tell`,
	`end run`,
}

// Resume opens a new Terminal window for a Claude Code session that is no longer running.
func (j Jumper) Resume(ctx context.Context, folder, id string) (string, error) {
	if folder == "" || !filepath.IsAbs(folder) {
		return "", errors.New("Its folder is not on this computer.")
	}
	if !resumeIDPattern.MatchString(id) {
		return "", errors.New("It has no valid Claude Code session id to resume.")
	}
	if _, err := j.osascript(ctx, resumeScript, folder, id); err != nil {
		return "", err
	}
	return "Opened it in a new Terminal window.", nil
}

// Start opens a new Terminal window running the chosen agent in the project's folder.
func (j Jumper) Start(ctx context.Context, folder, engine string) (string, error) {
	if folder == "" || !filepath.IsAbs(folder) {
		return "", errors.New("Its folder is not on this computer.")
	}
	program, ok := map[string]string{"Claude Code": "claude", "Codex": "codex"}[engine]
	if !ok {
		return "", errors.New("It starts Claude Code or Codex only.")
	}
	if _, err := j.osascript(ctx, startScript, folder, program); err != nil {
		return "", err
	}
	return "Opened " + engine + " in a new Terminal window.", nil
}

// Jump brings the session forward and returns a sentence saying what happened; an error is a sentence too.
func (j Jumper) Jump(ctx context.Context, s Session) (string, error) {
	if s.Host != "" && s.Host != j.Host {
		return "", fmt.Errorf("It runs on %s, not on this computer.", s.Host)
	}
	if s.PID <= 0 {
		return "", errors.New("It has no process on this computer to find.")
	}
	out, err := j.Run(ctx, "ps", "-o", "tty=", "-p", strconv.Itoa(s.PID))
	tty := strings.TrimSpace(string(out))
	if err != nil || tty == "" {
		return "", errors.New("It is no longer running.")
	}
	if tty == "??" || tty == "?" { // no terminal: macOS's ps prints two marks, Linux's one
		if s.Engine == "Codex" {
			return "", errors.New("It runs without a terminal, so there is no tab to bring forward.")
		}
		if id := j.attachable(ctx, s.PID, s.ID); id != "" {
			return j.attach(ctx, id)
		}
		return j.openPage(ctx, s.PID)
	}
	if !ttyName.MatchString(tty) {
		return "", errors.New("Its terminal is not one the board can find.")
	}
	out, err = j.osascript(ctx, focusScript, "/dev/"+tty)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(out)) != "found" {
		return "", fmt.Errorf("It is not in a Terminal tab (it runs on %s).", tty)
	}
	return "Brought its Terminal tab to the front.", nil
}

// attachable is the id claude attach takes for a background session, empty when Claude Code gives it none.
func (j Jumper) attachable(ctx context.Context, pid int, session string) string {
	out, err := j.Run(ctx, "claude", "agents", "--json")
	if err != nil {
		return ""
	}
	var listed []struct {
		ID        string `json:"id"`
		SessionID string `json:"sessionId"`
		PID       int    `json:"pid"`
	}
	if json.Unmarshal(out, &listed) != nil {
		return ""
	}
	for _, s := range listed {
		if (session != "" && s.SessionID == session) || s.PID == pid {
			if attachID.MatchString(s.ID) {
				return s.ID
			}
			return ""
		}
	}
	return ""
}

func (j Jumper) attach(ctx context.Context, id string) (string, error) {
	if _, err := j.osascript(ctx, attachScript, id); err != nil {
		return "", err
	}
	return "Opened it in a new Terminal window with claude attach.", nil
}

// openPage opens a session a Remote Control server runs where it is used: its page on claude.ai.
func (j Jumper) openPage(ctx context.Context, pid int) (string, error) {
	page := ""
	if j.Page != nil {
		page = j.Page(pid)
	}
	if page == "" {
		return "", errors.New("It runs in the background and Claude Code does not list it: open it with claude attach.")
	}
	if _, err := j.Run(ctx, "open", page); err != nil {
		return "", fmt.Errorf("It has no terminal: open %s in a browser.", page)
	}
	return "It has no terminal, so its page on claude.ai was opened.", nil
}

func (j Jumper) osascript(ctx context.Context, script []string, args ...string) ([]byte, error) {
	commandArgs := make([]string, 0, 2*len(script)+len(args))
	for _, l := range script {
		commandArgs = append(commandArgs, "-e", l)
	}
	out, err := j.Run(ctx, "osascript", append(commandArgs, args...)...)
	if errors.Is(err, exec.ErrNotFound) { // Linux has no osascript, and no Terminal app to ask
		return nil, errors.New("The board opens and finds Terminal windows on macOS only.")
	}
	if err != nil {
		return nil, errors.New("Terminal did not answer: macOS may need you to allow Automation for Terminal.")
	}
	return out, nil
}
