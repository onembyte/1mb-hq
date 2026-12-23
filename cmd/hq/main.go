package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/claudecode"
	"github.com/onembyte/1mb-hq/internal/local"
	"github.com/onembyte/1mb-hq/internal/source"
	"github.com/onembyte/1mb-hq/internal/terminal"
	"github.com/onembyte/1mb-hq/internal/ui"
)

func main() {
	if asked, err := isUpdate(os.Args[1:]); asked {
		if err == nil {
			err = updateSelf()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "hq:", err)
			os.Exit(1)
		}
		return
	}
	cwd, _ := os.Getwd()
	home, _ := os.UserHomeDir()
	s, err := parseSettings(os.Args[1:], os.Getenv, cwd, home, os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(0)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hq:", err)
		os.Exit(2)
	}
	if s.version {
		info, _ := debug.ReadBuildInfo()
		fmt.Println(versionText(version, info))
		return
	}
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).Output()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := wire(ctx, s, os.Getenv, home, run)
	if s.frame != "" {
		width, height, err := parseFrameSize(s.frame)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		note := "live"
		if w.local {
			note = "local"
		}
		os.Exit(runFrame(ctx, w.read, note, width, height, os.Stdout, os.Stderr))
	}
	model := ui.NewLiveModel(w.read, w.events, s.every, w.send).WithJump(w.jump).WithStart(w.start).WithPreview(w.preview).
		WithSearch(w.search).WithConversation(w.conversation).WithResume(w.resume).WithCleanup(w.listOld, w.moveOld)
	if w.local {
		model = model.WithLocal()
	}
	_, err = tea.NewProgram(model).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// updateSelf runs hq update for this program, with the terminal handed to the tool that does the work.
func updateSelf() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	info, _ := debug.ReadBuildInfo()
	return update(context.Background(), exe, version, info, func(ctx context.Context, name string, args ...string) error {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		return cmd.Run()
	}, os.Stdout)
}

// wiring is the board's source, as the settings pick it.
type wiring struct {
	read         ui.ReadFeed
	events       <-chan board.StreamEvent
	send         ui.SendAnswer
	preview      ui.PreviewAnswer // only the local source can say which entry an answer adds
	search       ui.SearchSessions
	conversation ui.OpenConversation
	resume       ui.ResumeSession
	listOld      ui.ListOld
	moveOld      ui.MoveOld
	jump         ui.JumpSession
	start        ui.StartSession
	host         string
	local        bool
}

func wire(ctx context.Context, s settings, getenv func(string) string, home string, run runner) wiring {
	claudeHome, _ := agentHomes(getenv, home)
	jumper := terminal.Jumper{Run: terminal.Run(run), Page: func(pid int) string {
		record, err := os.ReadFile(filepath.Join(claudeHome, "sessions", strconv.Itoa(pid)+".json"))
		if err != nil {
			return ""
		}
		return claudecode.RemotePage(record, pid)
	}}
	var w wiring
	if s.url != "" {
		w.host = s.host
		if w.host == "" {
			w.host = hostName(os.Hostname)
		}
		client := &http.Client{Timeout: 60 * time.Second}
		w.read = func(ctx context.Context) (board.Feed, error) { return source.Fetch(ctx, client, s.url) }
		w.send = source.NewAnswerer(client, s.url).Send
		if s.frame == "" {
			w.events = source.Stream(ctx, client, s.url)
		}
	} else {
		files, answers := newLocal(s, getenv, home, run)
		if s.host != "" {
			files.Agents.Host = s.host
		}
		w.host = files.Agents.Host
		w.read, w.send, w.preview, w.local = files.Read, answers.Send, answers.Preview, true
		if s.frame == "" { // a frame is printed once, so it waits for the whole read
			quick := local.NewQuick(files)
			w.read, w.events = quick.Read, quick.Events()
			index := local.NewIndex(files.FS, files.Agents.ClaudeHome, files.Now)
			w.search, w.conversation = index.Search, index.Conversation
			cleanup := newCleanup(files, run)
			w.listOld = func(folder string) ([]board.OldSession, error) {
				old, err := cleanup.List(folder)
				out := make([]board.OldSession, len(old))
				for i, s := range old {
					out[i] = board.OldSession{ID: s.ID, LastUsed: s.LastUsed, Bytes: s.Bytes}
				}
				return out, err
			}
			w.moveOld = func(ctx context.Context, folder string, ids []string) board.Moved {
				moved := cleanup.Move(ctx, folder, ids)
				return board.Moved{Sessions: moved.Sessions, Bytes: moved.Bytes, Kept: moved.Kept, Failed: moved.Failed}
			}
		}
	}
	// The jump finds only sessions named as this computer.
	jumper.Host = w.host
	if w.local {
		w.resume = newResume(os.DirFS(filepath.Join(claudeHome, "sessions")), w.host, processAlive, func(folder string) bool {
			info, err := os.Stat(folder)
			return err == nil && info.IsDir()
		}, jumper)
	}
	w.jump = func(ctx context.Context, a board.LiveAgent) (string, error) {
		return jumper.Jump(ctx, terminal.Session{Engine: a.Engine, Host: a.Session.Host, PID: a.Session.PID, ID: a.Session.Session})
	}
	w.start = func(ctx context.Context, folder, engine string) (string, error) {
		info, err := os.Stat(folder)
		if err != nil || !info.IsDir() {
			return "", errors.New("Its folder is not on this computer.")
		}
		return jumper.Start(ctx, folder, engine)
	}
	return w
}

func parseFrameSize(size string) (int, int, error) {
	invalid := func() (int, int, error) {
		return 0, 0, fmt.Errorf("invalid frame size %q (want WIDTHxHEIGHT)", size)
	}
	widthText, heightText, ok := strings.Cut(size, "x")
	if !ok {
		return invalid()
	}
	width, widthErr := strconv.Atoi(widthText)
	height, heightErr := strconv.Atoi(heightText)
	if widthErr != nil || heightErr != nil || width <= 0 || height <= 0 {
		return invalid()
	}
	return width, height, nil
}

func runFrame(ctx context.Context, read ui.ReadFeed, note string, width, height int, stdout, stderr io.Writer) int {
	feed, err := read(ctx)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, ui.RenderOverview(board.Overview(feed), width, height, note))
	return 0
}
