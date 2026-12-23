package claudecode

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func textFold(t *testing.T, text string) Conversation {
	var f TextFold
	for _, line := range strings.Split(text, "\n") {
		checkedTextLine(t, &f, []byte(line))
	}
	return f.Result()
}

func TestTextFoldKeepsOnlyPromptsAndReplies(t *testing.T) {
	got := textFold(t, `{"type":"system","timestamp":"2026-12-05T09:00:00Z","cwd":"/home/someone/work/tools/notes","content":"HIDDEN-SYSTEM"}
{"type":"user","timestamp":"2026-12-05T10:00:00.123Z","cwd":"/w/tools/other","message":{"content":"  PROMPT-1\n  keep this spacing  "}}
{"type":"assistant","timestamp":"2026-12-05T10:00:01.456Z","message":{"content":[{"type":"thinking","thinking":"HIDDEN-THINKING"},{"type":"text","text":"REPLY-1"},{"type":"tool_use","input":{"command":"HIDDEN-INPUT"}}]}}
{"type":"user","timestamp":"2026-12-05T10:00:02Z","message":{"content":[{"type":"text","text":"HIDDEN-TOOL-PROMPT"},{"type":"tool_result","content":[{"type":"text","text":"HIDDEN-OUTPUT"}]}]}}
{"type":"assistant","timestamp":"2026-12-05T10:00:03Z","message":{"content":[{"type":"thinking","thinking":"HIDDEN-THINKING-ONLY"},{"type":"tool_use","input":{"command":"HIDDEN-INPUT-ONLY"}}]}}
{"type":"assistant","timestamp":"2026-12-05T10:00:04Z","message":{"content":[{"type":"text","text":"REPLY-2"},{"type":"text","text":"REPLY-3"}]}}
{"type":"user","timestamp":"2026-12-05T10:00:05Z","isMeta":true,"message":{"content":"HIDDEN-META"}}
{"type":"user","timestamp":"2026-12-05T10:00:06Z","isCompactSummary":true,"message":{"content":"HIDDEN-COMPACT"}}
{"type":"user","timestamp":"2026-12-05T10:00:07Z","isVisibleInTranscriptOnly":true,"message":{"content":"HIDDEN-VISIBLE-ONLY"}}
{"type":"user","timestamp":"2026-12-05T10:00:08Z","isSidechain":true,"message":{"content":"HIDDEN-SIDE-PROMPT"}}
{"type":"assistant","timestamp":"2026-12-05T10:00:09Z","isSidechain":true,"message":{"content":[{"type":"text","text":"HIDDEN-SIDE-REPLY"}]}}
{"type":"assistant","timestamp":"2026-12-05T10:00:10Z","isApiErrorMessage":true,"message":{"content":[{"type":"text","text":"HIDDEN-API-ERROR"}]}}
{"type":"user","timestamp":"2026-12-05T10:01:00Z","message":{"content":[{"type":"text","text":"PROMPT-2"},{"type":"image","source":{"data":"HIDDEN-IMAGE"},"text":"HIDDEN-IMAGE-TEXT"},{"type":"text","text":"PROMPT-3"}]}}
{"type":"user","timestamp":"2026-12-05T10:02:00Z","message":{"content":"PROMPT-4<system-reminder>HIDDEN-REMINDER\nsecond line</system-reminder> END<system-reminder>HIDDEN-REMINDER-2</system-reminder>"}}
{"type":"user","timestamp":"2026-12-05T10:03:00Z","message":{"content":" \n<system-reminder>HIDDEN-ONLY-REMINDER</system-reminder>\n "}}
{"type":"user","message":{"content":[{"type":"image","source":{"data":"HIDDEN-ONLY-IMAGE"}}]}}
{"type":"user","message":{"content":" \n\t "}}
{"type":"assistant","timestamp":"2026-12-05T10:04:00Z","message":{"content":[{"type":"text","text":"REPLY-4"},{"type":"image","text":"HIDDEN-REPLY-IMAGE"}]}}
{"type":"system","timestamp":"2026-12-06T10:00:00Z","message":{"content":[{"type":"text","text":"HIDDEN-SYSTEM-BLOCK"}]}}
{"type":"progress","data":{"text":"HIDDEN-PROGRESS"}}
not JSON HIDDEN-BAD-LINE
null
[]
`)
	want := Conversation{
		CWD: "/home/someone/work/tools/notes", First: "2026-12-05T10:00:00", Last: "2026-12-05T10:04:00",
		Messages: []Message{
			{Role: "prompt", At: "2026-12-05T10:00:00", Text: "  PROMPT-1\n  keep this spacing  "},
			{Role: "reply", At: "2026-12-05T10:00:01", Text: "REPLY-1\n\nREPLY-2\n\nREPLY-3"},
			{Role: "prompt", At: "2026-12-05T10:01:00", Text: "PROMPT-2\n\nPROMPT-3"},
			{Role: "prompt", At: "2026-12-05T10:02:00", Text: "PROMPT-4 END"},
			{Role: "reply", At: "2026-12-05T10:04:00", Text: "REPLY-4"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "HIDDEN-") {
		t.Errorf("hidden content escaped: %s", data)
	}
}

func TestTextFoldDropsMachineTaggedPrompts(t *testing.T) {
	for _, tag := range []string{
		"<task-notification>", "<command-message>", "<command-name>", "<command-args>",
		"<local-command-caveat>", "<local-command-stdout>", "<local-command-stderr>",
		"<bash-input>", "<bash-stdout>", "<bash-stderr>", "<system-reminder>", "<cross-session-message",
	} {
		t.Run(tag, func(t *testing.T) {
			for _, content := range []any{
				" \n\t" + tag + "HIDDEN-MACHINE",
				[]map[string]string{{"type": "text", "text": " \n\t" + tag + "HIDDEN-MACHINE"}},
			} {
				line, err := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"content": content}})
				if err != nil {
					t.Fatal(err)
				}
				if got := textFold(t, string(line)); !reflect.DeepEqual(got, Conversation{}) {
					t.Errorf("machine prompt retained: %+v", got)
				}
			}
		})
	}
}

func TestTextFoldUsesTheNewestTitleOfEachKind(t *testing.T) {
	var f TextFold
	for _, tc := range []struct{ line, title string }{
		{`{"type":"ai-title","aiTitle":"Notes first"}`, "Notes first"},
		{`{"type":"ai-title","aiTitle":"Notes newest"}`, "Notes newest"},
		{`{"type":"custom-title","customTitle":"Parser first"}`, "Parser first"},
		{`{"type":"custom-title","customTitle":"Parser newest"}`, "Parser newest"},
		{`{"type":"ai-title","aiTitle":"Later automatic title"}`, "Parser newest"},
	} {
		checkedTextLine(t, &f, []byte(tc.line))
		if got := f.Result(); got.Title != tc.title || len(got.Messages) != 0 || got.First != "" || got.Last != "" {
			t.Errorf("after %s: %+v", tc.line, got)
		}
	}
}

func TestTextFoldKeepsAllTextAndDatesItsMessages(t *testing.T) {
	long := strings.Repeat("PROMPT-LONG α\n", 10000)
	line, err := json.Marshal(map[string]any{
		"type": "user", "timestamp": "short", "message": map[string]any{"content": long},
	})
	if err != nil {
		t.Fatal(err)
	}
	var f TextFold
	if got := f.Result(); !reflect.DeepEqual(got, Conversation{}) {
		t.Fatalf("zero fold: %+v", got)
	}
	checkedTextLine(t, &f, line)
	checkedTextLine(t, &f, []byte(`{"type":"assistant","timestamp":"2026-12-05T10:00:01Z","message":{"content":[{"type":"text","text":"REPLY-1"}]}}`))
	checkedTextLine(t, &f, []byte(`{"type":"assistant","timestamp":"2026-12-05T10:00:02Z","message":{"content":[{"type":"text","text":"REPLY-2"}]}}`))
	got := f.Result()
	want := Conversation{First: "short", Last: "2026-12-05T10:00:01", Messages: []Message{
		{Role: "prompt", At: "short", Text: long},
		{Role: "reply", At: "2026-12-05T10:00:01", Text: "REPLY-1\n\nREPLY-2"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("text or message timestamps changed")
	}
	got = textFold(t, `{"type":"assistant","message":{"content":[{"type":"text","text":"REPLY-WITHOUT-DATE"}]}}
{"type":"user","timestamp":"2026-12-05T09:00:00Z","message":{"content":"PROMPT-AFTER-REPLY"}}`)
	if len(got.Messages) != 2 || got.First != "" || got.Last != "2026-12-05T09:00:00" {
		t.Errorf("dates must belong to the first and last messages: %+v", got)
	}
}

func TestTextFoldKeepsThePromptAfterAReminder(t *testing.T) {
	got := textFold(t, `{"type":"user","timestamp":"2026-12-05T10:00:00Z","message":{"content":[{"type":"text","text":"<system-reminder>HIDDEN-REMINDER</system-reminder>"},{"type":"text","text":"PROMPT-AFTER"}]}}
{"type":"user","timestamp":"2026-12-05T10:01:00Z","message":{"content":"<system-reminder>HIDDEN-REMINDER</system-reminder>\n<command-name>HIDDEN-COMMAND</command-name>"}}`)
	want := []Message{{Role: "prompt", At: "2026-12-05T10:00:00", Text: "PROMPT-AFTER"}}
	if !reflect.DeepEqual(got.Messages, want) {
		t.Errorf("got %+v, want %+v", got.Messages, want)
	}
}

func TestTextFoldResultDoesNotChangeAfterLaterLines(t *testing.T) {
	var f TextFold
	checkedTextLine(t, &f, []byte(`{"type":"assistant","timestamp":"2026-12-05T10:00:01Z","message":{"content":[{"type":"text","text":"REPLY-1"}]}}`))
	before := f.Result()
	checkedTextLine(t, &f, []byte(`{"type":"assistant","timestamp":"2026-12-05T10:00:02Z","message":{"content":[{"type":"text","text":"REPLY-2"}]}}`))
	if before.Messages[0].Text != "REPLY-1" {
		t.Errorf("a result already returned changed to %q", before.Messages[0].Text)
	}
}
