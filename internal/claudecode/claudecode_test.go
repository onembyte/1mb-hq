package claudecode

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// transcript is invented. Every prompt, reply, tool input and tool output says SECRET; none of it may come out.
const transcript = `{"type":"user","timestamp":"2026-12-05T10:00:00.123Z","cwd":"/home/someone/work/tools/notes","message":{"role":"user","content":"SECRET-PROMPT please refactor"}}
{"type":"ai-title","aiTitle":"Refactor the notes parser"}
{"type":"assistant","timestamp":"2026-12-05T10:00:05Z","message":{"model":"claude-opus-5-5","usage":{"input_tokens":10,"cache_read_input_tokens":100,"cache_creation_input_tokens":5,"output_tokens":20},"content":[{"type":"text","text":"SECRET-REPLY sure"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"SECRET-INPUT ls"}}]}}
{"type":"user","timestamp":"2026-12-05T10:00:07Z","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"SECRET-OUTPUT files"}]}}
{"type":"assistant","timestamp":"2026-12-05T10:00:09Z","message":{"model":"claude-opus-5-5","usage":{"input_tokens":1,"output_tokens":2},"content":[{"type":"tool_use","id":"t2","name":"Agent","input":{"subagent_type":"general-purpose","prompt":"SECRET-INPUT go"}},{"type":"tool_use","id":"t3","name":"ScheduleWakeup","input":{"delaySeconds":900,"prompt":"SECRET-INPUT loop"}}]}}
{"type":"user","timestamp":"2026-12-05T10:00:10Z","message":{"content":[{"type":"tool_result","tool_use_id":"t3","content":"SECRET-OUTPUT ok"}]}}
{"type":"system","subtype":"turn_duration","timestamp":"2026-12-05T10:00:11Z"}
{"type":"system","subtype":"away_summary","timestamp":"2026-12-05T10:05:00Z","content":"Refactoring   the parser; tests pass. (disable recaps in /config)"}
{"type":"cost-state","totalLinesAdded":40,"totalLinesRemoved":7,"totalCostUSD":1.5}
{"type":"custom-title","customTitle":"notes refactor"}
{"type":"assistant","timestamp":"2026-12-05T10:06:00Z","isApiErrorMessage":true,"quotaLimits":{"status":"rejected","rateLimitType":"five_hour","resetsAt":1796443800},"message":{"model":"<synthetic>","content":[{"type":"text","text":"SECRET-REPLY limit"}]}}
not json
{"type":"user","timestamp":"2026-12-05T10:07:00Z","isSidechain":true,"message":{"content":"SECRET-PROMPT side"}}
`

func fold(text string) Summary {
	var f Fold
	for _, line := range strings.Split(text, "\n") {
		f.Line([]byte(line))
	}
	return f.Result()
}

func TestFoldReadsMetadataOnly(t *testing.T) {
	got := fold(transcript)
	want := Summary{
		Title: "notes refactor", CWD: "/home/someone/work/tools/notes",
		First: "2026-12-05T10:00:00", Last: "2026-12-05T10:07:00",
		Models:    []Pair{{"claude-opus-5-5", 2}},
		Tools:     []Pair{{"Agent", 1}, {"Bash", 1}, {"ScheduleWakeup", 1}},
		Subagents: []Pair{{"general-purpose", 1}},
		Turns:     1, Side: 1, Errors: 1, Bad: 1,
		TokensIn: 116, TokensOut: 22, TokensCached: 100,
		Usage: []Usage{{"2026-12-05", "claude-opus-5-5", 116, 22}},
		Hits:  []Hit{{"2026-12-05", "five_hour", 1}},
		Facts: Facts{OpenTool: "Agent", OpenSince: "2026-12-05T10:00:09", OpenSubagents: 1,
			LastTurnEnd: "2026-12-05T10:00:11", NextWake: "2026-12-05T10:15:09", LastActivity: "2026-12-05T10:07:00",
			AITitle: "Refactor the notes parser", Recap: "Refactoring the parser; tests pass.",
			LinesAdded: 40, LinesRemoved: 7, Model: "claude-opus-5-5"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%+v\nwant\n%+v", got, want)
	}
	out, _ := json.Marshal(got)
	if strings.Contains(string(out), "SECRET") {
		t.Fatalf("chat text came out: %s", out)
	}
}

func TestFoldCutsALongRecapAndKeepsTheNameWithoutATitle(t *testing.T) {
	long := strings.Repeat("word ", 100)
	got := fold(`{"type":"agent-name","agentName":"builder"}
{"type":"system","subtype":"away_summary","content":"` + long + `"}
{"type":"system","subtype":"scheduled_task_fire","timestamp":"2026-12-05T11:00:00Z"}`)
	if got.Title != "" || got.Name != "builder" {
		t.Errorf("title %q name %q", got.Title, got.Name)
	}
	if n := len([]rune(got.Facts.Recap)); n > RecapChars || !strings.HasSuffix(got.Facts.Recap, "…") {
		t.Errorf("recap %d runes: %q", n, got.Facts.Recap)
	}
	if got.Facts.LastCronFire != "2026-12-05T11:00:00" {
		t.Errorf("cron %q", got.Facts.LastCronFire)
	}
}

func TestParseSession(t *testing.T) {
	r, ok := ParseSession([]byte(`{"pid":4936,"sessionId":"abc","name":"notes","cwd":"/w/tools/notes","status":"idle","statusUpdatedAt":1796443800000,"startedAt":1796440200000,"kind":"interactive","waitingFor":"input needed"}`))
	want := Session{PID: 4936, ID: "abc", Name: "notes", CWD: "/w/tools/notes", Status: "idle", Since: "2026-12-05T04:10:00",
		Started: "2026-12-05T03:10:00", Kind: "interactive", WaitingFor: "input needed"}
	if !ok || r != want {
		t.Fatalf("got %+v, %v", r, ok)
	}
	r, ok = ParseSession([]byte(`{"pid":1,"sessionId":"x","waitingFor":"` + strings.Repeat("a", 41) + `"}`))
	if !ok || r.WaitingFor != "" || r.Name != "(unnamed)" {
		t.Fatalf("a long waiting reason or a missing name: %+v", r)
	}
	if _, ok := ParseSession([]byte(`{"sessionId":"no pid"}`)); ok {
		t.Fatal("a record without a pid passed")
	}
}

func TestLiveness(t *testing.T) {
	now := "2026-12-05T10:10:00"
	open := &Facts{OpenTool: "Agent", OpenSince: "2026-12-05T10:00:09", OpenSubagents: 1}
	bash := &Facts{OpenTool: "Bash", OpenSince: "2026-12-05T10:09:00"}
	loop := &Facts{NextWake: "2026-12-05T10:15:09", LastTurnEnd: "2026-12-05T10:00:11"}
	cron := &Facts{LastCronFire: "2026-12-05T10:02:00", LastTurnEnd: "2026-12-05T10:03:00"}
	past := &Facts{NextWake: "2026-12-05T10:05:00", LastTurnEnd: "2026-12-05T10:00:11"}
	for name, tc := range map[string]struct {
		status, since string
		facts         *Facts
		waiting       string
		want          State
	}{
		"waiting":        {"waiting", "s", nil, "input needed", State{"waiting", "waiting on you · input needed", "wait", "s", ""}},
		"subagent":       {"busy", "s", open, "", State{"working", "working · 1 subagent", "doing", "2026-12-05T10:00:09", "1 subagent running"}},
		"tool":           {"busy", "s", bash, "", State{"working", "working · Bash", "doing", "2026-12-05T10:09:00", ""}},
		"busy":           {"busy", "s", nil, "", State{"working", "working", "doing", "s", ""}},
		"next wake":      {"idle", "s", loop, "", State{"looping", "looping · next wake", "ok", "s", "2026-12-05T10:15:09"}},
		"scheduled task": {"idle", "s", cron, "", State{"looping", "looping · scheduled task", "ok", "2026-12-05T10:02:00", ""}},
		"idle":           {"idle", "", past, "", State{"idle", "idle", "plain", "2026-12-05T10:00:11", ""}},
		"other":          {"shell", "s", nil, "", State{"shell", "shell", "plain", "s", ""}},
		"none":           {"", "s", nil, "", State{"unknown", "unknown", "plain", "s", ""}},
	} {
		if got := Liveness(tc.status, tc.since, tc.facts, now, tc.waiting); got != tc.want {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestFoldCountsSidechainTurnsForASubagent(t *testing.T) {
	f := Fold{SidechainIsTurn: true}
	for _, line := range strings.Split(transcript, "\n") {
		f.Line([]byte(line))
	}
	if got := f.Result(); got.Turns != 2 || got.Side != 0 {
		t.Fatalf("turns %d side %d", got.Turns, got.Side)
	}
}

func TestRemotePageIsTheSessionsPlaceOnClaudeAI(t *testing.T) {
	if got := RemotePage([]byte(`{"pid":4936,"bridgeSessionId":"session_01AbC9"}`), 4936); got != "https://claude.ai/code/session_01AbC9" {
		t.Fatalf("got %q", got)
	}
	for name, record := range map[string]string{
		"not under Remote Control": `{"pid":4936}`,
		"another process":          `{"pid":7,"bridgeSessionId":"session_01AbC9"}`,
		"a path":                   `{"pid":4936,"bridgeSessionId":"session_01/../../x"}`,
		"a query":                  `{"pid":4936,"bridgeSessionId":"session_01?x=1"}`,
		"another address":          `{"pid":4936,"bridgeSessionId":"https://example.com"}`,
		"a line break":             `{"pid":4936,"bridgeSessionId":"session_01\n"}`,
		"not json":                 `session_01AbC9`,
	} {
		if got := RemotePage([]byte(record), 4936); got != "" {
			t.Errorf("%s: got %q", name, got)
		}
	}
}
