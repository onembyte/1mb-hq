package board

import (
	"encoding/json"
	"io"
	"time"
)

// Feed contains the board fields used by the terminal views.
type Feed struct {
	NowUTC  string `json:"now_utc"`
	Outside struct {
		Projects struct {
			Rows []OutsideProject `json:"rows"`
		} `json:"projects"`
	} `json:"outside"`
	CodeHealth    map[string]CodeHealth          `json:"code_health"`
	DeployTargets map[string][]string            `json:"deploy_targets"`
	Railway       map[string][][]json.RawMessage `json:"railway"`
	Doctor        *map[string][]DoctorFinding    `json:"doctor"`
	YourCall      []WaitingStep                  `json:"your_call"`
	ProjectsView  *ProjectsView                  `json:"projects_view"`
	Answers       map[string]AnswerRecord        `json:"answers"`
	Cards         map[string]SessionCard         `json:"-"`
	Pending       string                         `json:"-"` // what a local read has still to read, for the status bar
	Agents        struct {
		LiveAgents []LiveAgent       `json:"live_agents"`
		Runs       []json.RawMessage `json:"runs"`
	} `json:"agents"`
	Tasks struct {
		Open     int           `json:"open"`
		Doing    int           `json:"doing"`
		Projects []TaskProject `json:"projects"`
	} `json:"tasks"`
	Budget    BudgetFeed `json:"budget"`
	Decisions []Decision `json:"decisions"`
	Phases    []Phase    `json:"phases"`
	Next      []NextStep `json:"next"`
	Fleet     struct {
		Hosts []Host `json:"hosts"`
	} `json:"fleet"`
}

// Decision is one numbered decision: the server's own log; on this computer, a project's DECISIONS.md entry.
type Decision struct {
	ID      string    `json:"id"`
	Project string    `json:"-"` // the project it belongs to, for a local read
	At      time.Time `json:"-"` // when its file last changed, for a local read
}

type OutsideProject struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Owner    string `json:"owner"`
	Git      bool   `json:"git"`
	GitHub   string `json:"github"`
	Head     string `json:"head"`
}

type CodeHealth struct {
	Branch     string `json:"branch"`
	Dirty      int    `json:"dirty"`
	Ahead      int    `json:"ahead"`
	Behind     int    `json:"behind"`
	Upstream   bool   `json:"upstream"`
	Remote     bool   `json:"remote"`
	LastCommit string `json:"last_commit"`
}

type DoctorFinding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type StreamEvent struct {
	Name string
	Data string
}

// BudgetFeed is usage and limits in the server's board.json shapes: claude_hits rows are [day, limit type, refusals];
// claude_rate and codex_rate are [read, plan, 5-hour used, its minutes, its reset, weekly used, its minutes, its reset].
type BudgetFeed struct {
	ClaudeHits [][]json.RawMessage `json:"claude_hits"`
	ClaudeRate []json.RawMessage   `json:"claude_rate"`
	CodexRate  []json.RawMessage   `json:"codex_rate"`
	Days       int                 `json:"days"`
	Daily      []UsageDailyFeed    `json:"daily"`
	ByProject  []UsageProjectFeed  `json:"by_project"`
}

type UsageDailyFeed struct {
	Day       string `json:"day"`
	Engine    string `json:"engine"`
	TokensIn  int64  `json:"tokens_in"`
	TokensOut int64  `json:"tokens_out"`
}

type UsageProjectFeed struct {
	Project   string `json:"project"`
	ClaudeIn  int64  `json:"claude_in"`
	ClaudeOut int64  `json:"claude_out"`
	CodexIn   int64  `json:"codex_in"`
	CodexOut  int64  `json:"codex_out"`
	Sessions  int    `json:"sessions"`
	Turns     int    `json:"turns"`
}

type AnswerRecord struct {
	Answer *Answer  `json:"answer"`
	Steps  []Answer `json:"steps"`
}

type Answer struct {
	Item     string `json:"item"`
	Decision string `json:"decision"`
	Text     string `json:"text"`
	At       string `json:"at"`
	By       string `json:"by"`
}

type WaitingStep struct {
	Project string `json:"project"`
	File    string `json:"file"`
	Since   string `json:"since"`
	Task    struct {
		Line   int    `json:"line"`
		ID     string `json:"id"`
		Text   string `json:"text"`
		Status string `json:"status"`
		Note   string `json:"note"`
	} `json:"task"`
}

type TaskProject struct {
	Project string     `json:"project"`
	Active  bool       `json:"active"`
	Done    int        `json:"done"`
	Doing   int        `json:"doing"`
	Todo    int        `json:"todo"`
	Next    *TaskOpen  `json:"next"`
	Open    []TaskOpen `json:"open"`
}

type ProjectsView struct {
	Counts ProjectCounts `json:"counts"`
	Rows   []ProjectRow  `json:"rows"`
}

type ProjectCounts struct {
	Active      int `json:"active"`
	Archived    int `json:"archived"`
	Uncommitted int `json:"uncommitted"`
	Unpushed    int `json:"unpushed"`
	NoManifest  int `json:"no_manifest"`
}

type ProjectRow struct {
	Project    string   `json:"project"`
	Category   string   `json:"category"`
	Name       string   `json:"name"`
	Folder     string   `json:"folder,omitempty"`
	Archived   string   `json:"archived"`
	LastCommit string   `json:"last_commit"`
	Dirty      int      `json:"dirty"`
	Unpushed   int      `json:"unpushed"`
	Flags      []string `json:"flags"`
}

type TaskOpen struct {
	Line    int    `json:"line"`
	ID      string `json:"id"`
	Text    string `json:"text"`
	Status  string `json:"status"`
	Note    string `json:"note"`
	Section string `json:"section"`
}

type LiveAgent struct {
	Session struct {
		Session    string `json:"session"`
		PID        int    `json:"pid"`
		Name       string `json:"name"`
		Project    string `json:"project"`
		Status     string `json:"status"`
		Since      string `json:"since"`
		Started    string `json:"started"`
		Kind       string `json:"kind"`
		Host       string `json:"host"`
		CWD        string `json:"cwd"`
		WaitingFor string `json:"waiting_for"`
	} `json:"session"`
	State struct {
		State  string `json:"state"`
		Label  string `json:"label"`
		Tone   string `json:"tone"`
		Since  string `json:"since"`
		Detail string `json:"detail"`
	} `json:"state"`
	Facts *struct {
		Recap         string `json:"recap"`
		AITitle       string `json:"ai_title"`
		OpenTool      string `json:"open_tool"`
		OpenSubagents int    `json:"open_subagents"`
		LastActivity  string `json:"last_activity"`
		NextWake      string `json:"next_wake"`
		LinesAdded    int    `json:"lines_added"`
		LinesRemoved  int    `json:"lines_removed"`
		Model         string `json:"model"`
	} `json:"facts"`
	Model  string `json:"model"`
	Engine string `json:"engine"` // "Claude Code" or "Codex"
	Origin string `json:"origin"` // what started a Codex thread: a terminal, headless, a subagent, an app
}

type SessionCard struct {
	Summary   string            `json:"summary"`
	Trial     bool              `json:"trial"`
	Decisions []SessionDecision `json:"decisions"`
}

type SessionDecision struct {
	Text  string `json:"text"`
	Quote string `json:"quote"`
}

type Phase struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Steps []struct {
		Status string `json:"status"`
	} `json:"steps"`
}

type NextStep struct {
	Phase string `json:"phase"`
	Step  struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"step"`
	WaitsOn string `json:"waits_on"`
}

type Host struct {
	Name      string `json:"name"`
	Reachable bool   `json:"reachable"`
	Note      string `json:"note"`
}

func Decode(r io.Reader) (Feed, error) {
	var feed Feed
	err := json.NewDecoder(r).Decode(&feed)
	return feed, err
}
