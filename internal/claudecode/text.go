package claudecode

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

// Message is one prompt or one reply, as the person and the model wrote it.
type Message struct {
	Role string // "prompt" or "reply"
	At   string // the record's timestamp, cut to 19 characters like stamp()
	Text string
}

// Conversation is a transcript's title, folder, message times and messages.
type Conversation struct {
	Title, CWD, First, Last string // newest custom-title, else newest ai-title; first and last message's At
	Messages                []Message
}

// TextFold keeps a transcript's prompts and replies in memory for Search and its reader under D-020, and never
// a tool's input or output, thinking or system text. The zero value is ready.
type TextFold struct {
	customTitle, aiTitle, cwd string
	messages                  []Message
}

type textRecord struct {
	Type                      string `json:"type"`
	Timestamp                 string `json:"timestamp"`
	CWD                       string `json:"cwd"`
	CustomTitle               string `json:"customTitle"`
	AITitle                   string `json:"aiTitle"`
	IsMeta                    bool   `json:"isMeta"`
	IsCompactSummary          bool   `json:"isCompactSummary"`
	IsVisibleInTranscriptOnly bool   `json:"isVisibleInTranscriptOnly"`
	IsSidechain               bool   `json:"isSidechain"`
	IsAPIError                bool   `json:"isApiErrorMessage"`
	Message                   struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type textBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

var systemReminder = regexp.MustCompile(`(?s)<system-reminder>.*?</system-reminder>`)

// Line folds one transcript line, skipping unrecognized records and invalid JSON.
func (f *TextFold) Line(line []byte) {
	if !skippable(line, f.cwd != "") {
		f.foldLine(line)
	}
}

func skippable(line []byte, cwdKnown bool) bool {
	has := func(marker string) bool { return bytes.Contains(line, []byte(marker)) }
	if !cwdKnown && has(`"cwd"`) {
		return false
	}
	// Mixed formatting can hide a text block from the compact markers. Let JSON handle it.
	for rest := line; ; {
		i := bytes.Index(rest, []byte(`"type"`))
		if i < 0 {
			break
		}
		rest = rest[i+len(`"type"`):]
		if !bytes.HasPrefix(rest, []byte(`:"`)) {
			return false
		}
	}
	if has(`"type":"tool_result"`) {
		return true
	}
	if (has(`"type":"tool_use"`) || has(`"type":"thinking"`)) && !has(`"type":"text"`) {
		return true
	}
	return has(`"type":"`) && !has(`"type":"user"`) && !has(`"type":"assistant"`) &&
		!has(`"type":"custom-title"`) && !has(`"type":"ai-title"`)
}

func (f *TextFold) foldLine(line []byte) {
	var r textRecord
	if json.Unmarshal(line, &r) != nil {
		return
	}
	if f.cwd == "" && r.CWD != "" {
		f.cwd = r.CWD
	}
	var role, text string
	switch r.Type {
	case "custom-title":
		if r.CustomTitle != "" {
			f.customTitle = r.CustomTitle
		}
	case "ai-title":
		if r.AITitle != "" {
			f.aiTitle = r.AITitle
		}
	case "user":
		if r.IsMeta || r.IsCompactSummary || r.IsVisibleInTranscriptOnly || r.IsSidechain {
			return
		}
		if json.Unmarshal(r.Message.Content, &text) != nil {
			var toolResult bool
			text, toolResult = textBlocks(r.Message.Content)
			if toolResult {
				return
			}
		}
		if stripped := systemReminder.ReplaceAllString(text, ""); stripped != text {
			text = strings.TrimSpace(stripped) // a reminder ahead of the person's own text leaves no gap
		}
		if machinePrompt(text) {
			return
		}
		role = "prompt"
	case "assistant":
		if r.IsSidechain || r.IsAPIError {
			return
		}
		text, _ = textBlocks(r.Message.Content)
		role = "reply"
	}
	if strings.TrimSpace(text) == "" {
		return
	}
	if n := len(f.messages); role == "reply" && n > 0 && f.messages[n-1].Role == "reply" {
		f.messages[n-1].Text += "\n\n" + text
		return
	}
	f.messages = append(f.messages, Message{Role: role, At: stamp(r.Timestamp), Text: text})
}

func textBlocks(raw json.RawMessage) (string, bool) {
	var content []textBlock
	if json.Unmarshal(raw, &content) != nil {
		return "", false
	}
	var texts []string
	var toolResult bool
	for _, b := range content {
		switch b.Type {
		case "text":
			texts = append(texts, b.Text)
		case "tool_result":
			toolResult = true
		}
	}
	return strings.Join(texts, "\n\n"), toolResult
}

func machinePrompt(text string) bool {
	text = strings.TrimSpace(text)
	for _, prefix := range []string{
		"<task-notification>", "<command-message>", "<command-name>", "<command-args>",
		"<local-command-caveat>", "<local-command-stdout>", "<local-command-stderr>",
		"<bash-input>", "<bash-stdout>", "<bash-stderr>", "<system-reminder>", "<cross-session-message",
	} {
		if strings.HasPrefix(text, prefix) {
			return true
		}
	}
	return false
}

// Result returns the conversation folded so far.
func (f *TextFold) Result() Conversation {
	title := f.customTitle
	if title == "" {
		title = f.aiTitle
	}
	c := Conversation{Title: title, CWD: f.cwd, Messages: append([]Message(nil), f.messages...)}
	if len(c.Messages) > 0 {
		c.First = c.Messages[0].At
		c.Last = c.Messages[len(c.Messages)-1].At
	}
	return c
}
