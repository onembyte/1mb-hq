package board

import (
	"crypto/sha1"
	"encoding/hex"
	"sort"
	"strings"
)

type StepView struct {
	Project  string
	File     string
	ID       string
	ItemID   string
	Text     string
	FullText string
	Note     string
	Age      string
	Answer   *Answer
}

func ItemID(step WaitingStep) string {
	key := step.Task.ID
	if key == "" {
		digest := sha1.Sum([]byte(strings.Join(strings.Fields(step.Task.Text), " ")))
		key = "h" + hex.EncodeToString(digest[:])[:12]
	}
	return step.Project + "|" + step.File + "|" + key
}

func Steps(feed Feed) []StepView {
	waiting := append([]WaitingStep(nil), feed.YourCall...)
	sort.SliceStable(waiting, func(i, j int) bool { return waiting[i].Since > waiting[j].Since })
	out := make([]StepView, 0, len(waiting))
	for _, step := range waiting {
		item := ItemID(step)
		text := Plain(step.Task.Text)
		var answer *Answer
		if record, ok := feed.Answers[item]; ok {
			answer = record.Answer
		}
		out = append(out, StepView{Project: step.Project, File: step.File, ID: step.Task.ID, ItemID: item,
			Text: text, FullText: text, Note: Plain(step.Task.Note), Age: Age(step.Since, feed.NowUTC), Answer: answer})
	}
	return out
}
