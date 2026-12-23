package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCleanupWiringIsInteractiveAndLocalAndTrashReceivesArguments(t *testing.T) {
	home := t.TempDir()
	project := filepath.Join(home, "code", "tools", "invented notes")
	claude := filepath.Join(home, "invented claude")
	id := "12345678-1234-5678-9abc-123456789abc"
	transcript := filepath.Join(claude, "projects", "-notes", id+".jsonl")
	folder := strings.TrimSuffix(transcript, ".jsonl")
	for _, dir := range []string{project, folder} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(project, "PLAN.md"), []byte("# Invented plan"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(transcript, []byte(fmt.Sprintf("{\"cwd\":%q}\n", project)), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-9 * 24 * time.Hour)
	if err := os.Chtimes(transcript, old, old); err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name != "/usr/bin/trash" {
			return nil, exitError(128)
		}
		calls = append(calls, append([]string{name}, args...))
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > time.Minute || time.Until(deadline) < 55*time.Second {
			t.Error("Trash lacks a 60 s timeout")
		}
		return []byte("invented Trash output"), errors.New("invented runner failure")
	}
	getenv := env(map[string]string{"CLAUDE_CONFIG_DIR": claude})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := wire(ctx, settings{roots: []string{filepath.Join(home, "code")}}, getenv, home, run)
	if w.listOld == nil || w.moveOld == nil || len(calls) != 0 {
		t.Fatal("cleanup missing or ran while wiring")
	}
	list, err := w.listOld(project)
	if err != nil || len(list) != 1 || list[0].ID != id || list[0].Bytes == 0 {
		t.Fatalf("list: %+v %v", list, err)
	}
	result := w.moveOld(context.Background(), project, []string{id})
	if !reflect.DeepEqual(calls, [][]string{{"/usr/bin/trash", transcript, folder}}) {
		t.Fatalf("runner arguments: %v", calls)
	}
	if result.Sessions != 0 || len(result.Failed) != 1 || !strings.Contains(result.Failed[0], "invented runner failure") || !strings.Contains(result.Failed[0], "invented Trash output") {
		t.Fatalf("lost runner error/output: %+v", result)
	}
	cancel() // remote mode must not start a network request
	for _, s := range []settings{{url: "https://board.example.com"}, {frame: "80x24"}, {url: "https://board.example.com", frame: "80x24"}} {
		other := wire(ctx, s, getenv, home, run)
		if other.listOld != nil || other.moveOld != nil {
			t.Fatal("remote or frame mode has cleanup")
		}
	}
}

func TestCleanupHasNoCommandLineEntryPoint(t *testing.T) {
	home := t.TempDir()
	for _, args := range [][]string{{"-cleanup"}, {"-delete"}, {"cleanup"}, {"delete"}} {
		if _, err := parseSettings(args, env(nil), home, home, io.Discard); err == nil {
			t.Fatalf("accepted cleanup entry point %v", args)
		}
	}
}
