package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// B51, the worked example's blocks for the start commit and a halt while
// planning, with stub agents. The harness repository is brief A's complete plan
// on main, the ready brief B, and a bare origin.

const (
	b51Start  = "[vloop] start " + runID
	b51Plan   = "[vloop] plan " + runID
	b51Halted = "[vloop] halted " + runID
	b51OldID  = "A"
	b51Old    = "docs/briefs/A.loop-brief.md"
)

// b51Observe records, in the stub's folder, what the plan session sees.
const b51Observe = `if [ "$PHASE" = plan ] && [ ! -f "$dir/seen.state" ]; then
  git log -1 --format=%s > "$dir/seen.subject"
  git rev-parse HEAD^ > "$dir/seen.parent"
  git diff-tree --no-commit-id --name-only -r HEAD > "$dir/seen.paths"
  cp .vloop/state/state.json "$dir/seen.state"
  ls .vloop/state > "$dir/seen.ls"
fi
`

func b51Repo(t *testing.T, check string) *runRepo {
	t.Helper()
	r := newRunRepo(t)
	old := planJSON(t, planTask("T1", map[string]any{"status": "done"}), planTask("T2", map[string]any{"status": "done"}))
	old = strings.NewReplacer(`"run_id": "`+runID+`"`, `"run_id": "`+b51OldID+`"`, runBrief, b51Old,
		`"status": "planning"`, `"status": "complete"`).Replace(old)
	r.write(".vloop/state/state.json", old)
	r.write(".vloop/state/plan.md", "# Plan — A\n")
	r.write(".vloop/state/gates/T1/gate.sh", "exit 0\n")
	r.write(".vloop/state/gates/T2/gate.sh", "exit 0\n")
	r.write(".vloop/config.toml", "[[check]]\nname = \"all\"\npaths = [\"**\"]\nrun = \""+check+"\"\n")
	r.commitAll("brief A's plan")
	origin := t.TempDir()
	runGit(t, origin, "init", "-q", "--bare")
	r.git("remote", "add", "origin", origin)
	r.git("push", "-q", "origin", "main")
	return r
}

func (r *runRepo) b51State() map[string]any {
	r.t.Helper()
	var p map[string]any
	if err := json.Unmarshal([]byte(r.git("show", "HEAD:.vloop/state/state.json")), &p); err != nil {
		r.t.Fatal(err)
	}
	return p
}

func (r *runRepo) stubFile(name string) string {
	r.t.Helper()
	return strings.TrimSpace(r.exec("cat", r.env(), r.stub+"/"+name).out)
}

func (r *runRepo) wantSubject(want string) {
	r.t.Helper()
	if got := r.subjects("-1")[0]; got != want {
		r.t.Errorf("last commit %q, want %q", got, want)
	}
}

func (r *runRepo) wantStatusLine(want string) {
	r.t.Helper()
	res := r.vloop("status")
	wantExit(r.t, res, 0)
	if res.out != want {
		r.t.Errorf("status: %q, want %q", res.out, want)
	}
}

func TestB51StartCommit(t *testing.T) {
	t.Parallel()
	r := b51Repo(t, "true")
	main := strings.TrimSpace(r.git("rev-parse", "main"))
	see := `if [ "$PHASE" = plan ]; then
  '` + binPath + `' status > "$dir/seen.status"
  '` + binPath + `' doctor > "$dir/seen.doctor"
fi
`
	r.scripted(planJSON(t, planTask("T1", nil), planTask("T2", nil)), b51Observe+see+defaultScript)
	res := r.vloop("run", "--plan-only", runBrief)
	wantExit(t, res, 0)
	wantIn(t, "stdout", res.out, "created and switched to branch "+runID+"\n",
		"the plan A was for "+b51Old+" — you asked for "+runBrief+": resetting and planning fresh")

	if got := r.stubFile("seen.status"); !strings.HasPrefix(got, runID+" — planning · no tasks yet\nrunning: plan for ") {
		t.Errorf("the plan session's status: %q", got)
	}
	wantIn(t, "the plan session's doctor", r.stubFile("seen.doctor"), "✓ plan planning "+runBrief+" — no tasks yet")
	if got := r.stubFile("seen.subject"); got != b51Start {
		t.Errorf("the plan session sees %q, want %q", got, b51Start)
	}
	for _, p := range strings.Fields(r.stubFile("seen.paths")) {
		if !strings.HasPrefix(p, ".vloop/state/") {
			t.Errorf("the start commit holds %s", p)
		}
	}
	if ls := r.stubFile("seen.ls"); strings.Contains(ls, "plan.md") || strings.Contains(ls, "gates") {
		t.Errorf("the plan session sees the old plan's files: %q", ls)
	}
	var p struct {
		RunID                       string `json:"run_id"`
		Brief, Base, Branch, Status string
		Iteration                   int
		Created, Updated, Shell     string
		Checks                      []struct{ Name string }
		GateReview                  struct {
			Rounds  int
			Verdict string
		} `json:"gate_review"`
		Tasks []any
	}
	if err := json.Unmarshal([]byte(r.stubFile("seen.state")), &p); err != nil {
		t.Fatal(err)
	}
	if p.RunID != runID || p.Brief != runBrief || p.Branch != runID || p.Status != "planning" || p.Iteration != 0 ||
		p.Base != main || p.Base != r.stubFile("seen.parent") || p.Shell == "" || len(p.Checks) != 1 ||
		p.GateReview.Rounds != 0 || p.GateReview.Verdict != "" || p.Tasks == nil || len(p.Tasks) != 0 {
		t.Errorf("the empty plan: %+v", p)
	}
	for _, v := range []string{p.Created, p.Updated} {
		if at, err := time.Parse(time.RFC3339, v); err != nil || time.Since(at) > 10*time.Minute {
			t.Errorf("a time of the empty plan is not now: %q", v)
		}
	}
	if got := r.subjects("main..HEAD"); strings.Join(got, "|") != b51Plan+"|"+b51Start {
		t.Errorf("commits: %q", got)
	}
	if strings.TrimSpace(r.git("rev-parse", "main")) != main {
		t.Error("main moved")
	}
}

func TestB51BaseCheckHalt(t *testing.T) {
	t.Parallel()
	r := b51Repo(t, "false")
	r.scripted(planJSON(t, planTask("T1", nil)), defaultScript)
	res := r.vloop("run", "--plan-only", runBrief)
	wantExit(t, res, 1)
	wantIn(t, "stdout", res.out, "created and switched to branch "+runID)
	wantIn(t, "stderr", res.err, "check all fails on the base — fix it before planning: ")
	if r.branch() != runID || r.sessions() != 0 {
		t.Errorf("on %s after %d sessions", r.branch(), r.sessions())
	}
	r.wantHaltedEmpty()
	r.wantStatusLine(runID + " — halted · no tasks yet · vloop run plans it again\n")
	wantIn(t, "stdout", r.vloop("doctor").out, "! plan halted while planning "+runBrief+" — vloop run plans it again\n")

	// A started plan gets the brief check a fresh one gets: the refusal is the
	// one a fresh plan of the same draft brief gets.
	draft := strings.Replace(runBriefText(), "status: ready", "status: draft", 1)
	fresh := b51Repo(t, "true")
	fresh.write(runBrief, draft)
	fresh.commitAll("draft")
	refused := fresh.vloop("run", "--plan-only", runBrief)
	wantExit(t, refused, 1)
	wantIn(t, "stderr", refused.err, "draft")
	r.write(runBrief, draft)
	r.commitAll("draft")
	res = r.vloop("run", "--plan-only")
	wantExit(t, res, 1)
	if res.err != refused.err {
		t.Errorf("the started plan's refusal %q, the fresh one's %q", res.err, refused.err)
	}
	if r.sessions() != 0 {
		t.Error("a draft brief was planned")
	}

	r.write(runBrief, runBriefText())
	r.write(".vloop/config.toml", runCheckConfig)
	r.commitAll("ready, and the check fixed")
	res = r.vloop("run", "--plan-only")
	wantExit(t, res, 0)
	wantNotIn(t, "stdout", res.out, "resuming acceptance")
	r.wantSubject(b51Plan)
	starts := 0
	for _, s := range r.subjects("main..HEAD") {
		if s == b51Start {
			starts++
		}
	}
	if r.planSessions() != 1 || starts != 1 {
		t.Errorf("%d plan sessions and %d start commits, want 1 and 1", r.planSessions(), starts)
	}
}

func TestB51NoPlanHalt(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"untouched": "",
		"removed":   `if [ "$PHASE" = plan ]; then rm .vloop/state/state.json; fi` + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			r := b51Repo(t, "true")
			r.script(script)
			res := r.vloop("run", "--plan-only", runBrief)
			wantExit(t, res, 1)
			wantIn(t, "stderr", res.err, "vloop: planning produced no .vloop/state/state.json\n")
			r.wantHaltedEmpty()
			r.wantSubject(b51Halted)
			r.wantStatusLine(runID + " — halted · no tasks yet · vloop run plans it again\n")
			if r.b51State()["brief"] != runBrief {
				t.Errorf("the halted plan: %v", r.b51State())
			}
		})
	}
}

// A gate review that exits non-zero is a FAIL verdict, not a halt; one that
// times out halts in acceptance.
func TestB51AcceptanceHalt(t *testing.T) {
	t.Parallel()
	r := b51Repo(t, "true")
	r.scripted(planJSON(t, planTask("T1", nil), planTask("T2", nil)),
		defaultScript+`if [ "$PHASE" = gate-review ] && [ "$ATTEMPT" = 1 ]; then exec sleep 120; fi
`)
	res := r.runWith([]string{"VLOOP_RUN_SESSION_TIMEOUT=1"}, "--plan-only", runBrief)
	wantExit(t, res, 7)
	wantIn(t, "stderr", res.err, "gate review session timed out after ")
	r.wantSubject(b51Halted)
	p := r.b51State()
	if tasks, _ := p["tasks"].([]any); p["status"] != "halted" || len(tasks) != 2 {
		t.Errorf("the halted plan: status %v, tasks %v", p["status"], p["tasks"])
	}
	if s := r.git("status", "--porcelain", "--", ".vloop/state"); s != "" {
		t.Errorf(".vloop/state is not committed: %q", s)
	}
	status := r.vloop("status")
	wantExit(t, status, 0)
	if want := runID + " — halted · 0/2 done · 0 blocked · iteration 0\n"; !strings.HasPrefix(status.out, want) {
		t.Errorf("status: %q, want first %q", status.out, want)
	}

	res = r.vloop("run", "--plan-only")
	wantExit(t, res, 0)
	wantIn(t, "stdout", res.out, "resuming acceptance of "+runID+": round 1")
	r.wantSubject(b51Plan)
	if r.planSessions() != 1 || r.gateReviews() != 2 {
		t.Errorf("%d plan and %d gate review sessions, want 1 and 2", r.planSessions(), r.gateReviews())
	}
}

// A brief with a journal, planned with --replan and halted while planning, is
// planned again with no --replan, named or not.
func TestB51ReplannedStartedPlanNeedsNoReplan(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{"no brief": nil, "named": {runBrief}} {
		t.Run(name, func(t *testing.T) {
			r := b51Repo(t, "false")
			r.write(".vloop/state/journals/"+runID+".md", "# Journal\n")
			r.commitAll("an earlier run of the brief")
			r.scripted(planJSON(t, planTask("T1", nil)), defaultScript)
			wantExit(t, r.vloop("run", "--plan-only", "--replan", runBrief), 1)
			r.wantHaltedEmpty()

			r.write(".vloop/config.toml", runCheckConfig)
			r.commitAll("the check fixed")
			wantExit(t, r.vloop(append([]string{"run", "--plan-only"}, args...)...), 0)
			r.wantSubject(b51Plan)
		})
	}
}

// A started plan is planned again from round 1: the plan sessions of the run
// that halted do not count when acceptance is resumed later.
func TestB51PlanningAgainStartsAtRoundOne(t *testing.T) {
	t.Parallel()
	r := b51Repo(t, "true")
	r.scripted(planJSON(t, planTask("T1", nil)),
		strings.Replace(defaultScript, `cp "$dir/plan.json" .vloop/state/state.json`,
			`if [ -f "$dir/planned" ]; then cp "$dir/plan.json" .vloop/state/state.json; fi; touch "$dir/planned"`, 1)+
			`if [ "$PHASE" = gate-review ] && [ "$ATTEMPT" = 1 ]; then exec sleep 120; fi
`)
	wantExit(t, r.vloop("run", "--plan-only", runBrief), 1)
	wantExit(t, r.runWith([]string{"VLOOP_RUN_SESSION_TIMEOUT=1"}, "--plan-only"), 7)
	res := r.vloop("run", "--plan-only")
	wantExit(t, res, 0)
	wantIn(t, "stdout", res.out, "resuming acceptance of "+runID+": round 1")
}

// Exit 9 while planning commits nothing.
func TestB51RefsMovedCommitsNothing(t *testing.T) {
	t.Parallel()
	r := b51Repo(t, "true")
	r.script(`if [ "$PHASE" = plan ]; then git branch other HEAD; fi` + "\n")
	wantExit(t, r.vloop("run", "--plan-only", runBrief), 9)
	r.wantSubject(b51Start)
}

// A push on the base and a fetch in the plan session halt nothing.
func TestB51PushDuringRun(t *testing.T) {
	t.Parallel()
	r := b51Repo(t, "git push -q -u origin "+runID)
	// A branch of origin this clone has no remote-tracking ref for, so the
	// fetch creates one.
	r.git("push", "-q", "origin", "main:refs/heads/elsewhere")
	r.git("update-ref", "-d", "refs/remotes/origin/elsewhere")
	r.scripted(planJSON(t, planTask("T1", nil)),
		`if [ "$PHASE" = plan ]; then git fetch -q origin; fi`+"\n"+defaultScript)
	res := r.vloop("run", "--plan-only", runBrief)
	wantExit(t, res, 0)
	wantNotIn(t, "output", r.outputs(res), "REFS MOVED")
	r.wantSubject(b51Plan)
	r.git("rev-parse", "--verify", "refs/remotes/origin/"+runID)
	r.git("rev-parse", "--verify", "refs/remotes/origin/elsewhere")
	if got := strings.TrimSpace(r.git("config", "branch."+runID+".remote")); got != "origin" {
		t.Errorf("branch.%s.remote is %q, want origin", runID, got)
	}
}

// Everything else the guard watches still halts, and commits nothing.
func TestB51GuardStillHalts(t *testing.T) {
	t.Parallel()
	changed := func(key string) string {
		return "plan changed .git/config (" + key + ") — nothing was committed; restore it, then re-run"
	}
	moved := "REFS MOVED plan — the planning session changed git refs; nothing was committed"
	for name, c := range map[string]struct{ git, line string }{
		"hooks path":    {"config core.hooksPath x", changed("core.hookspath")},
		"local branch":  {"branch other HEAD", moved},
		"branch rebase": {"config branch." + runID + ".rebase true", changed("branch." + runID + ".rebase")},
	} {
		t.Run(name, func(t *testing.T) {
			r := b51Repo(t, "true")
			r.script(`if [ "$PHASE" = plan ]; then git ` + c.git + `; fi` + "\n")
			res := r.vloop("run", "--plan-only", runBrief)
			wantExit(t, res, 9)
			wantIn(t, "stderr", res.err, c.line)
			r.wantSubject(b51Start)
		})
	}
}

// A started plan in planning, as the start commit leaves it.
func TestB51StatusDoctor(t *testing.T) {
	t.Parallel()
	r := b51Repo(t, "true")
	r.script(`if [ "$PHASE" = plan ]; then cp .vloop/state/state.json "$dir/started.json"; fi` + "\n")
	wantExit(t, r.vloop("run", "--plan-only", runBrief), 1)
	// The plan session saw the plan in planning; put it back after the halt.
	r.write(".vloop/state/state.json", r.stubFile("started.json")+"\n")

	res := r.vloop("status")
	wantExit(t, res, 0)
	if want := runID + " — planning · no tasks yet\n"; res.out != want {
		t.Errorf("status: %q, want %q", res.out, want)
	}
	res = r.vloop("doctor")
	wantIn(t, "stdout", res.out, "✓ plan planning "+runBrief+" — no tasks yet\n")
}

const b51Merge = "When the default branch has moved, the current plan — .vloop/state/state.json, .vloop/state/plan.md and .vloop/state/gates/ — is one unit, and the work branch's survives whole: never mixed with the default branch's, never replaced by it. Bring the default branch into the work branch with a merge, not a rebase, and keep those three from the work branch; /vloop:operate has the commands. The squash then carries the branch's plan to the default branch. The run records beside them (the run, journal, metrics and brief-review folders, .vloop/interventions/ and .vloop/defects/) are named for their brief, run or date and do not conflict."

// b51WantSection asserts the merge rule is in CLAUDE.md once, between the
// interactive paragraph and the Written by line, a blank line from each.
func b51WantSection(t *testing.T, md, version string) {
	t.Helper()
	if n := strings.Count(md, b51Merge); n != 1 {
		t.Fatalf("CLAUDE.md holds the merge rule %d times:\n%s", n, md)
	}
	before, after, _ := strings.Cut(md, "\n\n"+b51Merge+"\n\n")
	last := before[strings.LastIndex(before, "\n")+1:]
	if !strings.HasPrefix(last, "In an interactive session you are the operator's hands") {
		t.Errorf("the paragraph before the merge rule is %q", last)
	}
	if !strings.HasPrefix(after, "Written by vloop "+version+". `vloop upgrade` rewrites this section, from its vloop:begin comment to its vloop:end comment, so edits here are lost; put your own rules outside it.\n") {
		t.Errorf("after the merge rule: %q", after)
	}
}

func TestB51Section(t *testing.T) {
	t.Parallel()
	r := b5New(t, false, false)
	r.write("go.mod", "module example.com/shop\n")
	b5Code(t, r.run("0.1.0", "init"), 0)
	md := r.read("CLAUDE.md")
	b51WantSection(t, md, "0.1.0")

	// An older version's section lacks the merge rule.
	above := "# Shop\n\nOur own text.\n\n"
	old := above + strings.Replace(md, b51Merge+"\n\n", "", 1)
	r.write("CLAUDE.md", old)
	b5Code(t, r.run("0.2.0", "upgrade", "--yes"), 0)
	got := r.read("CLAUDE.md")
	b51WantSection(t, got, "0.2.0")
	if !strings.HasPrefix(got, above+"<!-- vloop:begin -->") {
		t.Errorf("text outside the markers changed: %q", got)
	}
}
