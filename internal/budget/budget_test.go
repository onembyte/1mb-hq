package budget

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
	"github.com/onembyte/1mb-hq/internal/codex"
)

func f64(v float64) *float64 { return &v }
func i64(v int64) *int64     { return &v }

// runs is invented: a main session and its subagent in one project, Codex threads in two, and a run whose tokens all
// fall before the seven days.
func runs() []Run {
	return []Run{
		{Engine: "claude", Project: "tools/notes", Turns: 4,
			Usage: []Bucket{{"2026-12-05", "claude-opus-5-5", 100, 10}, {"2026-11-20", "claude-opus-5-5", 999, 999}},
			Hits:  []Hit{{"2026-12-05", "five_hour", 2}, {"2026-11-01", "five_hour", 9}}},
		{Engine: "claude", Agent: "Explore", Project: "tools/notes", Turns: 3,
			Usage: []Bucket{{"2026-12-05", "claude-haiku-5-5", 50, 5}}, Hits: []Hit{{"2026-12-05", "five_hour", 1}}},
		{Engine: "codex", Project: "tools/cli", Turns: 2, Usage: []Bucket{{"2026-12-04", "gpt-6-sol", 300, 30}},
			Rate: &codex.Rate{At: "2026-12-04T08:00:00", Plan: "plus", Used5: f64(80)}},
		{Engine: "codex", Project: "tools/notes", Turns: 1, Usage: []Bucket{{"2026-12-05", "gpt-6-sol", 20, 40}},
			Rate: &codex.Rate{At: "2026-12-05T09:00:00", Plan: "plus", Used5: f64(12.5), Window5: i64(300),
				Resets5: i64(1796460000), UsedWeek: f64(94), WindowWeek: i64(10080), ResetsWeek: i64(1796888286)}},
		{Engine: "claude", Project: "old/one", Turns: 9, Usage: []Bucket{{"2026-11-01", "claude-opus-5-5", 5, 5}}},
	}
}

func TestViewAddsUpTheLastDays(t *testing.T) {
	got := View(runs(), "2026-12-05", 7)
	if got.Days != 7 {
		t.Errorf("days %d", got.Days)
	}
	daily := []board.UsageDailyFeed{{Day: "2026-12-04", Engine: "codex", TokensIn: 300, TokensOut: 30}, {Day: "2026-12-05", Engine: "claude", TokensIn: 150, TokensOut: 15}, {Day: "2026-12-05", Engine: "codex", TokensIn: 20, TokensOut: 40}}
	if !reflect.DeepEqual(got.Daily, daily) {
		t.Errorf("daily %+v", got.Daily)
	}
	projects := []board.UsageProjectFeed{
		{Project: "tools/notes", ClaudeIn: 150, ClaudeOut: 15, CodexIn: 20, CodexOut: 40, Sessions: 2, Turns: 5},
		{Project: "tools/cli", CodexIn: 300, CodexOut: 30, Sessions: 1, Turns: 2},
	}
	if !reflect.DeepEqual(got.ByProject, projects) {
		t.Errorf("projects %+v", got.ByProject)
	}
	out, _ := json.Marshal(got)
	var shapes struct {
		ClaudeHits json.RawMessage `json:"claude_hits"`
		CodexRate  json.RawMessage `json:"codex_rate"`
		ClaudeRate json.RawMessage `json:"claude_rate"`
	}
	json.Unmarshal(out, &shapes)
	if string(shapes.ClaudeHits) != `[["2026-12-05","five_hour",3]]` {
		t.Errorf("hits %s", shapes.ClaudeHits)
	}
	if string(shapes.CodexRate) != `["2026-12-05T09:00:00","plus",12.5,300,1796460000,94,10080,1796888286]` {
		t.Errorf("codex rate %s", shapes.CodexRate)
	}
	if string(shapes.ClaudeRate) != "null" {
		t.Errorf("claude rate %s", shapes.ClaudeRate)
	}
}

func TestTheUsageViewReadsIt(t *testing.T) {
	var f board.Feed
	f.NowUTC = "2026-12-05T12:00:00"
	f.Budget = View(runs(), "2026-12-05", 7)
	f.Budget.ClaudeRate = ClaudeRate([]byte(`{"read":"2026-12-05T11:00:00","five_hour":{"used_percentage":40,"resets_at":1796482800}}`))
	d := board.Usage(f, time.UTC)
	if d.Refusals != 3 || !d.HasCodex || len(d.Windows) != 2 || d.Plan != "plus" || !d.HasClaude ||
		len(d.ClaudeWindows) != 1 || len(d.Daily) != 2 || len(d.Projects) != 2 || d.Projects[0].Project != "tools/notes" {
		t.Fatalf("usage %+v", d)
	}
}

func TestViewWithNothing(t *testing.T) {
	got := View(nil, "2026-12-05", 7)
	if got.Days != 7 || got.Daily != nil || got.ByProject != nil || got.ClaudeHits != nil || got.CodexRate != nil {
		t.Fatalf("%+v", got)
	}
}

func TestClaudeRate(t *testing.T) {
	for name, tc := range map[string]struct{ saved, want string }{
		"both":         {`{"read":"2026-12-05T10:00:00","five_hour":{"used_percentage":40,"resets_at":1796460000},"seven_day":{"used_percentage":12.5,"resets_at":1796888286}}`, `["2026-12-05T10:00:00",null,40,300,1796460000,12.5,10080,1796888286]`},
		"five only":    {`{"read":"2026-12-05T10:00:00","five_hour":{"used_percentage":0,"resets_at":1796460000}}`, `["2026-12-05T10:00:00",null,0,300,1796460000,null,null,null]`},
		"bad week":     {`{"read":"2026-12-05T10:00:00","five_hour":{"used_percentage":40,"resets_at":1796460000},"seven_day":{"used_percentage":140,"resets_at":1}}`, `["2026-12-05T10:00:00",null,40,300,1796460000,null,null,null]`},
		"float reset":  {`{"read":"2026-12-05T10:00:00","five_hour":{"used_percentage":40,"resets_at":1.5}}`, `null`},
		"bool percent": {`{"read":"2026-12-05T10:00:00","five_hour":{"used_percentage":true,"resets_at":1}}`, `null`},
		"zoned read":   {`{"read":"2026-12-05T10:00:00+00:00","five_hour":{"used_percentage":40,"resets_at":1}}`, `null`},
		"no time":      {`{"read":"2026-12-05","five_hour":{"used_percentage":40,"resets_at":1}}`, `null`},
		"no windows":   {`{"read":"2026-12-05T10:00:00"}`, `null`},
		"a list":       {`[1,2]`, `null`},
		"not json":     {`nope`, `null`},
	} {
		got, _ := json.Marshal(ClaudeRate([]byte(tc.saved)))
		if string(got) != tc.want {
			t.Errorf("%s: got %s", name, got)
		}
	}
}
