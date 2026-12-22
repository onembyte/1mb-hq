package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"
)

func built(version string, settings ...debug.BuildSetting) *debug.BuildInfo {
	info := &debug.BuildInfo{Settings: settings}
	info.Main.Version = version
	return info
}

func TestUpdateRunsTheToolThatInstalledTheBoard(t *testing.T) {
	commit := debug.BuildSetting{Key: "vcs.revision", Value: "0123456789abcdef"}
	homebrew := []string{"brew update", "brew upgrade --cask onembyte/tap/1mb-hq"}
	for name, tc := range map[string]struct {
		exe, stamped string
		info         *debug.BuildInfo
		want         []string
		says         string
	}{
		"Homebrew on macOS": {"/opt/homebrew/Caskroom/1mb-hq/0.1.1/1mb-hq_0.1.1_darwin_arm64/hq", "v0.1.1", built("(devel)", commit), homebrew, ""},
		"Homebrew on Linux": {"/opt/linuxbrew/Caskroom/1mb-hq/0.1.1/1mb-hq_0.1.1_linux_amd64/hq", "v0.1.1", nil, homebrew, ""},
		"go install":        {"/home/someone/go/bin/hq", "", built("v0.1.1"), []string{"go install github.com/onembyte/1mb-hq/cmd/hq@latest"}, ""},
		"an archive":        {"/home/someone/.local/bin/hq", "v0.1.1", built("(devel)", commit), nil, "https://github.com/onembyte/1mb-hq/releases/latest"},
		"a local build":     {"/home/someone/src/1mb-hq/hq", "", built("(devel)", commit), nil, "bin/hq update"},
		"no build record":   {"/home/someone/hq", "", nil, nil, "https://github.com/onembyte/1mb-hq/releases/latest"},
	} {
		var ran []string
		var out bytes.Buffer
		err := update(context.Background(), tc.exe, tc.stamped, tc.info, func(_ context.Context, name string, args ...string) error {
			ran = append(ran, strings.Join(append([]string{name}, args...), " "))
			return nil
		}, &out)
		if !reflect.DeepEqual(ran, tc.want) {
			t.Errorf("%s: ran %q, want %q", name, ran, tc.want)
		}
		if tc.want == nil && (err == nil || !strings.Contains(err.Error(), tc.says)) {
			t.Errorf("%s: said %v, want %q", name, err, tc.says)
		}
		if tc.want != nil && (err != nil || !strings.Contains(out.String(), "quit it with q")) {
			t.Errorf("%s: %v, said %q", name, err, out.String())
		}
	}
}

func TestUpdateStopsAtTheFirstFailure(t *testing.T) {
	ran := 0
	var out bytes.Buffer
	err := update(context.Background(), "/opt/homebrew/Caskroom/1mb-hq/0.1.1/x/hq", "v0.1.1", nil, func(context.Context, string, ...string) error {
		ran++
		return errors.New("exit status 1")
	}, &out)
	if ran != 1 || err == nil || !strings.Contains(err.Error(), "brew update") || strings.Contains(out.String(), "quit it with q") {
		t.Fatalf("ran %d, %v, said %q", ran, err, out.String())
	}
}

func TestIsUpdate(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want bool
		bad  bool
	}{{nil, false, false}, {[]string{"-version"}, false, false}, {[]string{"update"}, true, false}, {[]string{"update", "now"}, true, true}} {
		got, err := isUpdate(tc.args)
		if got != tc.want || (err != nil) != tc.bad {
			t.Errorf("%q: %v, %v", tc.args, got, err)
		}
	}
}

func TestHelpNamesUpdate(t *testing.T) {
	var out bytes.Buffer
	parseSettings([]string{"-h"}, env(nil), "/w", "/home/someone", &out)
	if !strings.Contains(out.String(), "hq update") || !strings.Contains(out.String(), "-roots") {
		t.Fatalf("help says %q", out.String())
	}
}

// The clone's launcher, bin/hq, on a made-up repo: a local remote, a stand-in for go, and no network.
type clone struct {
	t                  *testing.T
	repo, remote, tool string
	env                []string
}

func newClone(t *testing.T) clone {
	t.Helper()
	for _, tool := range []string{"bash", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not here")
		}
	}
	dir := t.TempDir()
	c := clone{t: t, repo: filepath.Join(dir, "clone"), remote: filepath.Join(dir, "remote"), tool: filepath.Join(dir, "tool")}
	c.env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull, "GIT_AUTHOR_NAME=someone",
		"GIT_AUTHOR_EMAIL=someone", "GIT_COMMITTER_NAME=someone", "GIT_COMMITTER_EMAIL=someone",
		"PATH="+c.tool+string(os.PathListSeparator)+os.Getenv("PATH"), "HQ_CLI=/nowhere/tool")
	launcher, err := os.ReadFile("../../bin/hq")
	if err != nil {
		t.Fatal(err)
	}
	c.write(filepath.Join(c.remote, "bin", "hq"), string(launcher), 0o755)
	c.write(filepath.Join(c.remote, "cmd", "hq", "main.go"), "one", 0o644)
	c.write(filepath.Join(c.remote, "internal", "x.go"), "x", 0o644)
	c.write(filepath.Join(c.remote, "go.mod"), "", 0o644)
	c.write(filepath.Join(c.remote, "go.sum"), "", 0o644)
	c.write(filepath.Join(c.remote, ".gitignore"), "/hq\n", 0o644)
	// go build -o APP ./cmd/hq: the app prints the source it was built from.
	c.write(filepath.Join(c.tool, "go"), "#!/bin/bash\nprintf '#!/bin/bash\\necho \"hq %s\"\\n' \"$(cat cmd/hq/main.go)\" > \"$3\"\nchmod +x \"$3\"\n", 0o755)
	c.git(c.remote, "init", "-q", "-b", "master")
	c.git(c.remote, "add", ".")
	c.git(c.remote, "commit", "-q", "-m", "one")
	c.git(dir, "clone", "-q", c.remote, c.repo)
	return c
}

func (c clone) write(path, text string, mode os.FileMode) {
	c.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		c.t.Fatal(err)
	}
}

func (c clone) git(dir string, args ...string) string {
	c.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, c.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		c.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (c clone) run(args ...string) (string, error) {
	cmd := exec.Command(filepath.Join(c.repo, "bin", "hq"), args...)
	cmd.Dir, cmd.Env = c.t.TempDir(), c.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (c clone) publish(source string) {
	c.write(filepath.Join(c.remote, "cmd", "hq", "main.go"), source, 0o644)
	c.git(c.remote, "commit", "-q", "-am", source)
}

func TestTheClonesUpdateTakesTheNewCommitsAndRebuilds(t *testing.T) {
	c := newClone(t)
	if out, err := c.run("-version"); err != nil || out != "hq one\n" {
		t.Fatalf("before: %q, %v", out, err)
	}
	c.publish("two")
	out, err := c.run("update")
	if err != nil || !strings.Contains(out, "hq two") || !strings.Contains(out, "quit it with q") {
		t.Fatalf("update: %q, %v", out, err)
	}
	if c.git(c.repo, "rev-parse", "HEAD") != c.git(c.remote, "rev-parse", "HEAD") {
		t.Fatal("the clone is not at the remote's commit")
	}
	if out, err := c.run("update"); err != nil || !strings.Contains(out, "newest version") || !strings.Contains(out, "hq two") {
		t.Fatalf("again: %q, %v", out, err)
	}
}

func TestTheClonesUpdateLeavesLocalWorkAlone(t *testing.T) {
	t.Run("unpushed commits stay, and the board is built from them", func(t *testing.T) {
		c := newClone(t)
		c.write(filepath.Join(c.repo, "cmd", "hq", "main.go"), "mine", 0o644)
		c.git(c.repo, "commit", "-q", "-am", "mine")
		head := c.git(c.repo, "rev-parse", "HEAD")
		out, err := c.run("update")
		if err != nil || !strings.Contains(out, "hq mine") || c.git(c.repo, "rev-parse", "HEAD") != head {
			t.Fatalf("%q, %v", out, err)
		}
	})
	t.Run("commits on both sides are never merged", func(t *testing.T) {
		c := newClone(t)
		c.write(filepath.Join(c.repo, "internal", "x.go"), "mine", 0o644)
		c.git(c.repo, "commit", "-q", "-am", "mine")
		c.publish("two")
		head := c.git(c.repo, "rev-parse", "HEAD")
		out, err := c.run("update")
		if err == nil || !strings.Contains(out, "Nothing was changed") || c.git(c.repo, "rev-parse", "HEAD") != head {
			t.Fatalf("%q, %v", out, err)
		}
	})
	t.Run("an uncommitted edit in the way", func(t *testing.T) {
		c := newClone(t)
		file := filepath.Join(c.repo, "cmd", "hq", "main.go")
		c.write(file, "edited", 0o644)
		c.publish("two")
		out, err := c.run("update")
		kept, _ := os.ReadFile(file)
		if err == nil || !strings.Contains(out, "Nothing was changed") || string(kept) != "edited" {
			t.Fatalf("%q, %v, file %q", out, err, kept)
		}
	})
	t.Run("no way to reach the remote", func(t *testing.T) {
		c := newClone(t)
		c.git(c.repo, "remote", "set-url", "origin", filepath.Join(c.remote, "gone"))
		if out, err := c.run("update"); err == nil || !strings.Contains(out, "Nothing was changed") {
			t.Fatalf("%q, %v", out, err)
		}
	})
	t.Run("another word is refused", func(t *testing.T) {
		c := newClone(t)
		if out, err := c.run("update", "now"); err == nil || !strings.Contains(out, "takes nothing after it") {
			t.Fatalf("%q, %v", out, err)
		}
	})
}
