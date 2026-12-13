package source

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

type Event = board.StreamEvent

type waitFunc func(context.Context, time.Duration) bool

func waitContext(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func Stream(ctx context.Context, client *http.Client, base string) <-chan Event {
	return streamWithWait(ctx, client, base, waitContext)
}

func streamWithWait(ctx context.Context, client *http.Client, base string, wait waitFunc) <-chan Event {
	events := make(chan Event)
	streamClient := *client
	streamClient.Timeout = 0
	url := strings.TrimRight(base, "/") + "/api/stream?page=board.json"
	go func() {
		defer close(events)
		delay := time.Second
		emit := func(event Event) bool {
			select {
			case events <- event:
				return true
			case <-ctx.Done():
				return false
			}
		}
		for ctx.Err() == nil {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err == nil {
				var reply *http.Response
				reply, err = streamClient.Do(req)
				if err == nil {
					if reply.StatusCode == http.StatusOK {
						_ = parseSSE(reply.Body, func(event Event) bool {
							if event.Name == "hello" {
								delay = time.Second
							}
							return emit(event)
						})
					}
					reply.Body.Close()
				}
			}
			if ctx.Err() != nil || !emit(Event{Name: "down"}) || !wait(ctx, delay) {
				return
			}
			if delay < 30*time.Second {
				delay = min(30*time.Second, delay*2)
			}
		}
	}()
	return events
}

func parseSSE(reader io.Reader, emit func(Event) bool) error {
	buffer := bufio.NewReader(reader)
	var name string
	var data []string
	for {
		line, err := buffer.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if len(line) > 0 {
			line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
			switch {
			case line == "":
				if len(data) > 0 && !emit(Event{Name: name, Data: strings.Join(data, "\n")}) {
					return nil
				}
				name, data = "", nil
			case strings.HasPrefix(line, ":"):
			default:
				field, value, found := strings.Cut(line, ":")
				if found {
					value = strings.TrimPrefix(value, " ")
				} else {
					value = ""
				}
				switch field {
				case "event":
					name = value
				case "data":
					data = append(data, value)
				}
			}
		}
		if err == io.EOF {
			return nil
		}
	}
}
