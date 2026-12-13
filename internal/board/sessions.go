package board

import (
	"sort"
	"strings"
)

type SessionView struct {
	Agent LiveAgent
	Card  SessionCard
	Steps []StepView
}

func (s SessionView) Waiting() int { return len(s.Steps) + len(s.Card.Decisions) }

type SessionGroup struct {
	Project  string
	Waiting  int
	Sessions []SessionView
}

type SessionsData struct {
	Groups []SessionGroup
	Count  int
	NowUTC string
}

func Sessions(feed Feed) SessionsData {
	d := SessionsData{Count: len(feed.Agents.LiveAgents), NowUTC: feed.NowUTC}
	steps := Steps(feed)
	byProject := make(map[string]*SessionGroup)
	for _, agent := range feed.Agents.LiveAgents {
		project := agent.Session.Project
		g := byProject[project]
		if g == nil {
			g = &SessionGroup{Project: project}
			byProject[project] = g
		}
		s := SessionView{Agent: agent, Card: feed.Cards[agent.Session.Session]}
		for _, step := range steps {
			if step.Project == project || strings.HasPrefix(step.Project, project+"/") {
				s.Steps = append(s.Steps, step)
			}
		}
		g.Waiting += s.Waiting()
		g.Sessions = append(g.Sessions, s)
	}
	for _, g := range byProject {
		sort.SliceStable(g.Sessions, func(i, j int) bool { return g.Sessions[i].Agent.Session.Name < g.Sessions[j].Agent.Session.Name })
		d.Groups = append(d.Groups, *g)
	}
	sort.Slice(d.Groups, func(i, j int) bool {
		if d.Groups[i].Waiting != d.Groups[j].Waiting {
			return d.Groups[i].Waiting > d.Groups[j].Waiting
		}
		return d.Groups[i].Project < d.Groups[j].Project
	})
	return d
}
