package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/onembyte/1mb-hq/internal/board"
)

func TestParseFrameSize(t *testing.T) {
	for _, tc := range []struct {
		input         string
		width, height int
		valid         bool
	}{
		{"160x46", 160, 46, true},
		{"80x24", 80, 24, true},
		{"0x46", 0, 0, false},
		{"160x0", 0, 0, false},
		{"160X46", 0, 0, false},
		{"160x46x2", 0, 0, false},
		{"bad", 0, 0, false},
	} {
		width, height, err := parseFrameSize(tc.input)
		if (err == nil) != tc.valid || (tc.valid && (width != tc.width || height != tc.height)) {
			t.Errorf("parseFrameSize(%q) = %d, %d, %v", tc.input, width, height, err)
		}
	}
}

func TestRunFrameReadsOnceAndPrintsOverview(t *testing.T) {
	file, err := os.Open("../../internal/board/testdata/board.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	feed, err := board.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	reads := 0
	read := func(context.Context) (board.Feed, error) { reads++; return feed, nil }
	var out, errOut bytes.Buffer
	if code := runFrame(context.Background(), read, "live", 160, 46, &out, &errOut); code != 0 || reads != 1 || errOut.Len() != 0 {
		t.Fatalf("code %d, reads %d, stderr %q", code, reads, errOut.String())
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 46 || !strings.Contains(ansi.Strip(out.String()), "Waiting on you") {
		t.Fatalf("unexpected frame: %d lines", len(lines))
	}
	if !strings.Contains(out.String(), "\x1b[") {
		t.Fatal("frame has no ANSI colour")
	}
}

func TestRunFrameReadFailure(t *testing.T) {
	reads := 0
	read := func(context.Context) (board.Feed, error) { reads++; return board.Feed{}, errors.New("offline") }
	var out, errOut bytes.Buffer
	if code := runFrame(context.Background(), read, "live", 160, 46, &out, &errOut); code != 1 || reads != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "offline") {
		t.Fatalf("code %d, reads %d, stdout %q, stderr %q", code, reads, out.String(), errOut.String())
	}
}

// A printed frame says where it read from, as the live board does.
func TestRunFrameSaysWhereItReads(t *testing.T) {
	read := func(context.Context) (board.Feed, error) { return board.Feed{ProjectsView: &board.ProjectsView{}}, nil }
	var out, errOut bytes.Buffer
	if code := runFrame(context.Background(), read, "local", 120, 20, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	if s := ansi.Strip(out.String()); !strings.Contains(s, " local ") || strings.Contains(s, " live ") ||
		!strings.Contains(s, "No projects found") {
		t.Errorf("frame:\n%s", s)
	}
}
