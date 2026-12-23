package local

import (
	"testing"
	"time"
)

func TestSearchAndConversationKeepOnlyTheRecordedCWD(t *testing.T) {
	x := NewIndex(searchHome(), textsHome, func() time.Time { return now })
	r := awaitIndex(t, x, "alpha", 50)
	if len(r.Hits) != 2 {
		t.Fatal("invented sessions missing")
	}
	for _, hit := range r.Hits {
		want := ""
		if hit.ID == "s-notes" {
			want = "/w/tools/notes"
		}
		c, ok := x.Conversation(hit.Folder, hit.ID)
		if !ok || hit.CWD != want || c.CWD != want {
			t.Fatalf("%s: hit cwd %q, conversation cwd %q, want %q", hit.ID, hit.CWD, c.CWD, want)
		}
	}
}
