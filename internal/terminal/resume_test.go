package terminal

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

const resumeID = "01234567-89ab-cdef-0123-456789abcdef"

func TestResumePassesTheFolderAndIDAsQuotedScriptArguments(t *testing.T) {
	f := &fake{}
	folder := "/home/someone/src/it's notes; $(false)"
	text, err := jumper(f).Resume(context.Background(), folder, resumeID)
	if err != nil || text != "Opened it in a new Terminal window." {
		t.Fatalf("got %q, %v", text, err)
	}
	want := []call{{"osascript", []string{
		"-e", `on run argv`,
		"-e", `tell application "Terminal"`,
		"-e", `do script "cd " & quoted form of (item 1 of argv) & " && claude --resume " & quoted form of (item 2 of argv)`,
		"-e", `activate`,
		"-e", `end tell`,
		"-e", `end run`,
		folder, resumeID,
	}}}
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls: %#v", f.calls)
	}
}

func TestResumeRefusesInvalidFoldersAndSessionIDsWithoutRunningAnything(t *testing.T) {
	for _, tc := range []struct{ folder, id string }{
		{"", resumeID}, {"relative/notes", resumeID},
		{"/w/tools/notes", ""}, {"/w/tools/notes", "01234567-89AB-cdef-0123-456789abcdef"},
		{"/w/tools/notes", "0123456789ab-cdef-0123-456789abcdef"},
		{"/w/tools/notes", "01234567-89ab-cdef-0123-456789abcdeg"},
		{"/w/tools/notes", resumeID + "\n"}, {"/w/tools/notes", resumeID + "; false"},
		{"/w/tools/notes", "--help"},
	} {
		f := &fake{}
		text, err := jumper(f).Resume(context.Background(), tc.folder, tc.id)
		if err == nil || err.Error() == "" || text != "" || len(f.calls) != 0 {
			t.Fatalf("folder %q id %q: %q, %v, calls %v", tc.folder, tc.id, text, err, f.calls)
		}
	}
}

func TestResumeReturnsTheTerminalError(t *testing.T) {
	f := &fake{fails: map[string]error{"osascript": errors.New("execution error")}}
	text, err := jumper(f).Resume(context.Background(), "/w/tools/notes", resumeID)
	if text != "" || err == nil || err.Error() != "Terminal did not answer: macOS may need you to allow Automation for Terminal." || len(f.calls) != 1 {
		t.Fatalf("got %q, %v, calls %v", text, err, f.calls)
	}
}
