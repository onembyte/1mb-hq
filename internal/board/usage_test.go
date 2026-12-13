package board

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestUsageFixture(t *testing.T) {
	d := Usage(fixture(t), time.UTC)
	if d.Refusals != 3 || len(d.Hits) != 2 || d.Hits[0].Day != "2026-12-03" || d.Hits[0].Limit != "5-hour" || d.Hits[0].Refused != 2 || d.Hits[1].Limit != "7-day" {
		t.Fatalf("Claude hits: %+v", d)
	}
	if !d.HasCodex || d.Plan != "plus" || d.ReadAge != "1 h" || len(d.Windows) != 2 || d.Windows[0].Name != "5-hour window" || d.Windows[0].Used != 10 || d.Windows[1].Name != "7-day window" || d.Windows[1].Used != 63 {
		t.Fatalf("Codex rate: %+v", d)
	}
	if d.Windows[0].Reset != "resets "+time.Unix(1796398156, 0).UTC().Format("Mon 15:04") {
		t.Fatalf("reset: %+v", d.Windows[0])
	}
	if !d.HasClaude || d.ClaudeReadAge != "2 min" || len(d.ClaudeWindows) != 2 || d.ClaudeWindows[0].Name != "5-hour window" || d.ClaudeWindows[0].Used != 44 || d.ClaudeWindows[1].Name != "7-day window" || d.ClaudeWindows[1].Used != 60 {
		t.Fatalf("Claude rate: %+v", d)
	}
	if d.ClaudeWindows[0].Reset != "resets "+time.Unix(1796425800, 0).UTC().Format("Mon 15:04") || d.ClaudeWindows[0].IsReset {
		t.Fatalf("Claude reset: %+v", d.ClaudeWindows[0])
	}
	if len(d.Daily) != 3 || d.Daily[0].Day != "2026-12-02" || d.Daily[0].ClaudeOut != 4_000_000 || d.Daily[0].CodexOut != 999 || d.Daily[2].CodexOut != 0 || d.Peak != 4_000_000 {
		t.Fatalf("daily: %+v", d)
	}
	if len(d.Projects) != 2 || d.Projects[0].Project != "lab/weather" || d.Projects[0].ClaudeIn != "1.0M" || d.Projects[0].ClaudeOut != "100.0k" || d.Projects[0].CodexIn != "200.0k" || d.Projects[0].CodexOut != "50.0k" || d.Projects[0].Sessions != 4 || d.Projects[0].Turns != 20 {
		t.Fatalf("projects: %+v", d)
	}
}

func TestUsageMissingRateAndNullableWindows(t *testing.T) {
	f := fixture(t)
	f.Budget.CodexRate = nil
	d := Usage(f, time.UTC)
	if d.HasCodex || len(d.Windows) != 0 {
		t.Fatalf("null rate: %+v", d)
	}
	f.Budget.CodexRate = []json.RawMessage{json.RawMessage(`"2026-12-04T12:59:00"`)}
	if Usage(f, time.UTC).HasCodex {
		t.Fatal("short rate accepted")
	}
	f, err := Decode(strings.NewReader(`{"now_utc":"2026-12-04T13:00:00","budget":{"codex_rate":["2026-12-04T12:57:00","plus",null,null,null,80,null,null]}}`))
	if err != nil {
		t.Fatal(err)
	}
	d = Usage(f, time.UTC)
	if !d.HasCodex || len(d.Windows) != 1 || d.Windows[0].Name != "? window" || d.Windows[0].Used != 80 || d.Windows[0].Reset != "" || d.ReadAge != "3 min" {
		t.Fatalf("nullable fields: %+v", d)
	}
}

func TestUsageClaudeNullableRateAndWindows(t *testing.T) {
	f := fixture(t)
	f.Budget.ClaudeRate = nil
	d := Usage(f, time.UTC)
	if d.HasClaude || len(d.ClaudeWindows) != 0 || d.ClaudeReadAge != "" {
		t.Fatalf("null Claude rate: %+v", d)
	}
	f, err := Decode(strings.NewReader(`{"now_utc":"2026-12-04T13:00:00","budget":{"claude_rate":["2026-12-04T12:57:00",null,null,null,null,80,null,null]}}`))
	if err != nil {
		t.Fatal(err)
	}
	d = Usage(f, time.UTC)
	if !d.HasClaude || len(d.ClaudeWindows) != 1 || d.ClaudeWindows[0].Name != "? window" || d.ClaudeWindows[0].Used != 80 || d.ClaudeReadAge != "3 min" {
		t.Fatalf("nullable Claude window: %+v", d)
	}
}

func TestUsagePastResetInBothRates(t *testing.T) {
	f, err := Decode(strings.NewReader(`{"now_utc":"2026-12-04T13:00:00","budget":{"claude_rate":["2026-12-04T12:58:00",null,44,300,1796389200,null,null,null],"codex_rate":["2026-12-04T12:58:00","plus",10,300,1796389200,null,null,null]}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := Usage(f, time.UTC)
	for _, w := range []UsageWindow{d.ClaudeWindows[0], d.Windows[0]} {
		if !w.IsReset || w.Reset != "at Fri 13:00" {
			t.Fatalf("past reset: %+v", w)
		}
	}
}
