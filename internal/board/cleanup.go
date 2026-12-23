package board

import "time"

// OldSession is a stopped Claude Code session unused for at least eight days.
type OldSession struct {
	ID       string
	LastUsed time.Time
	Bytes    int64
}

// Moved reports a cleanup's completed moves and the sessions left in place.
type Moved struct {
	Sessions int
	Bytes    int64
	Kept     []string
	Failed   []string
}
