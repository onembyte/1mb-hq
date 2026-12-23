package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/onembyte/1mb-hq/internal/board"
)

type ReadFeed func(context.Context) (board.Feed, error)
type SendAnswer func(context.Context, string, string, string) error

// JumpSession brings a live agent's session forward and returns a sentence saying what happened.
// The board never types into a session.
type JumpSession func(ctx context.Context, a board.LiveAgent) (string, error)

// StartSession opens a new Terminal window running the chosen agent in a project's folder and returns a sentence.
type StartSession func(ctx context.Context, folder, engine string) (string, error)

// PreviewAnswer says what an answer would write, for the confirmation bar; empty when there is nothing to say.
type PreviewAnswer func(ctx context.Context, item, decision string) string

type screen int

const (
	overviewScreen screen = iota
	answerScreen
	searchScreen
	readerScreen
)

type answerMode int

const (
	browseMode answerMode = iota
	choicesMode
	typingMode
	confirmMode
	sendingMode
)

type Model struct {
	listOld             ListOld
	moveOld             MoveOld
	cleanup             cleanupState
	openConversation    OpenConversation
	reader              readerState
	search              SearchSessions
	searchInput         answerInput
	searchResult        board.SearchResult
	searchSelected      int
	searchOffset        int
	searchSeq           uint64
	searchNotice        string
	searchChoosing      bool
	resume              ResumeSession
	resuming            resumeState
	read                ReadFeed
	events              <-chan board.StreamEvent
	send                SendAnswer
	every               time.Duration
	width, height       int
	tab                 int
	sessionData         board.SessionsData
	sessionSelected     int
	sessionOffset       int
	sessionQuestions    bool
	sessionQuestion     int
	sessionDetailOffset int
	sessionQuote        bool
	jump                JumpSession
	start               StartSession
	previewer           PreviewAnswer
	local               bool
	preview             string
	sessionJump         string
	sessionJumpFor      string
	sessionOpen         string
	sessionOpenFor      string
	answerFromSession   bool
	data                board.OverviewData
	taskData            board.TasksData
	agentData           board.AgentsData
	agentSelected       int
	agentOffset         int
	agentDetails        bool
	agentDetailOffset   int
	projectData         board.ProjectsData
	projectSelected     int
	projectOffset       int
	projectDetails      bool
	projectDetailOffset int
	projectFilter       int
	projectInput        answerInput
	projectSearching    bool
	projectChoosing     bool
	projectOpen         string
	projectOpenFor      string
	usageData           board.UsageData
	usageOffset         int
	taskSelected        int
	taskProjectOffset   int
	taskStepOffset      int
	hasData             bool
	status              string
	reading             bool
	again               bool
	streamUp            bool
	lastPrint           string
	feed                board.Feed
	pendingLive         *livePayload
	screen              screen
	mode                answerMode
	steps               []board.StepView
	selected            int
	choiceSelected      int
	input               answerInput
	decision            string
	notice              string
}

type readMsg struct {
	feed board.Feed
	err  error
	at   time.Time
}
type tickMsg struct{}
type streamMsg struct {
	board.StreamEvent
	closed bool
}
type livePayload struct {
	NowUTC     string
	LiveAgents []board.LiveAgent
}
type jumpMsg struct {
	key  string
	text string
	err  error
}
type openMsg struct {
	key  string
	text string
	err  error
}
type startMsg struct {
	key, text string
	err       error
}
type previewMsg struct{ item, decision, text string }

type answerMsg struct {
	item, decision string
	err            error
	at             time.Time
}

func NewModel(read ReadFeed, every time.Duration, send ...SendAnswer) Model {
	return NewLiveModel(read, nil, every, send...)
}

// WithLocal labels the status bar for the local source, which has no stream to be live or offline.
func (m Model) WithLocal() Model {
	m.local = true
	return m
}

// WithPreview shows, in the confirmation bar, what an answer would write before it is sent (the local source).
func (m Model) WithPreview(preview PreviewAnswer) Model {
	m.previewer = preview
	return m
}

// confirm opens the confirmation bar for decision and asks for its preview, when there is a previewer.
func (m *Model) confirm(decision string) tea.Cmd {
	m.mode, m.decision, m.preview = confirmMode, decision, ""
	if m.previewer == nil || len(m.steps) == 0 {
		return nil
	}
	item, previewer := m.steps[m.selected].ItemID, m.previewer
	return func() tea.Msg {
		return previewMsg{item: item, decision: decision, text: previewer(context.Background(), item, decision)}
	}
}

// WithJump lets enter on a chat question and o in Sessions bring the session forward.
func (m Model) WithJump(jump JumpSession) Model {
	m.jump = jump
	return m
}

// WithStart lets o in Projects open a new session in the project's folder.
func (m Model) WithStart(start StartSession) Model {
	m.start = start
	return m
}

func NewLiveModel(read ReadFeed, events <-chan board.StreamEvent, every time.Duration, send ...SendAnswer) Model {
	if every <= 0 {
		every = 30 * time.Second
	}
	input := answerInput{}
	m := Model{read: read, events: events, every: every, width: 80, height: 24, status: "reading", reading: true, input: input}
	if len(send) > 0 {
		m.send = send[0]
	}
	return m
}

func (m Model) listenCmd() tea.Cmd {
	if m.events == nil {
		return nil
	}
	return func() tea.Msg {
		event, ok := <-m.events
		return streamMsg{StreamEvent: event, closed: !ok}
	}
}

func (m *Model) requestFetch() tea.Cmd {
	if m.reading {
		m.again = true
		return nil
	}
	m.reading = true
	return m.readCmd()
}

func (m *Model) applyLive(payload livePayload) {
	m.feed.NowUTC = payload.NowUTC
	m.feed.Agents.LiveAgents = payload.LiveAgents
	m.data = board.Overview(m.feed)
	m.agentData = board.Agents(m.feed)
	m.keepAgentVisible()
	m.rebuildSessions()
}

func (m Model) readCmd() tea.Cmd {
	return func() tea.Msg {
		feed, err := m.read(context.Background())
		return readMsg{feed: feed, err: err, at: time.Now()}
	}
}

func (m Model) tickCmd() tea.Cmd {
	return tea.Tick(m.every, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m Model) Init() tea.Cmd { return tea.Batch(m.readCmd(), m.tickCmd(), m.listenCmd()) }

func (m Model) answerCmd(item, decision, answer string) tea.Cmd {
	return func() tea.Msg {
		if m.send == nil {
			return answerMsg{item: item, decision: decision, err: errors.New("no sender")}
		}
		return answerMsg{item: item, decision: decision, err: m.send(context.Background(), item, decision, answer), at: time.Now().UTC()}
	}
}

func (m *Model) move(delta int) {
	if len(m.steps) == 0 {
		return
	}
	m.selected = max(0, min(len(m.steps)-1, m.selected+delta))
	m.notice = ""
	m.input.SetValue("")
}

func (m *Model) moveView(delta int) {
	m.clearProjectOpen()
	m.agentDetails = false
	m.projectDetails = false
	m.sessionQuestions = false
	m.sessionQuote = false
	if m.tab == 4 {
		m.projectSearching = false
	}
	m.tab = (m.tab + delta + len(tabNames)) % len(tabNames)
	if m.tab == 5 {
		m.usageOffset = 0
	}
}

func (m *Model) answerKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if m.mode == sendingMode {
		return nil
	}
	if m.answerFromSession && (m.mode == browseMode || m.mode == choicesMode) && (key == "esc" || key == "left") {
		m.screen = overviewScreen
		m.mode = browseMode
		m.answerFromSession = false
		return nil
	}
	if m.mode == typingMode {
		switch key {
		case "esc":
			m.mode = browseMode
			m.input.Blur()
			return nil
		case "enter":
			if strings.TrimSpace(m.input.Value()) != "" {
				m.input.Blur()
				return m.confirm("answer")
			}
			return nil
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return cmd
	}
	if m.mode == confirmMode {
		switch key {
		case "n", "esc":
			m.mode = browseMode
		case "y":
			if len(m.steps) == 0 {
				m.mode = browseMode
				return nil
			}
			step := m.steps[m.selected]
			answer := ""
			if m.decision == "answer" {
				answer = m.input.Value()
			}
			m.mode, m.notice = sendingMode, ""
			return m.answerCmd(step.ItemID, m.decision, answer)
		}
		return nil
	}
	if m.mode == choicesMode {
		switch key {
		case "esc", "left":
			m.mode = browseMode
			return nil
		case "j", "down":
			m.choiceSelected = min(2, m.choiceSelected+1)
			return nil
		case "k", "up":
			m.choiceSelected = max(0, m.choiceSelected-1)
			return nil
		case "enter":
			switch m.choiceSelected {
			case 0:
				return m.confirm("approve")
			case 1:
				return m.confirm("disapprove")
			case 2:
				m.mode = typingMode
				return m.input.Focus()
			}
			return nil
		}
	}
	switch key {
	case "esc", "left":
		m.screen = overviewScreen
		m.notice = ""
	case "q":
		return tea.Quit
	case "j", "down":
		if m.mode == browseMode {
			m.move(1)
		}
	case "k", "up":
		if m.mode == browseMode {
			m.move(-1)
		}
	case "enter":
		if m.mode == browseMode && len(m.steps) > 0 {
			m.mode, m.choiceSelected, m.notice = choicesMode, 0, ""
		}
	case "a", "d":
		if len(m.steps) == 0 {
			return nil
		}
		m.notice = ""
		if key == "d" {
			return m.confirm("disapprove")
		}
		return m.confirm("approve")
	case "t":
		if len(m.steps) == 0 {
			return nil
		}
		m.mode, m.notice = typingMode, ""
		return m.input.Focus()
	case "r":
		return m.requestFetch()
	}
	return nil
}

func answerError(err error) string {
	// A local writer's refusal says why in its own words; nothing else from an error is shown.
	var notice interface{ Notice() string }
	if errors.As(err, &notice) {
		return "Not written: " + notice.Notice()
	}
	var status interface{ StatusCode() int }
	if errors.As(err, &status) {
		switch status.StatusCode() {
		case 400:
			return "Not sent (HTTP 400): the board did not accept it"
		case 403:
			return "Not sent (HTTP 403): the board refused the token"
		default:
			return "Not sent (HTTP " + strconv.Itoa(status.StatusCode()) + "): the board did not accept it"
		}
	}
	return "Not sent: the board cannot be reached"
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.keepTaskProjectVisible()
		m.clampTaskSteps()
		m.keepAgentVisible()
		m.keepProjectVisible()
		m.scrollProjectDetails(0)
		m.clampUsage()
		m.keepSessionVisible()
		m.keepSessionQuestionVisible()
		if m.screen == readerScreen {
			m.resizeReader()
		} else {
			m.keepSearchVisible()
		}
	case tea.KeyPressMsg:
		if m.cleanup.phase != cleanupClosed {
			cmd := m.cleanupKey(msg)
			return m, cmd
		}
		if m.screen == readerScreen {
			cmd := m.readerKey(msg)
			return m, cmd
		}
		if m.screen == searchScreen {
			cmd := m.searchKey(msg)
			return m, cmd
		}
		if m.screen == answerScreen {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			return m, m.answerKey(msg)
		}
		if m.tab == 4 && m.projectSearching {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			m.projectSearchKey(msg)
			return m, nil
		}
		if m.tab == 4 && m.projectChoosing {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "esc":
				m.projectChoosing = false
			case "c":
				cmd := m.startProject("Claude Code")
				return m, cmd
			case "x":
				cmd := m.startProject("Codex")
				return m, cmd
			}
			return m, nil
		}
		if m.tab == 4 && msg.String() == "o" {
			m.chooseProject()
			return m, nil
		}
		if m.tab == 4 && msg.String() == "d" {
			cmd := m.listOldSessions()
			return m, cmd
		}
		if m.tab == 1 {
			switch msg.String() {
			case "o":
				s, ok := sessionAt(m.sessionData, m.sessionSelected)
				if m.jump == nil || !ok {
					return m, nil
				}
				key := s.Agent.Session.Session
				m.sessionOpenFor, m.sessionOpen = key, "Looking for its terminal."
				jump, agent := m.jump, s.Agent
				return m, func() tea.Msg {
					ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					defer cancel()
					text, err := jump(ctx, agent)
					return openMsg{key: key, text: text, err: err}
				}
			case "a":
				if m.sessionQuestions {
					return m, nil
				}
			case "esc":
				m.sessionQuestions = false
				m.sessionQuote = false
				return m, nil
			case "j", "down":
				if m.sessionQuestions {
					m.moveSessionQuestion(1)
				} else {
					m.moveSession(1)
				}
				return m, nil
			case "k", "up":
				if m.sessionQuestions {
					m.moveSessionQuestion(-1)
				} else {
					m.moveSession(-1)
				}
				return m, nil
			case "pgdown", "pgup":
				delta := max(1, m.height-7)
				if msg.String() == "pgup" {
					delta = -delta
				}
				if m.sessionQuestions {
					m.scrollSessionDetails(delta)
				} else {
					m.moveSession(delta)
				}
				return m, nil
			case "enter":
				s, ok := sessionAt(m.sessionData, m.sessionSelected)
				if !ok {
					return m, nil
				}
				if !m.sessionQuestions {
					m.sessionQuestions = true
					m.sessionQuestion = 0
					m.sessionQuote = false
					m.sessionDetailOffset = 0
					m.keepSessionQuestionVisible()
					return m, nil
				}
				if m.sessionQuestion < len(s.Steps) {
					item := s.Steps[m.sessionQuestion].ItemID
					for i, step := range m.steps {
						if step.ItemID == item {
							m.selected = i
							m.screen = answerScreen
							m.mode = choicesMode
							m.choiceSelected = 0
							m.answerFromSession = true
							return m, nil
						}
					}
				} else if m.sessionQuestion < s.Waiting() {
					m.sessionQuote = true
					var cmd tea.Cmd
					if m.jump != nil {
						key := fmt.Sprintf("%s#%d", s.Agent.Session.Session, m.sessionQuestion)
						m.sessionJumpFor, m.sessionJump = key, "Looking for its Terminal tab."
						jump, agent := m.jump, s.Agent
						cmd = func() tea.Msg {
							ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
							defer cancel()
							text, err := jump(ctx, agent)
							return jumpMsg{key: key, text: text, err: err}
						}
					}
					m.keepSessionQuestionVisible()
					return m, cmd
				}
				return m, nil
			}
		}
		switch msg.String() {
		case "s":
			m.screen = searchScreen
			m.searchChoosing = false
			m.searchNotice = ""
			m.searchInput.SetValue("")
			m.searchSelected, m.searchOffset = 0, 0
			m.searchSeq++
			cmd := m.runSearch()
			return m, cmd
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.tab == 3 {
				m.agentDetails = false
			} else if m.tab == 4 {
				m.projectDetails = false
			}
		case "/":
			if m.tab == 4 {
				m.projectDetails = false
				m.projectDetailOffset = 0
				m.projectSearching = true
				m.projectInput.Focus()
				m.resetProjects()
			}
		case "f", "F", "shift+f":
			if m.tab == 4 {
				delta := 1
				if msg.String() != "f" {
					delta = -1
				}
				m.projectFilter = (m.projectFilter + delta + len(board.ProjectFilters)) % len(board.ProjectFilters)
				m.projectDetails = false
				m.resetProjects()
			}
		case "tab", "right":
			m.moveView(1)
		case "shift+tab", "left":
			m.moveView(-1)
		case "j", "down":
			if m.tab == 2 {
				m.moveTaskProject(1)
			} else if m.tab == 3 {
				m.moveAgent(1)
			} else if m.tab == 4 {
				m.moveProject(1)
			} else if m.tab == 5 {
				m.scrollUsage(1)
			}
		case "k", "up":
			if m.tab == 2 {
				m.moveTaskProject(-1)
			} else if m.tab == 3 {
				m.moveAgent(-1)
			} else if m.tab == 4 {
				m.moveProject(-1)
			} else if m.tab == 5 {
				m.scrollUsage(-1)
			}
		case "pgdown":
			if m.tab == 2 {
				m.scrollTaskSteps(taskStepPage(m.width, m.height))
			} else if m.tab == 3 && m.agentDetails {
				m.scrollAgentDetails(m.agentDetailPage())
			} else if m.tab == 3 {
				m.moveAgent(m.agentPage())
			} else if m.tab == 4 && m.projectDetails {
				m.scrollProjectDetails(m.projectDetailPage())
			} else if m.tab == 4 {
				m.moveProject(m.projectPage())
			} else if m.tab == 5 {
				m.scrollUsage(max(1, m.height-3))
			}
		case "pgup":
			if m.tab == 2 {
				m.scrollTaskSteps(-taskStepPage(m.width, m.height))
			} else if m.tab == 3 && m.agentDetails {
				m.scrollAgentDetails(-m.agentDetailPage())
			} else if m.tab == 3 {
				m.moveAgent(-m.agentPage())
			} else if m.tab == 4 && m.projectDetails {
				m.scrollProjectDetails(-m.projectDetailPage())
			} else if m.tab == 4 {
				m.moveProject(-m.projectPage())
			} else if m.tab == 5 {
				m.scrollUsage(-max(1, m.height-3))
			}
		case "ctrl+d":
			if m.tab == 2 {
				m.scrollTaskSteps(max(1, taskStepPage(m.width, m.height)/2))
			} else if m.tab == 3 && m.agentDetails {
				m.scrollAgentDetails(max(1, m.agentDetailPage()/2))
			} else if m.tab == 3 {
				m.moveAgent(max(1, m.agentPage()/2))
			} else if m.tab == 4 && m.projectDetails {
				m.scrollProjectDetails(max(1, m.projectDetailPage()/2))
			} else if m.tab == 4 {
				m.moveProject(max(1, m.projectPage()/2))
			} else if m.tab == 5 {
				m.scrollUsage(max(1, (m.height-3)/2))
			}
		case "ctrl+u":
			if m.tab == 2 {
				m.scrollTaskSteps(-max(1, taskStepPage(m.width, m.height)/2))
			} else if m.tab == 3 && m.agentDetails {
				m.scrollAgentDetails(-max(1, m.agentDetailPage()/2))
			} else if m.tab == 3 {
				m.moveAgent(-max(1, m.agentPage()/2))
			} else if m.tab == 4 && m.projectDetails {
				m.scrollProjectDetails(-max(1, m.projectDetailPage()/2))
			} else if m.tab == 4 {
				m.moveProject(-max(1, m.projectPage()/2))
			} else if m.tab == 5 {
				m.scrollUsage(-max(1, (m.height-3)/2))
			}
		case "a", "enter":
			if m.tab == 3 && msg.String() == "enter" && m.hasData && len(m.agentData.Runs) > 0 {
				m.agentDetails = !m.agentDetails
				m.agentDetailOffset = 0
			} else if m.tab == 4 && msg.String() == "enter" && m.hasData && len(m.visibleProjects()) > 0 {
				m.projectDetails = !m.projectDetails
				m.projectDetailOffset = 0
			} else if m.hasData && (m.tab == 0 || (m.tab >= 1 && m.tab <= 5) && msg.String() == "a") {
				m.clearProjectOpen()
				m.projectDetails = false
				m.screen, m.mode, m.selected, m.notice = answerScreen, browseMode, 0, ""
			}
		case "r":
			return m, m.requestFetch()
		}
	case oldListedMsg:
		if m.cleanup.phase == cleanupListing && msg.seq == m.cleanup.seq {
			m.cleanup.phase, m.cleanup.sessions = cleanupConfirm, append([]board.OldSession(nil), msg.sessions...)
			if msg.err != nil {
				m.cleanup.phase, m.cleanup.note = cleanupDone, visible(msg.err.Error())
			}
		}
	case oldMovedMsg:
		if m.cleanup.phase == cleanupMoving && msg.seq == m.cleanup.seq {
			m.cleanup.phase, m.cleanup.note = cleanupDone, cleanupResult(msg.result)
			m.cleanup.sessions = nil
		}
	case resumeMsg:
		m.resuming.busy = false
		m.resuming.note = msg.text
		if msg.err != nil {
			m.resuming.note = msg.err.Error()
		}
	case searchTickMsg:
		if m.screen != searchScreen || msg.seq != m.searchSeq || (msg.poll && !m.searchResult.Reading) {
			return m, nil
		}
		cmd := m.runSearch()
		return m, cmd
	case tickMsg:
		if !m.streamUp {
			return m, tea.Batch(m.requestFetch(), m.tickCmd())
		}
		return m, m.tickCmd()
	case streamMsg:
		if msg.closed {
			m.events = nil
			m.streamUp = false
			return m, nil
		}
		var fetch tea.Cmd
		switch msg.Name {
		case "hello":
			m.streamUp = true
			if msg.Data != m.lastPrint {
				m.lastPrint = msg.Data
				fetch = m.requestFetch()
			}
		case "changed":
			m.lastPrint = msg.Data
			fetch = m.requestFetch()
		case "live":
			var payload struct {
				NowUTC     *string            `json:"now_utc"`
				LiveAgents *[]board.LiveAgent `json:"live_agents"`
			}
			if json.Unmarshal([]byte(msg.Data), &payload) != nil || payload.NowUTC == nil || *payload.NowUTC == "" || payload.LiveAgents == nil {
				fetch = m.requestFetch()
			} else {
				live := livePayload{NowUTC: *payload.NowUTC, LiveAgents: *payload.LiveAgents}
				if m.reading || !m.hasData {
					m.pendingLive = &live
				}
				if m.hasData {
					m.applyLive(live)
				} else {
					fetch = m.requestFetch()
				}
			}
		case "down":
			m.streamUp = false
		}
		return m, tea.Batch(fetch, m.listenCmd())
	case readMsg:
		m.reading = false
		if msg.err != nil {
			m.status = "board not read: " + msg.err.Error()
		} else {
			m.feed = msg.feed
			m.data = board.Overview(msg.feed)
			m.rebuildSessions()
			selectedProject := ""
			if m.taskSelected < len(m.taskData.Projects) {
				selectedProject = m.taskData.Projects[m.taskSelected].Name
			}
			m.taskData = board.Tasks(msg.feed)
			m.taskSelected = 0
			for i, project := range m.taskData.Projects {
				if project.Name == selectedProject {
					m.taskSelected = i
					break
				}
			}
			m.keepTaskProjectVisible()
			m.clampTaskSteps()
			selectedRun := ""
			if m.agentSelected < len(m.agentData.Runs) {
				selectedRun = m.agentData.Runs[m.agentSelected].Name
			}
			m.agentData = board.Agents(msg.feed)
			if len(m.agentData.Runs) == 0 {
				m.agentDetails = false
			}
			m.agentSelected = 0
			for i, run := range m.agentData.Runs {
				if run.Name == selectedRun {
					m.agentSelected = i
					break
				}
			}
			m.keepAgentVisible()
			selectedProject = ""
			oldProjects := m.visibleProjects()
			if m.projectSelected < len(oldProjects) {
				selectedProject = oldProjects[m.projectSelected].Project
			}
			m.projectData = board.Projects(msg.feed)
			m.projectSelected = 0
			for i, project := range m.visibleProjects() {
				if project.Project == selectedProject {
					m.projectSelected = i
					break
				}
			}
			m.keepProjectVisible()
			if len(m.visibleProjects()) == 0 {
				m.projectDetails = false
			}
			m.scrollProjectDetails(0)
			m.usageData = board.Usage(msg.feed, time.Local)
			m.clampUsage()
			selectedItem := ""
			if m.selected < len(m.steps) {
				selectedItem = m.steps[m.selected].ItemID
			}
			m.steps = board.Steps(msg.feed)
			m.selected = 0
			for i, step := range m.steps {
				if step.ItemID == selectedItem {
					m.selected = i
					break
				}
			}
			if len(m.steps) == 0 && m.mode == choicesMode {
				m.mode = browseMode
			}
			m.hasData = true
			m.status = "updated " + msg.at.Format("15:04:05")
			if msg.feed.Pending != "" {
				m.status += " · " + msg.feed.Pending
			}
			if m.pendingLive != nil {
				if m.pendingLive.NowUTC > m.feed.NowUTC {
					m.applyLive(*m.pendingLive)
				}
				m.pendingLive = nil
			}
		}
		if m.again {
			m.again = false
			return m, m.requestFetch()
		}
	case jumpMsg:
		if msg.key == m.sessionJumpFor {
			m.sessionJump = msg.text
			if msg.err != nil {
				m.sessionJump = msg.err.Error()
			}
		}
	case openMsg:
		if msg.key == m.sessionOpenFor {
			m.sessionOpen = msg.text
			if msg.err != nil {
				m.sessionOpen = msg.err.Error()
			}
		}
	case startMsg:
		if msg.key == m.projectOpenFor {
			m.projectOpen = msg.text
			if msg.err != nil {
				m.projectOpen = msg.err.Error()
			}
		}
	case previewMsg:
		if m.mode == confirmMode && m.decision == msg.decision && m.selected < len(m.steps) && m.steps[m.selected].ItemID == msg.item {
			m.preview = msg.text
		}
		return m, nil
	case answerMsg:
		m.mode = browseMode
		if msg.err != nil {
			m.notice = answerError(msg.err)
		} else {
			m.notice = "sent · waiting on the agent"
			if m.answerFromSession {
				m.screen = overviewScreen
				m.answerFromSession = false
			}
			for i := range m.steps {
				if m.steps[i].ItemID == msg.item {
					m.steps[i].Answer = &board.Answer{Item: msg.item, Decision: msg.decision, At: msg.at.Format("2006-01-02T15:04:05"), By: "you"}
				}
			}
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	width, height := m.width, m.height
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	var content string
	note := "offline · " + m.status
	if m.local {
		note = "local · " + m.status
	} else if m.streamUp {
		note = "live · " + m.status
	}
	if m.screen == readerScreen {
		content = m.renderReader(width, height)
	} else if m.screen == searchScreen {
		content = m.renderSearch(width, height)
	} else if m.screen == answerScreen && m.hasData {
		content = renderAnswer(m.steps, m.selected, m.mode, m.decision, m.input.View(), m.notice, m.preview, width, height, m.choiceSelected)
	} else if m.tab == 0 && m.hasData {
		content = renderOverview(m.data, width, height, note)
	} else if m.tab == 1 && m.hasData {
		opened := ""
		if s, ok := sessionAt(m.sessionData, m.sessionSelected); ok && s.Agent.Session.Session == m.sessionOpenFor {
			opened = m.sessionOpen
		}
		content = renderSessions(m.sessionData, m.sessionSelected, m.sessionOffset, m.sessionQuestions, m.sessionQuestion, m.sessionDetailOffset, m.sessionQuote, m.sessionJump, opened, width, height, note)
	} else if m.tab == 2 && m.hasData {
		content = renderTasks(m.taskData, m.taskSelected, m.taskProjectOffset, m.taskStepOffset, width, height, note)
	} else if m.tab == 3 && m.hasData {
		content = renderAgentsAt(m.agentData, m.agentSelected, m.agentOffset, m.agentDetailOffset, width, height, note, m.agentDetails)
	} else if m.tab == 4 && m.hasData {
		content = renderProjectsStateAt(m.projectData, m.projectSelected, m.projectOffset, m.projectDetailOffset, width, height, note,
			board.ProjectFilters[m.projectFilter], m.projectInput, m.projectSearching, m.projectDetails, m.projectOpenLine(), projectCleanupView{enabled: m.hasCleanup(), state: &m.cleanup})
	} else if m.tab == 5 && m.hasData {
		content = renderUsage(m.usageData, m.usageOffset, width, height, note)
	} else {
		rows := tabs(m.tab, width)
		message := "Reading the board…"
		rows = append(rows, fit(line{seg(message, "muted")}, width, ""))
		for len(rows) < height-1 {
			rows = append(rows, fit(nil, width, ""))
		}
		rows = append(rows, status(width, note, width < 140))
		if len(rows) > height {
			rows = rows[:height]
		}
		content = strings.Join(rows, "\n")
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

var _ tea.Model = Model{}
