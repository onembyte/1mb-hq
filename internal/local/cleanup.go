package local

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/claudecode"
)

// OldSession is one Claude Code session of a project that can go to the Trash.
type OldSession struct {
	ID       string
	LastUsed time.Time
	Bytes    int64
	paths    []string
}

// Cleanup lists and moves a project's old Claude Code sessions under D-020.
type Cleanup struct {
	FS         fs.FS
	ClaudeHome string
	Roots      []string
	Alive      func(pid int) bool
	Now        func() time.Time
	Trash      func(ctx context.Context, paths ...string) error
	Root       string
}

// Moved reports the completed moves and the sessions left in place.
type Moved struct {
	Sessions int
	Bytes    int64
	Kept     []string
	Failed   []string
}

var cleanupSessionID = regexp.MustCompile(`\A[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\z`)

const unusedSessionAge = 8 * 24 * time.Hour

// walkSession follows directory links as well, checking each entry before descending into it.
func (c Cleanup) walkSession(name string, visit func(string, fs.FileInfo) error) error {
	var walk func(string, []fs.FileInfo) error
	walk = func(name string, parents []fs.FileInfo) error {
		info, err := fs.Stat(c.FS, name)
		if err != nil {
			return err
		}
		if err := visit(name, info); err != nil {
			return err
		}
		if !info.IsDir() {
			return nil
		}
		if len(parents) >= 256 {
			return errors.New("the session folder is too deeply nested")
		}
		for _, parent := range parents {
			if os.SameFile(parent, info) {
				return errors.New("the session folder contains a link loop")
			}
		}
		entries, err := fs.ReadDir(c.FS, name)
		if err != nil {
			return err
		}
		parents = append(parents, info)
		for _, entry := range entries {
			if err := walk(path.Join(name, entry.Name()), parents); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(name, nil)
}

func (c Cleanup) transcripts() ([]string, error) {
	if !fs.ValidPath(c.ClaudeHome) {
		return nil, errors.New("Claude Code's folder is not a valid disk path")
	}
	base := path.Join(c.ClaudeHome, "projects")
	buckets, err := fs.ReadDir(c.FS, base)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("Claude Code's projects folder could not be read")
	}
	var names []string
	for _, bucket := range buckets {
		folder := bucket.Name()
		if folder == "." || folder == ".." || strings.ContainsAny(folder, "/\\") {
			continue
		}
		info, err := fs.Stat(c.FS, path.Join(base, folder))
		if err != nil {
			return nil, errors.New("a Claude Code project folder could not be read")
		}
		if !info.IsDir() {
			continue
		}
		entries, err := fs.ReadDir(c.FS, path.Join(base, folder))
		if err != nil {
			return nil, errors.New("a Claude Code project folder could not be read")
		}
		for _, entry := range entries {
			id, ok := strings.CutSuffix(entry.Name(), ".jsonl")
			if ok && cleanupSessionID.MatchString(id) && !entry.IsDir() {
				names = append(names, path.Join(base, folder, entry.Name()))
			}
		}
	}
	return names, nil
}

func (c Cleanup) running() (map[string]bool, error) {
	base := path.Join(c.ClaudeHome, "sessions")
	entries, err := fs.ReadDir(c.FS, base)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("running sessions could not be checked")
	}
	live := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := fs.ReadFile(c.FS, path.Join(base, entry.Name()))
		if err != nil {
			return nil, errors.New("a running session record could not be read")
		}
		if s, ok := claudecode.ParseSession(data); ok {
			if c.Alive == nil {
				return nil, errors.New("running processes could not be checked")
			}
			if c.Alive(s.PID) {
				live[s.ID] = true
			}
		}
	}
	return live, nil
}

// sessionCWD reads metadata only, bounded even when a transcript contains very large lines.
func (c Cleanup) sessionCWD(name string) (string, error) {
	f, err := c.FS.Open(name)
	if err != nil {
		return "", errors.New("the transcript could not be read")
	}
	defer f.Close()
	s := bufio.NewScanner(io.LimitReader(f, 8<<20))
	s.Buffer(make([]byte, 4096), 8<<20)
	for n := 0; n < 256 && s.Scan(); n++ {
		var r struct {
			CWD string `json:"cwd"`
		}
		if json.Unmarshal(s.Bytes(), &r) == nil && r.CWD != "" {
			return r.CWD, nil
		}
	}
	if err := s.Err(); err != nil && !errors.Is(err, bufio.ErrTooLong) {
		return "", errors.New("the transcript could not be read")
	}
	return "", nil
}

func cleanupProjectAt(projects []project, folder string) (project, bool) {
	dir := path.Clean(strings.TrimPrefix(folder, "/"))
	for _, p := range projects {
		if p.dir == dir {
			return p, true
		}
	}
	return project{}, false
}

func (c Cleanup) folderName(folder string) string {
	if filepath.IsAbs(folder) && filepath.IsAbs(c.Root) {
		if rel, err := filepath.Rel(c.Root, folder); err == nil && (rel == "." || insideCleanup(c.Root, folder)) {
			return filepath.ToSlash(rel)
		}
	}
	return path.Clean(strings.TrimPrefix(folder, "/"))
}

// Include project ancestors of the recorded folder, including nested projects beyond the board's usual depth.
func (c Cleanup) projectsAt(projects []project, folder string) []project {
	dir := c.folderName(folder)
	for dir != "." && dir != "/" {
		underRoot := false
		for _, root := range c.Roots {
			root = path.Clean(strings.TrimPrefix(root, "/"))
			if root == "." || dir == root || strings.HasPrefix(dir, root+"/") {
				underRoot = true
				break
			}
		}
		if underRoot && isProject(c.FS, dir) {
			if _, ok := cleanupProjectAt(projects, dir); !ok {
				projects = append(projects, project{dir: dir, category: path.Base(path.Dir(dir)), name: path.Base(dir)})
			}
		}
		dir = path.Dir(dir)
	}
	return projects
}

func (c Cleanup) old(name string, projects []project, wanted project, live map[string]bool) (OldSession, bool, error) {
	id := strings.TrimSuffix(path.Base(name), ".jsonl")
	if live[id] {
		return OldSession{}, false, nil
	}
	info, err := fs.Stat(c.FS, name)
	if errors.Is(err, fs.ErrNotExist) {
		return OldSession{}, false, nil
	}
	if err != nil {
		return OldSession{}, false, errors.New("the transcript could not be checked")
	}
	if !info.Mode().IsRegular() {
		return OldSession{}, false, nil
	}
	cwd, err := c.sessionCWD(name)
	if err != nil {
		return OldSession{}, false, err
	}
	// placeIn's fallback is a folder name, so also require an actual project ancestor.
	dir := c.folderName(cwd)
	projects = c.projectsAt(projects, cwd)
	if cwd == "" || (dir != wanted.dir && !strings.HasPrefix(dir, wanted.dir+"/")) || placeIn(projects)(dir) != wanted.label() {
		return OldSession{}, false, nil
	}
	for _, p := range projects {
		if len(p.dir) > len(wanted.dir) && (dir == p.dir || strings.HasPrefix(dir, p.dir+"/")) {
			return OldSession{}, false, nil
		}
	}
	s := OldSession{ID: id, LastUsed: info.ModTime(), Bytes: info.Size(), paths: []string{name}}
	folder := strings.TrimSuffix(name, ".jsonl")
	if info, err := fs.Stat(c.FS, folder); err == nil {
		if !info.IsDir() {
			return OldSession{}, false, errors.New("the session folder is not a folder")
		}
		err = c.walkSession(folder, func(_ string, info fs.FileInfo) error {
			if !info.IsDir() {
				if !info.Mode().IsRegular() {
					return errors.New("unsupported session file")
				}
				s.Bytes += info.Size()
				if info.ModTime().After(s.LastUsed) {
					s.LastUsed = info.ModTime()
				}
			}
			return nil
		})
		if err != nil {
			return OldSession{}, false, errors.New("the session folder could not be checked")
		}
		s.paths = append(s.paths, folder)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return OldSession{}, false, errors.New("the session folder could not be checked")
	}
	return s, c.Now().Sub(s.LastUsed) >= unusedSessionAge, nil
}

// List returns stopped sessions unused for at least eight days, oldest first.
func (c Cleanup) List(projectFolder string) ([]OldSession, error) {
	projects := c.projectsAt(find(c.FS, c.Roots), projectFolder)
	wanted, ok := cleanupProjectAt(projects, c.folderName(projectFolder))
	if !ok {
		return nil, nil
	}
	names, err := c.transcripts()
	if err != nil {
		return nil, err
	}
	live, err := c.running()
	if err != nil {
		return nil, err
	}
	var out []OldSession
	for _, name := range names {
		s, old, err := c.old(name, projects, wanted, live)
		if err != nil {
			return nil, err
		}
		if old {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastUsed.Equal(out[j].LastUsed) {
			return out[i].ID < out[j].ID
		}
		return out[i].LastUsed.Before(out[j].LastUsed)
	})
	return out, nil
}

func insideCleanup(base, name string) bool {
	rel, err := filepath.Rel(base, name)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func (c Cleanup) safePaths(paths []string) ([]string, error) {
	if !filepath.IsAbs(c.Root) {
		return nil, errors.New("the disk's absolute root is missing")
	}
	home, err := filepath.EvalSymlinks(filepath.Join(c.Root, filepath.FromSlash(c.ClaudeHome)))
	if err != nil {
		return nil, errors.New("Claude Code's folder could not be checked")
	}
	base := filepath.Join(home, "projects")
	resolved, err := filepath.EvalSymlinks(base)
	if err != nil || resolved != base {
		return nil, errors.New("Claude Code's projects folder follows a link outside its location")
	}
	var absolute []string
	for _, name := range paths {
		if !fs.ValidPath(name) {
			return nil, errors.New("the session has an invalid path")
		}
		err := c.walkSession(name, func(child string, _ fs.FileInfo) error {
			target, err := filepath.EvalSymlinks(filepath.Join(c.Root, filepath.FromSlash(child)))
			if err != nil {
				return err
			}
			if !insideCleanup(base, target) {
				return errors.New("a session path follows a link outside Claude Code's projects folder")
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("the session paths are unsafe: %w", err)
		}
		absolute = append(absolute, filepath.Join(c.Root, filepath.FromSlash(name)))
	}
	return absolute, nil
}

// Move rechecks each selected id immediately before asking Trash to move its two session paths.
func (c Cleanup) Move(ctx context.Context, projectFolder string, ids []string) Moved {
	var out Moved
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		fail := func(err error) { out.Failed = append(out.Failed, id+": "+err.Error()) }
		if err := ctx.Err(); err != nil {
			fail(err)
			continue
		}
		if !cleanupSessionID.MatchString(id) {
			out.Kept = append(out.Kept, id)
			continue
		}
		projects := c.projectsAt(find(c.FS, c.Roots), projectFolder)
		wanted, ok := cleanupProjectAt(projects, c.folderName(projectFolder))
		if !ok {
			out.Kept = append(out.Kept, id)
			continue
		}
		names, err := c.transcripts()
		if err != nil {
			fail(err)
			continue
		}
		var matches []string
		for _, name := range names {
			if path.Base(name) == id+".jsonl" {
				matches = append(matches, name)
			}
		}
		if len(matches) != 1 {
			out.Kept = append(out.Kept, id)
			continue
		}
		name := matches[0]
		paths := []string{name}
		folder := strings.TrimSuffix(name, ".jsonl")
		_, folderErr := fs.Stat(c.FS, folder)
		_, linkErr := fs.ReadLink(c.FS, folder)
		if folderErr == nil || linkErr == nil {
			paths = append(paths, folder)
		}
		absolute, err := c.safePaths(paths)
		if err != nil {
			fail(err)
			continue
		}
		live, err := c.running()
		if err != nil {
			fail(err)
			continue
		}
		s, old, err := c.old(name, projects, wanted, live)
		if err != nil {
			fail(err)
			continue
		}
		if !old {
			out.Kept = append(out.Kept, id)
			continue
		}
		absolute, err = c.safePaths(s.paths)
		if err != nil {
			fail(err)
			continue
		}
		if c.Trash == nil {
			fail(errors.New("the Trash command is unavailable"))
			continue
		}
		if err := ctx.Err(); err != nil {
			fail(err)
			continue
		}
		if err := c.Trash(ctx, absolute...); err != nil {
			fail(err)
			continue
		}
		out.Sessions++
		out.Bytes += s.Bytes
	}
	return out
}
