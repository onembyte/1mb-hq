// Package terminal brings a live session's Terminal tab to the front.
// It never types into a session and never sends one a message: the scripts only select a tab or open
// `claude attach` in a new window. Every value reaches AppleScript as an argument, never pasted into a script.
package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// Jumper finds sessions on this computer; Host is the name the board gives this computer's sessions.
type Jumper struct {
	Host string
	Run  Run
}

var (
	ttyName  = regexp.MustCompile(`^ttys?[0-9]+$`)
	attachID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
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

// Jump brings the session forward and returns a sentence saying what happened; an error is a sentence too.
func (j Jumper) Jump(ctx context.Context, s Session) (string, error) {
	if s.Host != "" && s.Host != j.Host {
		return "", fmt.Errorf("It runs on %s, not on this computer.", s.Host)
	}
	if s.PID <= 0 {
		return "", errors.New("It has no process on this Mac to find.")
	}
	out, err := j.Run(ctx, "ps", "-o", "tty=", "-p", strconv.Itoa(s.PID))
	tty := strings.TrimSpace(string(out))
	if err != nil || tty == "" {
		return "", errors.New("It is no longer running.")
	}
	if tty == "??" {
		if s.Engine == "Codex" {
			return "", errors.New("It runs without a terminal, so there is no tab to bring forward.")
		}
		return j.attach(ctx, s.PID, s.ID)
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

func (j Jumper) attach(ctx context.Context, pid int, session string) (string, error) {
	missing := errors.New("It runs in the background and Claude Code does not list it: open it with claude attach.")
	out, err := j.Run(ctx, "claude", "agents", "--json")
	if err != nil {
		return "", missing
	}
	var listed []struct {
		ID        string `json:"id"`
		SessionID string `json:"sessionId"`
		PID       int    `json:"pid"`
	}
	if json.Unmarshal(out, &listed) != nil {
		return "", missing
	}
	id := ""
	for _, s := range listed {
		if (session != "" && s.SessionID == session) || s.PID == pid {
			id = s.ID
			break
		}
	}
	if !attachID.MatchString(id) {
		return "", missing
	}
	if _, err := j.osascript(ctx, attachScript, id); err != nil {
		return "", err
	}
	return "Opened it in a new Terminal window with claude attach.", nil
}

func (j Jumper) osascript(ctx context.Context, script []string, arg string) ([]byte, error) {
	args := make([]string, 0, 2*len(script)+1)
	for _, l := range script {
		args = append(args, "-e", l)
	}
	out, err := j.Run(ctx, "osascript", append(args, arg)...)
	if err != nil {
		return nil, errors.New("Terminal did not answer: macOS may need you to allow Automation for Terminal.")
	}
	return out, nil
}
