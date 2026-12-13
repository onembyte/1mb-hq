package board

import (
	"strings"
	"testing"
)

func TestAgentRunDetailsFromInventedFeed(t *testing.T) {
	f, err := Decode(strings.NewReader(`{"now_utc":"2026-12-04T16:20:00","agents":{"runs":[
{"engine":"claude","session":"12345678-main","title":"Main work","project":"ops/board","first":"2026-12-04T10:00:00","last":"2026-12-04T16:11:00","models":[["claude-opus-5-5",100],["claude-fable-5-2",20]],"turns":60,"subagent_turns":12,"api_errors":2,"tokens_in":2000000000,"tokens_out":4000000,"tokens_cached":1500000000,"tools":[["Bash",80],["Read",30],["Edit",20],["Write",40]],"subagents":[["general-purpose",10],["fork",4]],"limit_hits":[["2026-11-01","five_hour",1],["2026-11-02","seven_day",2]],"origin":"interactive","facts":{"recap":"PRIVATE"},"usage":["PRIVATE"],"codex":{"cwd":"/PRIVATE"}},
{"engine":"codex","session":"abcdef01-codex","title":"","project":"ops/board-tui","first":"2026-12-04T15:00:00","last":"2026-12-04T15:20:00","models":[["gpt-6-sol",1]],"turns":1,"tools":[["exec",23]],"origin":"headless (codex exec)","codex":{"cwd":"/PRIVATE"}},
{"engine":"claude","session":"22222222-child","title":"Map flows","agent":"Explore","parent":"12345678-main","project":"security/scanner","first":"2026-12-04T12:00:00","last":"2026-12-04T12:05:00"},
{"engine":"claude","session":"33333333-child","agent":"Plan","parent":"missing1-parent","project":"ops/board"}
]}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := Agents(f)
	if len(d.Runs) != 4 {
		t.Fatalf("runs: %+v", d.Runs)
	}
	main := d.Runs[0]
	if main.Where != "main · claude · ops/board" || main.First != "2026-12-04 10:00 UTC" || main.Last != "2026-12-04 16:11 UTC" || main.Models != "claude-opus-5-5 100 · claude-fable-5-2 20" || main.Origin != "interactive" || main.TurnsText != "60 + 12 sub" || main.APIErrors != 2 || main.TokensCached != "1.5B" || main.Tools != "Bash 80 · Read 30 · Edit 20 · Write 40" || main.Subagents != "general-purpose 10 · fork 4" || len(main.Limits) != 2 || main.Limits[0] != "2026-11-01  5-hour  1 refused" || main.Limits[1] != "2026-11-02  7-day   2 refused" {
		t.Fatalf("Claude details: %+v", main)
	}
	if d.Runs[1].Name != "session abcdef01" || d.Runs[1].Where != "main · codex · ops/board-tui" || d.Runs[1].Origin != "headless (codex exec)" || d.Runs[1].Models != "gpt-6-sol 1" || d.Runs[1].Tools != "exec 23" {
		t.Fatalf("Codex details: %+v", d.Runs[1])
	}
	if d.Runs[2].Where != "Explore · claude · security/scanner" || d.Runs[2].ParentName != "Main work" || d.Runs[3].Where != "Plan · claude · ops/board" || d.Runs[3].ParentName != "session missing1" {
		t.Fatalf("parents: %+v", d.Runs)
	}
	for _, run := range d.Runs {
		if strings.Contains(run.Where+run.Tools+run.Origin+run.Models, "PRIVATE") {
			t.Fatalf("private feed field leaked: %+v", run)
		}
	}
}

func TestAgentsFixture(t *testing.T) {
	d := Agents(fixture(t))
	if len(d.Live) != 2 || d.Live[0].Name != "shop-builder" || d.Live[0].Age != "3 min" || d.Live[0].Recap == "" || d.Live[1].Age != "2 h" || d.Live[1].Recap != "" {
		t.Fatalf("live agents: %+v", d.Live)
	}
	if len(d.Runs) != 4 {
		t.Fatalf("runs: %+v", d.Runs)
	}
	for i, want := range []struct {
		name, engine, project, in, out, tools, age string
		turns                                      int
	}{
		{"Checkout build", "claude", "web/shop", "2.0B", "4.0M", "Bash 80 · Read 30 · Edit 20 · Write 40 · Search 12", "5 min", 42},
		{"session abcdef01", "codex", "ops/board", "413.9k", "999", "Bash 7", "2 h", 1},
		{"session fedcba98", "codex", "~/src", "999", "0", "", "2 days", 1},
		{"Release check", "claude", "infra/relay", "1.2k", "500", "Read 5 · Bash 4 · Edit 3", "1 min", 8},
	} {
		got := d.Runs[i]
		if got.Name != want.name || got.Engine != want.engine || got.Project != want.project || got.TokensIn != want.in || got.TokensOut != want.out || got.Tools != want.tools || got.Age != want.age || got.Turns != want.turns {
			t.Errorf("run %d: %+v, want %+v", i, got, want)
		}
	}
}

func TestAgentsEmptyAndFallbackAge(t *testing.T) {
	f := fixture(t)
	f.Agents.LiveAgents = f.Agents.LiveAgents[:1]
	f.Agents.LiveAgents[0].State.Since = ""
	f.Agents.Runs = nil
	d := Agents(f)
	if d.Live[0].Age != "2 min" || len(d.Runs) != 0 {
		t.Fatalf("fallback and empty: %+v", d)
	}
}

func TestAgeUnderAMinuteIsNow(t *testing.T) {
	if got := Age("2026-12-04T15:37:01", "2026-12-04T15:37:28"); got != "now" {
		t.Fatalf("age = %q", got)
	}
	if got := Age("2026-12-04T15:36:20", "2026-12-04T15:37:28"); got != "1 min" {
		t.Fatalf("age = %q", got)
	}
}
