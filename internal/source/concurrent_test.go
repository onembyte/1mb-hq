package source

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// The board and its cards are asked for at once, so opening waits for the slower of the two, not for both in turn.
func TestFetchAsksForTheBoardAndItsCardsAtOnce(t *testing.T) {
	cardsAsked := make(chan struct{})
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/api/cards.json":
			close(cardsAsked)
			return response(200, `{"cards":{"abc":{"summary":"A"}}}`), nil
		case "/api/board.json":
			select {
			case <-cardsAsked:
				return response(200, `{"now_utc":"2026-12-04T13:00:00"}`), nil
			case <-time.After(2 * time.Second):
				return response(500, ""), nil
			}
		}
		return response(404, ""), nil
	})}
	f, err := Fetch(context.Background(), client, "http://board.test/")
	if err != nil || len(f.Cards) != 1 {
		t.Fatalf("fetch: %+v %v", f.Cards, err)
	}
}
