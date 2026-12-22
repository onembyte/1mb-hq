package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime/debug"
	"strings"
)

const (
	brewName = "onembyte/tap/1mb-hq"
	goName   = "github.com/onembyte/1mb-hq/cmd/hq@latest"
	releases = "https://github.com/onembyte/1mb-hq/releases/latest"
)

// isUpdate says whether the command is hq update, which takes nothing after it.
func isUpdate(args []string) (bool, error) {
	if len(args) == 0 || args[0] != "update" {
		return false, nil
	}
	if len(args) > 1 {
		return true, errors.New("hq update takes nothing after it")
	}
	return true, nil
}

// update gets the newest release with the tool that installed the board: Homebrew or Go. The board never replaces
// its own file, so for any other install it says where the new one is. exe is the running program, links followed.
func update(ctx context.Context, exe, stamped string, info *debug.BuildInfo, run func(ctx context.Context, name string, args ...string) error, out io.Writer) error {
	var steps [][]string
	switch {
	case strings.Contains(filepath.ToSlash(exe), "/Caskroom/1mb-hq/"):
		steps = [][]string{{"brew", "update"}, {"brew", "upgrade", "--cask", brewName}}
	case stamped != "":
		return errors.New("this hq came from a release archive: get the new one at " + releases)
	case fromCheckout(info):
		return errors.New("this hq was built from a clone: run its bin/hq update")
	case info != nil && strings.HasPrefix(info.Main.Version, "v"):
		steps = [][]string{{"go", "install", goName}}
	default:
		return errors.New("this hq does not say how it was installed: get the new one at " + releases)
	}
	for _, step := range steps {
		command := strings.Join(step, " ")
		fmt.Fprintln(out, "Running "+command)
		if err := run(ctx, step[0], step[1:]...); err != nil {
			return fmt.Errorf("%s did not finish: %w", command, err)
		}
	}
	fmt.Fprintln(out, "This is the newest version. If a board is open, quit it with q and start it again.")
	return nil
}

// fromCheckout says whether the program was built in a clone: Go records the commit only then.
func fromCheckout(info *debug.BuildInfo) bool {
	if info == nil {
		return false
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return true
		}
	}
	return false
}
