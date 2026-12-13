package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/onembyte/1mb-hq/internal/board"
)

func Fetch(ctx context.Context, client *http.Client, base string) (board.Feed, error) {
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
	cardsURL := strings.TrimRight(base, "/") + "/api/cards.json"
	cardsReq, err := http.NewRequestWithContext(ctx, http.MethodGet, cardsURL, nil)
	if err != nil {
		return feed, nil
	}
	cardsReply, err := client.Do(cardsReq)
	if err != nil {
		return feed, nil
	}
	defer cardsReply.Body.Close()
	if cardsReply.StatusCode != http.StatusOK {
		return feed, nil
	}
	var cards struct {
		Cards map[string]board.SessionCard `json:"cards"`
	}
	if json.NewDecoder(cardsReply.Body).Decode(&cards) == nil {
		feed.Cards = cards.Cards
	}
	return feed, nil
}
