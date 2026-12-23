package source

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
)

func TestFetchCardsOptional(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int
		body string
		want int
	}{
		{"good", 200, `{"cards":{"abc":{"summary":"A","trial":true,"decisions":[{"text":"Pick","quote":"Why?"}]}}}`, 1},
		{"missing", 404, "", 0},
		{"garbage", 200, "not json", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var paths []string
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				mu.Lock()
				paths = append(paths, r.URL.Path)
				mu.Unlock()
				if r.URL.Path == "/api/board.json" {
					return response(200, `{"now_utc":"2026-12-04T13:00:00"}`), nil
				}
				return response(tc.code, tc.body), nil
			})}
			f, err := Fetch(context.Background(), client, "http://board.test/")
			if err != nil || len(f.Cards) != tc.want || len(paths) != 2 || !slices.Contains(paths, "/api/board.json") || !slices.Contains(paths, "/api/cards.json") {
				t.Fatalf("fetch: %+v %v paths %v", f.Cards, err, paths)
			}
		})
	}
}
