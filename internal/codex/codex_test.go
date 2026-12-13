package codex

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// rollout is invented; every instruction, prompt, reply, tool input, tool output and error says SECRET. Its two token
// records are one turn: turn_token_usage is the turn's running total and usage is each response's own, as in a real
// rollout (summing turn_token_usage counted a 6.8M-token thread as 202M).
const rollout = `{"timestamp":"2026-12-05T09:00:00.000Z","type":"session_meta","payload":{"id":"th-1","originator":"codex_exec","source":"exec","model_provider":"openai","cwd":"/w/tools/notes","base_instructions":{"text":"SECRET-INSTRUCTIONS"}}}
{"timestamp":"2026-12-05T09:00:01Z","type":"turn_context","payload":{"cwd":"/w/tools/notes/sub","model":"gpt-6-sol","summary":"SECRET-SUMMARY"}}
{"timestamp":"2026-12-05T09:00:01Z","type":"event_msg","payload":{"type":"task_started","turn_id":"x"}}
{"timestamp":"2026-12-05T09:00:02Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"SECRET-PROMPT"}]}}
{"timestamp":"2026-12-05T09:00:03Z","type":"event_msg","payload":{"type":"user_message","message":"SECRET-PROMPT"}}
{"timestamp":"2026-12-05T09:00:04Z","type":"response_item","payload":{"type":"function_call","name":"shell","call_id":"c1","arguments":"SECRET-INPUT"}}
{"timestamp":"2026-12-05T09:00:05Z","type":"response_item","payload":{"type":"function_call_output","call_id":"c1","output":"SECRET-OUTPUT"}}
{"timestamp":"2026-12-05T09:00:06Z","type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","call_id":"c2","input":"SECRET-INPUT"}}
{"timestamp":"2026-12-05T09:00:07Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":1}},"rate_limits":{"plan_type":"plus","primary":{"used_percent":12.5,"window_minutes":300,"resets_at":1796460000},"secondary":{"used_percent":94.0,"window_minutes":10080,"resets_at":1796888286}}}}
{"timestamp":"2026-12-05T09:00:07Z","type":"token_usage_record","payload":{"thread_token_usage":{"input_tokens":600,"output_tokens":100,"cached_input_tokens":300},"turn_token_usage":{"input_tokens":600,"output_tokens":100},"usage":{"input_tokens":600,"output_tokens":100}}}
{"timestamp":"2026-12-05T09:00:08Z","type":"token_usage_record","payload":{"thread_token_usage":{"input_tokens":1000,"output_tokens":200,"cached_input_tokens":600},"turn_token_usage":{"input_tokens":1000,"output_tokens":200},"usage":{"input_tokens":400,"output_tokens":100}}}
{"timestamp":"2026-12-05T09:00:09Z","type":"event_msg","payload":{"type":"error","message":"SECRET-ERROR"}}
{"timestamp":"2026-12-05T09:00:10Z","type":"event_msg","payload":{"type":"agent_message","message":"SECRET-REPLY"}}
not json
`

func fold(text string) Summary {
	var f Fold
	for _, line := range strings.Split(text, "\n") {
		f.Line([]byte(line))
	}
	return f.Result()
}

func f64(v float64) *float64 { return &v }
func i64(v int64) *int64     { return &v }

func TestFoldReadsMetadataOnly(t *testing.T) {
	got := fold(rollout)
	want := Summary{
		Session: "th-1", Origin: "headless (codex exec)", Provider: "openai", CWD: "/w/tools/notes",
		First: "2026-12-05T09:00:00", Last: "2026-12-05T09:00:10",
		Models: []Pair{{"gpt-6-sol", 1}}, Tools: []Pair{{"apply_patch", 1}, {"shell", 1}},
		Turns: 1, Errors: 1, Bad: 1, TokensIn: 1000, TokensOut: 200, TokensCached: 600,
		Usage: []Usage{{"2026-12-05", "gpt-6-sol", 1000, 200}},
		Rate: &Rate{At: "2026-12-05T09:00:07", Plan: "plus", Used5: f64(12.5), Window5: i64(300), Resets5: i64(1796460000),
			UsedWeek: f64(94), WindowWeek: i64(10080), ResetsWeek: i64(1796888286)},
		Facts: Facts{CWD: "/w/tools/notes/sub", Model: "gpt-6-sol", TurnOpen: true, TurnSince: "2026-12-05T09:00:01",
			OpenTool: "apply_patch", OpenSince: "2026-12-05T09:00:06"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%+v\nwant\n%+v", got, want)
	}
	out, _ := json.Marshal(got)
	if strings.Contains(string(out), "SECRET") {
		t.Fatalf("chat text came out: %s", out)
	}
}

func TestFoldEndsATurn(t *testing.T) {
	got := fold(rollout + `{"timestamp":"2026-12-05T09:01:00Z","type":"event_msg","payload":{"type":"turn_aborted","reason":"SECRET"}}` + "\n")
	if got.Facts.TurnOpen || !got.Facts.Aborted || got.Facts.OpenTool != "" || got.Facts.TurnSince != "2026-12-05T09:01:00" {
		t.Fatalf("facts %+v", got.Facts)
	}
}

func TestOrigin(t *testing.T) {
	for _, tc := range []struct{ originator, source, want string }{
		{"codex_exec", `"exec"`, "headless (codex exec)"},
		{"", `{"subagent":"review"}`, "subagent (review)"},
		{"", `{"subagent":{"other":"explorer"}}`, "subagent (explorer)"},
		{"", `{"subagent":{"thread_spawn":{"depth":1}}}`, "subagent (thread_spawn)"},
		{"codex-tui", `"cli"`, "terminal"},
		{"codex_vscode", `"vscode"`, "IDE or app"},
		{"Codex Desktop", `"vscode"`, "app: Codex Desktop"},
		{"", `"mcp"`, "mcp"},
		{"", ``, "unknown"},
	} {
		if got := origin(tc.originator, json.RawMessage(tc.source)); got != tc.want {
			t.Errorf("%s %s: got %q", tc.originator, tc.source, got)
		}
	}
}

func TestLiveness(t *testing.T) {
	for name, tc := range map[string]struct {
		f    Facts
		last string
		want State
	}{
		"tool":        {Facts{TurnOpen: true, OpenTool: "shell", OpenSince: "a", TurnSince: "b"}, "c", State{"working", "working · shell", "doing", "a", ""}},
		"thinking":    {Facts{TurnOpen: true, TurnSince: "b"}, "c", State{"thinking", "thinking", "doing", "b", ""}},
		"interrupted": {Facts{Aborted: true, TurnSince: "b"}, "c", State{"interrupted", "interrupted", "plain", "b", ""}},
		"idle":        {Facts{TurnSince: "b"}, "c", State{"idle", "idle", "plain", "b", ""}},
		"idle, never": {Facts{}, "c", State{"idle", "idle", "plain", "c", ""}},
	} {
		if got := Liveness(tc.f, tc.last); got != tc.want {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestThreadNames(t *testing.T) {
	got := ThreadNames(`{"id":"th-1","thread_name":"old name","updated_at":"2026-12-01T00:00:00Z"}
{"id":"th-1","thread_name":"Notes search","updated_at":"2026-12-04T00:00:00Z"}
{"id":"th-2","thread_name":""}
not json
{"id":"th-3","thread_name":"Other","updated_at":"2026-12-02T00:00:00Z"}`)
	if want := map[string]string{"th-1": "Notes search", "th-3": "Other"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestHeldLocks(t *testing.T) {
	got := HeldLocks("p4936\nn/h/.codex/thread-writer-locks/th-1.lock\nn/h/.codex/thread-writer-locks/.tmp.lock\np5058\nn/h/.codex/thread-writer-locks/th-2.lock\nn/h/.codex/other\n")
	if want := map[string]bool{"th-1": true, "th-2": true}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
