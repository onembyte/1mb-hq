package local

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const cleanupHome = "home/someone/.claude"
const cleanupProject = "home/someone/code/tools/notes"

var cleanupNow = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

func cleanupID(n int) string { return fmt.Sprintf("%08x-1234-5678-9abc-123456789abc", n) }
func cleanupName(n int) string {
	return path.Join(cleanupHome, "projects", "-notes", cleanupID(n)+".jsonl")
}
func cleanupFile(text string, age time.Duration) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(text), ModTime: cleanupNow.Add(-age)}
}
func cleanupDisk() fstest.MapFS {
	return fstest.MapFS{
		cleanupProject + "/PLAN.md":             cleanupFile("# Invented plan", 0),
		cleanupProject + "/nested/PLAN.md":      cleanupFile("# Invented nested plan", 0),
		"home/someone/code/tools/other/PLAN.md": cleanupFile("# Another invented plan", 0),
	}
}
func cleanupOn(disk fs.FS) Cleanup {
	return Cleanup{FS: disk, ClaudeHome: cleanupHome, Roots: []string{"home/someone/code"},
		Alive: func(pid int) bool { return pid == 42 }, Now: func() time.Time { return cleanupNow }}
}
func cleanupRecord(cwd string) string { return fmt.Sprintf("{\"cwd\":%q}\n", cwd) }

func TestCleanupListsOnlyOldStoppedSessionsOfTheNearestProject(t *testing.T) {
	disk := cleanupDisk()
	for n := 1; n <= 10; n++ {
		disk[cleanupName(n)] = cleanupFile(cleanupRecord("/"+cleanupProject), 10*24*time.Hour)
	}
	disk[cleanupName(1)].ModTime = cleanupNow.Add(-20 * 24 * time.Hour)
	disk[strings.TrimSuffix(cleanupName(2), ".jsonl")+"/subagents/agent-old.jsonl"] = cleanupFile("invented", 8*24*time.Hour)
	disk[strings.TrimSuffix(cleanupName(3), ".jsonl")+"/deep/recent"] = cleanupFile("invented", 7*24*time.Hour+23*time.Hour)
	disk[cleanupName(4)].ModTime = cleanupNow.Add(-8 * 24 * time.Hour)
	disk[cleanupName(5)].ModTime = cleanupNow.Add(-7*24*time.Hour - 23*time.Hour)
	disk[cleanupHome+"/sessions/live.json"] = cleanupFile(fmt.Sprintf(`{"pid":42,"sessionId":%q}`, cleanupID(6)), 0)
	disk[cleanupHome+"/sessions/dead.json"] = cleanupFile(fmt.Sprintf(`{"pid":43,"sessionId":%q}`, cleanupID(7)), 0)
	disk[cleanupName(8)].Data = []byte(cleanupRecord("/" + cleanupProject + "/nested/src"))
	disk[cleanupName(9)].Data = []byte(cleanupRecord("/home/someone/code/tools/other"))
	disk[cleanupName(10)].Data = []byte("{\"type\":\"user\"}\n")
	for _, name := range []string{
		cleanupHome + "/projects/-notes/memory.jsonl", cleanupHome + "/projects/-notes/agent-odd.jsonl",
		cleanupHome + "/projects/-notes/AAAAAAAA-1234-5678-9abc-123456789abc.jsonl",
		cleanupHome + "/projects/-notes/memory/" + cleanupID(11) + ".jsonl",
		cleanupHome + "/projects/-notes/" + cleanupID(12) + "/subagents/" + cleanupID(13) + ".jsonl",
		cleanupHome + "/file-history/" + cleanupID(14) + ".jsonl",
	} {
		disk[name] = cleanupFile(cleanupRecord("/"+cleanupProject), 20*24*time.Hour)
	}
	c := cleanupOn(disk)
	got, err := c.List("/" + cleanupProject)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range got {
		ids = append(ids, s.ID)
	}
	want := []string{cleanupID(1), cleanupID(7), cleanupID(2), cleanupID(4)}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("listed %v, want %v", ids, want)
	}
	if got[2].LastUsed != cleanupNow.Add(-8*24*time.Hour) || got[2].Bytes != int64(len(disk[cleanupName(2)].Data)+len("invented")) {
		t.Fatalf("folder files not counted: %+v", got[2])
	}
	if !reflect.DeepEqual(got[2].paths, []string{cleanupName(2), strings.TrimSuffix(cleanupName(2), ".jsonl")}) {
		t.Fatalf("wrong move paths: %v", got[2].paths)
	}
	if got, err := c.List("/home/someone/outside/notes"); err != nil || len(got) != 0 {
		t.Fatalf("unknown project: %v, %v", got, err)
	}
	nested, err := c.List("/" + cleanupProject + "/nested")
	if err != nil || len(nested) != 1 || nested[0].ID != cleanupID(8) {
		t.Fatalf("nested project's own sessions: %v, %v", nested, err)
	}
}

func TestCleanupReadsTheFirstCWDWithinBothBounds(t *testing.T) {
	for name, text := range map[string]string{
		"first wins": cleanupRecord("/home/someone/code/tools/other") + cleanupRecord("/"+cleanupProject),
		"no cwd":     "{}\n",
		"line 257":   strings.Repeat("{}\n", 256) + cleanupRecord("/"+cleanupProject),
		"past 8 MB":  "{\"padding\":\"" + strings.Repeat("x", 8<<20) + "\"}\n" + cleanupRecord("/"+cleanupProject),
	} {
		t.Run(name, func(t *testing.T) {
			disk := cleanupDisk()
			disk[cleanupName(1)] = cleanupFile(text, 10*24*time.Hour)
			got, err := cleanupOn(disk).List("/" + cleanupProject)
			if err != nil || len(got) != 0 {
				t.Fatalf("listed outside bound: %v, %v", got, err)
			}
		})
	}
	for _, prefix := range []string{strings.Repeat("{}\n", 255), "bad json\n{}\n", "{\"padding\":\"" + strings.Repeat("x", 1<<20) + "\"}\n"} {
		disk := cleanupDisk()
		disk[cleanupName(1)] = cleanupFile(prefix+cleanupRecord("/"+cleanupProject), 10*24*time.Hour)
		got, err := cleanupOn(disk).List("/" + cleanupProject)
		if err != nil || len(got) != 1 {
			t.Fatalf("valid bounded cwd missed: %v, %v", got, err)
		}
	}
}

func cleanupTemp(t *testing.T) (Cleanup, string) {
	t.Helper()
	root := t.TempDir()
	disk := cleanupDisk()
	for n := 1; n <= 7; n++ {
		disk[cleanupName(n)] = cleanupFile(cleanupRecord("/"+cleanupProject), 10*24*time.Hour)
	}
	disk[strings.TrimSuffix(cleanupName(1), ".jsonl")+"/subagents/agent-old.jsonl"] = cleanupFile("invented folder contents", 9*24*time.Hour)
	disk[cleanupHome+"/file-history/keep"] = cleanupFile("never moved", 0)
	disk[cleanupHome+"/sessions/keep.json"] = cleanupFile("{}", 0)
	for name, f := range disk {
		full := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, f.Data, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(full, f.ModTime, f.ModTime); err != nil {
			t.Fatal(err)
		}
	}
	c := cleanupOn(os.DirFS(root))
	c.Root = root
	return c, root
}

func TestCleanupMoveRechecksAndPassesOnlyExactAbsolutePaths(t *testing.T) {
	c, root := cleanupTemp(t)
	listed, err := c.List("/" + cleanupProject)
	if err != nil || len(listed) != 7 {
		t.Fatalf("list: %v %v", listed, err)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(cleanupHome+"/sessions/again.json", fmt.Sprintf(`{"pid":42,"sessionId":%q}`, cleanupID(2)))
	recent := filepath.Join(root, cleanupName(3))
	at := cleanupNow.Add(-7*24*time.Hour - 23*time.Hour)
	if err := os.Chtimes(recent, at, at); err != nil {
		t.Fatal(err)
	}
	write(cleanupName(4), cleanupRecord("/home/someone/code/tools/other"))
	old := cleanupNow.Add(-10 * 24 * time.Hour)
	if err := os.Chtimes(filepath.Join(root, cleanupName(4)), old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, strings.TrimSuffix(cleanupName(5), ".jsonl")), 0o755); err != nil {
		t.Fatal(err)
	}
	write(strings.TrimSuffix(cleanupName(5), ".jsonl")+"/used-again", "recent")
	var calls [][]string
	c.Trash = func(_ context.Context, paths ...string) error {
		calls = append(calls, append([]string(nil), paths...))
		if strings.HasSuffix(paths[0], cleanupID(6)+".jsonl") {
			return errors.New("invented Trash is full")
		}
		return nil
	}
	ids := []string{cleanupID(1), cleanupID(2), cleanupID(3), cleanupID(4), cleanupID(5), cleanupID(6), cleanupID(7), "../file-history", cleanupID(999), cleanupID(1)}
	got := c.Move(context.Background(), "/"+cleanupProject, ids)
	wantCalls := [][]string{
		{filepath.Join(root, cleanupName(1)), filepath.Join(root, strings.TrimSuffix(cleanupName(1), ".jsonl"))},
		{filepath.Join(root, cleanupName(6))}, {filepath.Join(root, cleanupName(7))},
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("Trash paths: %v, want %v", calls, wantCalls)
	}
	var wantBytes int64
	for _, s := range listed {
		if s.ID == cleanupID(1) || s.ID == cleanupID(7) {
			wantBytes += s.Bytes
		}
	}
	if got.Sessions != 2 || got.Bytes != wantBytes || len(got.Kept) != 6 || len(got.Failed) != 1 || !strings.Contains(got.Failed[0], cleanupID(6)) || !strings.Contains(got.Failed[0], "invented Trash is full") {
		t.Fatalf("move: %+v, want bytes %d", got, wantBytes)
	}
}

func TestCleanupRechecksRunningBeforeEachTrashCall(t *testing.T) {
	c, root := cleanupTemp(t)
	var calls [][]string
	c.Trash = func(_ context.Context, paths ...string) error {
		calls = append(calls, append([]string(nil), paths...))
		record := fmt.Sprintf(`{"pid":42,"sessionId":%q}`, cleanupID(2))
		if err := os.WriteFile(filepath.Join(root, cleanupHome, "sessions", "new.json"), []byte(record), 0o600); err != nil {
			t.Fatal(err)
		}
		return nil
	}
	got := c.Move(context.Background(), "/"+cleanupProject, []string{cleanupID(1), cleanupID(2)})
	want := [][]string{{filepath.Join(root, cleanupName(1)), filepath.Join(root, strings.TrimSuffix(cleanupName(1), ".jsonl"))}}
	if !reflect.DeepEqual(calls, want) || got.Sessions != 1 || !reflect.DeepEqual(got.Kept, []string{cleanupID(2)}) {
		t.Fatalf("recheck: %+v, paths %v", got, calls)
	}
}

func TestCleanupCountsFilesBehindContainedLinks(t *testing.T) {
	c, root := cleanupTemp(t)
	folder := strings.TrimSuffix(cleanupName(2), ".jsonl")
	target := filepath.Join(root, cleanupHome, "projects", "-notes", "linked-files")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(target, "invented")
	if err := os.WriteFile(file, []byte("invented linked content"), 0o600); err != nil {
		t.Fatal(err)
	}
	at := cleanupNow.Add(-9 * 24 * time.Hour)
	if err := os.Chtimes(file, at, at); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, folder), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, folder, "linked")); err != nil {
		t.Fatal(err)
	}
	list, err := c.List("/" + cleanupProject)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, s := range list {
		if s.ID == cleanupID(2) {
			found = true
			info, _ := os.Stat(filepath.Join(root, cleanupName(2)))
			if !s.LastUsed.Equal(at) || s.Bytes != info.Size()+int64(len("invented linked content")) {
				t.Fatalf("linked files not counted: %+v", s)
			}
		}
	}
	if !found {
		t.Fatal("contained linked session was omitted")
	}
	var calls [][]string
	c.Trash = func(_ context.Context, paths ...string) error {
		calls = append(calls, append([]string(nil), paths...))
		return nil
	}
	got := c.Move(context.Background(), "/"+cleanupProject, []string{cleanupID(2)})
	if got.Sessions != 1 || !reflect.DeepEqual(calls, [][]string{{filepath.Join(root, cleanupName(2)), filepath.Join(root, folder)}}) {
		t.Fatalf("contained link move: %+v %v", got, calls)
	}
	at = cleanupNow.Add(-7*24*time.Hour - 23*time.Hour)
	if err := os.Chtimes(file, at, at); err != nil {
		t.Fatal(err)
	}
	calls = nil
	got = c.Move(context.Background(), "/"+cleanupProject, []string{cleanupID(2)})
	if len(calls) != 0 || !reflect.DeepEqual(got.Kept, []string{cleanupID(2)}) {
		t.Fatalf("linked recent file moved: %+v %v", got, calls)
	}
}

func TestCleanupRefusesAnEscapeBehindAContainedLink(t *testing.T) {
	c, root := cleanupTemp(t)
	folder := strings.TrimSuffix(cleanupName(2), ".jsonl")
	target := filepath.Join(root, cleanupHome, "projects", "-notes", "linked-files")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, cleanupHome, "file-history"), filepath.Join(target, "escape")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, folder)); err != nil {
		t.Fatal(err)
	}
	c.Trash = func(context.Context, ...string) error { t.Fatal("unsafe link reached Trash"); return nil }
	got := c.Move(context.Background(), "/"+cleanupProject, []string{cleanupID(2)})
	if len(got.Failed) != 1 {
		t.Fatalf("nested link escape: %+v", got)
	}
}

func TestCleanupMoveRefusesEscapingLinks(t *testing.T) {
	for _, kind := range []string{"transcript", "folder", "folder child", "bucket", "projects", "dangling folder", "project folder", "sibling prefix"} {
		t.Run(kind, func(t *testing.T) {
			c, root := cleanupTemp(t)
			outside := filepath.Join(root, cleanupHome, "file-history")
			link := filepath.Join(root, cleanupName(2))
			target := filepath.Join(outside, "outside.jsonl")
			if err := os.WriteFile(target, []byte(cleanupRecord("/"+cleanupProject)), 0o600); err != nil {
				t.Fatal(err)
			}
			old := cleanupNow.Add(-10 * 24 * time.Hour)
			if err := os.Chtimes(target, old, old); err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "transcript":
				if err := os.Remove(link); err != nil {
					t.Fatal(err)
				}
			case "folder":
				link = strings.TrimSuffix(link, ".jsonl")
				target = outside
			case "dangling folder":
				link = strings.TrimSuffix(link, ".jsonl")
				target = filepath.Join(outside, "missing")
			case "project folder":
				link = strings.TrimSuffix(link, ".jsonl")
				target = filepath.Join(root, cleanupProject)
			case "sibling prefix":
				link = strings.TrimSuffix(link, ".jsonl")
				target = filepath.Join(root, cleanupHome, "projects-outside")
				if err := os.MkdirAll(target, 0o755); err != nil {
					t.Fatal(err)
				}
			case "folder child":
				link = strings.TrimSuffix(link, ".jsonl") + "/escape"
				if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
					t.Fatal(err)
				}
				target = outside
			case "bucket", "projects":
				link = filepath.Dir(link)
				if kind == "projects" {
					link = filepath.Dir(link)
				}
				// The replacement tree stays entirely in this test's made-up home.
				target = filepath.Join(outside, "replacement")
				if err := os.Rename(link, target); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			var called bool
			c.Trash = func(context.Context, ...string) error { called = true; return nil }
			got := c.Move(context.Background(), "/"+cleanupProject, []string{cleanupID(2)})
			if called || len(got.Failed) != 1 || got.Sessions != 0 {
				t.Fatalf("unsafe move: %+v, called %v", got, called)
			}
		})
	}
}

func TestCleanupMissingHomeAndCanceledMove(t *testing.T) {
	c := cleanupOn(cleanupDisk())
	if got, err := c.List("/" + cleanupProject); err != nil || len(got) != 0 {
		t.Fatalf("missing home: %v %v", got, err)
	}
	c, _ = cleanupTemp(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.Trash = func(context.Context, ...string) error { t.Fatal("canceled move called Trash"); return nil }
	got := c.Move(ctx, "/"+cleanupProject, []string{cleanupID(1)})
	if got.Sessions != 0 || len(got.Failed) != 1 {
		t.Fatalf("canceled move: %+v", got)
	}
}

func TestCleanupMapsRealFoldersIntoTheConfiguredFSRoot(t *testing.T) {
	c, root := cleanupTemp(t)
	project := filepath.Join(root, cleanupProject)
	transcript := filepath.Join(root, cleanupName(2))
	if err := os.WriteFile(transcript, []byte(cleanupRecord(project)), 0o600); err != nil {
		t.Fatal(err)
	}
	old := cleanupNow.Add(-10 * 24 * time.Hour)
	if err := os.Chtimes(transcript, old, old); err != nil {
		t.Fatal(err)
	}
	list, err := c.List(project)
	if err != nil || len(list) != 7 {
		t.Fatalf("absolute project under FS root: %v, %v", list, err)
	}
	var calls [][]string
	c.Trash = func(_ context.Context, paths ...string) error {
		calls = append(calls, append([]string(nil), paths...))
		return nil
	}
	got := c.Move(context.Background(), project, []string{cleanupID(2)})
	if got.Sessions != 1 || !reflect.DeepEqual(calls, [][]string{{transcript}}) {
		t.Fatalf("root mapping: %+v, paths %v", got, calls)
	}
}
