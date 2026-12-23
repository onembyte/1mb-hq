package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/codex"
	"github.com/onembyte/1mb-hq/internal/gitstate"
	"github.com/onembyte/1mb-hq/internal/local"
)

// runner runs a command and returns its output; main runs the real one, tests a fake.
type runner = gitstate.Run

// newLocal wires the local source and its answers. It reads through the whole disk as an fs.FS, so the paths
// it hands the local package are absolute paths without their leading slash.
func newLocal(s settings, getenv func(string) string, home string, run runner) (local.Source, local.Answers) {
	disk := os.DirFS("/")
	roots := make([]string, len(s.roots))
	for i, root := range s.roots {
		roots[i] = fsPath(root)
	}
	git := func(dir string) (board.CodeHealth, string, bool) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return gitstate.Read(ctx, run, "/"+dir)
	}
	claudeHome, codexHome := agentHomes(getenv, home)
	locks := filepath.Join(codexHome, "thread-writer-locks")
	agents := local.Agents{ClaudeHome: fsPath(claudeHome), CodexHome: fsPath(codexHome), Alive: processAlive,
		OpenThreads: func() map[string]int {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return openThreads(ctx, run, locks)
		},
		Host: hostName(os.Hostname), Days: 7, Tail: local.NewTail()}
	source := local.Source{FS: disk, Roots: roots, Git: git, Agents: agents, Now: time.Now}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	answers := local.Answers{FS: disk, Roots: roots, Append: local.AppendFile, Who: who(ctx, run, getenv, home), Now: time.Now}
	return source, answers
}

func newCleanup(files local.Source, run runner) local.Cleanup {
	return local.Cleanup{FS: files.FS, ClaudeHome: files.Agents.ClaudeHome, Roots: files.Roots,
		Alive: processAlive, Now: files.Now, Root: "/",
		Trash: func(ctx context.Context, paths ...string) error {
			ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
			defer cancel()
			out, err := run(ctx, "/usr/bin/trash", paths...)
			if err != nil {
				var exit *exec.ExitError
				if errors.As(err, &exit) {
					out = append(out, exit.Stderr...)
				}
				if text := strings.TrimSpace(string(out)); text != "" {
					return fmt.Errorf("%w: %s", err, text)
				}
			}
			return err
		}}
}

// fsPath turns an absolute path into its name in os.DirFS("/").
func fsPath(abs string) string {
	rel := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(abs)), "/")
	if rel == "" {
		return "."
	}
	return rel
}

// agentHomes are Claude Code's and Codex's folders, where each tool keeps them.
func agentHomes(getenv func(string) string, home string) (claude, codexHome string) {
	claude, codexHome = getenv("CLAUDE_CONFIG_DIR"), getenv("CODEX_HOME")
	if claude == "" {
		claude = filepath.Join(home, ".claude")
	}
	if codexHome == "" {
		codexHome = filepath.Join(home, ".codex")
	}
	return claude, codexHome
}

// processAlive says whether a process runs, without signalling it: signal 0 only checks.
func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// openThreads gives open Codex thread ids and the pids holding their writer locks; nil when the locks cannot be
// read, so a thread that moved in the last minutes counts as live instead.
func openThreads(ctx context.Context, run runner, folder string) map[string]int {
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return nil
	}
	out, err := run(ctx, "lsof", "-nP", "-Fpn", "+d", folder)
	var exit interface{ ExitCode() int }
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) { // 1: nothing in the folder is open
		return nil
	}
	return codex.HeldLocks(string(out))
}

// who signs an answer: the name in git's settings, else the login name.
func who(ctx context.Context, run runner, getenv func(string) string, home string) string {
	if out, err := run(ctx, "git", "-C", home, "config", "--get", "user.name"); err == nil {
		if name := strings.TrimSpace(string(out)); name != "" {
			return name
		}
	}
	if user := strings.TrimSpace(getenv("USER")); user != "" {
		return user
	}
	return "someone"
}

// hostName is the name this computer's sessions carry, such as "laptop" for laptop.local.
func hostName(hostname func() (string, error)) string {
	name, err := hostname()
	if name, _, _ = strings.Cut(strings.TrimSpace(name), "."); err != nil || name == "" {
		return "this computer"
	}
	return strings.ToLower(name)
}
