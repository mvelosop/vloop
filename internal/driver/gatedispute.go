package driver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mvelosop/vloop/internal/state"
)

const (
	gateDisputeFile = tmpDir + "/gate-dispute.json"
	gateDisputeLog  = tmpDir + "/gate-dispute.log"
	gateRulingFile  = tmpDir + "/gate-ruling.json"
	gateRulingDir   = tmpDir + "/gate-ruling"
)

// disputeOutcome is where the gate review's ruling on a dispute left it: kind
// is uphold, replace (the replacement was kept), escalate, or operator (a
// second dispute, or a replacement the driver refused); why is the text after
// the dispute in the notes, and the reason of an upheld or kept ruling.
type disputeOutcome struct {
	kind string
	why  string
}

func (it *Iterator) disputeLine(id, what string) {
	it.warn("   GATE DISPUTE %s — %s", id, what)
}

// settleDispute is run.gate-dispute = auto: a second dispute goes to the
// operator; otherwise the gate review rules, and a replacement is kept only if
// the driver can check it (E5).
func (it *Iterator) settleDispute(task *state.Task, iter int, w workReport) (disputeOutcome, error) {
	id := task.ID
	if it.priorDisputes(id) > 0 {
		it.disputeLine(id, "a second dispute on the same task; "+id+" awaits the operator")
		return disputeOutcome{kind: "operator", why: "a second dispute on the same task"}, nil
	}

	// What the ruling session is given: the dispute, and the gate run on the work.
	own, err := it.runGate(iter, id, id)
	if err != nil {
		return disputeOutcome{}, err
	}
	log, _ := os.ReadFile(filepath.Join(it.RunDir, "gates", id+".log"))
	input, _ := json.Marshal(map[string]any{"task": id, "reason": w.disputeReason, "evidence": w.disputeEvidence,
		"verify": task.Verify, "exit": own.exit})
	if err := os.MkdirAll(filepath.Join(it.Root, filepath.FromSlash(tmpDir)), 0o755); err != nil {
		return disputeOutcome{}, err
	}
	if err := os.WriteFile(filepath.Join(it.Root, filepath.FromSlash(gateDisputeFile)), input, 0o644); err != nil {
		return disputeOutcome{}, err
	}
	if err := os.WriteFile(filepath.Join(it.Root, filepath.FromSlash(gateDisputeLog)), log, 0o644); err != nil {
		return disputeOutcome{}, err
	}

	ruling, reason, verify, err := it.rulingSession(task, iter)
	if err != nil {
		return disputeOutcome{}, err
	}
	switch ruling {
	case "uphold":
		it.disputeLine(id, "the gate review upheld the gate; back to work")
		return disputeOutcome{kind: "uphold", why: reason}, nil
	case "replace":
		return it.tryReplacement(task, iter, reason, verify)
	}
	it.disputeLine(id, "the gate review escalated it; "+id+" awaits the operator")
	return disputeOutcome{kind: "escalate", why: "the gate review escalated: " + reason}, nil
}

// priorDisputes counts the disputes of the task this plan's iteration records
// show the loop upheld or replaced, across every run of the plan.
func (it *Iterator) priorDisputes(id string) int {
	files, _ := filepath.Glob(filepath.Join(it.Root, filepath.FromSlash(runsDir), it.plan.RunID, "*", "iterations.jsonl"))
	n := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, line := range bytes.Split(data, []byte("\n")) {
			var r struct {
				Task    string `json:"task"`
				Dispute *struct {
					Ruling string `json:"ruling"`
				} `json:"gate_dispute"`
			}
			if json.Unmarshal(line, &r) == nil && r.Task == id && r.Dispute != nil &&
				(r.Dispute.Ruling == "uphold" || r.Dispute.Ruling == "replace") {
				n++
			}
		}
	}
	return n
}

// rulingSession runs the gate review's kind of session on the dispute and
// returns its ruling, reason and replacement command. A missing or invalid
// ruling, or a session that broke a guard, is an escalation.
func (it *Iterator) rulingSession(task *state.Task, iter int) (ruling, reason, verify string, err error) {
	root := it.Root
	id := task.ID
	model, effort := it.resolved.For(task, PhaseGateReview)
	_ = os.Remove(filepath.Join(root, filepath.FromSlash(gateRulingFile)))
	_ = os.RemoveAll(filepath.Join(root, filepath.FromSlash(gateRulingDir)))
	before := refsState(root)
	guard := snapshotState(root)
	gguard := snapshotGit(root)
	inputs := snapshotInputs(root, it.RunDir)
	tree := snapshotTree(root)
	_ = os.Remove(filepath.Join(root, filepath.FromSlash(GateRefusedFile)))
	res, err := it.r.Run(Spec{Agent: it.resolved.Agent(PhaseGateReview), Phase: PhaseGateReview, Iteration: iter, Arg: id, Model: model, Effort: effort, PlanSHA: guard.hash()})
	it.spent += res.Cost
	if err == nil {
		it.sessionDone(Spec{Phase: PhaseGateReview, Arg: id}, res)
	}
	if err != nil {
		return "", "", "", err
	}
	inputsChanged, err := it.restoreInputs(inputs, PhaseGateReview, res.Path)
	if err = it.afterSession(res, PhaseGateReview, err); err != nil {
		return "", "", "", err
	}
	if err := it.gitChanged(gguard, PhaseGateReview); err != nil {
		return "", "", "", err
	}
	if err := it.gitRefsMoved(before, id, PhaseGateReview); err != nil {
		return "", "", "", err
	}
	treeChanged, treeFailed := tree.revert()
	if len(treeFailed) > 0 {
		return "", "", "", halt(ExitPreflight, "the gate review session changed files the driver could not revert: %s", strings.Join(treeFailed, "; "))
	}
	for _, p := range treeChanged {
		it.warn("vloop: the gate review session changed %s — reverted", p)
	}
	if touched := guard.restoreTouched(); len(touched) > 0 {
		it.warn("   STATE TAMPERING %s — gate review session modified %s; restored", id, strings.Join(touched, ", "))
		return "escalate", "the gate review session changed the plan or the gates", "", nil
	}
	if res.TimedOut {
		it.warn("   the gate review session for %s timed out after %s", id, it.sessionTimeout())
		return "", "", "", errSessionError
	}
	if inputsChanged || len(treeChanged) > 0 {
		return "escalate", "the gate review session changed files other than its ruling", "", nil
	}
	data, ok := it.readReport("gate-ruling.json", "gate-ruling/v1")
	if !ok {
		return "escalate", "the gate review left no valid ruling", "", nil
	}
	var r struct {
		Task   string `json:"task"`
		Ruling string `json:"ruling"`
		Reason string `json:"reason"`
		Verify string `json:"verify"`
	}
	_ = json.Unmarshal(data, &r)
	if r.Task != id {
		return "escalate", "the ruling names " + r.Task + ", not " + id, "", nil
	}
	return r.Ruling, it.r.Mask(r.Reason), it.r.Mask(r.Verify), nil
}

// tryReplacement keeps the ruling's replacement only when the driver can check
// it: the gate-shape rules, no check, a failure on the tree from before the
// task's first iteration, a pass on the work (E5). Anything else leaves the old
// command and folder exactly as they were.
func (it *Iterator) tryReplacement(task *state.Task, iter int, reason, verify string) (disputeOutcome, error) {
	root, id := it.Root, task.ID
	folder, err := readRulingFolder(filepath.Join(root, filepath.FromSlash(gateRulingDir), id))
	if err != nil {
		return disputeOutcome{}, err
	}
	oldGates, err := state.GateFiles(root)
	if err != nil {
		return disputeOutcome{}, err
	}
	oldVerify := task.Verify
	if verify == "" {
		verify = oldVerify
	}
	folderChanged := false
	if len(folder) > 0 {
		cur := map[string][]byte{}
		for p, d := range oldGates {
			if rest, ok := strings.CutPrefix(p, id+"/"); ok {
				cur[rest] = d
			}
		}
		folderChanged = !sameFiles(cur, folder)
	}
	if verify == oldVerify && !folderChanged {
		it.disputeLine(id, "the gate review escalated it; "+id+" awaits the operator")
		return disputeOutcome{kind: "escalate", why: "the gate review escalated: " + reason + " (its replacement changed neither the command nor the folder)"}, nil
	}

	restore := func() {
		task.Verify = oldVerify
		state.RestoreGateFiles(root, oldGates)
	}
	refuse := func(problem string) (disputeOutcome, error) {
		restore()
		why := "the replacement gate " + problem
		it.disputeLine(id, why+"; "+id+" awaits the operator")
		return disputeOutcome{kind: "operator", why: why}, nil
	}

	// The replacement goes where the gate-shape rules and the work's run read it.
	if folderChanged {
		want := map[string][]byte{}
		for p, d := range oldGates {
			if !strings.HasPrefix(p, id+"/") {
				want[p] = d
			}
		}
		for p, d := range folder {
			want[id+"/"+p] = d
		}
		state.RestoreGateFiles(root, want)
	}
	task.Verify = verify

	// 1. the gate-shape rules, on this task alone
	cp := *it.plan
	cp.Tasks = []state.Task{*task}
	for _, l := range GateShapeProblems(root, &cp) {
		if strings.HasPrefix(l, "gate shape rejected: "+id+"  ") {
			return refuse("has a shape problem: " + l)
		}
	}
	// 2. no plan check's run text
	for _, c := range it.plan.Checks {
		if c.Run == "" {
			continue
		}
		held := strings.Contains(verify, c.Run)
		for _, d := range folder {
			held = held || strings.Contains(string(d), c.Run)
		}
		if held {
			return refuse("runs the check " + c.Name)
		}
	}
	// 3. it fails, and changes nothing, on the tree before the task's first iteration
	exit, changed, err := it.runOnBase(task, verify, folder)
	if err != nil {
		restore()
		return disputeOutcome{}, err
	}
	if exit == 0 {
		return refuse("passes without the task's work")
	}
	if len(changed) > 0 {
		return refuse("changes the tree without the task's work")
	}
	// 4. it passes on the work
	own, err := it.runGate(iter, id, id)
	if err != nil {
		restore()
		return disputeOutcome{}, err
	}
	if own.exit != 0 {
		return refuse("fails on the work")
	}

	task.Verify = oldVerify
	if err := state.RecordGateBy(root, it.plan, id, verify, "gate review: "+reason, "loop", it.now()); err != nil {
		restore()
		return disputeOutcome{}, err
	}
	if err := it.save(); err != nil {
		return disputeOutcome{}, err
	}
	it.gateReplaced = append(it.gateReplaced, "gate replaced by the loop: "+id+" — "+reason)
	it.disputeLine(id, "the gate review replaced the gate; it fails without the task's work and passes with it")
	return disputeOutcome{kind: "replace", why: reason}, nil
}

// runOnBase runs the replacement gate on a temporary checkout, outside the
// working tree, of the commit before the task's first iteration in this plan
// (HEAD when it has none). It returns the gate's exit code and the paths the
// gate changed there.
func (it *Iterator) runOnBase(task *state.Task, verify string, folder map[string][]byte) (int, []string, error) {
	root, id := it.Root, task.ID
	base := it.baseCommit(id)
	tmp, err := os.MkdirTemp("", "vloop-gate-base-")
	if err != nil {
		return 0, nil, err
	}
	co := filepath.Join(tmp, "checkout")
	if _, err := git(root, "worktree", "add", "--detach", "-q", co, base); err != nil {
		_ = os.RemoveAll(tmp)
		return 0, nil, fmt.Errorf("cannot check out %s for the replacement gate: %w", base, err)
	}
	defer func() {
		_, _ = git(root, "worktree", "remove", "--force", co)
		_ = os.RemoveAll(tmp)
		_, _ = git(root, "worktree", "prune")
	}()
	if len(folder) > 0 {
		dir := filepath.Join(co, filepath.FromSlash(state.GateFolder(id)))
		if err := os.RemoveAll(dir); err != nil {
			return 0, nil, err
		}
		for p, d := range folder {
			abs := filepath.Join(dir, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
				return 0, nil, err
			}
			if err := os.WriteFile(abs, d, 0o644); err != nil {
				return 0, nil, err
			}
		}
	}
	envBase := it.Env
	if envBase == nil {
		envBase = os.Environ()
	}
	env := append(dropEnv(envBase, "VLOOP_ACTIVE_TASK", "VLOOP_GATE_TASK", PlanHashEnv), "VLOOP_ACTIVE_TASK="+id, "VLOOP_GATE_TASK="+id)
	cmd, err := state.GateCommand(co, it.plan.Shell, verify, env)
	if err != nil {
		return 0, nil, halt(ExitPreflight, "%v", err)
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	tree := snapshotTreeIgnoring(co, gateMayWrite(it.plan.GateScratch))
	timedOut, runErr := state.RunGroup(cmd, it.gateTimeout())
	changed, _ := tree.revert()
	exit := 0
	if runErr != nil {
		var ee *exec.ExitError
		if !errors.As(runErr, &ee) {
			return 0, nil, fmt.Errorf("cannot run the replacement gate of %s: %w", id, runErr)
		}
		if exit = ee.ExitCode(); exit <= 0 {
			exit = 1
		}
	}
	if timedOut {
		exit = max(exit, 1)
	}
	return exit, changed, nil
}

// baseCommit is the commit before the task's first iteration in this plan: the
// parent of the first "[vloop] <id>: ..." commit after the plan's own commit;
// HEAD when the task has none.
func (it *Iterator) baseCommit(id string) string {
	out, err := git(it.Root, "log", "--reverse", "--format=%H%x09%s")
	if err != nil {
		return "HEAD"
	}
	first := ""
	for _, l := range strings.Split(out, "\n") {
		hash, subject, ok := strings.Cut(l, "\t")
		switch {
		case !ok:
		case strings.HasPrefix(subject, "[vloop] plan "):
			first = ""
		case first == "" && strings.HasPrefix(subject, "[vloop] "+id+": "):
			first = hash
		}
	}
	if first == "" {
		return "HEAD"
	}
	if p, err := git(it.Root, "rev-parse", first+"^"); err == nil && p != "" {
		return p
	}
	return "HEAD"
}

// readRulingFolder reads the regular files of the folder the gate review left
// for its replacement, keyed by their "/"-separated path; none when it left no
// folder.
func readRulingFolder(dir string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	return files, err
}

func sameFiles(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for p, d := range a {
		if o, ok := b[p]; !ok || !bytes.Equal(d, o) {
			return false
		}
	}
	return true
}

// awaitDispute leaves the task awaiting the operator after a dispute, with the
// escalation saying why.
func (it *Iterator) awaitDispute(task *state.Task, iter int, w workReport, why string) {
	task.Status, task.Notes = "awaiting-operator", w.dispute+"\n"+why
	task.Escalation = &state.Escalation{Source: "dispute", Summary: task.ID + "'s gate was disputed: " + w.disputeReason,
		Trigger: w.disputeEvidence, Context: fmt.Sprintf("run %s, iteration %d; %s", it.plan.RunID, iter, why),
		Run: it.plan.RunID, Iteration: iter}
}
