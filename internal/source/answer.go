package source

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

type StatusError struct{ Code int }

func (e *StatusError) Error() string   { return fmt.Sprintf("board returned HTTP %d", e.Code) }
func (e *StatusError) StatusCode() int { return e.Code }

var metaTag = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
var metaAttr = regexp.MustCompile(`(?is)([a-z][a-z0-9_-]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)

// Token reads the board page. The returned token must remain in memory only.
func Token(ctx context.Context, client *http.Client, base string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+"/", nil)
	if err != nil {
		return "", err
	}
	reply, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer reply.Body.Close()
	if reply.StatusCode != http.StatusOK {
		return "", &StatusError{Code: reply.StatusCode}
	}
	page, err := io.ReadAll(io.LimitReader(reply.Body, 1<<20))
	if err != nil {
		return "", err
	}
	for _, tag := range metaTag.FindAllString(string(page), -1) {
		attrs := map[string]string{}
		for _, match := range metaAttr.FindAllStringSubmatch(tag, -1) {
			attrs[strings.ToLower(match[1])] = html.UnescapeString(match[2] + match[3] + match[4])
		}
		if strings.EqualFold(attrs["name"], "hq-token") && attrs["content"] != "" {
			return attrs["content"], nil
		}
	}
	return "", errors.New("board page has no token")
}

func SendAnswer(ctx context.Context, client *http.Client, base, token, item, decision, answerText string) error {
	if decision != "approve" && decision != "disapprove" && decision != "answer" {
		return errors.New("invalid decision")
	}
	if decision == "answer" && strings.TrimSpace(answerText) == "" {
		return errors.New("answer is empty")
	}
	if len([]rune(answerText)) > 2000 {
		return errors.New("answer is too long")
	}
	for _, r := range answerText {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return errors.New("answer has a control character")
		}
	}
	body, err := json.Marshal(struct {
		Item     string `json:"item"`
		Decision string `json:"decision"`
		Text     string `json:"text"`
	}{item, decision, answerText})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/api/answer", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-HQ-Token", token)
	reply, err := client.Do(req)
	if err != nil {
		return err
	}
	defer reply.Body.Close()
	if reply.StatusCode != http.StatusNoContent {
		return &StatusError{Code: reply.StatusCode}
	}
	return nil
}

type Answerer struct {
	client *http.Client
	base   string
	mu     sync.Mutex
	token  string
}

func NewAnswerer(client *http.Client, base string) *Answerer {
	return &Answerer{client: client, base: base}
}

func (a *Answerer) Send(ctx context.Context, item, decision, answerText string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token == "" {
		token, err := Token(ctx, a.client, a.base)
		if err != nil {
			return err
		}
		a.token = token
	}
	err := SendAnswer(ctx, a.client, a.base, a.token, item, decision, answerText)
	var status *StatusError
	if !errors.As(err, &status) || status.Code != http.StatusForbidden {
		return err
	}
	a.token = ""
	token, err := Token(ctx, a.client, a.base)
	if err != nil {
		return err
	}
	a.token = token
	return SendAnswer(ctx, a.client, a.base, a.token, item, decision, answerText)
}
