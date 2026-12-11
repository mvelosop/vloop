package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeTrust(t *testing.T, home string, projects map[string]bool) {
	t.Helper()
	doc := map[string]any{}
	for k, v := range projects {
		doc[k] = map[string]any{"hasTrustDialogAccepted": v}
	}
	raw, err := json.Marshal(map[string]any{"projects": doc})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDoctorTrustedFromAbove(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	src := filepath.Join(home, "src")
	repo := filepath.Join(src, "repo-wt")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	fsRoot := filepath.VolumeName(home) + string(filepath.Separator)
	caseless := runtime.GOOS == "darwin" || runtime.GOOS == "windows"
	upper := ""
	if caseless {
		upper = "~/SRC"
	}
	for _, c := range []struct {
		name     string
		projects map[string]bool
		trusted  bool
		from     string
	}{
		{"parent", map[string]bool{src: true}, true, "~/src"},
		{"own entry", map[string]bool{repo: true}, true, ""},
		{"own and parent", map[string]bool{repo: true, src: true}, true, ""},
		{"own false", map[string]bool{src: true, repo: false}, true, "~/src"},
		{"cut sibling", map[string]bool{filepath.Join(home, "sr"): true}, false, ""},
		{"prefix sibling", map[string]bool{filepath.Join(src, "repo"): true}, false, ""},
		{"nearest", map[string]bool{home: true, src: true}, true, "~/src"},
		{"home", map[string]bool{home: true}, true, "~"},
		{"trailing separator", map[string]bool{src + string(filepath.Separator): true}, true, "~/src"},
		{"filesystem root", map[string]bool{fsRoot: true}, true, filepath.ToSlash(fsRoot)},
		{"case", map[string]bool{filepath.Join(home, "SRC"): true}, caseless, upper},
		{"only false", map[string]bool{src: false}, false, ""},
	} {
		writeTrust(t, home, c.projects)
		if trusted, from := doctorTrusted(repo); trusted != c.trusted || from != c.from {
			t.Errorf("%s: got %v %q, want %v %q", c.name, trusted, from, c.trusted, c.from)
		}
	}
	if err := os.Remove(filepath.Join(home, ".claude.json")); err != nil {
		t.Fatal(err)
	}
	if trusted, _ := doctorTrusted(repo); trusted {
		t.Error("trusted without ~/.claude.json")
	}
}

func TestDoctorTrustRowNamesTheFolderAbove(t *testing.T) {
	e := newDoctorEnv(t)
	home, err := filepath.EvalSymlinks(e.home)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	e.home = home
	src := filepath.Join(home, "src")
	e.repo = filepath.Join(src, "repo-wt")
	if err := os.MkdirAll(e.repo, 0o755); err != nil {
		t.Fatal(err)
	}
	e.git("init", "-q", "-b", "main")

	writeTrust(t, home, map[string]bool{src: true, e.repo: false})
	if c := e.want("trust", resPass); c.Message != "inherited from ~/src" {
		t.Errorf("message %q", c.Message)
	}
	writeTrust(t, home, map[string]bool{e.repo: true})
	if c := e.want("trust", resPass); c.Message != "" {
		t.Errorf("message %q", c.Message)
	}
	writeTrust(t, home, map[string]bool{filepath.Join(home, "sr"): true})
	const untrusted = "this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog"
	if c := e.want("trust", resWarning); c.Message != untrusted {
		t.Errorf("message %q", c.Message)
	}
}
