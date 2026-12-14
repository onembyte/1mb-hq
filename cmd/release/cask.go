package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/onembyte/1mb-hq/internal/release"
)

// caskFor reads the release's sums from a local file or the published release.
func caskFor(ctx context.Context, client *http.Client, version, sumsFile string) (string, error) {
	if err := release.CheckStableVersion(version); err != nil {
		return "", err
	}
	var data []byte
	var err error
	if sumsFile != "" {
		data, err = os.ReadFile(sumsFile)
		if err != nil {
			return "", err
		}
	} else {
		url := "https://github.com/onembyte/1mb-hq/releases/download/" + version + "/SHA256SUMS"
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return "", err
		}
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("no SHA256SUMS for %s (HTTP %d): is the release published?", version, resp.StatusCode)
		}
		data, err = io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
		if err != nil {
			return "", err
		}
		if len(data) > 1<<20 {
			return "", fmt.Errorf("SHA256SUMS for %s is larger than 1 MiB", version)
		}
	}
	return release.Cask(version, data)
}
