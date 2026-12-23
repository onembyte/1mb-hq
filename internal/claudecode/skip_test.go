package claudecode

import (
	"reflect"
	"strings"
	"testing"
)

func checkedTextLine(t *testing.T, f *TextFold, line []byte) {
	t.Helper()
	slow := *f
	slow.messages = append([]Message(nil), f.messages...)
	f.Line(line)
	slow.foldLine(line)
	if !reflect.DeepEqual(f.Result(), slow.Result()) {
		t.Fatal("byte check changed the folded conversation")
	}
}

func TestSkippable(t *testing.T) {
	for _, tc := range []struct {
		name, line  string
		known, skip bool
	}{
		{"first cwd", `{"type":"system","cwd":"/w/tools/notes"}`, false, false},
		{"known cwd", `{"type":"system","cwd":"/w/tools/notes"}`, true, true},
		{"tool result", `{"type":"user","message":{"content":[{"type":"tool_result","content":"output"}]}}`, true, true},
		{"tool use", `{"type":"assistant","message":{"content":[{"type":"tool_use","input":{}}]}}`, true, true},
		{"thinking", `{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"thought"}]}}`, true, true},
		{"text with tool", `{"type":"assistant","message":{"content":[{"type":"tool_use"},{"type":"text","text":"reply"}]}}`, true, false},
		{"text with thinking", `{"type":"assistant","message":{"content":[{"type":"thinking"},{"type":"text","text":"reply"}]}}`, true, false},
		{"api request", `{"type":"api-request","request":{"body":"unused"}}`, true, true},
		{"attachment", `{"type":"attachment","attachment":{"content":"unused"}}`, true, true},
		{"user", `{"type":"user","message":{"content":"prompt"}}`, true, false},
		{"custom title", `{"type":"custom-title","customTitle":"Notes"}`, true, false},
		{"ai title", `{"type":"ai-title","aiTitle":"Notes"}`, true, false},
		{"escaped marker", `{"type":"user","message":{"content":"\"type\":\"tool_result\""}}`, true, false},
		{"spaced", `{"type": "system", "cwd": "/w/tools/notes"}`, false, false},
		{"mixed cwd", `{"type":"system","cwd": "/w/tools/notes"}`, false, false},
		{"mixed text", `{"type":"assistant","message":{"content":[{"type":"thinking"},{"type": "text","text":"reply"}]}}`, true, false},
		{"mixed text tab", "{\"type\":\"assistant\",\"message\":{\"content\":[{\"type\":\"thinking\"},{\"type\"\t:\"text\",\"text\":\"reply\"}]}}", true, false},
		{"invalid", `not JSON`, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := skippable([]byte(tc.line), tc.known); got != tc.skip {
				t.Errorf("skippable = %v, want %v", got, tc.skip)
			}
			var f TextFold
			if tc.known {
				f.cwd = "/w/tools/notes"
			}
			checkedTextLine(t, &f, []byte(tc.line))
			checkedTextLine(t, &f, []byte(strings.ReplaceAll(tc.line, `:`, `: `)))
		})
	}
}
