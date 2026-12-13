package release

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var when = time.Date(2026, 12, 5, 4, 30, 0, 0, time.UTC)

// entries lists a tar.gz: each name with its mode, and the files' text.
func entries(t *testing.T, data []byte) ([]string, map[string]string) {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(zr)
	var names []string
	texts := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if !h.ModTime.Equal(when) || h.Uid != 0 || h.Gid != 0 || h.Uname != "" || h.Gname != "" {
			t.Errorf("%s: header %+v", h.Name, h)
		}
		names = append(names, h.Name+" "+h.FileInfo().Mode().String())
		body, _ := io.ReadAll(tr)
		texts[h.Name] = string(body)
	}
	return names, texts
}

func TestArchiveIsTheSameEachTime(t *testing.T) {
	files := []File{{"hq", 0o755, []byte("binary")}, {"LICENSE.md", 0o644, []byte("MIT")}}
	var a, b bytes.Buffer
	if err := Archive(&a, "1mb-hq_0.1.0_linux_amd64", files, when); err != nil {
		t.Fatal(err)
	}
	if err := Archive(&b, "1mb-hq_0.1.0_linux_amd64", files, when); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatal("two archives of the same files differ")
	}
	names, texts := entries(t, a.Bytes())
	want := []string{"1mb-hq_0.1.0_linux_amd64/ drwxr-xr-x", "1mb-hq_0.1.0_linux_amd64/hq -rwxr-xr-x", "1mb-hq_0.1.0_linux_amd64/LICENSE.md -rw-r--r--"}
	if !reflect.DeepEqual(names, want) || texts["1mb-hq_0.1.0_linux_amd64/hq"] != "binary" {
		t.Errorf("names %v, texts %v", names, texts)
	}
}

func TestSumsReadLikeShasum(t *testing.T) {
	got := Sums(map[string][]byte{"b.tar.gz": []byte("two"), "a.tar.gz": []byte("one")})
	sum := func(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
	if want := sum("one") + "  a.tar.gz\n" + sum("two") + "  b.tar.gz\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCheckVersion(t *testing.T) {
	for _, ok := range []string{"v0.1.0", "v1.20.3", "v0.1.0-rc.1"} {
		if err := CheckVersion(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "0.1.0", "v1", "v1.2", "v1.2.3 ", "v1.2.3/x", "dev"} {
		if CheckVersion(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func module(t *testing.T, path, version, licenceName, text string) Module {
	t.Helper()
	dir := t.TempDir()
	if licenceName != "" {
		if err := os.WriteFile(filepath.Join(dir, licenceName), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+path+"\n"), 0o644)
	return Module{Path: path, Version: version, Dir: dir}
}

func TestNoticesCarryEachModulesLicence(t *testing.T) {
	a := module(t, "example.com/zeta", "v1.0.0", "LICENSE", "Zeta licence text\n")
	b := module(t, "example.com/alpha", "v0.2.0", "LICENSE.md", "Alpha licence text")
	c := module(t, "example.com/copy", "v3.0.0", "COPYING", "Copying text")
	got, err := Notices([]byte("Go licence text\n"), []Module{a, b, c, a})
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	order := []string{"## Go", "Go licence text", "## example.com/alpha v0.2.0", "Alpha licence text",
		"## example.com/copy v3.0.0", "Copying text", "## example.com/zeta v1.0.0", "Zeta licence text"}
	at := 0
	for _, want := range order {
		i := strings.Index(text[at:], want)
		if i < 0 {
			t.Fatalf("%q missing or out of order in\n%s", want, text)
		}
		at += i + len(want)
	}
	if strings.Count(text, "example.com/zeta") != 1 {
		t.Error("a module listed twice")
	}
	if _, err := Notices([]byte("Go"), []Module{module(t, "example.com/none", "v1.0.0", "", "")}); err == nil || !strings.Contains(err.Error(), "example.com/none") {
		t.Errorf("a module without a licence: %v", err)
	}
}

func plan(t *testing.T) (Plan, *[]string) {
	t.Helper()
	var built []string
	mod := module(t, "example.com/lib", "v1.0.0", "LICENSE", "Lib licence")
	return Plan{
		Version: "v0.1.0",
		Out:     filepath.Join(t.TempDir(), "dist"),
		Time:    when,
		Build: func(target Target, version, out string) error {
			built = append(built, target.OS+"/"+target.Arch+" "+version)
			return os.WriteFile(out, []byte("binary for "+target.OS+"/"+target.Arch), 0o755)
		},
		Modules:   func(Target) ([]Module, error) { return []Module{mod}, nil },
		GoLicence: []byte("Go licence"),
		Docs:      []File{{"LICENSE.md", 0o644, []byte("MIT")}, {"README.md", 0o644, []byte("Read me")}},
		Private:   []string{"/home/someone"},
	}, &built
}

func TestRunWritesEachTargetAndTheSums(t *testing.T) {
	p, built := plan(t)
	names, err := p.Run()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"1mb-hq_0.1.0_darwin_amd64.tar.gz", "1mb-hq_0.1.0_darwin_arm64.tar.gz", "1mb-hq_0.1.0_linux_amd64.tar.gz", "1mb-hq_0.1.0_linux_arm64.tar.gz", "SHA256SUMS"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("names %v", names)
	}
	if len(*built) != 4 || (*built)[0] != "darwin/arm64 v0.1.0" {
		t.Errorf("built %v", *built)
	}
	sums := map[string][]byte{}
	for _, name := range names[:4] {
		data, err := os.ReadFile(filepath.Join(p.Out, name))
		if err != nil {
			t.Fatal(err)
		}
		sums[name] = data
	}
	if text, _ := os.ReadFile(filepath.Join(p.Out, "SHA256SUMS")); string(text) != Sums(sums) {
		t.Errorf("SHA256SUMS:\n%s", text)
	}
	list, texts := entries(t, sums["1mb-hq_0.1.0_linux_arm64.tar.gz"])
	dir := "1mb-hq_0.1.0_linux_arm64/"
	wantList := []string{dir + " drwxr-xr-x", dir + "hq -rwxr-xr-x", dir + "LICENSE.md -rw-r--r--", dir + "README.md -rw-r--r--", dir + "THIRD_PARTY_NOTICES.md -rw-r--r--"}
	if !reflect.DeepEqual(list, wantList) || texts[dir+"hq"] != "binary for linux/arm64" || !strings.Contains(texts[dir+"THIRD_PARTY_NOTICES.md"], "Lib licence") {
		t.Errorf("archive %v %v", list, texts)
	}
	if _, err := os.Stat(filepath.Join(p.Out, "hq")); !errors.Is(err, os.ErrNotExist) {
		t.Error("a loose binary was left in the output")
	}
}

func TestRunRefuses(t *testing.T) {
	for name, change := range map[string]func(*Plan){
		"a bad version":  func(p *Plan) { p.Version = "0.1" },
		"a changed tree": func(p *Plan) { p.Dirty = true },
		"a used folder": func(p *Plan) {
			os.MkdirAll(p.Out, 0o755)
			os.WriteFile(filepath.Join(p.Out, "SHA256SUMS"), []byte("old"), 0o644)
		},
		"a private path in a binary": func(p *Plan) {
			p.Build = func(target Target, version, out string) error {
				return os.WriteFile(out, []byte("built in /home/someone/src"), 0o755)
			}
		},
		"a failed build": func(p *Plan) {
			p.Build = func(Target, string, string) error { return errors.New("no compiler") }
		},
	} {
		p, _ := plan(t)
		change(&p)
		if _, err := p.Run(); err == nil {
			t.Errorf("%s: no error", name)
		}
		if entries, _ := os.ReadDir(p.Out); name != "a used folder" && len(entries) > 0 {
			t.Errorf("%s: left %d files", name, len(entries))
		}
	}
}

// signed gives a plan whose Sign marks each binary it signs and whose Notarize keeps what it was sent.
func signed(t *testing.T) (Plan, *[]string, *map[string]string) {
	t.Helper()
	p, _ := plan(t)
	var order []string
	sent := map[string]string{}
	p.Sign = func(binary string) error {
		data, err := os.ReadFile(binary)
		if err != nil {
			return err
		}
		order = append(order, "sign "+filepath.Base(binary))
		return os.WriteFile(binary, append(data, " signed"...), 0o755)
	}
	p.Notarize = func(zipPath string) error {
		order = append(order, "notarize")
		zr, err := zip.OpenReader(zipPath)
		if err != nil {
			return err
		}
		defer zr.Close()
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			body, _ := io.ReadAll(rc)
			rc.Close()
			sent[f.Name+" "+f.Mode().String()] = string(body)
		}
		return nil
	}
	return p, &order, &sent
}

// With Sign and Notarize, the macOS binaries are signed, sent to the notary service together after every target
// built, and the archives carry the signed binaries; Linux is left as built.
func TestRunSignsAndNotarizesTheMacBinaries(t *testing.T) {
	p, order, sent := signed(t)
	names, err := p.Run()
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"sign 1mb-hq_0.1.0_darwin_arm64", "sign 1mb-hq_0.1.0_darwin_amd64", "notarize"}
	if !reflect.DeepEqual(*order, wantOrder) {
		t.Errorf("order %v", *order)
	}
	wantSent := map[string]string{
		"1mb-hq_0.1.0_darwin_arm64/hq -rwxr-xr-x": "binary for darwin/arm64 signed",
		"1mb-hq_0.1.0_darwin_amd64/hq -rwxr-xr-x": "binary for darwin/amd64 signed",
	}
	if !reflect.DeepEqual(*sent, wantSent) {
		t.Errorf("sent %v", *sent)
	}
	for _, c := range []struct{ archive, hq string }{
		{"1mb-hq_0.1.0_darwin_arm64", "binary for darwin/arm64 signed"},
		{"1mb-hq_0.1.0_linux_amd64", "binary for linux/amd64"},
	} {
		data, err := os.ReadFile(filepath.Join(p.Out, c.archive+".tar.gz"))
		if err != nil {
			t.Fatal(err)
		}
		if _, texts := entries(t, data); texts[c.archive+"/hq"] != c.hq {
			t.Errorf("%s holds %q", c.archive, texts[c.archive+"/hq"])
		}
	}
	if len(names) != 5 {
		t.Errorf("names %v", names)
	}
}

// Nothing is written when a signature fails, when Apple does not accept the binaries, or when signing has no notary.
func TestRunRefusesAnUnacceptedRelease(t *testing.T) {
	for name, change := range map[string]func(*Plan){
		"a failed signature":       func(p *Plan) { p.Sign = func(string) error { return errors.New("no identity") } },
		"a refused notarization":   func(p *Plan) { p.Notarize = func(string) error { return errors.New("Invalid") } },
		"signing with no notary":   func(p *Plan) { p.Notarize = nil },
		"a notary with no signing": func(p *Plan) { p.Sign = nil },
	} {
		p, _, _ := signed(t)
		change(&p)
		if _, err := p.Run(); err == nil {
			t.Errorf("%s: no error", name)
		}
		if entries, _ := os.ReadDir(p.Out); len(entries) > 0 {
			t.Errorf("%s: left %d files", name, len(entries))
		}
	}
}
