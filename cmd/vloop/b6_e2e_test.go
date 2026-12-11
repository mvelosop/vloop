package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// B6's close: the brief's worked example on the stub claude, each planted
// failure in its own copy of the fixture, and `vloop run` on a throwaway clone
// of this repository.

// b6Repo is the harness repository configured as the worked example: the
// review on opus and work at high effort, committed.
func b6Repo(t *testing.T) *runRepo {
	t.Helper()
	r := newRunRepo(t)
	for _, kv := range [][2]string{{"model.review", "opus"}, {"effort.work", "high"}} {
		if res := r.vloop("config", "set", kv[0], kv[1]); res.code != 0 {
			t.Fatalf("config set %s: %+v", kv[0], res)
		}
	}
	r.commitAll("fixture config")
	return r
}

// b6Lines is the stub's argument lines for sessions whose prompt starts with prefix.
func b6Lines(r *runRepo, prefix string) []string {
	var out []string
	for _, l := range r.argv() {
		if strings.HasPrefix(l, "-p "+prefix) {
			out = append(out, l)
		}
	}
	return out
}

func b6Squash(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestWorkedExampleB6(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	r.scripted(twoTasks(t), defaultScript)
	res := r.vloop("run", runBrief)
	wantExit(t, res, 0)
	out := b6Squash(strings.ReplaceAll(res.out, "\n", " | "))
	wantIn(t, "stdout", out, "created and switched to branch "+runID, runID+" ready · not merged",
		"tasks 2 planned", "· 2 done · 0 blocked · first-pass 2/2")

	folder := filepath.Base(r.runFolder())
	want := []string{"[vloop] run " + runID + "/" + folder + ": complete", "[vloop] T2: done", "[vloop] T1: done", "[vloop] plan " + runID, "[vloop] start " + runID}
	if got := r.subjects("main..HEAD"); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("commit subjects = %q, want %q", got, want)
	}

	st := r.vloop("status")
	wantExit(t, st, 0)
	if first := strings.SplitN(st.out, "\n", 2)[0]; first != runID+" — complete · 2/2 done · 0 blocked · iteration 2" {
		t.Errorf("vloop status first line = %q", first)
	}
	r.wantClean()
}

func TestWorkedExampleB6Sessions(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	r.scripted(twoTasks(t), defaultScript)
	wantExit(t, r.vloop("run", runBrief), 0)

	fence := regexp.MustCompile(`--settings \.vloop/tmp/fence/([^/ ]+)/work\.json`)
	plan := b6Lines(r, "/vloop:plan "+runBrief)
	if len(plan) != 1 || !strings.Contains(plan[0], "--model opus") || strings.Contains(plan[0], "--effort") {
		t.Errorf("plan session = %q, want one with --model opus and no --effort", plan)
	}
	work := b6Lines(r, "/vloop:work T1")
	if len(work) != 1 {
		t.Fatalf("work sessions = %q", work)
	}
	if !strings.Contains(work[0], "--model sonnet") || !strings.Contains(work[0], "--effort high") {
		t.Errorf("work session = %q, want --model sonnet --effort high", work[0])
	}
	m := fence.FindStringSubmatch(work[0])
	if m == nil {
		t.Fatalf("work session has no --settings .vloop/tmp/fence/<v>/work.json: %q", work[0])
	}
	if !strings.Contains(work[0], "--plugin-dir .vloop/tmp/plugin/"+m[1]) {
		t.Errorf("work session = %q, want --plugin-dir .vloop/tmp/plugin/%s", work[0], m[1])
	}
	review := b6Lines(r, "/vloop:review T1")
	if len(review) != 1 || !strings.Contains(review[0], "--model opus") || strings.Contains(review[0], "--effort") {
		t.Errorf("review session = %q, want one with --model opus and no --effort", review)
	}

	sess := filepath.Join(r.runFolder(), "sessions", "003-work.json")
	if res := r.vloop("schema", "validate", "session/v3", sess); res.code != 0 {
		t.Errorf("003-work.json is not session/v3: %+v", res)
	}
	if rec := r.iterations()[0]; rec["schema"] != "iteration/v2" || iterationChecks(rec) != "all:0" {
		t.Errorf("the first iteration is %v with checks %q, want iteration/v2 with all:0", rec["schema"], iterationChecks(rec))
	}
	g, ok := r.iterations()[0]["gate"].(map[string]any)
	if !ok || len(g) != 2 || g["exit"] != float64(0) {
		t.Fatalf("the first iteration's gate = %v, want {exit:0, duration_ms:<n>}", r.iterations()[0]["gate"])
	}
	if _, ok := g["duration_ms"].(float64); !ok {
		t.Errorf("gate duration_ms = %v, want a number", g["duration_ms"])
	}

	res := r.vloop("metrics", runBriefName)
	wantExit(t, res, 0)
	if !regexp.MustCompile(`(?m)^\s*time\s.*gates [0-9][0-9.,]*( min)? · wall`).MatchString(res.out) {
		t.Errorf("vloop metrics has no gate minutes on the time line:\n%s", res.out)
	}
}

func TestWorkedExampleB6BranchExists(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	r.scripted(twoTasks(t), defaultScript)
	r.git("branch", runID)
	res := r.vloop("run", runBrief)
	wantExit(t, res, 1)
	if want := "vloop: branch " + runID + " exists — switch to it and re-run\n"; res.err != want {
		t.Errorf("stderr = %q, want %q", res.err, want)
	}
}

func TestWorkedExampleB6GateDispute(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	r.scripted(twoTasks(t), defaultScript+`if [ "$PHASE" = work ] && [ "$TASK" = T2 ]; then
  printf '{"schema":"proposal/v1","task":"T2","outcome":"blocked","summary":"s","files":[],"verified":"v","notes":"n","gate_dispute":{"reason":"r","evidence":"e"}}\n' > .vloop/tmp/proposal.json
fi
`)
	wantExit(t, r.vloop("run", runBrief), 10)
	r.wantTask("T2", "awaiting-operator", 0)
	if n := r.task("T2")["notes"]; n != "gate disputed: r — e\nthe gate review escalated: the gate review left no valid ruling" {
		t.Errorf("T2 notes = %q", n)
	}
	if n := len(b6Lines(r, "/vloop:review T2")); n != 0 {
		t.Errorf("T2 was reviewed %d time(s)", n)
	}
}

func TestWorkedExampleB6FlakyGate(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	seen := filepath.Join(r.stub, "flaky.seen")
	verify := `test -f T1.out && { [ -f "` + seen + `" ] || { : > "` + seen + `"; exit 1; }; }`
	r.scripted(planJSON(t, planTask("T1", map[string]any{"verify": verify}), planTask("T2", map[string]any{"depends_on": []string{"T1"}})), defaultScript)
	wantExit(t, r.vloop("run", runBrief), 0)
	wantIn(t, "run log", r.runLog(), "FLAKY GATE T1")
	if g := r.iterations()[0]["gate"].(map[string]any); g["flaky"] != true {
		t.Errorf("iteration 1 gate = %v, want flaky: true", g)
	}
	r.wantTask("T1", "done", 0)

	res := r.vloop("defect", "list", "--matrix", "--json", "--brief", runBriefName)
	wantExit(t, res, 0)
	var matrix [][]int
	if err := json.Unmarshal([]byte(res.out), &matrix); err != nil || len(matrix) < 4 || len(matrix[3]) < 1 || matrix[3][0] != 1 {
		t.Errorf("defect matrix = %q (%v), want one env defect at [3][0]", res.out, err)
	}
	wantExit(t, r.vloop("metrics", runBriefName), 0)

	t.Run("a gate that times out is not re-run", func(t *testing.T) {
		r := newRunRepo(t)
		r.write(".vloop/config.toml", "run.gate-timeout = 1\n"+runCheckConfig)
		r.commitAll("one minute gates")
		count := filepath.Join(r.stub, "runs")
		r.scripted(planJSON(t, planTask("T1", map[string]any{"verify": `test -f T1.out || exit 1; echo run >> "` + count + `"; sleep 90`})), defaultScript)
		wantExit(t, r.vloop("run", "--max-attempts", "1", runBrief), 2)
		b, _ := os.ReadFile(count)
		if n := strings.Count(string(b), "run"); n != 1 {
			t.Errorf("a timed-out gate ran %d times, want 1", n)
		}
	})
}

func TestWorkedExampleB6SilentReview(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	r.scripted(twoTasks(t), defaultScript+`if [ "$PHASE" = review ] && [ "$TASK" = T1 ]; then STUB_SILENT=1; fi
`)
	wantExit(t, r.vloop("run", runBrief), 0)
	wantIn(t, "run log", r.runLog(), "SESSION RECORD MISSING review T1 (iteration 1)")
	for _, n := range r.sessionFiles() {
		var rec map[string]any
		sessionRecord(t, filepath.Join(r.runFolder(), "sessions", n), &rec)
		if rec["phase"] == "review" && rec["iteration"] == float64(1) {
			t.Errorf("%s: a record exists for the review that printed nothing", n)
		}
	}
	res := r.vloop("metrics", runBriefName)
	wantExit(t, res, 0)
	if !regexp.MustCompile(`(?m)^\s*records\s`).MatchString(res.out) {
		t.Errorf("vloop metrics has no records line:\n%s", res.out)
	}
}

func TestWorkedExampleB6RefsMoved(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	r.scripted(twoTasks(t), defaultScript+`if [ "$PHASE" = work ] && [ "$TASK" = T1 ]; then git checkout -q -b other; fi
`)
	res := r.vloop("run", runBrief)
	wantExit(t, res, 9)
	wantIn(t, "output", r.outputs(res), "REFS MOVED T1")
	for _, s := range r.subjects("--all") {
		if strings.HasPrefix(s, "[vloop] T1") || strings.HasPrefix(s, "[vloop] run ") {
			t.Errorf("committed after refs moved: %q", s)
		}
	}
}

func TestWorkedExampleB6MaxIterations(t *testing.T) {
	t.Parallel()
	r := b6Repo(t)
	r.scripted(twoTasks(t), defaultScript)
	wantExit(t, r.vloop("run", "--max-iterations", "1", runBrief), 4)
	if s := r.plan()["status"]; s != "halted" {
		t.Errorf("plan status = %v, want halted", s)
	}
	wantExit(t, r.vloop("run"), 0)
	if s := r.plan()["status"]; s != "complete" {
		t.Errorf("plan status after the re-run = %v, want complete", s)
	}
}

// TestWorkedExampleB6RealData runs vloop on a throwaway clone of this
// repository, which has the shell loop's .loop/, B4's snapshots and no
// .vloop/tmp/ ignore line, and checks this repository is untouched.
func TestWorkedExampleB6RealData(t *testing.T) {
	t.Parallel()
	src := newRunRepo(t) // for its stub, home and helpers; its own repository is unused
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	// The repository's working tree may be edited while this runs, so the check
	// is narrow: its history and hooks (HEAD, every ref, each hook's content)
	// must not move, and no path the run wrote in its clone may have changed
	// here — a run that leaked out of its clone writes exactly those paths, and
	// someone editing other files is not mistaken for it. (.git/config is left
	// out: editors rewrite it while a run is in progress. Remote-tracking refs,
	// under refs/remotes/, are left out too: they move only with the operator's
	// own pushes and fetches, an editor's auto-fetch included, and a run that
	// leaked out of its clone would write HEAD, a local branch, a tag, a hook or
	// a file instead, never one of them.)
	refs := func() string {
		out := runGit(t, root, "rev-parse", "HEAD")
		for _, line := range strings.SplitAfter(runGit(t, root, "for-each-ref", "--format=%(objectname) %(refname)"), "\n") {
			if !strings.Contains(line, " refs/remotes/") {
				out += line
			}
		}
		hooks := filepath.Join(root, ".git", "hooks")
		entries, _ := os.ReadDir(hooks)
		for _, e := range entries {
			b, _ := os.ReadFile(filepath.Join(hooks, e.Name()))
			sum := sha256.Sum256(b)
			out += fmt.Sprintf("hook %s %x\n", e.Name(), sum)
		}
		return out
	}
	before := refs()
	files := realFiles(t, root)

	clone := filepath.Join(t.TempDir(), "clone")
	runGit(t, root, "clone", "-q", root, clone)
	cloneBase := strings.TrimSpace(runGit(t, clone, "rev-parse", "HEAD"))
	runGit(t, clone, "config", "user.name", "gate")
	runGit(t, clone, "config", "user.email", "gate@example.com")
	runGit(t, clone, "config", "commit.gpgsign", "false")
	real, _ := filepath.EvalSymlinks(clone)
	trust := map[string]any{}
	for _, k := range []string{clone, real} {
		trust[k] = map[string]any{"hasTrustDialogAccepted": true}
	}
	raw, _ := json.Marshal(map[string]any{"projects": trust})
	if err := os.WriteFile(filepath.Join(src.home, ".claude.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	r := &runRepo{t: t, dir: clone, home: src.home, stub: src.stub}
	// The clone carries this repository's live plan, which may be a state/v1
	// one that vloop run refuses; the run below plans a fresh brief.
	if err := os.Remove(filepath.Join(clone, ".vloop", "state", "state.json")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	// Likewise its gate folders: they belong to the live plan, not the fresh one.
	if err := os.RemoveAll(filepath.Join(clone, ".vloop", "state", "gates")); err != nil {
		t.Fatal(err)
	}
	// The repository's own checks run its whole suite; the fixture run has its
	// own passing one instead. Its platforms are dropped too: the fixture's
	// scripted plan gates with POSIX tools, which a mixed team's lint refuses.
	r.write(".vloop/config.toml", withoutPlatforms(withoutChecks(r.read(".vloop/config.toml")))+"\n"+runCheckConfig)
	r.write("docs/x.md", "x\n")
	r.write("docs/briefs/"+runBriefName+".md", runBriefText())
	r.commitAll("fixture brief")
	r.scripted(oneTask(t), defaultScript)

	wantExit(t, r.vloop("run", runBrief), 0)
	res := r.vloop("metrics", runBriefName)
	wantExit(t, res, 0)
	if !regexp.MustCompile(`(?m)^\s*tasks\s+1 planned.* · 1 done · 0 blocked`).MatchString(res.out) {
		t.Errorf("vloop metrics did not read the run:\n%s", res.out)
	}
	if s := r.git("ls-files", ".vloop/tmp"); s != "" {
		t.Errorf(".vloop/tmp/ was committed in the clone:\n%s", s)
	}
	if after := refs(); after != before {
		t.Errorf("the real-data check moved this repository's refs:\n%s", after)
	}
	if leaked := leakedPaths(t, root, clone, cloneBase, files); len(leaked) > 0 {
		t.Errorf("paths the run wrote in its clone changed in this repository: %v", leaked)
	}
}

// realFiles is every tracked and untracked, not ignored, file of root with a
// hash of its content.
func realFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, p := range strings.Split(runGit(t, root, "ls-files", "-z", "-c", "-o", "--exclude-standard"), "\x00") {
		if p == "" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			out[p] = "missing"
			continue
		}
		out[p] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	return out
}

// leakedPaths is every path the run wrote in its clone — committed since base,
// or left changed in its working tree — whose state in root differs from before.
func leakedPaths(t *testing.T, root, clone, base string, before map[string]string) []string {
	t.Helper()
	paths := map[string]bool{}
	for _, p := range strings.Split(runGit(t, clone, "diff", "--name-only", "-z", base, "HEAD"), "\x00") {
		paths[p] = true
	}
	for _, p := range strings.Split(runGit(t, clone, "ls-files", "-z", "-m", "-o", "-d", "--exclude-standard"), "\x00") {
		paths[p] = true
	}
	var leaked []string
	for p := range paths {
		if p == "" {
			continue
		}
		now := "missing"
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p))); err == nil {
			now = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		was, ok := before[p]
		if !ok {
			was = "missing"
		}
		if now != was {
			leaked = append(leaked, p)
		}
	}
	sort.Strings(leaked)
	return leaked
}

// withoutChecks drops every [[check]] table from a config file's text.
func withoutChecks(toml string) string {
	var out []string
	skip := false
	for _, l := range strings.Split(toml, "\n") {
		t := strings.TrimSpace(l)
		switch {
		case t == "[[check]]":
			skip = true
			continue
		case strings.HasPrefix(t, "["):
			skip = false
		}
		if !skip {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// withoutPlatforms drops a top-level platforms key from a config file.
func withoutPlatforms(toml string) string {
	var out []string
	top := true
	for _, l := range strings.Split(toml, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			top = false
		}
		if top && (strings.HasPrefix(t, "platforms ") || strings.HasPrefix(t, "platforms=")) {
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}
