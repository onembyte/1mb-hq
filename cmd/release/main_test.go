package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/onembyte/1mb-hq/internal/release"
)

func TestModulesFromGoList(t *testing.T) {
	stream := `{"ImportPath":"fmt","Standard":true}
{"ImportPath":"example.com/lib/a","Module":{"Path":"example.com/lib","Version":"v1.2.0","Dir":"/cache/lib-v1.2.0"}}
{"ImportPath":"example.com/lib/b","Module":{"Path":"example.com/lib","Version":"v1.2.0","Dir":"/cache/lib-v1.2.0"}}
{"ImportPath":"github.com/onembyte/1mb-hq/cmd/hq","Module":{"Path":"github.com/onembyte/1mb-hq","Main":true,"Dir":"/src"}}
{"ImportPath":"example.com/other","Module":{"Path":"example.com/other","Version":"v0.1.0","Dir":"/cache/other-v0.1.0","Replace":{"Path":"example.com/fork","Version":"v0.1.1","Dir":"/cache/fork-v0.1.1"}}}
`
	got, err := modules(strings.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	want := []release.Module{{Path: "example.com/lib", Version: "v1.2.0", Dir: "/cache/lib-v1.2.0"},
		{Path: "example.com/fork", Version: "v0.1.1", Dir: "/cache/fork-v0.1.1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if _, err := modules(strings.NewReader("{")); err == nil {
		t.Error("a broken stream was read")
	}
}

// Go's licence sits in GOROOT, or one folder up where a package manager moves it (Homebrew: libexec is GOROOT).
func TestGoLicence(t *testing.T) {
	plain := t.TempDir()
	os.WriteFile(filepath.Join(plain, "LICENSE"), []byte("Go plain"), 0o644)
	brew := t.TempDir()
	os.Mkdir(filepath.Join(brew, "libexec"), 0o755)
	os.WriteFile(filepath.Join(brew, "LICENSE"), []byte("Go brew"), 0o644)
	for dir, want := range map[string]string{plain: "Go plain", filepath.Join(brew, "libexec"): "Go brew"} {
		if got, err := goLicence(dir); err != nil || string(got) != want {
			t.Errorf("%s: %q, %v", dir, got, err)
		}
	}
	if _, err := goLicence(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("no licence found, no error")
	}
}

// notarytool's JSON answer: only "Accepted" passes, and the submission id comes back for its log.
func TestNotaryAnswer(t *testing.T) {
	for _, c := range []struct {
		json, id string
		ok       bool
	}{
		{`{"id":"a1b2","status":"Accepted","message":"Processing complete"}`, "a1b2", true},
		{`{"id":"c3d4","status":"Invalid","message":"Processing complete"}`, "c3d4", false},
		{`{"id":"e5f6","status":"In Progress"}`, "e5f6", false},
		{`not json`, "", false},
	} {
		id, err := notaryAnswer([]byte(c.json))
		if id != c.id || (err == nil) != c.ok {
			t.Errorf("%s: id %q, err %v", c.json, id, err)
		}
	}
}

// The commands that sign one binary: hardened runtime, a secure timestamp and a fixed identifier, then a strict check.
func TestSignCommands(t *testing.T) {
	got := signCommands("Developer ID Application", "/w/hq")
	want := [][]string{
		{"codesign", "--force", "--options", "runtime", "--timestamp", "--identifier", "io.github.onembyte.1mb-hq",
			"--sign", "Developer ID Application", "/w/hq"},
		{"codesign", "--verify", "--strict", "--verbose=2", "/w/hq"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}
