package driver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mvelosop/vloop/internal/brief"
	"github.com/mvelosop/vloop/internal/config"
	"github.com/mvelosop/vloop/internal/state"
)

// Exit codes the driver ends a run with (R-3), beyond 0.
const (
	ExitPreflight  = 1 // a refusal before anything ran, or a plan that is not fit
	ExitRefsMoved  = 9 // a session moved git refs
	journalsDir    = ".vloop/state/journals"
	runsDir        = ".vloop/state/runs"
	planMarkdown   = ".vloop/state/plan.md"
	briefsDir      = "docs/briefs"
	briefSuffix    = ".loop-brief.md"
	runFolderStamp = "20060102-150405"
)

// Halt is a run that stops with an exit code. Its message is the one line the
// command prints after "vloop: ".
type Halt struct {
	Code int
	Err  error
}

func (h *Halt) Error() string { return h.Err.Error() }
func (h *Halt) Unwrap() error { return h.Err }

func halt(code int, format string, a ...any) *Halt {
	return &Halt{Code: code, Err: fmt.Errorf(format, a...)}
}

// Planner is the plan phase of one `vloop run`: it puts the run on its work
// branch, runs the plan session, checks what it wrote, and commits the plan.
type Planner struct {
	Root     string
	Version  string
	Brief    string // repo-relative with "/", and it exists; "" means the plan's own, else the newest
	PlanOnly bool
	Replan   bool
	Out, Err io.Writer // progress and warnings; may be nil
	Quiet    bool

	AwakeWarn string // why the keep-awake hold could not be taken; logged once to run.log

	SessionTimeout time.Duration // the plan session is killed after this; none when zero
	CostCeiling    float64       // the run's cost ceiling, for the cost line and warnings

	Claude string           // test seams, as Runner's
	Now    func() time.Time // the driver's clock
	Home   string
	User   string

	Judge CallJudge // the fence judge the CLI hands in, as Iterator's

	// held is the plan loaded and stamped in acceptance, which a halt keeps; nil
	// while there is none, or once it was discarded: a halt then keeps the empty
	// plan.
	held *state.Plan
}

// PlanResult says what the plan phase did.
type PlanResult struct {
	Plan    *state.Plan
	Planned bool   // this call ran the plan session and committed its plan
	RunDir  string // the run folder the plan session used; "" when this call did not plan
}

func (p *Planner) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// git runs git in the repository and returns its trimmed stdout.
func git(root string, args ...string) (string, error) {
	cmd := gitCmd(root, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return strings.TrimSpace(string(out)), fmt.Errorf("git %s: %s", args[0], oneLine(msg))
		}
	}
	return strings.TrimSpace(string(out)), err
}

func oneLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// CurrentBranch is the branch HEAD is on; "HEAD" when detached.
func CurrentBranch(root string) string {
	b, err := git(root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}
	return b
}

// OnDefaultBranch reports whether HEAD is on the default branch: the one
// origin/HEAD names, else main or master.
func OnDefaultBranch(root string) bool {
	cur, err := git(root, "symbolic-ref", "--short", "-q", "HEAD")
	if err != nil || cur == "" {
		return false
	}
	if def, err := git(root, "symbolic-ref", "--short", "-q", "refs/remotes/origin/HEAD"); err == nil && def != "" {
		return cur == strings.TrimPrefix(def, "origin/")
	}
	return cur == "main" || cur == "master"
}

// remoteRefs is where the remote-tracking refs live. A push or a fetch moves
// them, so the guard of S-2 does not watch them.
const remoteRefs = "refs/remotes/"

// refsState is where HEAD points and every ref outside refs/remotes/, one per
// line.
func refsState(root string) []string {
	head, err := git(root, "symbolic-ref", "-q", "HEAD")
	if err != nil || head == "" {
		head, _ = git(root, "rev-parse", "-q", "--verify", "HEAD")
	}
	lines := []string{"HEAD -> " + head}
	refs, _ := git(root, "for-each-ref", "--format=%(refname) %(objectname) %(symref)")
	for _, l := range strings.Split(refs, "\n") {
		// A ref that is no symref ends in a space, which git() trims from the
		// last line only: trim them all, so a ref does not look moved when one
		// after it comes or goes.
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, remoteRefs) {
			lines = append(lines, l)
		}
	}
	return lines
}

// refsDiff lists what differs between two refsState snapshots, "before:" and
// "after:" lines; empty when nothing moved.
func refsDiff(before, after []string) []string {
	count := func(ls []string) map[string]int {
		m := map[string]int{}
		for _, l := range ls {
			m[l]++
		}
		return m
	}
	b, a := count(before), count(after)
	var out []string
	for _, l := range before {
		if a[l] < b[l] {
			out = append(out, "     before: "+l)
		}
	}
	for _, l := range after {
		if b[l] < a[l] {
			out = append(out, "     after:  "+l)
		}
	}
	return out
}

// requireCleanTree refuses when git status lists a modified, staged or
// untracked-not-ignored path, so `git add -A` cannot sweep stray files into the
// driver's commits. .vloop/tmp/ never counts; a resume also tolerates
// .vloop/state/, where the operator's task edits wait for the next iteration,
// and a fresh run its own run id's folders under .vloop/state/runs/, which a
// refusal before planning (a check failing on the base) leaves behind.
func requireCleanTree(root string, resuming bool, runID string) error {
	raw, err := gitCmd(root, "status", "--porcelain", "-z", "--untracked-files=all").Output() // untrimmed: entries start with a space
	if err != nil {
		return halt(ExitPreflight, "git status: %v", err)
	}
	out := string(raw)
	var dirty []string
	parts := strings.Split(out, "\x00")
	for i := 0; i < len(parts); i++ {
		e := parts[i]
		if len(e) < 4 {
			continue
		}
		if e[0] == 'R' || e[0] == 'C' { // the next entry is the rename's source
			i++
		}
		f := e[3:]
		if strings.HasPrefix(f, ".vloop/tmp/") || (resuming && strings.HasPrefix(f, ".vloop/state/")) ||
			(runID != "" && strings.HasPrefix(f, ".vloop/state/runs/"+runID+"/")) {
			continue
		}
		dirty = append(dirty, f)
	}
	if len(dirty) == 0 {
		return nil
	}
	sort.Strings(dirty)
	list := strings.Join(dirty, ", ")
	if len(dirty) > 10 {
		list = fmt.Sprintf("%s and %d more", strings.Join(dirty[:10], ", "), len(dirty)-10)
	}
	return halt(ExitPreflight, "the tree is not clean — commit, ignore or remove these first: %s", list)
}

type term struct {
	p *Planner
	r *Runner
}

// say prints a progress line and logs it.
func (t term) say(format string, a ...any) {
	line := t.r.Mask(fmt.Sprintf(format, a...))
	t.r.Logf("%s", line)
	if t.p.Out != nil && !t.p.Quiet {
		fmt.Fprintln(t.p.Out, line)
	}
}

// sessionDone prints the line of a plan or gate review session that just
// finished, and the warnings for the thresholds the run's spend crossed.
func (t term) sessionDone(s Spec, res Result) {
	spent := spendIn(t.r.RunDir)
	t.say("%s", sessionLine(s, res.Wall, res.Cost, spent, t.p.CostCeiling))
	for _, w := range costWarnings(spent-res.Cost, spent, t.p.CostCeiling) {
		t.warn("%s", w)
	}
}

// show prints a line on stdout without logging it.
func (t term) show(format string, a ...any) {
	if t.p.Out != nil && !t.p.Quiet {
		fmt.Fprintln(t.p.Out, t.r.Mask(fmt.Sprintf(format, a...)))
	}
}

// warn prints a warning on stderr and logs it.
func (t term) warn(format string, a ...any) {
	line := t.r.Mask(fmt.Sprintf(format, a...))
	t.r.Logf("%s", line)
	if t.p.Err != nil {
		fmt.Fprintln(t.p.Err, line)
	}
}

// Plan runs the plan phase. A refusal or a plan that is not fit is a *Halt; the
// working tree is changed only after every refusal that can be made without a
// session has been made. A fresh plan starts with the work branch and a
// committed empty plan; a halt from then to acceptance, other than a moved ref,
// is recorded in the plan and committed.
func (p *Planner) Plan() (*PlanResult, error) {
	root := p.Root
	pre, err := p.preflight()
	if err != nil {
		return nil, err
	}
	existing, hasPlan, briefPath, resuming, cur, checkDefs := pre.existing, pre.hasPlan, pre.briefPath, pre.resuming, pre.cur, pre.checkDefs

	started := resuming && existing.Started() // planned again from round 1
	accepting := resuming && !started && needsAcceptance(existing)
	if resuming && !started && !accepting {
		return p.alreadyPlanned(existing)
	}

	var (
		runID, runDir string
		r             *Runner
		logFile       *os.File
		startRound    int
	)
	runID, runDir, briefPath, cur, startRound, err = p.openRun(existing, accepting, briefPath, cur)
	if err != nil {
		return nil, err
	}
	if logFile, err = os.OpenFile(filepath.Join(runDir, "run.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err != nil {
		return nil, err
	}
	defer logFile.Close()
	r = &Runner{Root: root, Version: p.Version, RunID: runID, RunDir: runDir, Log: logFile,
		Claude: p.Claude, Now: p.Now, Home: p.Home, User: p.User, Timeout: p.SessionTimeout, Judge: p.Judge}
	t := term{p, r}

	shell, err := config.Get(root, "shell")
	if err != nil {
		return nil, halt(ExitPreflight, "%v", err)
	}
	gt, err := config.Get(root, config.BudgetKeys.GateTimeout)
	if err != nil {
		return nil, halt(ExitPreflight, "%v", err)
	}
	gateMin, _ := strconv.Atoi(gt.Value)
	model, effort, err := ModelEffort(root, nil, PhasePlan)
	if err != nil {
		return nil, halt(ExitPreflight, "%v", err)
	}
	if p.PlanOnly && p.AwakeWarn != "" {
		r.Logf("%s", AwakeWarning(p.AwakeWarn))
	}

	// empty is the plan of this run while it has no tasks.
	var empty *state.Plan
	p.held = nil
	if accepting {
		empty = emptyPlan(root, runID, briefPath, cur, existing.Base, existing.Created, shell.Value, checkDefs)
		p.held = existing
	} else {
		if c, err := p.workBranch(runID); err != nil {
			return nil, err
		} else if c != "" {
			cur = c
		}
		var base, created string
		if started {
			base, created = existing.Base, existing.Created
		} else {
			if base, err = git(root, "rev-parse", "HEAD"); err != nil {
				return nil, halt(ExitPreflight, "%v", err)
			}
			created = p.now().UTC().Format(time.RFC3339)
		}
		empty = emptyPlan(root, runID, briefPath, cur, base, created, shell.Value, checkDefs)
		if err := resetPlan(root); err != nil { // the previous plan, or what a killed run left
			return nil, err
		}
		if hasPlan && !started {
			t.say("the plan %s was for %s — you asked for %s: resetting and planning fresh", existing.RunID, existing.Brief, briefPath)
		}
		if err := savePlanAs(root, empty, "planning"); err != nil {
			return nil, err
		}
		if !started { // a started plan has its start commit
			if err := commitState(root, "[vloop] start "+runID, state.FilePath, planMarkdown, state.GatesDir); err != nil {
				return nil, halt(ExitPreflight, "cannot commit the start of the run: %v", err)
			}
		}
	}
	head, err := git(root, "rev-parse", "HEAD")
	if err != nil {
		return nil, halt(ExitPreflight, "%v", err)
	}
	halted := func(err error) error {
		p.recordHalt(t, logFile, err, empty, cur, head)
		return err
	}

	session := func() error { return p.planSession(t, r, runDir, briefPath, model, effort) }
	if accepting {
		t.say("resuming acceptance of %s: round %d", runID, startRound)
	} else {
		// Every check passes on the base before anything is planned: one that
		// fails would be blamed on the first task.
		if err := t.baseChecks(planChecks(checkDefs), shell.Value, time.Duration(gateMin)*time.Minute); err != nil {
			return nil, halted(err)
		}
		t.say("planning from %s using %s", briefPath, model)
		if err := session(); err != nil {
			return nil, halted(err)
		}
	}

	plan, blocked, err := p.acceptPlan(t, runID, briefPath, cur, time.Duration(gateMin)*time.Minute, startRound, session)
	if err != nil {
		return nil, halted(err)
	}

	rendered, err := p.commitPlan(t, logFile, plan, runID)
	if err != nil {
		return nil, err
	}
	if blocked != nil { // the plan is kept, blocked, for the operator's amendment
		return nil, blocked
	}
	if p.PlanOnly { // after the commit, so on the terminal only: the log is committed
		t.planOnlyReport(runID, plan)
	}
	return &PlanResult{Plan: rendered, Planned: true, RunDir: runDir}, nil
}

// emptyPlan is a run's plan before it has tasks, with the shell, checks and gate
// scratch an accepted plan would have.
func emptyPlan(root, runID, briefPath, branch, base, created, shell string, defs []config.CheckDef) *state.Plan {
	plan := &state.Plan{Schema: state.SchemaName, RunID: runID, Brief: briefPath, Base: base, Branch: branch,
		Created: created, Shell: shell, Checks: planChecks(defs), GateScratch: []string{}, Tasks: []state.Task{}}
	if v, err := config.Get(root, "run.gate-scratch"); err == nil {
		plan.GateScratch = append([]string{}, v.List...)
	}
	return plan
}

// savePlanAs writes a plan, the empty one or the one a halt keeps, with the
// status given.
func savePlanAs(root string, plan *state.Plan, status string) error {
	plan.Status = status
	if err := os.MkdirAll(filepath.Dir(state.Path(root)), 0o755); err != nil {
		return err
	}
	return state.Save(root, plan)
}

// commitState commits what the paths given hold or lost, and nothing else,
// whatever a session or a check left in the index.
func commitState(root, subject string, paths ...string) error {
	if _, err := git(root, "reset", "-q", "--", "."); err != nil {
		return err
	}
	var have []string
	for _, path := range paths {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err == nil {
			have = append(have, path)
		} else if tracked, err := git(root, "ls-files", "--", path); err == nil && tracked != "" {
			have = append(have, path)
		}
	}
	if _, err := git(root, append([]string{"add", "-A", "--"}, have...)...); err != nil {
		return err
	}
	_, err := git(root, "commit", "-q", "-m", subject)
	return err
}

// recordHalt marks the run's plan halted and commits it with the run folder. A
// moved ref commits nothing: the operator restores it first. The halt's own
// code and message stand, so a failure to record it is only a warning.
func (p *Planner) recordHalt(t term, logFile *os.File, cause error, empty *state.Plan, branch, head string) {
	var h *Halt
	if errors.As(cause, &h) && h.Code == ExitRefsMoved {
		return
	}
	root := p.Root
	record := func() error {
		if now, _ := git(root, "rev-parse", "HEAD"); now != head || CurrentBranch(root) != branch {
			return errors.New("HEAD moved while planning")
		}
		plan := p.held
		if plan == nil { // none loaded, or discarded
			plan = empty
			if err := resetPlan(root); err != nil {
				return err
			}
		}
		if err := savePlanAs(root, plan, "halted"); err != nil {
			return err
		}
		t.r.Logf("committing the halted plan")
		logFile.Sync()
		paths := []string{state.FilePath, planMarkdown, state.GatesDir, strings.TrimSuffix(relRunDir(root, t.r.RunDir), "/")}
		return commitState(root, "[vloop] halted "+empty.RunID, paths...)
	}
	if err := record(); err != nil {
		t.warn("warning: the halt was not committed: %v", err)
	}
}

// alreadyPlanned is the result of a resume whose plan is accepted: its
// fixtures are checked and its work branch entered, and nothing is planned.
func (p *Planner) alreadyPlanned(existing *state.Plan) (*PlanResult, error) {
	if p.PlanOnly {
		t := p.bareTerm()
		t.show("--plan-only, but %s is already planned — nothing to do", existing.RunID)
		t.show("read:   %s", planMarkdown)
		return &PlanResult{Plan: existing}, nil
	}
	if err := CheckFixtures(p.Root, existing); err != nil {
		return nil, err
	}
	if _, err := p.workBranch(existing.RunID); err != nil {
		return nil, err
	}
	return &PlanResult{Plan: existing}, nil
}

// openRun settles the run id, makes its run folder and returns the brief, the
// branch and the acceptance round to start from. A halt during acceptance left
// the plan stamped and planning: acceptance goes on from the round it was in,
// in a run folder of its own, and the plan session does not run again.
func (p *Planner) openRun(existing *state.Plan, accepting bool, briefPath, cur string) (runID, runDir, briefOut, branch string, startRound int, err error) {
	root := p.Root
	startRound = 1
	if !accepting {
		runID = brief.RunID(briefPath)
		if err = p.workBranchFree(runID); err != nil {
			return
		}
		runDir, err = newRunDir(root, runID, p.now())
		return runID, runDir, briefPath, cur, startRound, err
	}
	runID, briefPath = existing.RunID, existing.Brief
	if err = CheckFixtures(root, existing); err != nil {
		return
	}
	c, err := p.workBranch(runID)
	if err != nil {
		return
	}
	if c != "" {
		cur = c
	}
	if runDir, err = newRunDir(root, runID, p.now()); err != nil {
		return
	}
	startRound = min(max(plannedSessions(root, runID), 1), planRounds)
	return runID, runDir, briefPath, cur, startRound, nil
}

// planPreflight is what the plan phase settles before it changes anything: the
// plan on disk, the brief to plan or resume, and the checks configured.
type planPreflight struct {
	existing  *state.Plan
	hasPlan   bool
	briefPath string
	resuming  bool
	cur       string
	checkDefs []config.CheckDef
}

// preflight makes every refusal that needs no session: which brief, whether it
// may be planned, that the gate scratch is ignored, checks exist and the tree
// is clean.
func (p *Planner) preflight() (planPreflight, error) {
	root := p.Root
	existing, err := state.Load(root)
	if err != nil && !errors.Is(err, state.ErrNoPlan) {
		return planPreflight{}, halt(ExitPreflight, "%v", err)
	}
	hasPlan := err == nil
	cur := CurrentBranch(root)

	briefPath := p.Brief
	if briefPath == "" && !hasPlan {
		entries, err := brief.Load(root)
		if err != nil {
			return planPreflight{}, halt(ExitPreflight, "%v", err)
		}
		if briefPath = brief.Newest(entries); briefPath == "" {
			return planPreflight{}, halt(ExitPreflight, "no ready brief in %s/ — name one, or set status: ready on a checked brief", briefsDir)
		}
	}

	// Naming a brief the plan does not hold means a fresh plan; naming the one
	// it holds is resuming it, whatever branch it was stamped on. A started plan
	// resumes by being planned again, so its brief is checked as a fresh one's.
	resuming := hasPlan && (briefPath == "" || existing.Brief == briefPath)
	if briefPath != "" && !p.Replan && !resuming {
		journal := journalsDir + "/" + brief.RunID(briefPath) + ".md"
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(journal))); err == nil {
			return planPreflight{}, halt(ExitPreflight, "refusing to plan: %s already exists — planning would re-derive work this brief already produced; re-plan deliberately with --replan", journal)
		}
	}
	if hasPlan && briefPath == "" && existing.Branch != "" && existing.Branch != cur {
		return planPreflight{}, halt(ExitPreflight, "the plan %s was made on branch %s and you are on %s — name its brief to resume it, or another brief to plan afresh", existing.RunID, existing.Branch, cur)
	}

	started := resuming && existing.Started()
	if started {
		briefPath = existing.Brief
	}
	if !resuming || started {
		lang, err := config.Get(root, "language")
		if err != nil {
			return planPreflight{}, halt(ExitPreflight, "%v", err)
		}
		// A started plan is planned again with no --replan: a journal it has is
		// that of the run --replan already let through.
		if err := brief.Plannable(root, briefPath, brief.SetFor(lang.Value), p.Replan || started); err != nil {
			return planPreflight{}, halt(ExitPreflight, "%v", err)
		}
	}
	scratch, err := config.Get(root, "run.gate-scratch")
	if err != nil {
		return planPreflight{}, halt(ExitPreflight, "%v", err)
	}
	for _, d := range scratch.List {
		if !GitIgnored(root, d) {
			return planPreflight{}, halt(ExitPreflight, "gate scratch %s is not ignored by git — add it to .gitignore", d)
		}
	}
	checkDefs, err := config.Checks(root)
	if err != nil {
		return planPreflight{}, halt(ExitPreflight, "%v", err)
	}
	if len(checkDefs) == 0 {
		return planPreflight{}, halt(ExitPreflight, "no check configured — add a [[check]] to .vloop/config.toml")
	}
	if err := requireCleanTree(root, resuming, brief.RunID(briefPath)); err != nil {
		return planPreflight{}, err
	}

	return planPreflight{existing: existing, hasPlan: hasPlan, briefPath: briefPath, resuming: resuming, cur: cur, checkDefs: checkDefs}, nil
}

// resetPlan removes another brief's plan, its rendering and its gate fixtures.
func resetPlan(root string) error {
	for _, f := range []string{state.FilePath, planMarkdown} {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(f))); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return os.RemoveAll(filepath.Join(root, filepath.FromSlash(state.GatesDir)))
}

// commitPlan writes the plan's journal and rendering and commits the plan,
// returning the plan as loaded back.
func (p *Planner) commitPlan(t term, logFile *os.File, plan *state.Plan, runID string) (*state.Plan, error) {
	root := p.Root
	if err := writeJournal(root, plan); err != nil {
		return nil, err
	}
	rendered, err := state.Load(root)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(planMarkdown)), []byte(rendered.Markdown()), 0o644); err != nil {
		return nil, err
	}
	t.say("committing the plan")
	logFile.Sync()
	// .vloop/tmp/ is scratch: never committed, whether or not .gitignore lists it.
	if _, err := git(root, "add", "-A"); err != nil {
		return nil, halt(ExitPreflight, "%v", err)
	}
	if _, err := git(root, "reset", "-q", "--", ".vloop/tmp"); err != nil {
		return nil, halt(ExitPreflight, "%v", err)
	}
	if _, err := git(root, "commit", "-q", "-m", "[vloop] plan "+runID); err != nil {
		return nil, halt(ExitPreflight, "cannot commit the plan: %v", err)
	}
	return rendered, nil
}

// planOnlyReport prints what --plan-only leaves for the operator.
func (t term) planOnlyReport(runID string, plan *state.Plan) {
	t.show("")
	t.show("═══ plan only ═══")
	t.show("plan:   %s — %d task(s)", runID, len(plan.Tasks))
	t.show("first:  %s", firstReady(plan))
	t.show("read:   %s   (verify commands are in %s)", planMarkdown, state.FilePath)
	t.show("adjust: vloop task set | note | drop")
	t.show("run it: vloop run")
}

// planFailure is the halt line of a plan session that exited non-zero; it
// names the agent that ran the session.
func planFailure(agent string, code int, runDir string) string {
	return fmt.Sprintf("planning session failed (%s exited %d) — see %s", agent, code, runDir)
}

// planSession runs one plan session and refuses what it moved or how it ended.
func (p *Planner) planSession(t term, r *Runner, runDir, briefPath, model, effort string) error {
	root := p.Root
	before := refsState(root)
	gguard := snapshotGit(root)
	tree := snapshotTree(root)
	agent, err := ResolveAgent(root, PhasePlan)
	if err != nil {
		return halt(ExitPreflight, "%v", err)
	}
	res, err := r.Run(Spec{Agent: agent, Phase: PhasePlan, Arg: briefPath, Model: model, Effort: effort})
	if err != nil {
		return halt(ExitPreflight, "planning session failed: %v", err)
	}
	t.sessionDone(Spec{Phase: PhasePlan}, res)
	if h := res.backstop(PhasePlan, t.warn); h != nil {
		return h
	}
	if what := gguard.changed(); what != "" {
		return halt(ExitRefsMoved, "plan changed %s — nothing was committed; restore it, then re-run", what)
	}
	if moved := refsDiff(before, refsState(root)); len(moved) > 0 {
		t.warn("REFS MOVED plan — the planning session changed git refs; nothing was committed:")
		for _, l := range moved {
			t.warn("%s", l)
		}
		t.warn("restore them (git branch -m, git switch, git update-ref -d, git remote set-head), then re-run")
		return halt(ExitRefsMoved, "REFS MOVED plan — the planning session changed git refs; nothing was committed")
	}
	if err := t.revertTree(tree, "plan"); err != nil {
		return err
	}
	if res.TimedOut {
		return halt(ExitSessionError, "planning session timed out after %s — see %s", p.SessionTimeout, relRunDir(root, runDir))
	}
	if res.ExitCode != 0 {
		return halt(ExitPreflight, "%s", planFailure(agent, res.ExitCode, relRunDir(root, runDir)))
	}
	return nil
}

// revertTree undoes what a plan or gate-review session changed outside
// .vloop/state/ and .vloop/tmp/, one warning per path in path order.
func (t term) revertTree(tree treeGuard, phase string) error {
	changed, failed := tree.revert()
	if len(failed) > 0 {
		return halt(ExitPreflight, "the %s session changed files the driver could not revert: %s", phase, strings.Join(failed, "; "))
	}
	for _, p := range changed {
		t.warn("vloop: the %s session changed %s — reverted", phase, p)
	}
	return nil
}

// CheckFixtures refuses a plan whose gate folder no longer matches the fixtures
// stamped on a task: the change was not recorded by vloop task verify.
func CheckFixtures(root string, plan *state.Plan) error {
	id, err := state.FixturesMismatch(root, plan)
	if err != nil {
		return halt(ExitPreflight, "%v", err)
	}
	if id != "" {
		return halt(ExitPreflight, "the gate fixtures of %s changed outside vloop task verify — record the change with vloop task verify %s --reason '<why>'", id, id)
	}
	return nil
}

// workBranch is R-2: on the default branch the run gets a branch named for its
// run id, and the name is returned; anywhere else it runs where it is and the
// result is "".
func (p *Planner) workBranch(runID string) (string, error) {
	if !OnDefaultBranch(p.Root) {
		return "", nil
	}
	if err := p.workBranchFree(runID); err != nil {
		return "", err
	}
	if _, err := git(p.Root, "switch", "-q", "-c", runID); err != nil {
		return "", halt(ExitPreflight, "cannot create branch %s: %v", runID, err)
	}
	if p.Out != nil && !p.Quiet {
		fmt.Fprintf(p.Out, "created and switched to branch %s\n", runID)
	}
	return runID, nil
}

// workBranchFree refuses when the run would branch off the default branch and
// the branch for its run id already exists.
func (p *Planner) workBranchFree(runID string) error {
	if !OnDefaultBranch(p.Root) {
		return nil
	}
	if gitCmd(p.Root, "show-ref", "--verify", "--quiet", "refs/heads/"+runID).Run() == nil {
		return halt(ExitPreflight, "branch %s exists — switch to it and re-run", runID)
	}
	return nil
}

// bareTerm is a terminal without a run: progress goes to stdout only.
func (p *Planner) bareTerm() term {
	return term{p, &Runner{Home: p.Home, User: p.User}}
}

func firstReady(p *state.Plan) string {
	for _, t := range p.Tasks {
		if t.Status == "pending" && len(t.DependsOn) == 0 {
			return t.ID
		}
	}
	return "none"
}

func relRunDir(root, dir string) string {
	if rel, err := filepath.Rel(root, dir); err == nil {
		return filepath.ToSlash(rel) + "/"
	}
	return dir
}

// newRunDir creates .vloop/state/runs/<run id>/<YYYYMMDD-HHMMSS>/ (UTC) with its
// sessions/ folder, suffixing -2, -3… when a run already took that second.
func newRunDir(root, runID string, now time.Time) (string, error) {
	base := filepath.Join(root, filepath.FromSlash(runsDir), runID)
	stamp := now.UTC().Format(runFolderStamp)
	dir := filepath.Join(base, stamp)
	for n := 2; ; n++ {
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			break
		}
		dir = filepath.Join(base, stamp+"-"+strconv.Itoa(n))
	}
	return dir, os.MkdirAll(filepath.Join(dir, "sessions"), 0o755)
}

var taskPointer = regexp.MustCompile(`^schema: /tasks/(\d+)`)

// needsAcceptance reports whether a plan's acceptance has not finished: it is
// still planning, or no gate review has passed it and no work has begun on it.
// A plan the gate review failed twice is blocked and resumes as the iterator
// resumes it.
func needsAcceptance(p *state.Plan) bool {
	return p.Status == "planning" || (p.Status != "blocked" && p.GateReview.Verdict != "PASS" && p.Iteration == 0)
}

// plannedSessions counts the plan sessions the run id's folders recorded since
// planning last began at round 1: the acceptance rounds already spent.
func plannedSessions(root, runID string) int {
	dirs, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(runsDir), runID, "*"))
	sort.Slice(dirs, func(i, j int) bool { return runFolderLess(filepath.Base(dirs[i]), filepath.Base(dirs[j])) })
	n := 0
	for i := len(dirs) - 1; i >= 0; i-- {
		m, _ := filepath.Glob(filepath.Join(dirs[i], "sessions", "*-plan.json"))
		n += len(m)
		log, _ := os.ReadFile(filepath.Join(dirs[i], "run.log"))
		if strings.HasPrefix(string(log), "planning from ") || strings.Contains(string(log), "\nplanning from ") {
			break
		}
	}
	return n
}

// runFolderLess orders run folder names by their stamp, then by the -2, -3…
// suffix of a second taken more than once.
func runFolderLess(a, b string) bool {
	split := func(s string) (string, int) {
		if len(s) <= len(runFolderStamp) {
			return s, 1
		}
		n, _ := strconv.Atoi(s[len(runFolderStamp)+1:])
		return s[:len(runFolderStamp)], n
	}
	sa, na := split(a)
	sb, nb := split(b)
	if sa != sb {
		return sa < sb
	}
	return na < nb
}

// acceptPlan checks the plan the session wrote and, when it is fit, stamps it
// — planning while acceptance goes on, running once the gate review has passed
// it — and saves it. A halt in between leaves it stamped and planning, for
// the re-run to resume from round startRound. A plan that is not fit is
// removed — the session's output is not a plan — and the problems are listed. A round is the base run
// of the gates and then the gate review; a plan that fails either goes back to
// the plan session once. The plan the gate review failed twice is saved
// blocked and returned with the halt that ends the run, for the caller to
// commit first.
func (p *Planner) acceptPlan(t term, runID, briefPath, branch string, gateTimeout time.Duration, startRound int, revise func() error) (*state.Plan, *Halt, error) {
	root := p.Root
	for round := startRound; ; round++ {
		plan, err := p.loadPlan(t)
		if err != nil {
			return nil, nil, err
		}
		// Stamped before any gate runs, so a halt in acceptance keeps a plan the
		// re-run can resume.
		if plan, err = p.stampPlan(plan, runID, briefPath, branch, "planning"); err != nil {
			return nil, nil, err
		}
		p.held = plan
		problems, err := p.baseGates(t, plan, gateTimeout)
		if err != nil {
			return nil, nil, err
		}
		reviewed := false
		gaps := 0
		if len(problems) == 0 {
			// The review runs vloop task gate, on the plan stamped and saved above.
			t.say("planned: %s — %d tasks", runID, len(plan.Tasks))
			if problems, gaps, err = p.gateReviewRound(t, round); err != nil {
				return nil, nil, err
			}
			reviewed = true
			plan.GateReview = state.GateReview{Rounds: round, Verdict: "PASS"}
			if len(problems) > 0 {
				plan.GateReview.Verdict = "FAIL"
			} else {
				plan.Status = "running"
			}
			if err := state.Save(root, plan); err != nil {
				return nil, nil, err
			}
			if len(problems) == 0 {
				return plan, nil, nil
			}
		}
		for _, l := range problems {
			t.warn("  %s", l)
		}
		if gaps > 0 {
			// Only the operator can add a check: nothing goes back to the planner
			// and no task is kept, so the re-run plans afresh.
			p.held = nil
			_ = os.Remove(state.Path(root))
			_ = os.RemoveAll(filepath.Join(root, filepath.FromSlash(state.GatesDir)))
			_ = os.Remove(filepath.Join(root, filepath.FromSlash(planMarkdown)))
			line := checkGapLine(root, t.r.RunDir, round, gaps)
			t.r.Logf("%s", t.r.Mask(line))
			return nil, nil, halt(ExitBlocked, "%s", line)
		}
		if round >= planRounds {
			if reviewed {
				plan.Status = "blocked"
				if err := state.Save(root, plan); err != nil {
					return nil, nil, err
				}
				line := gateReviewFailedLine(root, t.r.RunDir, round)
				t.r.Logf("%s", t.r.Mask(line)) // logged; the halt prints it, once
				return plan, halt(ExitBlocked, "%s", line), nil
			}
			p.held = nil
			_ = os.Remove(state.Path(root))
			_ = os.RemoveAll(filepath.Join(root, filepath.FromSlash(state.GatesDir)))
			return nil, nil, halt(ExitPreflight, "the plan is not fit (%d problem(s)) after %d rounds, the plan was discarded and the halt committed — see above and %s", len(problems), planRounds, relRunDir(root, t.r.RunDir)+"run.log")
		}
		t.say("sending %d problem(s) back to the plan session", len(problems))
		if err := writeProblems(root, problems); err != nil {
			return nil, nil, err
		}
		p.held = nil // a revision session that fails leaves no plan to keep
		err = revise()
		_ = os.Remove(filepath.Join(root, filepath.FromSlash(planProblems)))
		if err != nil {
			return nil, nil, err
		}
	}
}

// loadPlan reads and checks the plan the session wrote: a plan that fails the
// schema or the gate-shape checks is removed and halts, with no second round.
func (p *Planner) loadPlan(t term) (*state.Plan, error) {
	root := p.Root
	noPlan := func() error {
		p.held = nil
		return halt(ExitPreflight, "planning produced no %s", state.FilePath)
	}
	data, err := os.ReadFile(state.Path(root))
	if errors.Is(err, os.ErrNotExist) {
		return nil, noPlan()
	}
	if err != nil {
		return nil, err
	}
	// A plan with no tasks is no plan, whatever else the session wrote.
	var probe struct {
		Tasks []json.RawMessage `json:"tasks"`
	}
	if json.Unmarshal(data, &probe) == nil && len(probe.Tasks) == 0 {
		return nil, noPlan()
	}
	reject := func(problems []string) error {
		p.held = nil
		for _, l := range problems {
			t.warn("  %s", l)
		}
		_ = os.Remove(state.Path(root))
		_ = os.RemoveAll(filepath.Join(root, filepath.FromSlash(state.GatesDir)))
		return halt(ExitPreflight, "the plan is not fit (%d problem(s)), the plan was discarded and the halt committed — see above and %s", len(problems), relRunDir(root, t.r.RunDir)+"run.log")
	}

	if !json.Valid(data) {
		return nil, reject([]string{state.FilePath + " is not valid JSON"})
	}
	var areas []string
	if v, err := config.Get(root, "areas"); err == nil {
		areas = v.List
	}
	rep, err := state.CheckBytes(root, data, areas)
	if err != nil {
		return nil, halt(ExitPreflight, "%v", err)
	}
	var plan state.Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, reject(rep.Problems)
	}
	problems := make([]string, 0, len(rep.Problems))
	for _, pr := range rep.Problems {
		if m := taskPointer.FindStringSubmatch(pr); m != nil {
			if i, _ := strconv.Atoi(m[1]); i < len(plan.Tasks) {
				pr = plan.Tasks[i].ID + ": " + pr
			}
		}
		problems = append(problems, pr)
	}
	if len(rep.Problems) == 0 {
		problems = append(problems, GateShapeProblems(root, &plan)...)
	}
	if len(rep.Problems) == 0 {
		stray, err := state.StrayGateFolders(root, &plan)
		if err != nil {
			return nil, err
		}
		for _, id := range stray {
			problems = append(problems, fmt.Sprintf("%s/%s is a gate folder for %s, which is not a task of the plan", state.GatesDir, id, id))
		}
	}
	if len(problems) > 0 {
		return nil, reject(problems)
	}
	for _, w := range rep.Warnings {
		t.warn("warning: %s", w)
	}
	for _, b := range BlindReferences(root, &plan) {
		t.warn("warning: folder reference with no index.md, README.md or README-*.md: %s", b)
	}
	if ids := HeadDiffAdvisory(&plan); len(ids) > 0 {
		t.warn("warning: %s diff against HEAD without reading VLOOP_ACTIVE_TASK or VLOOP_GATE_TASK — during another task's iteration the only uncommitted work in the tree is that task's, not this gate's", strings.Join(ids, " "))
	}
	return &plan, nil
}

// stampPlan stamps a plan with what the driver holds and saves it with the
// status given.
func (p *Planner) stampPlan(plan *state.Plan, runID, briefPath, branch, status string) (*state.Plan, error) {
	root := p.Root

	// The driver stamps what it already holds, rather than trusting the session
	// to record it: which run, brief and branch the plan belongs to.
	plan.RunID, plan.Brief, plan.Branch = runID, briefPath, branch
	plan.Status = status
	// The plan's checks are the config's, whatever the session wrote.
	if defs, err := config.Checks(root); err == nil {
		plan.Checks = planChecks(defs)
	}
	if v, err := config.Get(root, "run.gate-scratch"); err == nil {
		plan.GateScratch = append([]string{}, v.List...)
	}
	// The planner may have run a gate while drafting it; acceptance leaves the
	// scratch folders empty like every other gate run.
	if err := state.EmptyScratch(root, plan.GateScratch); err != nil {
		return nil, err
	}
	if err := state.StampFixtures(root, plan); err != nil {
		return nil, err
	}
	if err := state.Save(root, plan); err != nil {
		return nil, err
	}
	return plan, nil
}

// writeJournal opens the plan's journal, named for the run id so a resumed run
// keeps appending to it, and notes the plan in it.
func writeJournal(root string, plan *state.Plan) error {
	path := filepath.Join(root, filepath.FromSlash(journalsDir), plan.RunID+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(&b, "# Journal — %s\n\nAppend-only narrative of this plan. Rendered state lives in %s.\n", plan.RunID, planMarkdown)
	}
	fmt.Fprintf(&b, "\n## Plan — %s\n\n- **Brief:** `%s`\n- **Tasks:** %d\n", plan.RunID, plan.Brief, len(plan.Tasks))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(b.String())
	return err
}

// GitIgnored reports whether git ignores the repo-relative folder rel, as it
// would the files a gate leaves in it.
func GitIgnored(root, rel string) bool {
	probe := strings.TrimSuffix(rel, "/") + "/.vloop-probe"
	return gitCmd(root, "check-ignore", "-q", "--no-index", "--", probe).Run() == nil
}
