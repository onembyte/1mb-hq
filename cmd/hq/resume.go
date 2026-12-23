package main

import (
	"context"
	"errors"
	"io/fs"

	"github.com/onembyte/1mb-hq/internal/claudecode"
	"github.com/onembyte/1mb-hq/internal/terminal"
	"github.com/onembyte/1mb-hq/internal/ui"
)

type resumeJumper interface {
	Jump(context.Context, terminal.Session) (string, error)
	Resume(context.Context, string, string) (string, error)
}

// newResume checks Claude Code's current records on each request, before considering a new window.
func newResume(sessions fs.FS, host string, alive func(int) bool, isDir func(string) bool, jumper resumeJumper) ui.ResumeSession {
	return func(ctx context.Context, id, cwd string) (string, error) {
		entries, _ := fs.ReadDir(sessions, ".")
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			record, err := fs.ReadFile(sessions, entry.Name())
			if err != nil {
				continue
			}
			s, ok := claudecode.ParseSession(record)
			if ok && s.ID == id && alive(s.PID) {
				return jumper.Jump(ctx, terminal.Session{Engine: "Claude Code", Host: host, PID: s.PID, ID: id})
			}
		}
		if cwd == "" {
			return "", errors.New("Claude Code did not record this session's folder, so it cannot be resumed here.")
		}
		if !isDir(cwd) {
			return "", errors.New("Its folder is gone: " + cwd)
		}
		return jumper.Resume(ctx, cwd, id)
	}
}
