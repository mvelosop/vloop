package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// brief review's preflight with trust granted above the repository. No claude
// is on PATH, so the preflight always stops and no session starts; only the
// trust line differs.
func TestBriefReviewPreflightInheritedTrust(t *testing.T) {
	scratchRepo(t) // clears the VLOOP_ settings
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", t.TempDir())
	src := filepath.Join(home, "src")
	repo := filepath.Join(src, "repo-wt")
	rel := "docs/briefs/B20990101-0001-x.loop-brief.md"
	for _, d := range []string{".git", ".vloop", "docs/briefs"} {
		if err := os.MkdirAll(filepath.Join(repo, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, rel), []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const refusal = "  ✗ trust this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog\n"

	for _, c := range []struct {
		name     string
		projects map[string]bool
		trusted  bool
	}{
		{"parent", map[string]bool{src: true}, true},
		{"parent, own false", map[string]bool{src: true, repo: false}, true},
		{"cut sibling", map[string]bool{filepath.Join(home, "sr"): true}, false},
	} {
		writeTrust(t, home, c.projects)
		code, _, errOut := run(t, "-C", repo, "brief", "review", rel)
		if code != 1 || !strings.Contains(errOut, "  ✗ claude claude is not on PATH\n") || !strings.Contains(errOut, "vloop: preflight failed — ") {
			t.Errorf("%s: exit %d %q", c.name, code, errOut)
		}
		if c.trusted && strings.Contains(errOut, "✗ trust") {
			t.Errorf("%s: refused an inherited trust: %q", c.name, errOut)
		}
		if !c.trusted && !strings.Contains(errOut, refusal) {
			t.Errorf("%s: stderr lacks the trust refusal: %q", c.name, errOut)
		}
	}
}
