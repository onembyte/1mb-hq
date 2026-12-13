package board

import (
	"sort"
	"strings"
)

type TaskStepData struct {
	ID      string
	Text    string
	Note    string
	Section string
	State   string
}

type TaskProjectData struct {
	Name       string
	Done       int
	Total      int
	Open       int
	InProgress int
	Steps      []TaskStepData
}

type TasksData struct {
	Projects []TaskProjectData
}

func Tasks(feed Feed) TasksData {
	type waitingKey struct {
		project string
		line    int
		text    string
	}
	waiting := make(map[waitingKey]bool, len(feed.YourCall))
	for _, step := range feed.YourCall {
		waiting[waitingKey{step.Project, step.Task.Line, step.Task.Text}] = true
	}
	d := TasksData{}
	for _, project := range feed.Tasks.Projects {
		if !project.Active || len(project.Open) == 0 || strings.HasPrefix(project.Project, "archive/") {
			continue
		}
		p := TaskProjectData{Name: project.Project, Done: project.Done, Total: project.Done + project.Doing + project.Todo, Open: len(project.Open), InProgress: project.Doing}
		for _, step := range project.Open {
			state := "to do"
			if step.Status == "doing" {
				state = "in progress"
			}
			if waiting[waitingKey{project.Project, step.Line, step.Text}] {
				state = "your call"
			}
			p.Steps = append(p.Steps, TaskStepData{ID: step.ID, Text: Plain(step.Text), Note: Plain(step.Note), Section: step.Section, State: state})
		}
		d.Projects = append(d.Projects, p)
	}
	sort.Slice(d.Projects, func(i, j int) bool {
		if d.Projects[i].Open != d.Projects[j].Open {
			return d.Projects[i].Open > d.Projects[j].Open
		}
		return d.Projects[i].Name < d.Projects[j].Name
	})
	return d
}
