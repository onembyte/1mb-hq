// Command release builds the board's release archives into a folder on this computer:
//
//	go run ./cmd/release -version v0.1.0
//	go run ./cmd/release -version v0.1.0 -sign
//	go run ./cmd/release -cask v0.1.0 > Casks/1mb-hq.rb
//	go run ./cmd/release -cask v0.1.0 -sums dist/v0.1.0/SHA256SUMS
//
// It builds macOS and Linux for arm64 and amd64 from the committed tree, with the version stamped and the build
// paths stripped, and writes one archive per system and SHA256SUMS to dist/<version>. It publishes nothing.
// With -cask, it prints the cask for the tap from the release's own sums and publishes nothing.
//
// With -sign, on a Mac, the macOS binaries are signed with a Developer ID Application identity from the keychain
// (hardened runtime, secure timestamp) and sent to Apple's notary service with a stored notarytool profile; nothing
// is written unless Apple accepts them. Create the profile once with
// `xcrun notarytool store-credentials 1mb-hq-notary --apple-id ... --team-id ...`.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// signCommands are the commands that sign one binary and check the signature.
func signCommands(identity, binary string) [][]string {
	return [][]string{
		{"codesign", "--force", "--options", "runtime", "--timestamp", "--identifier", "io.github.onembyte.1mb-hq",
			"--sign", identity, binary},
		{"codesign", "--verify", "--strict", "--verbose=2", binary},
	}
}

// notaryAnswer reads `notarytool submit --wait --output-format json`: the submission id, and an error unless Apple
// accepted it.
func notaryAnswer(out []byte) (string, error) {
	var answer struct{ ID, Status, Message string }
	if err := json.Unmarshal(out, &answer); err != nil {
		return "", fmt.Errorf("notarytool's answer cannot be read: %w", err)
	}
	if answer.Status != "Accepted" {
		return answer.ID, fmt.Errorf("Apple's answer is %q: %s", answer.Status, answer.Message)
	}
	return answer.ID, nil
}

func sign(identity string) func(string) error {
	return func(binary string) error {
		for _, args := range signCommands(identity, binary) {
			cmd := exec.Command(args[0], args[1:]...)
			cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("%s: %w", strings.Join(args[:2], " "), err)
			}
		}
		return nil
	}
}

func notarize(profile string) func(string) error {
	return func(zipPath string) error {
		fmt.Fprintln(os.Stderr, "release: sending the macOS binaries to Apple's notary service and waiting for its answer")
		cmd := exec.Command("xcrun", "notarytool", "submit", zipPath, "--keychain-profile", profile, "--wait",
			"--output-format", "json")
		cmd.Stderr = os.Stderr
		out, runErr := cmd.Output()
		id, err := notaryAnswer(out)
		if err != nil && id != "" {
			logCmd := exec.Command("xcrun", "notarytool", "log", id, "--keychain-profile", profile)
			logCmd.Stdout, logCmd.Stderr = os.Stderr, os.Stderr
			_ = logCmd.Run()
		}
		if err == nil && runErr != nil {
			err = runErr
		}
		return err
	}
}

func output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

func main() {
	version := flag.String("version", "", "the version to stamp, such as v0.1.0")
	cask := flag.String("cask", "", "print the Homebrew cask for a published release, from its SHA256SUMS")
	sums := flag.String("sums", "", "with -cask, read this SHA256SUMS instead of the published one")
	out := flag.String("out", "", "the folder for the archives (default dist/<version>)")
	signRelease := flag.Bool("sign", false, "sign the macOS binaries and have Apple notarize them (on a Mac)")
	identity := flag.String("identity", "Developer ID Application", "the keychain identity to sign with, or a unique part of its name")
	profile := flag.String("notary-profile", "1mb-hq-notary", "the notarytool keychain profile to send with")
	flag.Parse()
	given := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if given["cask"] {
		if given["version"] || given["sign"] {
			fmt.Fprintln(os.Stderr, "release: -cask runs alone")
			os.Exit(1)
		}
		text, err := caskFor(context.Background(), &http.Client{Timeout: 30 * time.Second}, *cask, *sums)
		if err != nil {
			fmt.Fprintln(os.Stderr, "release:", err)
			os.Exit(1)
		}
		fmt.Print(text)
		return
	}
	if given["sums"] {
		fmt.Fprintln(os.Stderr, "release: -sums needs -cask")
		os.Exit(1)
	}
	var signing *signer
	if *signRelease {
		signing = &signer{identity: *identity, profile: *profile}
	}
	if err := run(*version, *out, signing); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

// signer says how to sign and notarize the macOS binaries.
type signer struct{ identity, profile string }

func run(version, out string, signing *signer) error {
	if _, err := os.Stat("go.mod"); err != nil {
		return errors.New("run it from the repo's top folder")
	}
	if signing != nil && runtime.GOOS != "darwin" {
		return errors.New("-sign needs a Mac: codesign and notarytool come with Xcode")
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
	plan := release.Plan{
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
	}
	if signing != nil {
		plan.Sign, plan.Notarize = sign(signing.identity), notarize(signing.profile)
	}
	names, err := plan.Run()
	if err != nil {
		return err
	}
	for _, name := range names {
		fmt.Println(filepath.Join(out, name))
	}
	return nil
}
