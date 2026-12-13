// Package release builds the board's release archives on this computer: one per target, each the same
// bytes every time for the same commit, with the licence, the README and the notices of everything built in, and a
// SHA256SUMS file that `shasum -a 256 -c` reads. Nothing is published here; publishing is the person's own step.
package release

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Target is one system the board is built for.
type Target struct{ OS, Arch string }

// Targets are built in this order.
var Targets = []Target{{"darwin", "arm64"}, {"darwin", "amd64"}, {"linux", "arm64"}, {"linux", "amd64"}}

// Module is a Go module built into the binary; Dir is its folder in the module cache, which holds its licence.
type Module struct{ Path, Version, Dir string }

// File is one file of an archive.
type File struct {
	Name string
	Mode int64
	Data []byte
}

var semver = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)

// CheckVersion accepts a version such as v0.1.0 or v0.1.0-rc.1.
func CheckVersion(v string) error {
	if !semver.MatchString(v) {
		return fmt.Errorf("version %q is not like v0.1.0", v)
	}
	return nil
}

// Archive writes files as a gzipped tar inside folder. The bytes depend only on the arguments: every entry has the
// same time, no owner, and the gzip header no name or time.
func Archive(w io.Writer, folder string, files []File, modTime time.Time) error {
	zw, err := gzip.NewWriterLevel(w, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(zw)
	write := func(h *tar.Header, data []byte) error {
		h.ModTime, h.Format = modTime, tar.FormatUSTAR
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	if err := write(&tar.Header{Name: folder + "/", Mode: 0o755, Typeflag: tar.TypeDir}, nil); err != nil {
		return err
	}
	for _, f := range files {
		if err := write(&tar.Header{Name: folder + "/" + f.Name, Mode: f.Mode, Size: int64(len(f.Data)), Typeflag: tar.TypeReg}, f.Data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return zw.Close()
}

// Sums is the SHA256SUMS text: one "digest  name" line per file, by name.
func Sums(files map[string][]byte) string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, name := range names {
		sum := sha256.Sum256(files[name])
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	}
	return b.String()
}

var licenceName = regexp.MustCompile(`(?i)^(licen[cs]e|copying)(\.(md|txt))?$`)

func licence(dir string) ([]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() && licenceName.MatchString(e.Name()) {
			return os.ReadFile(filepath.Join(dir, e.Name()))
		}
	}
	return nil, os.ErrNotExist
}

// Notices is THIRD_PARTY_NOTICES.md: Go's licence, then each module's, by path, each once. A module without a
// licence file is an error, so nothing ships without its notice.
func Notices(goLicence []byte, modules []Module) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("# Third-party notices\n\nhq is built with Go and the modules below. Their licences follow, as their authors wrote them.\n\n")
	fmt.Fprintf(&b, "## Go\n\n%s\n", strings.TrimRight(string(goLicence), "\n"))
	sorted := append([]Module(nil), modules...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	seen := map[string]bool{}
	for _, m := range sorted {
		key := m.Path + " " + m.Version
		if seen[key] {
			continue
		}
		seen[key] = true
		text, err := licence(m.Dir)
		if err != nil {
			return nil, fmt.Errorf("%s: no licence file in its folder", key)
		}
		fmt.Fprintf(&b, "\n## %s\n\n%s\n", key, strings.TrimRight(string(text), "\n"))
	}
	return b.Bytes(), nil
}

// Plan is one release. Build writes the binary for a target to out, with the version stamped; Modules lists what a
// target's binary has built in. Private holds strings no binary may contain, such as the builder's home folder.
type Plan struct {
	Version   string
	Out       string
	Time      time.Time
	Dirty     bool
	Build     func(target Target, version, out string) error
	Modules   func(Target) ([]Module, error)
	GoLicence []byte
	Docs      []File
	Private   []string
	// Sign signs one macOS binary in place. Notarize sends a zip of the signed macOS binaries to Apple's notary
	// service and returns nil only when Apple accepts them. Give both, or neither for an unsigned release.
	Sign     func(binary string) error
	Notarize func(zipPath string) error
}

// Run builds every target and writes the archives and SHA256SUMS to Out, which must be new or empty. With Sign and
// Notarize, the macOS binaries are signed and sent to Apple together once every target has built. It writes nothing
// unless every target built and passed its checks and, when signing, Apple accepted the binaries; it returns the
// names written.
func (p Plan) Run() ([]string, error) {
	if err := CheckVersion(p.Version); err != nil {
		return nil, err
	}
	if (p.Sign == nil) != (p.Notarize == nil) {
		return nil, fmt.Errorf("signing and notarizing go together: give both or neither")
	}
	if p.Dirty {
		return nil, fmt.Errorf("the work tree has uncommitted changes: commit them first, so the release matches its commit")
	}
	if entries, err := os.ReadDir(p.Out); err == nil && len(entries) > 0 {
		return nil, fmt.Errorf("%s already holds files: use a new folder", p.Out)
	}
	work, err := os.MkdirTemp("", "hq-release-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	type output struct {
		target         Target
		folder, binary string
	}
	var built []output
	for _, target := range Targets {
		folder := fmt.Sprintf("1mb-hq_%s_%s_%s", strings.TrimPrefix(p.Version, "v"), target.OS, target.Arch)
		binary := filepath.Join(work, folder)
		if err := p.Build(target, p.Version, binary); err != nil {
			return nil, fmt.Errorf("%s/%s: %w", target.OS, target.Arch, err)
		}
		data, err := os.ReadFile(binary)
		if err != nil {
			return nil, err
		}
		for _, private := range p.Private {
			if private != "" && bytes.Contains(data, []byte(private)) {
				return nil, fmt.Errorf("the %s/%s binary holds a private path: build with -trimpath", target.OS, target.Arch)
			}
		}
		built = append(built, output{target, folder, binary})
	}
	if p.Sign != nil {
		var mac []File
		for _, b := range built {
			if b.target.OS != "darwin" {
				continue
			}
			if err := p.Sign(b.binary); err != nil {
				return nil, fmt.Errorf("signing %s/%s: %w", b.target.OS, b.target.Arch, err)
			}
			data, err := os.ReadFile(b.binary)
			if err != nil {
				return nil, err
			}
			mac = append(mac, File{b.folder + "/hq", 0o755, data})
		}
		zipPath := filepath.Join(work, "notarize.zip")
		if err := writeZip(zipPath, mac, p.Time); err != nil {
			return nil, err
		}
		if err := p.Notarize(zipPath); err != nil {
			return nil, fmt.Errorf("Apple's notary service did not accept the macOS binaries: %w", err)
		}
	}
	archives := map[string][]byte{}
	for _, b := range built {
		target, folder := b.target, b.folder
		data, err := os.ReadFile(b.binary)
		if err != nil {
			return nil, err
		}
		modules, err := p.Modules(target)
		if err != nil {
			return nil, fmt.Errorf("%s/%s modules: %w", target.OS, target.Arch, err)
		}
		notices, err := Notices(p.GoLicence, modules)
		if err != nil {
			return nil, err
		}
		files := append([]File{{"hq", 0o755, data}}, p.Docs...)
		files = append(files, File{"THIRD_PARTY_NOTICES.md", 0o644, notices})
		var archive bytes.Buffer
		if err := Archive(&archive, folder, files, p.Time); err != nil {
			return nil, err
		}
		archives[folder+".tar.gz"] = archive.Bytes()
	}
	if err := os.MkdirAll(p.Out, 0o755); err != nil {
		return nil, err
	}
	var names []string
	for name, data := range archives {
		if err := os.WriteFile(filepath.Join(p.Out, name), data, 0o644); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	if err := os.WriteFile(filepath.Join(p.Out, "SHA256SUMS"), []byte(Sums(archives)), 0o644); err != nil {
		return nil, err
	}
	sort.Strings(names)
	return append(names, "SHA256SUMS"), nil
}

// writeZip writes files to a zip at name, for the notary service: each with its mode and the release's time.
func writeZip(name string, files []File, modTime time.Time) error {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		h := &zip.FileHeader{Name: f.Name, Method: zip.Deflate, Modified: modTime}
		h.SetMode(fs.FileMode(f.Mode))
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := w.Write(f.Data); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(name, buf.Bytes(), 0o644)
}
