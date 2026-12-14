package ui

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/local"
	"github.com/onembyte/1mb-hq/internal/shot"
)

// The README's screenshots: an invented computer read by the local source, drawn by the board, saved as SVG.
// Regenerate them with: go test ./internal/ui -run TestScreens -update
var update = flag.Bool("update", false, "rewrite the screenshots in docs/screens")

var demoNow = time.Date(2026, 12, 5, 10, 41, 0, 0, time.UTC)

const demoTable = "## Steps\n\n| # | Step | Done when | Status |\n|---|---|---|---|\n"

func demoFile(text string, at time.Time) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(text), ModTime: at}
}

func demoManifest(name, category, status, summary string) *fstest.MapFile {
	return demoFile(fmt.Sprintf("name: %s\ncategory: %s\nstatus: %s\nsummary: %s\ntest: go test ./...\n", name, category, status, summary), demoNow)
}

func demoDecisions(n int) *fstest.MapFile {
	text := "# Decisions\n"
	for i := 1; i <= n; i++ {
		text += fmt.Sprintf("\n## D-%03d: A choice\n\n- Who and when: Sam, 2026-12-0%d\n- What: a choice.\n- Why: a reason.\n- Rejected: none.\n- Supersedes: none.\n", i, i)
	}
	return demoFile(text, demoNow)
}

// demoDisk is someone's computer: five projects under ~/code, two live Claude Code sessions, a Codex thread, and
// the limit readings. Everything in it is invented.
func demoDisk() fstest.MapFS {
	ms := func(t time.Time) int64 { return t.UnixMilli() }
	at := func(d time.Duration) string { return demoNow.Add(-d).Format(time.RFC3339) }
	code := "home/someone/code/"
	claude := "home/someone/.claude/"
	return fstest.MapFS{
		code + "tools/notes/project.yaml": demoManifest("notes", "tools", "active", "A notes app with search"),
		code + "tools/notes/PLAN.md": demoFile("# Plan: notes\n\n"+demoTable+
			"| 1 | Write the parser | it parses every sample | done 2026-12-01 |\n"+
			"| 2 | Add search | a query finds the note | done 2026-12-03 |\n"+
			"| 3 | Deploy to the staging box **(ask)** | the box serves /health | todo |\n"+
			"| 4 | Tell the first users | a note is out | todo |\n", demoNow),
		code + "tools/notes/DECISIONS.md": demoDecisions(3),
		code + "tools/cli/project.yaml":   demoManifest("cli", "tools", "active", "The command line for notes"),
		code + "tools/cli/PLAN.md": demoFile(demoTable+
			"| 1 | Choose the flag style | the help reads well | done 2026-12-02 |\n"+
			"| 2 | Drop the old config format **(ask)** | old files are refused with a hint | todo |\n"+
			"| 3 | Shell completion | tab completes the commands | todo |\n", demoNow),
		code + "tools/cli/DECISIONS.md": demoDecisions(2),
		code + "web/shop/project.yaml":  demoManifest("shop", "web", "active", "A small online shop"),
		code + "web/shop/PLAN.md": demoFile(demoTable+
			"| 1 | Cart page | tests pass | done 2026-11-28 |\n"+
			"| 2 | Checkout flow | an order goes through | doing |\n"+
			"| 3 | Switch payments to the new provider **(ask)** | a test payment clears | todo |\n", demoNow),
		code + "ops/backups/project.yaml": demoManifest("backups", "ops", "active", "Nightly copies of the shop data"),
		code + "ops/backups/PLAN.md": demoFile(demoTable+
			"| 1 | Nightly copy | a dated copy exists | done 2026-11-20 |\n"+
			"| 2 | Restore drill | a restore works end to end | blocked: waits on a spare disk |\n", demoNow),
		code + "archive/old-site/project.yaml": demoManifest("old-site", "archive", "archived", "The first site"),

		claude + "sessions/4101.json": demoFile(fmt.Sprintf(`{"pid":4101,"sessionId":"s-notes","name":"notes","cwd":"/home/someone/code/tools/notes","status":"busy","statusUpdatedAt":%d,"startedAt":%d,"kind":"interactive"}`,
			ms(demoNow.Add(-4*time.Minute)), ms(demoNow.Add(-50*time.Minute))), demoNow),
		claude + "sessions/4102.json": demoFile(fmt.Sprintf(`{"pid":4102,"sessionId":"s-shop","name":"shop","cwd":"/home/someone/code/web/shop","status":"idle","statusUpdatedAt":%d,"startedAt":%d,"kind":"interactive"}`,
			ms(demoNow.Add(-12*time.Minute)), ms(demoNow.Add(-2*time.Hour))), demoNow),
		claude + "projects/-home-someone-code-tools-notes/s-notes.jsonl": demoFile(fmt.Sprintf(
			`{"type":"user","timestamp":"%s","cwd":"/home/someone/code/tools/notes","message":{"content":"invented"}}
{"type":"ai-title","aiTitle":"Search ranking"}
{"type":"assistant","timestamp":"%s","message":{"model":"claude-opus-5-5","usage":{"input_tokens":182000,"output_tokens":24000},"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"invented"}}]}}
`, at(48*time.Minute), at(4*time.Minute)), demoNow),
		claude + "projects/-home-someone-code-web-shop/s-shop.jsonl": demoFile(fmt.Sprintf(
			`{"type":"user","timestamp":"%s","cwd":"/home/someone/code/web/shop","message":{"content":"invented"}}
{"type":"ai-title","aiTitle":"Checkout flow"}
{"type":"assistant","timestamp":"%s","message":{"model":"claude-sonnet-5-5","usage":{"input_tokens":96000,"output_tokens":15000},"content":[{"type":"text","text":"invented"}]}}
{"type":"system","subtype":"turn_duration","timestamp":"%s"}
`, at(115*time.Minute), at(13*time.Minute), at(12*time.Minute)), demoNow),
		claude + "projects/-home-someone-code-tools-cli/s-cli.jsonl": demoFile(fmt.Sprintf(
			`{"type":"user","timestamp":"%s","cwd":"/home/someone/code/tools/cli","message":{"content":"invented"}}
{"type":"ai-title","aiTitle":"Flag style"}
{"type":"assistant","timestamp":"%s","message":{"model":"claude-sonnet-5-5","usage":{"input_tokens":64000,"output_tokens":9000},"content":[{"type":"text","text":"invented"}]}}
`, at(26*time.Hour), at(25*time.Hour)), demoNow.Add(-25*time.Hour)),
		claude + "rate-limits.json": demoFile(fmt.Sprintf(`{"read":"%s","five_hour":{"used_percentage":38,"resets_at":%d},"seven_day":{"used_percentage":21,"resets_at":%d}}`,
			demoNow.Add(-2*time.Minute).Format("2006-01-02T15:04:05"), demoNow.Add(3*time.Hour).Unix(), demoNow.Add(4*24*time.Hour).Unix()), demoNow),

		"home/someone/.codex/sessions/2026/12/05/rollout-2026-12-05T10-20-00-th-cli.jsonl": demoFile(fmt.Sprintf(
			`{"timestamp":"%s","type":"session_meta","payload":{"id":"th-cli","originator":"codex_exec","source":"exec","cwd":"/home/someone/code/tools/cli"}}
{"timestamp":"%s","type":"turn_context","payload":{"cwd":"/home/someone/code/tools/cli","model":"gpt-6-sol"}}
{"timestamp":"%s","type":"event_msg","payload":{"type":"task_started"}}
{"timestamp":"%s","type":"token_usage_record","payload":{"usage":{"input_tokens":41000,"output_tokens":5200}}}
{"timestamp":"%s","type":"event_msg","payload":{"type":"token_count","rate_limits":{"plan_type":"plus","primary":{"used_percent":12.0,"window_minutes":300,"resets_at":%d},"secondary":{"used_percent":30.0,"window_minutes":10080,"resets_at":%d}}}}
{"timestamp":"%s","type":"event_msg","payload":{"type":"task_complete","last_agent_message":"invented"}}
`, at(21*time.Minute), at(21*time.Minute), at(21*time.Minute), at(9*time.Minute), at(9*time.Minute), demoNow.Add(2*time.Hour).Unix(), demoNow.Add(5*24*time.Hour).Unix(), at(8*time.Minute)), demoNow.Add(-8*time.Minute)),
		"home/someone/.codex/session_index.jsonl": demoFile(`{"id":"th-cli","thread_name":"Config migration","updated_at":"2026-12-05T10:33:00Z"}`, demoNow),
	}
}

func demoGit(dir string) (board.CodeHealth, string, bool) {
	switch filepath.Base(dir) {
	case "notes":
		return board.CodeHealth{Branch: "main", Dirty: 2, Ahead: 1, Upstream: true, Remote: true, LastCommit: "2026-12-05"}, "github.com/someone/notes", true
	case "cli":
		return board.CodeHealth{Branch: "main", Upstream: true, Remote: true, LastCommit: "2026-12-04"}, "github.com/someone/cli", true
	case "shop":
		return board.CodeHealth{Branch: "checkout", Dirty: 5, Upstream: true, Remote: true, LastCommit: "2026-12-05"}, "github.com/someone/shop", true
	case "backups":
		return board.CodeHealth{Branch: "main", LastCommit: "2026-11-20"}, "", true
	}
	return board.CodeHealth{}, "", false
}

func TestScreens(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	// The board shows times in the computer's zone; the pictures must not depend on where they are made.
	zone := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = zone })
	disk, roots := demoDisk(), []string{"home/someone/code"}
	source := local.Source{FS: disk, Roots: roots, Git: demoGit, Now: func() time.Time { return demoNow },
		Agents: local.Agents{ClaudeHome: "home/someone/.claude", CodexHome: "home/someone/.codex", Host: "laptop", Days: 7,
			Alive: func(pid int) bool { return pid == 4101 || pid == 4102 }}}
	answers := local.Answers{FS: disk, Roots: roots, Who: "Sam", Now: func() time.Time { return demoNow },
		Append: func(string, []byte) error { t.Fatal("a screenshot wrote an answer"); return nil }}
	feed, err := source.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	start := NewModel(func(context.Context) (board.Feed, error) { return feed, nil }, time.Minute, answers.Send).
		WithPreview(answers.Preview).WithLocal()
	next, _ := start.Update(tea.WindowSizeMsg{Width: 160, Height: 42})
	next, _ = next.(Model).Update(readMsg{feed: feed, at: demoNow})
	start = next.(Model)

	keys := func(m Model, names ...string) Model {
		for _, name := range names {
			var cmd tea.Cmd
			m, cmd = press(m, name)
			if msg, ok := runIf(cmd).(previewMsg); ok {
				next, _ := m.Update(msg)
				m = next.(Model)
			}
		}
		return m
	}
	style := shot.Style{Background: "#1a1724", Foreground: violet["text"]}
	pictures := map[string]string{}
	frames := map[string]string{}
	for _, s := range []struct {
		name string
		keys []string
	}{
		{"overview", nil},
		{"sessions", []string{"right"}},
		{"tasks", []string{"right", "right"}},
		{"usage", []string{"left"}},
		{"projects", []string{"left", "left"}},
		{"confirm", []string{"a", "enter", "enter"}},
	} {
		frames[s.name] = keys(start, s.keys...).View().Content
		pictures[s.name] = shot.SVG(frames[s.name], style)
	}
	// The tour: the views in the order a first look takes them, three seconds each.
	var tour []string
	for _, name := range []string{"overview", "sessions", "tasks", "confirm", "usage", "projects"} {
		tour = append(tour, frames[name])
	}
	pictures["tour"] = shot.Tour(tour, style, 3*time.Second)
	for name, svg := range pictures {
		file := filepath.Join("..", "..", "docs", "screens", name+".svg")
		if *update {
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(svg), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if saved, err := os.ReadFile(file); err != nil || string(saved) != svg {
			t.Errorf("docs/screens/%s.svg is out of date: run go test ./internal/ui -run TestScreens -update", name)
		}
	}
}

// runIf runs a command that answers at once, such as a preview; a timer or nothing gives nil.
func runIf(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}
	out := make(chan tea.Msg, 1)
	go func() { out <- cmd() }()
	select {
	case msg := <-out:
		return msg
	case <-time.After(200 * time.Millisecond):
		return nil
	}
}
