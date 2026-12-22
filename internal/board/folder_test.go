package board

import "testing"

// A project's folder comes from this computer's files, or from a board server that names it; the view keeps it so o in
// Projects can open a session there.
func TestProjectsKeepTheirFolder(t *testing.T) {
	f := Feed{ProjectsView: &ProjectsView{Rows: []ProjectRow{
		{Project: "tools/notes", Category: "tools", Name: "notes", Folder: "/home/someone/src/notes"},
		{Project: "web/shop", Category: "web", Name: "shop"},
	}}}
	d := Projects(f)
	folders := map[string]string{}
	for _, row := range d.Rows {
		folders[row.Project] = row.Folder
	}
	if folders["tools/notes"] != "/home/someone/src/notes" || folders["web/shop"] != "" || len(folders) != 2 {
		t.Fatalf("folders %v", folders)
	}
}
