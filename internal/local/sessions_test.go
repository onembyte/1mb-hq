package local

import (
	"encoding/json"
	"io"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/onembyte/1mb-hq/internal/board"
)

func dated(text string, at time.Time) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(text), ModTime: at}
}

// agentHome is an invented home: in .claude two live sessions, one gone, one broken record, transcripts inside and
// outside the seven days and a subagent's; in .codex an open thread, a finished one, an old one and the thread names.
// Every instruction, prompt, reply, tool input and output says SECRET.
func agentHome() fstest.MapFS {
	recent, old := now.Add(-24*time.Hour), now.Add(-10*24*time.Hour)
	return fstest.MapFS{
		"h/.claude/projects/-w-tools-notes/s-live/subagents/agent-a1.jsonl": dated(`{"type":"user","timestamp":"2026-12-05T11:00:10Z","isSidechain":true,"cwd":"/w/tools/notes","message":{"content":"SECRET-PROMPT"}}
{"type":"assistant","timestamp":"2026-12-05T11:00:12Z","isSidechain":true,"message":{"model":"claude-haiku-5-5","usage":{"input_tokens":7,"output_tokens":8},"content":[{"type":"tool_use","id":"u1","name":"Grep","input":{"pattern":"SECRET-INPUT"}}]}}
`, now),
		"h/.claude/projects/-w-tools-notes/s-live/subagents/agent-a1.meta.json": file(`{"agentType":"Explore","description":"Find the parser","toolUseId":"t-x","finished":false,"prompt":"SECRET-PROMPT"}`),
		"h/.claude/projects/-w-tools-notes/s-live/subagents/agent-a0.jsonl":     dated(`{"type":"user","timestamp":"2026-11-20T11:00:10Z","isSidechain":true,"message":{"content":"SECRET-PROMPT"}}`+"\n", old),
		"h/.codex/sessions/2026/12/05/rollout-2026-12-05T11-50-00-th-open.jsonl": dated(`{"timestamp":"2026-12-05T11:50:00Z","type":"session_meta","payload":{"id":"th-open","originator":"codex-tui","source":"cli","model_provider":"openai","cwd":"/w/tools/cli","base_instructions":{"text":"SECRET-INSTRUCTIONS"}}}
{"timestamp":"2026-12-05T11:50:01Z","type":"turn_context","payload":{"cwd":"/w/tools/cli","model":"gpt-6-sol"}}
{"timestamp":"2026-12-05T11:50:01Z","type":"event_msg","payload":{"type":"task_started"}}
{"timestamp":"2026-12-05T11:57:00Z","type":"response_item","payload":{"type":"function_call","name":"shell","call_id":"c1","arguments":"SECRET-INPUT"}}
{"timestamp":"2026-12-05T11:57:00Z","type":"token_usage_record","payload":{"thread_token_usage":{"input_tokens":900,"output_tokens":90,"cached_input_tokens":800},"usage":{"input_tokens":900,"output_tokens":90}}}
{"timestamp":"2026-12-05T11:57:00Z","type":"event_msg","payload":{"type":"token_count","rate_limits":{"plan_type":"pro","primary":{"used_percent":5.0,"window_minutes":300,"resets_at":1796500000}}}}
`, now),
		"h/.codex/sessions/2026/12/04/rollout-2026-12-04T08-00-00-th-done.jsonl": dated(`{"timestamp":"2026-12-04T08:00:00Z","type":"session_meta","payload":{"id":"th-done","originator":"codex_exec","source":"exec","cwd":"/w/tools/notes"}}
{"timestamp":"2026-12-04T08:00:01Z","type":"turn_context","payload":{"cwd":"/w/tools/notes","model":"gpt-6-astra"}}
{"timestamp":"2026-12-04T08:00:01Z","type":"event_msg","payload":{"type":"task_started"}}
{"timestamp":"2026-12-04T08:09:00Z","type":"event_msg","payload":{"type":"task_complete","last_agent_message":"SECRET-REPLY"}}
`, recent),
		"h/.codex/sessions/2026/11/20/rollout-2026-11-20T08-00-00-th-old.jsonl": dated(`{"timestamp":"2026-11-20T08:00:00Z","type":"session_meta","payload":{"id":"th-old","source":"exec","cwd":"/w/tools/cli"}}`+"\n", old),
		"h/.claude/rate-limits.json":   file(`{"read":"2026-12-05T11:30:00","five_hour":{"used_percentage":40,"resets_at":1796482800},"seven_day":{"used_percentage":20,"resets_at":1796888286}}`),
		"h/.codex/session_index.jsonl": file(`{"id":"th-open","thread_name":"CLI flags","updated_at":"2026-12-05T11:50:00Z"}`),
		"h/.claude/sessions/4936.json": file(`{"pid":4936,"sessionId":"s-live","name":"notes","cwd":"/w/tools/notes","status":"busy","statusUpdatedAt":1796467800000,"startedAt":1796464200000,"kind":"interactive"}`),
		"h/.claude/sessions/5058.json": file(`{"pid":5058,"sessionId":"s-old","name":"cli","cwd":"/w/tools/cli","status":"idle","statusUpdatedAt":1796467800000,"kind":"interactive"}`),
		"h/.claude/sessions/777.json":  file(`{"pid":777,"sessionId":"s-gone","cwd":"/w/tools/cli","status":"idle"}`),
		"h/.claude/sessions/bad.json":  file(`not json`),
		"h/.claude/projects/-w-tools-notes/s-live.jsonl": dated(`{"type":"user","timestamp":"2026-12-05T11:00:00Z","cwd":"/w/tools/notes","message":{"content":"SECRET-PROMPT"}}
{"type":"ai-title","aiTitle":"Notes search"}
{"type":"assistant","timestamp":"2026-12-05T11:00:05Z","message":{"model":"claude-opus-5-5","usage":{"input_tokens":3,"output_tokens":4},"content":[{"type":"text","text":"SECRET-REPLY"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"SECRET-INPUT"}}]}}
`, now),
		"h/.claude/projects/-w-tools-cli/s-old.jsonl": dated(`{"type":"user","timestamp":"2026-11-25T09:00:00Z","cwd":"/w/tools/cli","message":{"content":"SECRET-PROMPT"}}
{"type":"system","subtype":"turn_duration","timestamp":"2026-11-25T09:01:00Z"}
`, old),
		"h/.claude/projects/-w-tools-cli/s-recent.jsonl": dated(`{"type":"custom-title","customTitle":"cli cleanup"}
{"type":"user","timestamp":"2026-12-04T09:00:00Z","cwd":"/w/tools/cli","message":{"content":"SECRET-PROMPT"}}
{"type":"assistant","timestamp":"2026-12-04T09:00:09Z","message":{"model":"claude-sonnet-5-5","usage":{"input_tokens":5,"output_tokens":6},"content":[{"type":"tool_use","id":"t9","name":"Read","input":{"file_path":"SECRET-INPUT"}}]}}
`, recent),
		"h/.claude/projects/-w-tools-cli/s-ancient.jsonl": dated(`{"type":"user","timestamp":"2026-11-01T09:00:00Z","cwd":"/w/tools/cli","message":{"content":"SECRET-PROMPT"}}
`, old),
	}
}

func alive(pid int) bool { return pid == 4936 || pid == 5058 }

// reader reads agentHome's two homes; OpenThreads stays unset, so a Codex thread is live when it moved in the last
// five minutes.
func reader(tail *Tail) Agents {
	return Agents{ClaudeHome: "h/.claude", CodexHome: "h/.codex", Alive: alive, Place: place, Host: "laptop", Days: 7, Tail: tail}
}

func place(cwd string) string { return strings.TrimPrefix(cwd, "/w/") }

func TestSessionsReadsLiveSessionsAndTheirFacts(t *testing.T) {
	live, _, _ := reader(nil).Read(agentHome(), now)
	if len(live) != 3 || live[0].Session.Session != "s-live" || live[1].Session.Session != "s-old" || live[0].Engine != "Claude Code" {
		t.Fatalf("live %+v", live)
	}
	notes := live[0]
	if notes.Session.PID != 4936 || notes.Session.Project != "tools/notes" || notes.Session.Host != "laptop" ||
		notes.Session.CWD != "/w/tools/notes" || notes.Session.Started != "2026-12-05T09:50:00" {
		t.Errorf("session %+v", notes.Session)
	}
	if notes.State.State != "working" || notes.State.Label != "working · Bash" || notes.State.Since != "2026-12-05T11:00:05" {
		t.Errorf("state %+v", notes.State)
	}
	if notes.Facts == nil || notes.Facts.AITitle != "Notes search" || notes.Facts.OpenTool != "Bash" || notes.Model != "claude-opus-5-5" {
		t.Errorf("facts %+v model %q", notes.Facts, notes.Model)
	}
	if cli := live[1]; cli.State.State != "idle" || cli.Facts == nil || cli.Facts.LastActivity != "2026-11-25T09:01:00" {
		t.Errorf("a live session with an older transcript: %+v %+v", cli.State, cli.Facts)
	}
}

func TestSessionsReadsRunsOfTheLastDays(t *testing.T) {
	_, runs, _ := reader(nil).Read(agentHome(), now)
	var f board.Feed
	f.Agents.Runs = runs
	sessions := map[string]bool{}
	for _, raw := range runs {
		var r struct {
			Session, Title, Project, Engine string
			TokensIn                        int64 `json:"tokens_in"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		sessions[r.Session] = true
		if r.Session == "s-recent" && (r.Title != "cli cleanup" || r.Project != "tools/cli" || r.Engine != "claude" || r.TokensIn != 5) {
			t.Errorf("run %+v", r)
		}
	}
	if len(sessions) != 6 || !sessions["s-live"] || !sessions["s-recent"] || !sessions["s-old"] || !sessions["a1"] ||
		!sessions["th-open"] || !sessions["th-done"] {
		t.Fatalf("runs %v: the last seven days and every live session, nothing older", sessions)
	}
	if d := board.Agents(f); len(d.Runs) != 6 {
		t.Errorf("the Agents view shows %d runs", len(d.Runs))
	}
}

func TestSessionsNeverCarryChatText(t *testing.T) {
	live, runs, _ := reader(nil).Read(agentHome(), now)
	out, _ := json.Marshal(struct {
		Live []board.LiveAgent
		Runs []json.RawMessage
	}{live, runs})
	if strings.Contains(string(out), "SECRET") {
		t.Fatalf("chat text came out: %s", out)
	}
}

func TestSessionsWithoutAClaudeHome(t *testing.T) {
	live, runs, _ := reader(nil).Read(fstest.MapFS{}, now)
	if len(live) != 0 || len(runs) != 0 {
		t.Fatalf("live %v runs %v", live, runs)
	}
}

// counting wraps a filesystem and counts the transcript bytes read through it.
type counting struct {
	fs.FS
	n *int
}

type countingFile struct {
	fs.File
	n *int
}

func (c counting) Open(name string) (fs.File, error) {
	f, err := c.FS.Open(name)
	if err != nil || !strings.HasSuffix(name, ".jsonl") {
		return f, err
	}
	return countingFile{f, c.n}, nil
}

func (c countingFile) Read(p []byte) (int, error) {
	n, err := c.File.Read(p)
	*c.n += n
	return n, err
}

func (c countingFile) Seek(offset int64, whence int) (int64, error) {
	return c.File.(io.Seeker).Seek(offset, whence)
}

func TestTailReadsOnlyWhatWasAppended(t *testing.T) {
	home := agentHome()
	read := 0
	tail := NewTail()
	fsys := counting{home, &read}
	reader(tail).Read(fsys, now)
	first := read

	key := "h/.claude/projects/-w-tools-notes/s-live.jsonl"
	added := `{"type":"user","timestamp":"2026-12-05T11:00:07Z","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"SECRET-OUTPUT"}]}}` + "\n" +
		`{"type":"system","subtype":"turn_duration","timestamp":"2026-12-05T11:00:08Z"}` + "\n"
	home[key].Data = append(home[key].Data, added...)
	home[key].ModTime = now.Add(time.Minute)
	read = 0
	live, _, _ := reader(tail).Read(fsys, now)
	if read > len(added)+len("\n") {
		t.Errorf("the second read took %d bytes for %d appended (first read %d)", read, len(added), first)
	}
	fresh, _, _ := reader(nil).Read(home, now)
	if !reflect.DeepEqual(live, fresh) {
		t.Fatalf("the tail differs from a full read:\n%+v\n%+v", live, fresh)
	}
	if live[0].Facts.OpenTool != "" || live[0].State.Label != "working" {
		t.Errorf("the appended result did not close the call: %+v %+v", live[0].Facts, live[0].State)
	}

	home[key].Data = []byte(`{"type":"ai-title","aiTitle":"Rewritten"}` + "\n")
	home[key].ModTime = now.Add(2 * time.Minute)
	live, _, _ = reader(tail).Read(fsys, now)
	if live[0].Facts.AITitle != "Rewritten" || live[0].Model != "" {
		t.Fatalf("a shorter file was not folded again: %+v", live[0].Facts)
	}
}

func TestAPartialLastLineWaitsForItsEnd(t *testing.T) {
	home := agentHome()
	key := "h/.claude/projects/-w-tools-notes/s-live.jsonl"
	whole := `{"type":"ai-title","aiTitle":"Half written"}`
	home[key].Data = append(home[key].Data, whole[:20]...)
	tail := NewTail()
	live, _, _ := reader(tail).Read(home, now)
	if live[0].Facts.AITitle != "Notes search" {
		t.Fatalf("a partial line was read: %+v", live[0].Facts)
	}
	home[key].Data = append(home[key].Data, whole[20:]+"\n"...)
	home[key].ModTime = now.Add(time.Minute)
	live, _, _ = reader(tail).Read(home, now)
	if live[0].Facts.AITitle != "Half written" {
		t.Fatalf("the finished line was not read: %+v", live[0].Facts)
	}
}

type run struct {
	Engine, Session, Title, Agent, Parent, Project, Origin string
	Turns                                                  int
	SubagentTurns                                          int   `json:"subagent_turns"`
	TokensIn                                               int64 `json:"tokens_in"`
	Models                                                 [][]interface{}
}

func runsBySession(t *testing.T, raws []json.RawMessage) map[string]run {
	out := map[string]run{}
	for _, raw := range raws {
		var r run
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		out[r.Session] = r
	}
	return out
}

func TestReadsSubagentRuns(t *testing.T) {
	_, raws, _ := reader(nil).Read(agentHome(), now)
	r := runsBySession(t, raws)["a1"]
	if r.Engine != "claude" || r.Parent != "s-live" || r.Agent != "Explore" || r.Title != "Find the parser" ||
		r.Project != "tools/notes" || r.Turns != 1 || r.SubagentTurns != 0 || r.TokensIn != 7 {
		t.Fatalf("subagent run %+v", r)
	}
}

func TestReadsCodexThreads(t *testing.T) {
	_, raws, _ := reader(nil).Read(agentHome(), now)
	runs := runsBySession(t, raws)
	open, done := runs["th-open"], runs["th-done"]
	if open.Engine != "codex" || open.Title != "CLI flags" || open.Origin != "terminal" || open.Project != "tools/cli" ||
		open.Turns != 1 || open.TokensIn != 900 || len(open.Models) != 1 {
		t.Errorf("open thread %+v", open)
	}
	if done.Title != "" || done.Origin != "headless (codex exec)" || done.Project != "tools/notes" {
		t.Errorf("finished thread %+v", done)
	}
	if _, ok := runs["th-old"]; ok {
		t.Error("a thread older than the seven days was read")
	}
}

func TestCodexThreadsMovingInTheLastMinutesAreLive(t *testing.T) {
	live, _, _ := reader(nil).Read(agentHome(), now)
	codex := live[len(live)-1]
	if codex.Engine != "Codex" || codex.Session.Session != "th-open" || codex.Session.Name != "CLI flags" ||
		codex.Session.PID != 0 || codex.Session.Project != "tools/cli" || codex.Session.Kind != "terminal" ||
		codex.Session.Host != "laptop" || codex.Session.CWD != "/w/tools/cli" || codex.Origin != "terminal" ||
		codex.Model != "gpt-6-sol" || codex.State.Label != "working · shell" || codex.Session.Status != "working" {
		t.Fatalf("codex %+v", codex)
	}
}

func TestCodexThreadsWithAHeldLockAreLive(t *testing.T) {
	r := reader(nil)
	r.OpenThreads = func() map[string]int { return map[string]int{"th-done": 5058} }
	live, _, _ := r.Read(agentHome(), now)
	if len(live) != 3 {
		t.Fatalf("live %d", len(live))
	}
	codex := live[2]
	if codex.Session.Session != "th-done" || codex.Session.Name != "Codex · headless (codex exec)" ||
		codex.State.State != "idle" || codex.State.Since != "2026-12-04T08:09:00" || codex.Session.PID != 5058 {
		t.Fatalf("codex %+v", codex)
	}
}

func TestBudgetAddsUpTheLastDays(t *testing.T) {
	r := reader(nil)
	_, _, usage := r.Read(agentHome(), now)
	got := r.Budget(agentHome(), usage, now)
	daily := []board.UsageDailyFeed{
		{Day: "2026-12-04", Engine: "claude", TokensIn: 5, TokensOut: 6},
		{Day: "2026-12-05", Engine: "claude", TokensIn: 10, TokensOut: 12},
		{Day: "2026-12-05", Engine: "codex", TokensIn: 900, TokensOut: 90},
	}
	if !reflect.DeepEqual(got.Daily, daily) {
		t.Errorf("daily %+v", got.Daily)
	}
	projects := []board.UsageProjectFeed{
		{Project: "tools/cli", ClaudeIn: 5, ClaudeOut: 6, CodexIn: 900, CodexOut: 90, Sessions: 2, Turns: 2},
		{Project: "tools/notes", ClaudeIn: 10, ClaudeOut: 12, Sessions: 1, Turns: 1},
	}
	if !reflect.DeepEqual(got.ByProject, projects) {
		t.Errorf("projects %+v", got.ByProject)
	}
	if len(got.CodexRate) != 8 || string(got.CodexRate[1]) != `"pro"` || string(got.CodexRate[2]) != "5" {
		t.Errorf("codex rate %s", got.CodexRate)
	}
	if len(got.ClaudeRate) != 8 || string(got.ClaudeRate[0]) != `"2026-12-05T11:30:00"` || string(got.ClaudeRate[5]) != "20" {
		t.Errorf("claude rate %s", got.ClaudeRate)
	}
	if got.Days != 7 {
		t.Errorf("days %d", got.Days)
	}
}

func TestBudgetWithoutTheStatusLineFile(t *testing.T) {
	home := agentHome()
	delete(home, "h/.claude/rate-limits.json")
	r := reader(nil)
	_, _, usage := r.Read(home, now)
	if got := r.Budget(home, usage, now); got.ClaudeRate != nil || got.CodexRate == nil {
		t.Fatalf("rates %s %s", got.ClaudeRate, got.CodexRate)
	}
}
