package source

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestParseSSE(t *testing.T) {
	input := "event: hello\r\ndata: first\r\ndata: second\r\n\r\n: ping\r\nevent: changed\ndata: next\n\n"
	var got []Event
	err := parseSSE(&oneByteReader{reader: strings.NewReader(input)}, func(e Event) bool { got = append(got, e); return true })
	if err != nil || !reflect.DeepEqual(got, []Event{{Name: "hello", Data: "first\nsecond"}, {Name: "changed", Data: "next"}}) {
		t.Fatalf("events %v, error %v", got, err)
	}
}

type oneByteReader struct{ reader io.Reader }

func (r *oneByteReader) Read(p []byte) (int, error) {
	return r.reader.Read(p[:min(len(p), 1)])
}

func TestStreamBackoffCapsAtThirtySeconds(t *testing.T) {
	client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("offline")
	})}
	var waits []time.Duration
	events := streamWithWait(context.Background(), client, "http://board.test", func(_ context.Context, d time.Duration) bool {
		waits = append(waits, d)
		return len(waits) < 7
	})
	for range events {
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second}
	if !reflect.DeepEqual(waits, want) {
		t.Fatalf("waits %v, want %v", waits, want)
	}
}

func TestStreamReconnectAndBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	tries := 0
	client := &http.Client{Timeout: time.Nanosecond, Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "http://board.test/api/stream?page=board.json" {
			t.Errorf("URL %s", r.URL)
		}
		mu.Lock()
		tries++
		n := tries
		mu.Unlock()
		if n <= 2 {
			return nil, errors.New("offline")
		}
		if n == 3 {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("event: hello\ndata: print1\n\n")), Header: make(http.Header)}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("event: changed\ndata: print2\n\n")), Header: make(http.Header)}, nil
	})}
	var waits []time.Duration
	events := streamWithWait(ctx, client, "http://board.test/", func(_ context.Context, d time.Duration) bool {
		mu.Lock()
		waits = append(waits, d)
		mu.Unlock()
		return true
	})
	var got []Event
	for len(got) < 6 {
		select {
		case e := <-events:
			got = append(got, e)
		case <-time.After(time.Second):
			t.Fatalf("timed out: %v", got)
		}
	}
	cancel()
	if got[0].Name != "down" || got[1].Name != "down" || got[2].Name != "hello" || got[3].Name != "down" || got[4].Name != "changed" || got[5].Name != "down" {
		t.Fatalf("events %v", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(waits) < 3 || !reflect.DeepEqual(waits[:3], []time.Duration{time.Second, 2 * time.Second, time.Second}) {
		t.Fatalf("waits %v", waits)
	}
}

func TestStreamCancelClosesPipe(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader, writer := io.Pipe()
	defer writer.Close()
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		go func() { <-r.Context().Done(); reader.Close() }()
		return &http.Response{StatusCode: 200, Body: reader, Header: make(http.Header)}, nil
	})}
	events := Stream(ctx, client, "http://board.test")
	if _, err := writer.Write([]byte("event: hello\ndata: p\n\n")); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-events:
		if e.Name != "hello" {
			t.Fatalf("event %v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("no hello")
	}
	cancel()
	select {
	case _, ok := <-events:
		if ok {
			t.Fatal("channel remained open")
		}
	case <-time.After(time.Second):
		t.Fatal("stream did not stop")
	}
}
