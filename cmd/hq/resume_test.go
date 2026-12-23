package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/onembyte/1mb-hq/internal/terminal"
)

const resumeSessionID = "01234567-89ab-cdef-0123-456789abcdef"

type resumeJumperFake struct {
	jumps   []terminal.Session
	resumes [][2]string
	err     error
}

func (j *resumeJumperFake) Jump(_ context.Context, s terminal.Session) (string, error) {
	j.jumps = append(j.jumps, s)
	return "Found the running session.", j.err
}

func (j *resumeJumperFake) Resume(_ context.Context, folder, id string) (string, error) {
	j.resumes = append(j.resumes, [2]string{folder, id})
	return "Opened it in a new Terminal window.", j.err
}

func TestResumeChecksEveryCurrentRecordBeforeOpeningAnything(t *testing.T) {
	for _, tc := range []struct {
		name, record   string
		alive, running bool
	}{
		{"running", `{"pid":42,"sessionId":"` + resumeSessionID + `"}`, true, true},
		{"dead", `{"pid":42,"sessionId":"` + resumeSessionID + `"}`, false, false},
		{"another session", `{"pid":42,"sessionId":"fedcba98-7654-3210-fedc-ba9876543210"}`, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := fstest.MapFS{"a-invalid.json": {Data: []byte("invalid")}}
			j := &resumeJumperFake{}
			folderChecks := 0
			resume := newResume(home, "invented-laptop", func(pid int) bool {
				if pid != 42 {
					t.Errorf("checked pid %d", pid)
				}
				return tc.alive
			}, func(folder string) bool {
				folderChecks++
				if folder != "/w/tools/notes" {
					t.Errorf("checked folder %q", folder)
				}
				return true
			}, j)
			// Written after wiring: the last feed cannot decide whether it runs now.
			home["z-session.json"] = &fstest.MapFile{Data: []byte(tc.record)}
			cwd := "/w/tools/notes"
			if tc.running {
				cwd = ""
			}
			text, err := resume(context.Background(), resumeSessionID, cwd)
			if err != nil {
				t.Fatal(err)
			}
			if tc.running {
				want := []terminal.Session{{Engine: "Claude Code", Host: "invented-laptop", PID: 42, ID: resumeSessionID}}
				if !reflect.DeepEqual(j.jumps, want) || len(j.resumes) != 0 || folderChecks != 0 || text != "Found the running session." {
					t.Fatalf("jump %v, resume %v, folder checks %d, text %q", j.jumps, j.resumes, folderChecks, text)
				}
			} else if len(j.jumps) != 0 || !reflect.DeepEqual(j.resumes, [][2]string{{cwd, resumeSessionID}}) || text != "Opened it in a new Terminal window." {
				t.Fatalf("jump %v, resume %v, text %q", j.jumps, j.resumes, text)
			}
		})
	}
}

func TestResumeSaysWhyItsFolderCannotBeUsed(t *testing.T) {
	for _, tc := range []struct{ cwd, want string }{
		{"", "Claude Code did not record this session's folder, so it cannot be resumed here."},
		{"/w/tools/gone notes", "Its folder is gone: /w/tools/gone notes"},
	} {
		j := &resumeJumperFake{}
		resume := newResume(fstest.MapFS{}, "invented-laptop", func(int) bool { return false }, func(string) bool {
			if tc.cwd == "" {
				t.Error("checked an unrecorded folder")
			}
			return false
		}, j)
		text, err := resume(context.Background(), resumeSessionID, tc.cwd)
		if err == nil {
			if text != tc.want {
				t.Fatalf("got %q", text)
			}
		} else if err.Error() != tc.want {
			t.Fatal(err)
		}
		if len(j.jumps) != 0 || len(j.resumes) != 0 {
			t.Fatal("a refused resume opened something")
		}
	}
}

func TestResumeNeverFallsBackAfterAJumpError(t *testing.T) {
	want := errors.New("Its running tab could not be found.")
	j := &resumeJumperFake{err: want}
	home := fstest.MapFS{"record.json": {Data: []byte(`{"pid":42,"sessionId":"` + resumeSessionID + `"}`)}}
	resume := newResume(home, "invented-laptop", func(int) bool { return true }, func(string) bool { t.Fatal("checked folder after finding a running session"); return true }, j)
	_, err := resume(context.Background(), resumeSessionID, "/w/tools/notes")
	if !errors.Is(err, want) || len(j.jumps) != 1 || len(j.resumes) != 0 {
		t.Fatalf("got %v, %+v", err, j)
	}
}

func TestResumeWiringIsLocalAndUsesTheConfiguredSessionsFolder(t *testing.T) {
	home := t.TempDir()
	claude := filepath.Join(home, "invented-claude")
	sessions := filepath.Join(claude, "sessions")
	if err := os.MkdirAll(sessions, 0o755); err != nil {
		t.Fatal(err)
	}
	var programs []string
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		programs = append(programs, name)
		if name == "ps" {
			return []byte("ttys009"), nil
		}
		return []byte("found"), nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := wire(ctx, settings{roots: []string{home}, host: "invented-laptop"}, env(map[string]string{"CLAUDE_CONFIG_DIR": claude}), home, run)
	if w.resume == nil {
		t.Fatal("local source has no resume")
	}
	record := `{"pid":` + strconv.Itoa(os.Getpid()) + `,"sessionId":"` + resumeSessionID + `"}`
	if err := os.WriteFile(filepath.Join(sessions, "record.json"), []byte(record), 0o644); err != nil {
		t.Fatal(err)
	}
	programs = nil
	text, err := w.resume(context.Background(), resumeSessionID, "")
	if err != nil || text != "Brought its Terminal tab to the front." || !reflect.DeepEqual(programs, []string{"ps", "osascript"}) {
		t.Fatalf("got %q, %v, programs %v", text, err, programs)
	}
	remote := wire(ctx, settings{url: "https://board.example.com", frame: "80x24"}, env(nil), home, run)
	if remote.resume != nil {
		t.Fatal("a board address has resume")
	}
}
