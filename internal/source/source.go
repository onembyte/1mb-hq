package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/onembyte/1mb-hq/internal/board"
)

// Fetch reads the board and its session cards. Both are asked for at once, so opening waits for the slower of the two
// rather than for each in turn; the cards are optional.
func Fetch(ctx context.Context, client *http.Client, base string) (board.Feed, error) {
	cards := make(chan map[string]board.SessionCard, 1)
	go func() { cards <- fetchCards(ctx, client, base) }()
	url := strings.TrimRight(base, "/") + "/api/board.json"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return board.Feed{}, err
	}
	reply, err := client.Do(req)
	if err != nil {
		return board.Feed{}, err
	}
	defer reply.Body.Close()
	if reply.StatusCode != http.StatusOK {
		return board.Feed{}, fmt.Errorf("board returned HTTP %d", reply.StatusCode)
	}
	feed, err := board.Decode(reply.Body)
	if err != nil {
		return feed, err
	}
	feed.Cards = <-cards
	return feed, nil
}

func fetchCards(ctx context.Context, client *http.Client, base string) map[string]board.SessionCard {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+"/api/cards.json", nil)
	if err != nil {
		return nil
	}
	reply, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer reply.Body.Close()
	if reply.StatusCode != http.StatusOK {
		return nil
	}
	var cards struct {
		Cards map[string]board.SessionCard `json:"cards"`
	}
	if json.NewDecoder(reply.Body).Decode(&cards) != nil {
		return nil
	}
	return cards.Cards
}
