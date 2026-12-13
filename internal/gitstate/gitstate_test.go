package gitstate

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/onembyte/1mb-hq/internal/board"
)

type fake struct {
	calls   []string
	replies map[string]string
	fails   map[string]bool
}

func (f *fake) run(_ context.Context, name string, args ...string) ([]byte, error) {
	line := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, line)
	for key, failed := range f.fails {
		if failed && strings.Contains(line, key) {
			return nil, errors.New("exit status 128")
		}
	}
	for key, reply := range f.replies {
		if strings.Contains(line, key) {
			return []byte(reply), nil
		}
	}
	return nil, nil
}

const status = `# branch.oid 1234567890abcdef
# branch.head main
# branch.upstream origin/main
# branch.ab +2 -1
1 .M N... 100644 100644 100644 aaa bbb notes.go
1 A. N... 000000 100644 100644 000 ccc search.go
? scratch.txt
`

func TestReadParsesBranchChangesAndRemote(t *testing.T) {
	f := &fake{replies: map[string]string{
		"status --porcelain=v2 --branch": status,
		"log -1 --format=%cs":            "2026-12-03\n",
		"remote get-url origin":          "git@github.com:someone/notes.git\n",
	}}
	health, remote, ok := Read(context.Background(), f.run, "/w/tools/notes")
	want := board.CodeHealth{Branch: "main", Dirty: 3, Ahead: 2, Behind: 1, Upstream: true, Remote: true, LastCommit: "2026-12-03"}
	if !ok || health != want || remote != "github.com/someone/notes" {
		t.Fatalf("got %+v %q %v", health, remote, ok)
	}
	for _, c := range f.calls {
		if !strings.HasPrefix(c, "git -C /w/tools/notes ") {
			t.Errorf("a call outside the project: %q", c)
		}
	}
}

func TestReadWithoutUpstreamOrRemote(t *testing.T) {
	f := &fake{replies: map[string]string{
		"status --porcelain=v2 --branch": "# branch.oid (initial)\n# branch.head master\n",
		"log -1 --format=%cs":            "",
	}, fails: map[string]bool{"remote get-url origin": true}}
	health, remote, ok := Read(context.Background(), f.run, "/w/x")
	if !ok || health != (board.CodeHealth{Branch: "master"}) || remote != "" {
		t.Fatalf("got %+v %q %v", health, remote, ok)
	}
}

func TestReadOutsideARepository(t *testing.T) {
	f := &fake{fails: map[string]bool{"status": true}}
	if _, _, ok := Read(context.Background(), f.run, "/w/y"); ok || len(f.calls) != 1 {
		t.Fatalf("ok %v, calls %v", ok, f.calls)
	}
}

func TestRemoteNames(t *testing.T) {
	for in, want := range map[string]string{
		"https://github.com/someone/notes.git":   "github.com/someone/notes",
		"git@github.com:someone/notes.git":       "github.com/someone/notes",
		"ssh://git@gitlab.example.org/a/b.git":   "gitlab.example.org/a/b",
		"https://user:secret@github.com/a/b.git": "github.com/a/b",
		"/Users/someone/repos/notes.git":         "notes",
		"https://github.com/someone/notes\n":     "github.com/someone/notes",
	} {
		if got := remoteName(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
