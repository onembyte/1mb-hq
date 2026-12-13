// Package gitstate reads a project's git state for the Projects view: branch, uncommitted files, commits ahead and
// behind, the last commit's date and the remote's name. It only reads; every call is `git -C <dir> ...`.
package gitstate

import (
	"context"
	"strconv"
	"strings"

	"github.com/onembyte/1mb-hq/internal/board"
)

// Run runs a program and returns its standard output; cmd/hq passes os/exec, tests pass a fake.
type Run func(ctx context.Context, name string, args ...string) ([]byte, error)

// Read returns the state of the repository at dir; ok is false when dir is not a repository.
func Read(ctx context.Context, run Run, dir string) (health board.CodeHealth, remote string, ok bool) {
	git := func(args ...string) ([]byte, error) { return run(ctx, "git", append([]string{"-C", dir}, args...)...) }
	out, err := git("status", "--porcelain=v2", "--branch")
	if err != nil {
		return board.CodeHealth{}, "", false
	}
	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case line == "":
		case strings.HasPrefix(line, "# branch.head "):
			health.Branch = strings.TrimPrefix(line, "# branch.head ")
		case strings.HasPrefix(line, "# branch.upstream "):
			health.Upstream = true
		case strings.HasPrefix(line, "# branch.ab "):
			for _, field := range strings.Fields(strings.TrimPrefix(line, "# branch.ab ")) {
				n, _ := strconv.Atoi(field[1:])
				if field[0] == '+' {
					health.Ahead = n
				} else if field[0] == '-' {
					health.Behind = n
				}
			}
		case strings.HasPrefix(line, "#"), strings.HasPrefix(line, "!"):
		default:
			health.Dirty++
		}
	}
	if out, err := git("log", "-1", "--format=%cs"); err == nil {
		health.LastCommit = strings.TrimSpace(string(out))
	}
	if out, err := git("remote", "get-url", "origin"); err == nil && strings.TrimSpace(string(out)) != "" {
		health.Remote = true
		remote = remoteName(string(out))
	}
	return health, remote, true
}

// remoteName shortens a remote URL to host/owner/repo, dropping the scheme, any user or password and ".git".
// A path on disk keeps only its last folder.
func remoteName(url string) string {
	url = strings.TrimSuffix(strings.TrimSpace(url), ".git")
	if strings.HasPrefix(url, "/") {
		return url[strings.LastIndex(url, "/")+1:]
	}
	if i := strings.Index(url, "://"); i >= 0 {
		url = url[i+3:]
	} else if at := strings.Index(url, "@"); at >= 0 {
		// scp form: git@host:owner/repo
		url = strings.Replace(url[at+1:], ":", "/", 1)
	}
	if at := strings.LastIndex(url, "@"); at >= 0 {
		url = url[at+1:]
	}
	return url
}
