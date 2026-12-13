package local

import (
	"context"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

// Source is the whole board read from the computer it runs on: the projects under Roots, and Claude
// Code's and Codex's own files. Nothing leaves the computer. Each Read is a fresh snapshot; the Agents' Tail keeps the
// transcript reads incremental between snapshots, so reads must not overlap (the board reads one at a time).
type Source struct {
	FS     fs.FS
	Roots  []string // fs paths, without a leading slash
	Git    Git
	Agents Agents // its Place is set on each read, from the projects found
	Now    func() time.Time
}

// Read returns the feed in the shape a board server sends, so every view reads it unchanged.
func (s Source) Read(ctx context.Context) (board.Feed, error) {
	if err := ctx.Err(); err != nil {
		return board.Feed{}, err
	}
	now := s.Now()
	feed := Read(s.FS, s.Roots, s.Git, now)
	agents := s.Agents
	agents.Place = placeIn(find(s.FS, s.Roots))
	live, runs, usage := agents.Read(s.FS, now)
	feed.Agents.LiveAgents, feed.Agents.Runs = live, runs
	feed.Budget = agents.Budget(s.FS, usage, now)
	return feed, ctx.Err()
}

// placeIn names the project a session's folder is in; a folder outside every project goes by its own name.
func placeIn(projects []project) func(cwd string) string {
	return func(cwd string) string {
		dir := path.Clean(strings.TrimPrefix(cwd, "/"))
		if cwd == "" || dir == "." {
			return ""
		}
		best := -1
		for i, p := range projects {
			if (dir == p.dir || strings.HasPrefix(dir, p.dir+"/")) && (best < 0 || len(p.dir) > len(projects[best].dir)) {
				best = i
			}
		}
		if best >= 0 {
			return projects[best].label()
		}
		return path.Base(dir)
	}
}
