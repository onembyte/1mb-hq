package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
)

// settings say where the board reads from: a board server when a URL is given, by -url or HQ_URL; otherwise the
// computer it runs on, with projects under the roots (the folder it starts in, or -roots).
type settings struct {
	url     string
	host    string
	roots   []string // absolute and clean
	every   time.Duration
	frame   string
	version bool
}

// Refresh intervals when -every is not given: the server pushes changes, so its refresh is only a fallback; the
// local source has no push, so it reads more often.
const (
	serverEvery = 30 * time.Second
	localEvery  = 10 * time.Second
)

func parseSettings(args []string, getenv func(string) string, cwd, home string, output io.Writer) (settings, error) {
	flags := flag.NewFlagSet("hq", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.Usage = func() {
		fmt.Fprintln(output, "hq opens the board; hq update gets the newest version. The options:")
		flags.PrintDefaults()
	}
	url := flags.String("url", getenv("HQ_URL"), "a board server, such as http://localhost:8080 (default $HQ_URL); "+
		"without one, the board reads this computer's files")
	host := flags.String("host", strings.TrimSpace(getenv("HQ_HOST")), "the name a board server gives this computer's sessions (default $HQ_HOST, else this computer's name)")
	roots := flags.String("roots", "", "folders holding projects, comma-separated (default: the current folder)")
	every := flags.Duration("every", 0, "how often to read again (default 10s, or 30s from a server)")
	frame := flags.String("frame", "", "print one Overview frame at WIDTHxHEIGHT and exit")
	showVersion := flags.Bool("version", false, "print the version and exit")
	if err := flags.Parse(args); err != nil {
		return settings{}, err
	}
	if flags.NArg() > 0 {
		return settings{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	s := settings{url: strings.TrimSpace(*url), host: strings.TrimSpace(*host), every: *every, frame: *frame, version: *showVersion}
	given := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if given["every"] && s.every <= 0 {
		return settings{}, errors.New("-every must be above zero")
	}
	if s.url != "" {
		if given["roots"] {
			return settings{}, errors.New("-roots reads this computer's files, so it does not go with a server URL")
		}
		if s.every == 0 {
			s.every = serverEvery
		}
		return s, nil
	}
	if s.every == 0 {
		s.every = localEvery
	}
	if !given["roots"] {
		s.roots = []string{filepath.Clean(cwd)}
		return s, nil
	}
	for _, root := range strings.Split(*roots, ",") {
		root = strings.TrimSpace(root)
		switch {
		case root == "":
			continue
		case root == "~":
			root = home
		case strings.HasPrefix(root, "~/"):
			root = filepath.Join(home, root[2:])
		case !filepath.IsAbs(root):
			root = filepath.Join(cwd, root)
		}
		s.roots = append(s.roots, filepath.Clean(root))
	}
	if len(s.roots) == 0 {
		return settings{}, errors.New("-roots names no folder")
	}
	return s, nil
}
