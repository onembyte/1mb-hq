package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSearchIsWiredOnlyForInteractiveLocalSource(t *testing.T) {
	home := t.TempDir()
	claude := filepath.Join(home, "invented-claude")
	folder := filepath.Join(claude, "projects", "-w-tools-notes")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	text := `{"type":"user","timestamp":"2026-12-05T11:00:00Z","cwd":"/w/tools/notes","message":{"content":"invented wiring needle"}}` + "\n"
	if err := os.WriteFile(filepath.Join(folder, "s-notes.jsonl"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	getenv := env(map[string]string{"CLAUDE_CONFIG_DIR": claude})
	run := func(context.Context, string, ...string) ([]byte, error) { return nil, exitError(128) }
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the remote stream must never try the network
	w := wire(ctx, settings{roots: []string{home}}, getenv, home, run)
	if w.search == nil {
		t.Fatal("interactive local source has no search")
	}
	if w.conversation == nil {
		t.Fatal("interactive local source has no conversation lookup")
	}
	if _, ok := w.conversation("-w-tools-notes", "s-notes"); ok {
		t.Fatal("conversation lookup read text before Search")
	}
	first := w.search("needle", 50)
	if !first.Reading || first.Read != 0 {
		t.Fatal("wiring read text before Search")
	}
	deadline := time.After(3 * time.Second)
	for {
		result := w.search("needle", 50)
		if !result.Reading {
			if result.Matches != 1 || result.Hits[0].Project != "notes" {
				t.Fatal("search did not use the configured Claude home")
			}
			c, ok := w.conversation(result.Hits[0].Folder, result.Hits[0].ID)
			if !ok || c.Title != result.Hits[0].Title || c.Project != "notes" || len(c.Messages) != 1 || c.Messages[0].Text != "invented wiring needle" {
				t.Fatal("reader and Search were not wired to the same configured index")
			}
			break
		}
		select {
		case <-deadline:
			t.Fatal("wired index did not finish")
		case <-time.After(time.Millisecond):
		}
	}
	for _, s := range []settings{
		{url: "https://board.example.com", roots: []string{home}},
		{frame: "80x24", roots: []string{home}},
		{url: "https://board.example.com", frame: "80x24", roots: []string{home}},
	} {
		other := wire(ctx, s, getenv, home, run)
		if other.search != nil || other.conversation != nil {
			t.Fatal("remote or printed frame constructed a search index or conversation lookup")
		}
	}
}
