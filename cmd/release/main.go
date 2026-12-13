// Command release builds the board's release archives into a folder on this computer:
//
//	go run ./cmd/release -version v0.1.0
//
// It builds macOS and Linux for arm64 and amd64 from the committed tree, with the version stamped and the build
// paths stripped, and writes one archive per system and SHA256SUMS to dist/<version>. It publishes nothing.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/release"
)

// modules reads `go list -deps -json`: the modules built in, each once, as replaced if replaced, without the main
// module.
func modules(r io.Reader) ([]release.Module, error) {
	type module struct {
		Path, Version, Dir string
		Main               bool
		Replace            *module
	}
	var out []release.Module
	seen := map[string]bool{}
	decoder := json.NewDecoder(r)
	for {
		var pkg struct{ Module *module }
		if err := decoder.Decode(&pkg); errors.Is(err, io.EOF) {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		m := pkg.Module
		if m == nil || m.Main {
			continue
		}
		if m.Replace != nil {
			m = m.Replace
		}
		if key := m.Path + " " + m.Version; !seen[key] {
			seen[key] = true
			out = append(out, release.Module{Path: m.Path, Version: m.Version, Dir: m.Dir})
		}
	}
}

// goLicence reads Go's licence from GOROOT, or from the folder above it, where Homebrew moves it.
func goLicence(goroot string) ([]byte, error) {
	for _, dir := range []string{goroot, filepath.Dir(goroot)} {
		if data, err := os.ReadFile(filepath.Join(dir, "LICENSE")); err == nil {
			return data, nil
		}
	}
	return nil, fmt.Errorf("Go's licence is not in %s or the folder above it", goroot)
}

func goCommand(target release.Target, args ...string) *exec.Cmd {
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOOS="+target.OS, "GOARCH="+target.Arch, "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	return cmd
}

func output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

func main() {
	version := flag.String("version", "", "the version to stamp, such as v0.1.0")
	out := flag.String("out", "", "the folder for the archives (default dist/<version>)")
	flag.Parse()
	if err := run(*version, *out); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(version, out string) error {
	if _, err := os.Stat("go.mod"); err != nil {
		return errors.New("run it from the repo's top folder")
	}
	if out == "" {
		out = filepath.Join("dist", version)
	}
	status, err := output("git", "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("git status: %w", err)
	}
	stamp, err := output("git", "log", "-1", "--format=%ct")
	if err != nil {
		return fmt.Errorf("git log: %w", err)
	}
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return fmt.Errorf("the commit time %q: %w", stamp, err)
	}
	goroot, err := output("go", "env", "GOROOT")
	if err != nil {
		return err
	}
	goLicenceText, err := goLicence(goroot)
	if err != nil {
		return err
	}
	var docs []release.File
	for _, name := range []string{"LICENSE.md", "README.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		docs = append(docs, release.File{Name: name, Mode: 0o644, Data: data})
	}
	home, _ := os.UserHomeDir()
	names, err := release.Plan{
		Version: version,
		Out:     out,
		Time:    time.Unix(seconds, 0).UTC(),
		Dirty:   status != "",
		Build: func(target release.Target, version, binary string) error {
			return goCommand(target, "build", "-trimpath", "-ldflags", "-s -w -X main.version="+version, "-o", binary, "./cmd/hq").Run()
		},
		Modules: func(target release.Target) ([]release.Module, error) {
			listed, err := goCommand(target, "list", "-deps", "-json", "./cmd/hq").Output()
			if err != nil {
				return nil, err
			}
			return modules(bytes.NewReader(listed))
		},
		GoLicence: goLicenceText,
		Docs:      docs,
		Private:   []string{home},
	}.Run()
	if err != nil {
		return err
	}
	for _, name := range names {
		fmt.Println(filepath.Join(out, name))
	}
	return nil
}
