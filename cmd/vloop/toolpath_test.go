package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// toolPath is a PATH that holds the named tools and no agent, for the tests
// that run doctor: it looks for claude and copilot, and no test may start a
// real one. git must be found; another tool that is not is left out. Windows
// has no unprivileged links, so there it is the tools' own folders, which must
// hold no agent.
func toolPath(t *testing.T, tools ...string) string {
	t.Helper()
	bin := t.TempDir()
	dirs := []string{bin}
	for _, tool := range append([]string{"git"}, tools...) {
		p, err := exec.LookPath(tool)
		if err != nil {
			if tool == "git" {
				t.Skip("git not on PATH")
			}
			continue
		}
		if runtime.GOOS != "windows" {
			if err := os.Symlink(p, filepath.Join(bin, tool)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		dir := filepath.Dir(p)
		for _, agent := range []string{"claude", "copilot"} {
			if found, _ := filepath.Glob(filepath.Join(dir, agent+".*")); len(found) > 0 {
				t.Fatalf("the folder of %s also holds an agent: %s", tool, strings.Join(found, ", "))
			}
		}
		dirs = append(dirs, dir)
	}
	return strings.Join(dirs, string(os.PathListSeparator))
}

// stubTools is what the shell scripts of the stub agents call.
var stubTools = []string{"sh", "dirname", "env", "sort", "sed", "cat", "true"}

// doctor runs vloop doctor with the stubs first on a PATH that holds no real
// agent.
func (r *runRepo) doctor(args ...string) result {
	r.t.Helper()
	path := "PATH=" + r.stub + string(os.PathListSeparator) + toolPath(r.t, stubTools...)
	return r.exec(binPath, r.env(path), append(args, "doctor")...)
}
