package source

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFetch(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"ok", 200, `{"now_utc":"2026-12-04T13:00:00"}`, ""},
		{"server", 500, "failed", "500"},
		{"json", 200, "{", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/api/cards.json" {
					return response(404, ""), nil
				}
				if r.URL.String() != "http://board.test/api/board.json" {
					t.Errorf("URL: %s", r.URL)
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
			})}
			_, err := Fetch(context.Background(), client, "http://board.test/")
			if tc.name == "ok" && err != nil {
				t.Fatal(err)
			}
			if tc.name != "ok" && err == nil {
				t.Fatal("wanted error")
			}
			if tc.wantErr != "" && !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q lacks %q", err, tc.wantErr)
			}
		})
	}
}

func TestFetchTransportError(t *testing.T) {
	client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return nil, errors.New("offline") })}
	if _, err := Fetch(context.Background(), client, "http://board.test"); err == nil || !strings.Contains(err.Error(), "offline") {
		t.Fatalf("got %v", err)
	}
}

func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestTokenAndSendAnswer(t *testing.T) {
	reads, posts := 0, 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case "http://board.test/":
			reads++
			if r.Method != "GET" {
				t.Errorf("token method: %s", r.Method)
			}
			return response(200, `<html><meta name="hq-token" content="abc&amp;def"></html>`), nil
		case "http://board.test/api/answer":
			posts++
			if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-HQ-Token") != "abc&def" {
				t.Errorf("answer request: %s %+v", r.Method, r.Header)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if len(body) != 3 || body["item"] != "p|f|id" || body["decision"] != "answer" || body["text"] != "yes" {
				t.Errorf("body: %+v", body)
			}
			return response(204, ""), nil
		}
		t.Fatalf("unexpected URL: %s", r.URL)
		return nil, nil
	})}
	token, err := Token(context.Background(), client, "http://board.test/")
	if err != nil || token != "abc&def" {
		t.Fatalf("token: %q, %v", token, err)
	}
	if err := SendAnswer(context.Background(), client, "http://board.test/", token, "p|f|id", "answer", "yes"); err != nil {
		t.Fatal(err)
	}
	if reads != 1 || posts != 1 {
		t.Fatalf("reads %d posts %d", reads, posts)
	}
}

func TestAnswererRefreshesTokenOnce(t *testing.T) {
	for _, final := range []int{204, 403} {
		t.Run(http.StatusText(final), func(t *testing.T) {
			reads, posts := 0, 0
			client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/" {
					reads++
					return response(200, `<meta content="token`+string(rune('0'+reads))+`" name="hq-token">`), nil
				}
				posts++
				if r.Header.Get("X-HQ-Token") != "token"+string(rune('0'+posts)) {
					t.Errorf("post %d token", posts)
				}
				if posts == 1 {
					return response(403, ""), nil
				}
				return response(final, ""), nil
			})}
			a := NewAnswerer(client, "http://board.test")
			err := a.Send(context.Background(), "p|f|id", "approve", "")
			if final == 204 && err != nil {
				t.Fatal(err)
			}
			if final == 403 {
				var s *StatusError
				if !errors.As(err, &s) || s.Code != 403 {
					t.Fatalf("error: %v", err)
				}
			}
			if reads != 2 || posts != 2 {
				t.Fatalf("reads %d posts %d", reads, posts)
			}
		})
	}
}

func TestAnswerFailures(t *testing.T) {
	for _, code := range []int{400, 403} {
		client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return response(code, ""), nil })}
		err := SendAnswer(context.Background(), client, "http://board.test", "token", "p|f|id", "approve", "")
		var s *StatusError
		if !errors.As(err, &s) || s.Code != code {
			t.Fatalf("status %d: %v", code, err)
		}
	}
	client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return response(200, "<html>none</html>"), nil })}
	if token, err := Token(context.Background(), client, "http://board.test"); err == nil || token != "" {
		t.Fatalf("missing token: %q %v", token, err)
	}
	client.Transport = transport(func(*http.Request) (*http.Response, error) { return nil, errors.New("unreachable") })
	if err := NewAnswerer(client, "http://board.test").Send(context.Background(), "p|f|id", "approve", ""); err == nil || !strings.Contains(err.Error(), "unreachable") {
		t.Fatalf("unreachable: %v", err)
	}
}

func TestAnswererCachesTokenAndDoesNotRetry400(t *testing.T) {
	reads, posts := 0, 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/" {
			reads++
			return response(200, `<meta name="hq-token" content="cached">`), nil
		}
		posts++
		if r.Header.Get("X-HQ-Token") != "cached" {
			t.Error("wrong token")
		}
		if posts == 2 {
			return response(400, ""), nil
		}
		return response(204, ""), nil
	})}
	a := NewAnswerer(client, "http://board.test")
	if err := a.Send(context.Background(), "p|f|1", "approve", ""); err != nil {
		t.Fatal(err)
	}
	var status *StatusError
	if err := a.Send(context.Background(), "p|f|2", "disapprove", ""); !errors.As(err, &status) || status.Code != 400 {
		t.Fatalf("second send: %v", err)
	}
	if reads != 1 || posts != 2 {
		t.Fatalf("reads %d posts %d", reads, posts)
	}
}

func TestSendAnswerRejectsInvalidTextBeforeTransport(t *testing.T) {
	client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected request"); return nil, nil })}
	for _, tc := range []struct{ decision, text string }{{"answer", ""}, {"answer", "bad\x00text"}, {"answer", strings.Repeat("a", 2001)}, {"other", ""}} {
		if err := SendAnswer(context.Background(), client, "http://board.test", "secret", "p|f|id", tc.decision, tc.text); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("invalid text: %v", err)
		}
	}
}
