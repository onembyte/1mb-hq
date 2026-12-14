package board

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type ProjectData struct {
	Project, Name, Category, Folder     string
	Status, Owner, Repo, Branch, Head   string
	YourCall, Progress, Deploys, Doctor string
	Railway, DoctorLines                []string
	DoctorSeverity                      string
	DoctorLineTones                     []string
	HasChecklist                        bool
	Done, Total                         int
	Next, LastCommit, Changes           string
	Flags                               []string
	WaitsOnYou                          int
}

var ProjectFilters = []string{"all", "needs attention", "your call", "uncommitted", "unpushed", "no manifest"}

func FilterProjects(rows []ProjectData, filter, query string) []ProjectData {
	query = strings.ToLower(strings.TrimSpace(query))
	out := make([]ProjectData, 0, len(rows))
	for _, row := range rows {
		flags := make(map[string]bool, len(row.Flags))
		for _, flag := range row.Flags {
			flags[flag] = true
		}
		matches := false
		switch filter {
		case "needs attention":
			matches = flags["uncommitted"] || flags["unpushed"]
		case "your call":
			matches = row.WaitsOnYou > 0
		case "uncommitted":
			matches = flags["uncommitted"]
		case "unpushed":
			matches = flags["unpushed"]
		case "no manifest":
			matches = flags["nomanifest"]
		default:
			matches = true
		}
		if matches && strings.Contains(strings.ToLower(row.Category+"/"+row.Name), query) {
			out = append(out, row)
		}
	}
	return out
}

type ProjectsData struct {
	Known  bool
	Active int
	Rows   []ProjectData
}

func Projects(feed Feed) ProjectsData {
	if feed.ProjectsView == nil {
		return ProjectsData{}
	}
	d := ProjectsData{Known: true, Active: feed.ProjectsView.Counts.Active}
	checklists := make(map[string]TaskProject, len(feed.Tasks.Projects))
	outside := make(map[string]OutsideProject, len(feed.Outside.Projects.Rows))
	for _, project := range feed.Outside.Projects.Rows {
		outside[project.Category+"/"+project.Name] = project
	}
	waiting := make(map[string]int, len(feed.YourCall))
	for _, step := range feed.YourCall {
		waiting[step.Project]++
	}
	for _, project := range feed.Tasks.Projects {
		checklists[project.Project] = project
	}
	for _, row := range feed.ProjectsView.Rows {
		if row.Archived != "" {
			continue
		}
		p := ProjectData{Project: row.Project, Name: row.Name, Category: row.Category, Folder: row.Folder, LastCommit: row.LastCommit,
			Flags: append([]string(nil), row.Flags...), WaitsOnYou: waiting[row.Project]}
		if source, ok := outside[row.Project]; ok {
			p.Status, p.Owner, p.Head = source.Status, source.Owner, source.Head
			switch {
			case source.GitHub != "":
				p.Repo = source.GitHub
			case source.Git:
				p.Repo = "no remote"
			default:
				p.Repo = "not git"
			}
		}
		if health, ok := feed.CodeHealth[row.Project]; ok {
			p.Branch = health.Branch
			if health.Ahead > 0 {
				p.Branch += fmt.Sprintf(" · ahead %d", health.Ahead)
			}
			if health.Behind > 0 {
				p.Branch += fmt.Sprintf(" · behind %d", health.Behind)
			}
			if health.LastCommit != "" {
				p.LastCommit = health.LastCommit
			}
		}
		if p.WaitsOnYou > 0 {
			p.YourCall = fmt.Sprintf("%d steps", p.WaitsOnYou)
			if p.WaitsOnYou == 1 {
				p.YourCall = "1 step"
			}
		}
		if checklist, ok := checklists[row.Project]; ok {
			p.HasChecklist = true
			p.Done = checklist.Done
			p.Total = checklist.Done + checklist.Doing + checklist.Todo
			p.Progress = fmt.Sprintf("%d of %d done", p.Done, p.Total)
			if checklist.Doing > 0 {
				p.Progress += fmt.Sprintf(" · %d in progress", checklist.Doing)
			}
			p.Next = "all done"
			if p.Total == 0 {
				p.Next = "empty checklist"
			}
			if p.Total > 0 && checklist.Next != nil && Plain(checklist.Next.Text) != "" {
				p.Next = Plain(checklist.Next.Text)
			}
		}
		var changes []string
		if row.Dirty > 0 {
			changes = append(changes, fmt.Sprintf("%d uncommitted", row.Dirty))
		}
		if row.Unpushed > 0 {
			changes = append(changes, fmt.Sprintf("%d unpushed", row.Unpushed))
		}
		p.Changes = strings.Join(changes, " · ")
		p.Deploys = strings.Join(feed.DeployTargets[row.Project], ", ")
		for _, entry := range feed.Railway[row.Project] {
			if len(entry) != 2 {
				continue
			}
			var deploy struct{ Service, Status, Attempt string }
			if json.Unmarshal(entry[0], &deploy) != nil {
				continue
			}
			value := deploy.Status
			if deploy.Status == "SUCCESS" {
				var behind *int
				if json.Unmarshal(entry[1], &behind) != nil {
					continue
				}
				switch {
				case behind == nil:
					value = "deployed commit not in the local repo"
				case *behind == 0:
					value = "deployed = latest"
				case *behind == 1:
					value = "1 commit not deployed"
				default:
					value = fmt.Sprintf("%d commits not deployed", *behind)
				}
			}
			if deploy.Attempt != "" {
				value += " · newest attempt " + deploy.Attempt
			}
			p.Railway = append(p.Railway, deploy.Service+"  "+value)
		}
		if feed.Doctor == nil {
			p.Doctor, p.DoctorSeverity = "not checked yet", "muted"
		} else if findings, ok := (*feed.Doctor)[row.Project]; ok {
			if len(findings) == 0 {
				p.Doctor, p.DoctorSeverity = "clean", "ok"
			} else {
				errors, warnings := 0, 0
				for _, finding := range findings {
					tone := "muted"
					switch finding.Severity {
					case "error":
						errors++
						tone = "bad"
					case "warn":
						warnings++
						tone = "wait"
					}
					p.DoctorLines = append(p.DoctorLines, finding.Rule+"  "+finding.Message)
					p.DoctorLineTones = append(p.DoctorLineTones, tone)
				}
				var counts []string
				if errors > 0 {
					counts = append(counts, fmt.Sprintf("%d error%s", errors, plural(errors)))
					p.DoctorSeverity = "bad"
				}
				if warnings > 0 {
					counts = append(counts, fmt.Sprintf("%d warning%s", warnings, plural(warnings)))
					if errors == 0 {
						p.DoctorSeverity = "wait"
					}
				}
				p.Doctor = strings.Join(counts, " · ")
			}
		}
		d.Rows = append(d.Rows, p)
	}
	sort.Slice(d.Rows, func(i, j int) bool {
		if d.Rows[i].LastCommit != d.Rows[j].LastCommit {
			return d.Rows[i].LastCommit > d.Rows[j].LastCommit
		}
		return d.Rows[i].Project < d.Rows[j].Project
	})
	return d
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
