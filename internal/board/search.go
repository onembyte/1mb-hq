package board

type SearchHit struct {
	ID, Folder string // the session id and its folder under Claude Code's projects folder
	CWD        string // the session's folder as recorded in its transcript, empty when absent
	Title      string // its title, else the first line of its first prompt
	Project    string // the last part of its cwd, else Folder
	Last       string // its last message's time, as the fold gives it
	Role       string // "prompt" or "reply"
	Snippet    string
	Message    int // snippet's message index; -1 for a title-only match
}

type SearchMessage struct{ Role, At, Text string }

type SearchConversation struct {
	ID, Folder, Title, Project, First, Last string
	CWD                                     string
	Messages                                []SearchMessage
}

type SearchResult struct {
	Hits        []SearchHit
	Matches     int // matching sessions, including hits beyond the limit
	Read, Total int // transcripts processed so far, of all found
	Reading     bool
}
