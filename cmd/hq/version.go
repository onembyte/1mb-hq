package main

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// version is stamped by a release build: go build -ldflags "-X main.version=v0.1.0".
var version = ""

var pseudo = regexp.MustCompile(`-(?:0\.)?\d{14}-[0-9a-f]{12}$`)

// versionText names the build: the stamped version, else the module version go install recorded, else "dev"; then
// the commit it was built from, when Go recorded one.
func versionText(stamped string, info *debug.BuildInfo) string {
	v := stamped
	var revision, modified string
	if info != nil {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				revision = s.Value
			case "vcs.modified":
				modified = s.Value
			}
		}
	}
	if main := ""; v == "" && info != nil {
		main = strings.TrimSuffix(info.Main.Version, "+dirty")
		// A local build gets a pseudo-version from its commit; with the commit named below, it reads as dev.
		if main != "(devel)" && !(pseudo.MatchString(main) && revision != "") {
			v = main
		}
	}
	if v == "" {
		v = "dev"
	}
	out := "hq " + v
	if revision != "" {
		out += " (" + revision[:min(12, len(revision))]
		if modified == "true" {
			out += ", modified"
		}
		out += ")"
	}
	return out
}
