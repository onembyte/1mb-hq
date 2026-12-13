package shipped

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// projectFiles are the files the methodical skill's checker needs for an active project, beside README.md.
var projectFiles = []string{"project.yaml", "AGENTS.md", "PLAN.md", "DECISIONS.md", "BUILD-LOG.md", "MEMORY.md"}

func tracked(t *testing.T, names ...string) []string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", root, "ls-files", "--"}, names...)...).Output()
	if err != nil {
		t.Skip("not a git checkout:", err)
	}
	return strings.Fields(string(out))
}

// The repo keeps its own project files, so it shows the skill at work.
func TestTheRepoIsAMethodicalProject(t *testing.T) {
	if got := tracked(t, projectFiles...); len(got) != len(projectFiles) {
		t.Fatalf("tracked project files %v, want all of %v", got, projectFiles)
	}
	data, err := os.ReadFile(filepath.Join(root, "project.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	var keys []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		m := regexp.MustCompile(`^([a-z]+): (\S.*)$`).FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("project.yaml: %q is not a key: value line", line)
		}
		keys, values[m[1]] = append(keys, m[1]), m[2]
	}
	if strings.Join(keys, ",") != "name,category,status,summary,test" {
		t.Errorf("project.yaml keys %v", keys)
	}
	if values["name"] != "1mb-hq" || values["status"] != "active" || values["test"] != "go test ./..." {
		t.Errorf("project.yaml %v", values)
	}

	// The checker itself, on a copy laid out as <category>/<name>, the way it expects a project to sit.
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("no python3 for the skill's checker")
	}
	dir := filepath.Join(t.TempDir(), values["category"], values["name"])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range append([]string{"README.md", ".gitignore"}, projectFiles...) {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	check := filepath.Join(root, "skill", "methodical", "scripts", "check.py")
	if out, err := exec.Command(python, "-I", check, "--strict", "--project", dir).CombinedOutput(); err != nil {
		t.Errorf("the skill's checker: %v\n%s", err, out)
	}
}

// Each person's own agent notes stay on their disk: never tracked, and ignored so they cannot come back.
func TestWorkingNotesStayOff(t *testing.T) {
	notes := []string{"CLAUDE.md"}
	if got := tracked(t, notes...); len(got) > 0 {
		t.Errorf("working notes tracked: %v", got)
	}
	for _, name := range notes {
		if err := exec.Command("git", "-C", root, "check-ignore", "-q", "--no-index", name).Run(); err != nil {
			t.Errorf("%s is not ignored", name)
		}
	}
}
