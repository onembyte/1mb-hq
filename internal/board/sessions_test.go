package board

import "testing"

func TestSessionsGroupingAndQuestions(t *testing.T) {
	f := Feed{NowUTC: "2026-12-04T13:00:00"}
	for _, row := range []struct{ id, name, project string }{
		{"1", "zeta", "home/recipes"},
		{"2", "alpha", "home/recipes"},
		{"3", "category", "garden"},
		{"4", "home", "~/src"},
	} {
		var a LiveAgent
		a.Session.Session, a.Session.Name, a.Session.Project = row.id, row.name, row.project
		f.Agents.LiveAgents = append(f.Agents.LiveAgents, a)
	}
	for _, project := range []string{"garden/beds", "garden/other", "home/recipes", "home/recipes-extra"} {
		step := WaitingStep{Project: project}
		step.Task.Text = project
		f.YourCall = append(f.YourCall, step)
	}
	f.Cards = map[string]SessionCard{"1": {Summary: "First", Decisions: []SessionDecision{{Text: "Choose a size", Quote: "Which size?"}}}, "4": {Summary: "Home"}}
	d := Sessions(f)
	if len(d.Groups) != 3 || d.Groups[0].Project != "home/recipes" || d.Groups[1].Project != "garden" || d.Groups[2].Project != "~/src" {
		t.Fatalf("group order: %+v", d.Groups)
	}
	if d.Groups[0].Waiting != 3 || d.Groups[1].Waiting != 2 || d.Groups[2].Waiting != 0 {
		t.Fatalf("group counts: %+v", d.Groups)
	}
	if d.Groups[0].Sessions[0].Agent.Session.Name != "alpha" || len(d.Groups[0].Sessions[0].Steps) != 1 || len(d.Groups[0].Sessions[1].Card.Decisions) != 1 {
		t.Fatalf("session order or questions: %+v", d.Groups[0])
	}
}
