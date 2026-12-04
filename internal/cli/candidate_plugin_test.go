package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// A candidate user, from init to the plugin that matches the binary: the
// release's plugin, installed for the project first, is the one Claude loads.
func TestCandidateFromInitToTheMatchingPlugin(t *testing.T) {
	e := newDoctorEnv(t)
	e.build = Build{Version: "0.15.0-rc.8", Commit: "unknown", Module: "v0.15.0-rc.8"}
	e.repo, _ = filepath.EvalSymlinks(t.TempDir())
	e.git("init", "-q", "-b", "main")
	e.git("config", "user.name", "t")
	e.git("config", "user.email", "t@example.com")
	e.git("commit", "-q", "--allow-empty", "-m", "base")
	user := claudeEntry("0.15.0-rc.8", "user", "")
	e.plugins = "[" + claudeEntry("0.14.0", "project", e.repo) + "," + user + "]"
	e.claude(true)
	out, code := e.run("init")
	if want := "  if either installs another version than 0.15.0-rc.8: vloop self-update, here\n"; code != 0 || !strings.Contains(out, want) {
		t.Fatalf("init: exit %d, output:\n%s", code, out)
	}
	e.wantRow("the release's plugin first", "plugin", resWarning, "the vloop plugin is 0.14.0 but this binary is 0.15.0-rc.8 — vloop run is unaffected; vloop self-update updates the binary and the plugin")

	e.plugins = "[" + claudeEntry("0.15.0-rc.8", "project", e.repo) + "," + user + "]"
	e.claude(true)
	out, _ = e.run("doctor")
	rows := strings.Split(out, "\n")
	if rows[0] != "✓ vloop 0.15.0-rc.8" || !strings.Contains(out, "\n✓ plugin 0.15.0-rc.8 (project)\n") {
		t.Errorf("the candidate's own plugin: output:\n%s", out)
	}
}
