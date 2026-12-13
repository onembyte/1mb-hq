package board

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type UsageHit struct {
	Day, Limit string
	Refused    int
}

type UsageWindow struct {
	Name, Reset string
	Used        float64
	IsReset     bool
}

type UsageDay struct {
	Day                     string
	ClaudeOut, CodexOut     int64
	ClaudeCount, CodexCount string
}

type UsageProject struct {
	Project, ClaudeIn, ClaudeOut, CodexIn, CodexOut string
	Sessions, Turns                                 int
}

type UsageData struct {
	Refusals      int
	Hits          []UsageHit
	HasClaude     bool
	ClaudeWindows []UsageWindow
	ClaudeReadAge string
	HasCodex      bool
	Windows       []UsageWindow
	Plan          string
	ReadAge       string
	Daily         []UsageDay
	Peak          int64
	Projects      []UsageProject
}

type usageRate struct {
	Has     bool
	Windows []UsageWindow
	Plan    string
	ReadAge string
}

func parseUsageRate(rate []json.RawMessage, now string, location *time.Location) usageRate {
	if len(rate) < 8 {
		return usageRate{}
	}
	d := usageRate{Has: true}
	var read string
	json.Unmarshal(rate[0], &read)
	json.Unmarshal(rate[1], &d.Plan)
	d.ReadAge = Age(read, now)
	if len(now) > 19 {
		now = now[:19]
	}
	nowTime, nowErr := time.Parse("2006-01-02T15:04:05", now)
	for _, start := range []int{2, 5} {
		var used *float64
		if json.Unmarshal(rate[start], &used) != nil || used == nil {
			continue
		}
		var minutes *int
		json.Unmarshal(rate[start+1], &minutes)
		window := UsageWindow{Name: usageWindowName(minutes), Used: *used}
		var reset *int64
		if json.Unmarshal(rate[start+2], &reset) == nil && reset != nil {
			when := time.Unix(*reset, 0)
			window.IsReset = nowErr == nil && !when.After(nowTime)
			prefix := "resets "
			if window.IsReset {
				prefix = "at "
			}
			window.Reset = prefix + when.In(location).Format("Mon 15:04")
		}
		d.Windows = append(d.Windows, window)
	}
	return d
}

func usageWindowName(minutes *int) string {
	if minutes == nil {
		return "? window"
	}
	if *minutes > 0 && *minutes%1440 == 0 {
		return fmt.Sprintf("%d-day window", *minutes/1440)
	}
	if *minutes > 0 && *minutes%60 == 0 {
		return fmt.Sprintf("%d-hour window", *minutes/60)
	}
	return fmt.Sprintf("%d-minute window", *minutes)
}

func Usage(f Feed, location *time.Location) UsageData {
	if location == nil {
		location = time.UTC
	}
	var d UsageData
	for _, raw := range f.Budget.ClaudeHits {
		if len(raw) < 3 {
			continue
		}
		var day, kind string
		var refused int
		if json.Unmarshal(raw[0], &day) != nil || json.Unmarshal(raw[1], &kind) != nil || json.Unmarshal(raw[2], &refused) != nil {
			continue
		}
		switch kind {
		case "five_hour":
			kind = "5-hour"
		case "seven_day":
			kind = "7-day"
		default:
			kind = strings.ReplaceAll(kind, "_", " ")
		}
		d.Hits = append(d.Hits, UsageHit{day, kind, refused})
		d.Refusals += refused
	}
	claude := parseUsageRate(f.Budget.ClaudeRate, f.NowUTC, location)
	d.HasClaude, d.ClaudeWindows, d.ClaudeReadAge = claude.Has, claude.Windows, claude.ReadAge
	codex := parseUsageRate(f.Budget.CodexRate, f.NowUTC, location)
	d.HasCodex, d.Windows, d.Plan, d.ReadAge = codex.Has, codex.Windows, codex.Plan, codex.ReadAge
	days := map[string]*UsageDay{}
	for _, entry := range f.Budget.Daily {
		day := days[entry.Day]
		if day == nil {
			day = &UsageDay{Day: entry.Day}
			days[entry.Day] = day
		}
		switch entry.Engine {
		case "claude":
			day.ClaudeOut += entry.TokensOut
		case "codex":
			day.CodexOut += entry.TokensOut
		}
	}
	for _, day := range days {
		day.ClaudeCount = shortCount(day.ClaudeOut)
		day.CodexCount = shortCount(day.CodexOut)
		d.Daily = append(d.Daily, *day)
		d.Peak = max(d.Peak, day.ClaudeOut, day.CodexOut)
	}
	sort.Slice(d.Daily, func(i, j int) bool { return d.Daily[i].Day < d.Daily[j].Day })
	for _, p := range f.Budget.ByProject {
		d.Projects = append(d.Projects, UsageProject{
			Project: p.Project, ClaudeIn: shortCount(p.ClaudeIn), ClaudeOut: shortCount(p.ClaudeOut),
			CodexIn: shortCount(p.CodexIn), CodexOut: shortCount(p.CodexOut), Sessions: p.Sessions, Turns: p.Turns,
		})
	}
	return d
}
