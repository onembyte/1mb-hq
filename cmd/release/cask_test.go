package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/1mb-hq/internal/release"
)

const releaseSums = `23f37eb591e7e3b511ad56fc5d053a3b421261e327b41296ae40e54a8196a3b4  1mb-hq_0.1.0_darwin_amd64.tar.gz
37b6c5bcae384888efea47f092da92cac5186cacf1d2c3cd84d073a5cbe8b21d  1mb-hq_0.1.0_darwin_arm64.tar.gz
2ffc45f4a2d6fc6a01a37df6b15c137b84e6bf5c8801895e77f837475f49b7e1  1mb-hq_0.1.0_linux_amd64.tar.gz
c6ae863931db0b27cd451d12763b8aef5247d1517bc6f7a3b6804a8173d2750f  1mb-hq_0.1.0_linux_arm64.tar.gz
`

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func answer(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: io.NopCloser(strings.NewReader(body)),
		Header: http.Header{}}
}

// noNetwork fails the test on any request.
func noNetwork(t *testing.T) *http.Client {
	return &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		t.Errorf("a request was sent: %s", r.URL)
		return answer(500, ""), nil
	})}
}

// The cask comes from the published release's own SHA256SUMS.
func TestCaskReadsThePublishedSums(t *testing.T) {
	var asked []string
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		asked = append(asked, r.Method+" "+r.URL.String())
		return answer(200, releaseSums), nil
	})}
	got, err := caskFor(context.Background(), client, "v0.1.0", "")
	if err != nil {
		t.Fatal(err)
	}
	want, _ := release.Cask("v0.1.0", []byte(releaseSums))
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if len(asked) != 1 || asked[0] != "GET https://github.com/onembyte/1mb-hq/releases/download/v0.1.0/SHA256SUMS" {
		t.Errorf("asked %q", asked)
	}
}

// -sums reads a local file, such as dist/<version>/SHA256SUMS, and sends nothing.
func TestCaskReadsALocalSumsFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "SHA256SUMS")
	if err := os.WriteFile(file, []byte(releaseSums), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := caskFor(context.Background(), noNetwork(t), "v0.1.0", file)
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := release.Cask("v0.1.0", []byte(releaseSums)); got != want {
		t.Errorf("got\n%s", got)
	}
}

func TestCaskRefusesAReleaseThatIsNotThere(t *testing.T) {
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		return answer(404, "Not Found"), nil
	})}
	_, err := caskFor(context.Background(), client, "v9.9.9", "")
	if err == nil || !strings.Contains(err.Error(), "SHA256SUMS") || !strings.Contains(err.Error(), "v9.9.9") {
		t.Errorf("got %v", err)
	}
}

// A pre-release gets no cask, and nothing is fetched for it.
func TestCaskRefusesAPreReleaseBeforeFetching(t *testing.T) {
	if _, err := caskFor(context.Background(), noNetwork(t), "v0.2.0-rc.1", ""); err == nil {
		t.Error("a cask was written for a pre-release")
	}
}

// A body far larger than any SHA256SUMS is cut short, not read whole.
func TestCaskRefusesAnOversizedAnswer(t *testing.T) {
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		return answer(200, releaseSums+strings.Repeat("x", 2<<20)), nil
	})}
	if _, err := caskFor(context.Background(), client, "v0.1.0", ""); err == nil {
		t.Error("an oversized answer was read")
	}
}
