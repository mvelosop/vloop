package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// The run's preflight with trust granted above the repository: ~/src covers
// ~/src/repo-wt, ~/sr does not.
func TestRunPreflightInheritedTrust(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the stub claude is a POSIX shell script and cannot run on windows")
	}
	// Resolved before the repository and the keys exist, so that the root, the
	// keys and the home folder agree.
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(home, "src")
	r := newRunRepoAt(t, filepath.Join(src, "repo-wt"), home)
	r.planWith(planJSON(t, planTask("T1", nil)))
	trust := func(projects map[string]bool) {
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

	trust(map[string]bool{filepath.Join(home, "sr"): true})
	res := r.vloop("run", "--plan-only", runBrief)
	wantExit(t, res, 1)
	wantIn(t, "stderr", res.err,
		"  ✗ trust this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog\n",
		"preflight failed")
	if r.sessions() != 0 || r.has(".vloop/state/state.json") {
		t.Error("a refused preflight changed something")
	}

	trust(map[string]bool{src: true, r.dir: false})
	res = r.vloop("run", "--plan-only", runBrief)
	wantExit(t, res, 0)
	wantNotIn(t, "stderr", res.err, "✗ trust", "preflight failed")
	if !r.has(".vloop/state/state.json") {
		t.Error("the run did not go on to plan")
	}
}
