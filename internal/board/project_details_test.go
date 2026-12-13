package board

import (
	"strings"
	"testing"
)

func TestProjectDetailsDecodeAndFormat(t *testing.T) {
	raw := `{
		"outside":{"projects":{"rows":[{"category":"web","name":"shop","status":"active","owner":"Sam","git":true,"github":"team/shop","head":"abc123"},{"category":"ai","name":"solo","status":"no manifest","owner":"robot","git":false}]}},
		"code_health":{"web/shop":{"branch":"main","dirty":2,"ahead":3,"behind":1,"last_commit":"2026-12-04"}},
		"deploy_targets":{"web/shop":["server","laptop"]},
		"railway":{"web/shop":[[{"service":"front","status":"SUCCESS","attempt":""},0],[{"service":"worker","status":"SUCCESS","attempt":"FAILED"},3],[{"service":"old","status":"SUCCESS","attempt":""},null],[{"service":"bad","status":"FAILED","attempt":""},1]]},
		"doctor":{"web/shop":[{"rule":"S7","severity":"error","message":"no instructions"},{"rule":"S8","severity":"warn","message":"check owner"},{"rule":"S9","severity":"info","message":"extra note"}]},
		"projects_view":{"counts":{"active":2},"rows":[{"project":"web/shop","category":"web","name":"shop","last_commit":"2026-12-03","dirty":2,"unpushed":1},{"project":"ai/solo","category":"ai","name":"solo"}]},
		"tasks":{"projects":[{"project":"web/shop","done":247,"doing":3,"todo":20,"next":{"text":"Finish the **long** next step"}}]},
		"your_call":[{"project":"web/shop"},{"project":"web/shop"}]
	}`
	f, err := Decode(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	rows := Projects(f).Rows
	if len(rows) != 2 {
		t.Fatalf("rows: %+v", rows)
	}
	p := rows[0]
	if p.Status != "active" || p.Owner != "Sam" || p.Repo != "team/shop" || p.Branch != "main · ahead 3 · behind 1" || p.Head != "abc123" || p.LastCommit != "2026-12-04" || p.Changes != "2 uncommitted · 1 unpushed" || p.YourCall != "2 steps" || p.Progress != "247 of 270 done · 3 in progress" || p.Next != "Finish the long next step" || p.Deploys != "server, laptop" {
		t.Errorf("project details: %+v", p)
	}
	wantRailway := []string{"front  deployed = latest", "worker  3 commits not deployed · newest attempt FAILED", "old  deployed commit not in the local repo", "bad  FAILED"}
	if len(p.Railway) != len(wantRailway) {
		t.Fatalf("railway: %v", p.Railway)
	}
	for i, want := range wantRailway {
		if p.Railway[i] != want {
			t.Errorf("railway %d: %q", i, p.Railway[i])
		}
	}
	if p.Doctor != "1 error · 1 warning" || len(p.DoctorLines) != 3 || p.DoctorLines[0] != "S7  no instructions" || p.DoctorLines[2] != "S9  extra note" {
		t.Errorf("doctor: %+v", p)
	}
	q := rows[1]
	if q.Status != "no manifest" || q.Owner != "robot" || q.Repo != "not git" || q.Branch != "" || q.Head != "" || q.Progress != "" || q.Next != "" || q.Doctor != "" {
		t.Errorf("minimal project: %+v", q)
	}
}

func TestProjectDetailsDoctorNullAndRepoFallback(t *testing.T) {
	f, err := Decode(strings.NewReader(`{"outside":{"projects":{"rows":[{"category":"ops","name":"board","git":true}]}},"doctor":null,"projects_view":{"rows":[{"project":"ops/board","category":"ops","name":"board"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	p := Projects(f).Rows[0]
	if p.Repo != "no remote" || p.Doctor != "not checked yet" {
		t.Fatalf("null doctor/repo: %+v", p)
	}
	f, err = Decode(strings.NewReader(`{"doctor":{"ops/board":[]},"projects_view":{"rows":[{"project":"ops/board","category":"ops","name":"board"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := Projects(f).Rows[0].Doctor; got != "clean" {
		t.Fatalf("clean doctor: %q", got)
	}
}
