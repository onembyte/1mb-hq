package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

func liveModel(t *testing.T) (Model, *int) {
	t.Helper()
	feed := answerFeed(t)
	reads := new(int)
	m := NewLiveModel(func(context.Context) (board.Feed, error) { *reads++; return feed, nil }, make(chan board.StreamEvent), time.Second)
	next, _ := m.Update(readMsg{feed: feed, at: time.Date(2026, 12, 4, 13, 5, 9, 0, time.UTC)})
	return next.(Model), reads
}

func TestStreamPrintsAndFetchOverlap(t *testing.T) {
	m, reads := liveModel(t)
	m0, cmd := m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "hello", Data: "one"}})
	m = m0.(Model)
	if cmd == nil || !m.reading || !m.streamUp || m.lastPrint != "one" || !strings.Contains(m.View().Content, "live") {
		t.Fatal("new hello did not start fetch or mark live")
	}
	m0, same := m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "hello", Data: "one"}})
	m = m0.(Model)
	if same == nil || m.again {
		t.Fatal("same hello queued a fetch")
	}
	m0, queued := m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "changed", Data: "two"}})
	m = m0.(Model)
	if queued == nil || !m.again || m.lastPrint != "two" {
		t.Fatal("changed did not queue one fetch")
	}
	m0, _ = m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "changed", Data: "three"}})
	m = m0.(Model)
	m0, next := m.Update(m.readCmd()())
	m = m0.(Model)
	if *reads != 1 || next == nil || !m.reading || m.again {
		t.Fatal("queued fetch did not start after completion")
	}
	m0, next = m.Update(next())
	m = m0.(Model)
	if *reads != 2 || next != nil || m.reading {
		t.Fatal("overlap queued more than one fetch")
	}
}

func TestLiveUpdatesOnlyAgentsAndBadFrameFetches(t *testing.T) {
	m, _ := liveModel(t)
	beforeTasks := m.taskData
	data := `{"now_utc":"2026-12-04T15:51:49","live_agents":[{"session":{"name":"new-session","project":"ops/board"},"state":{"label":"working","since":"2026-12-04T15:50:00"}}]}`
	next, cmd := m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "live", Data: data}})
	m = next.(Model)
	if cmd == nil || len(m.data.Running) != 1 || m.data.Running[0].Name != "new-session" || len(m.agentData.Live) != 1 || m.agentData.Live[0].Name != "new-session" || m.feed.NowUTC != "2026-12-04T15:51:49" || len(m.taskData.Projects) != len(beforeTasks.Projects) {
		t.Fatal("live did not update the feed and both agent views")
	}
	next, cmd = m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "live", Data: "{"}})
	m = next.(Model)
	if cmd == nil || !m.reading {
		t.Fatal("bad live frame did not fetch")
	}
}

func TestLiveArrivingDuringFetchSurvivesStaleFetch(t *testing.T) {
	m, _ := liveModel(t)
	stale := m.feed
	m.reading = true
	frame := `{"now_utc":"2026-12-04T15:51:49","live_agents":[{"session":{"name":"latest-session"}}]}`
	next, _ := m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "live", Data: frame}})
	m = next.(Model)
	next, _ = m.Update(readMsg{feed: stale, at: time.Now()})
	m = next.(Model)
	if m.feed.NowUTC != "2026-12-04T15:51:49" || len(m.data.Running) != 1 || m.data.Running[0].Name != "latest-session" {
		t.Fatal("fetch erased the newer live frame")
	}
}

func TestDownFallbackAndStatus(t *testing.T) {
	m, _ := liveModel(t)
	next, _ := m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "hello", Data: "same"}})
	m = next.(Model)
	next, _ = m.Update(readMsg{feed: m.feed, at: time.Date(2026, 12, 4, 13, 5, 9, 0, time.UTC)})
	m = next.(Model)
	if !strings.Contains(m.View().Content, "live") || !strings.Contains(m.View().Content, "updated 13:05:09") {
		t.Fatal("live status missing")
	}
	next, _ = m.Update(tickMsg{})
	m = next.(Model)
	if m.reading {
		t.Fatal("fallback fetched while live")
	}
	next, _ = m.Update(streamMsg{StreamEvent: board.StreamEvent{Name: "down"}})
	m = next.(Model)
	if m.streamUp || !strings.Contains(m.View().Content, "offline") {
		t.Fatal("offline status missing")
	}
	next, cmd := m.Update(tickMsg{})
	m = next.(Model)
	if cmd == nil || !m.reading {
		t.Fatal("fallback did not fetch")
	}
}
