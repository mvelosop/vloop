package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The gate review's ruling on a gate dispute under run.gate-dispute = auto
// (E4), and the checks a replacement must meet before the driver keeps it (E5).
// The stub claude plays the work session that disputes T1's gate and, for the
// session started as /vloop:gate-review T1, the ruling.

const (
	rulingWhy      = "the ruling reason"
	rulingDispute  = `{"reason":"the gate reads T1.out","evidence":"the work writes T1.alt"}`
	rulingScriptIn = `if [ "$PHASE" = work ] && [ "$TASK" = T1 ]; then
  touch T1.alt; rm -f T1.out; mkdir -p .vloop/tmp
  printf '{"schema":"proposal/v1","task":"T1","outcome":"blocked","summary":"s","files":["T1.alt"],"verified":"v","notes":"n","gate_dispute":%s}\n' '` + rulingDispute + `' > .vloop/tmp/proposal.json
fi
`
)

// rulingScript is the stub for a run whose T1 work disputes its gate and whose
// ruling session (/vloop:gate-review T1) runs body.
func rulingScript(body string) string {
	return defaultScript + rulingScriptIn + `if [ "$PHASE" = gate-review ] && [ "$prompt" = "/vloop:gate-review T1" ]; then
mkdir -p .vloop/tmp
cp .vloop/tmp/gate-dispute.json "$dir/dispute.json"; cp .vloop/tmp/gate-dispute.log "$dir/dispute.log"
` + body + `fi
`
}

func rulingJSON(ruling, verify string) string {
	v := ""
	if verify != "" {
		v = fmt.Sprintf(`,"verify":%q`, verify)
	}
	return fmt.Sprintf(`printf '{"schema":"gate-ruling/v1","task":"T1","ruling":"%s","reason":"%s"%s}\n' > .vloop/tmp/gate-ruling.json
`, ruling, rulingWhy, v)
}

func (r *runRepo) rulingSessions() int {
	n := 0
	for _, l := range r.argv() {
		if strings.Contains(l, "/vloop:gate-review T1") {
			n++
		}
	}
	return n
}

func (r *runRepo) gateDisputeRuling(iter int) any {
	r.t.Helper()
	rec := r.iterations()[iter-1]
	gd, _ := rec["gate_dispute"].(map[string]any)
	return gd["ruling"]
}

func rulingRepo(t *testing.T, body string) *runRepo {
	t.Helper()
	r := newRunRepo(t)
	r.scripted(planJSON(t, planTask("T1", nil), planTask("T2", map[string]any{"depends_on": []string{"T1"}})), rulingScript(body))
	return r
}

func TestGateRulingReplace(t *testing.T) {
	t.Parallel()
	r := rulingRepo(t, rulingJSON("replace", "test -f T1.alt"))
	res := r.vloop("run", runBrief)
	wantExit(t, res, 0)
	wantIn(t, "the run's output", r.outputs(res),
		"GATE DISPUTE T1 — the gate review replaced the gate; it fails without the task's work and passes with it",
		"gate replaced by the loop: T1 — "+rulingWhy)
	r.wantTask("T1", "done", 0)
	task := r.task("T1")
	if task["verify"] != "test -f T1.alt" {
		t.Errorf("verify = %v", task["verify"])
	}
	hist, _ := task["gate_history"].([]any)
	if len(hist) != 1 {
		t.Fatalf("gate_history = %v, want one entry", hist)
	}
	if h := hist[0].(map[string]any); h["by"] != "loop" || h["reason"] != "gate review: "+rulingWhy || h["verify"] != "test -f T1.out" {
		t.Errorf("gate_history[0] = %v", h)
	}
	if got := r.gateDisputeRuling(1); got != "replace" {
		t.Errorf("iteration 1 gate_dispute.ruling = %v", got)
	}
	if r.rulingSessions() != 1 || r.reviewed("T1") != 1 {
		t.Errorf("ruling sessions %d, reviews of T1 %d; want 1 and 1", r.rulingSessions(), r.reviewed("T1"))
	}
	input, err := os.ReadFile(filepath.Join(r.stub, "dispute.json"))
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, "gate-dispute.json", string(input), `"task":"T1"`, `"verify":"test -f T1.out"`, `"exit":1`, "the gate reads T1.out", "the work writes T1.alt")
	r.wantClean()
}

// TestGateRulingRefused: a replacement that breaks one of E5's conditions is
// refused, the old gate stays and the task awaits the operator.
func TestGateRulingRefused(t *testing.T) {
	t.Parallel()
	for _, k := range []struct{ name, verify, problem string }{
		{"passes without the work", "true && test -f T1.alt || true", "runs the check all"}, // the plan's one check runs "true"
		{"exit 0", "exit 0", "passes without the task's work"},
		{"writes a file", "touch stray.txt; exit 1", "changes the tree without the task's work"},
		{"fails on the work", "test -f T1.never", "fails on the work"},
		{"fixed ref", "git diff --quiet main -- . ; test -f T1.alt", "has a shape problem: gate shape rejected: T1  diffs against main"},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			r := rulingRepo(t, rulingJSON("replace", k.verify))
			res := r.vloop("run", runBrief)
			wantExit(t, res, 10)
			wantIn(t, "the run's output", r.outputs(res), "GATE DISPUTE T1 — the replacement gate "+k.problem)
			r.wantTask("T1", "awaiting-operator", 0)
			task := r.task("T1")
			if task["verify"] != "test -f T1.out" {
				t.Errorf("verify = %v, want the old one", task["verify"])
			}
			if hist, _ := task["gate_history"].([]any); len(hist) != 0 {
				t.Errorf("gate_history = %v, want none", hist)
			}
			if r.has("stray.txt") {
				t.Error("the replacement's file reached the working tree")
			}
			wantIn(t, "notes", task["notes"].(string), "gate disputed: the gate reads T1.out — the work writes T1.alt\nthe replacement gate "+k.problem)
			if got := r.gateDisputeRuling(1); got != "operator" {
				t.Errorf("gate_dispute.ruling = %v, want operator", got)
			}
			if r.iterations()[0]["outcome"] != "needs_operator" {
				t.Errorf("outcome = %v", r.iterations()[0]["outcome"])
			}
			r.wantClean()
		})
	}
}

// TestGateRulingReplacedAfterFailure: the base is the tree before the task's
// first iteration, not HEAD, which holds a failed attempt's committed file.
func TestGateRulingReplacedAfterFailure(t *testing.T) {
	t.Parallel()
	r := newRunRepo(t)
	r.scripted(planJSON(t, planTask("T1", nil)), defaultScript+`if [ "$PHASE" = work ] && [ "$TASK" = T1 ] && [ "$ATTEMPT" = 1 ]; then
  rm -f T1.out; touch T1.alt; mkdir -p .vloop/tmp
fi
if [ "$PHASE" = work ] && [ "$TASK" = T1 ] && [ "$ATTEMPT" = 2 ]; then
  touch T1.alt; rm -f T1.out; mkdir -p .vloop/tmp
  printf '{"schema":"proposal/v1","task":"T1","outcome":"blocked","summary":"s","files":[],"verified":"v","notes":"n","gate_dispute":%s}\n' '`+rulingDispute+`' > .vloop/tmp/proposal.json
fi
if [ "$PHASE" = gate-review ] && [ "$prompt" = "/vloop:gate-review T1" ]; then
mkdir -p .vloop/tmp
`+rulingJSON("replace", "test -f T1.alt")+`fi
`)
	res := r.vloop("run", runBrief)
	wantExit(t, res, 0)
	wantIn(t, "the run's output", r.outputs(res), "the gate review replaced the gate")
	r.wantTask("T1", "done", 1)
	if got := r.iterations()[0]["outcome"]; got != "gate_failed" {
		t.Errorf("iteration 1 outcome = %v", got)
	}
}

func TestGateRulingUpholdThenSecondDispute(t *testing.T) {
	t.Parallel()
	r := rulingRepo(t, rulingJSON("uphold", ""))
	res := r.vloop("run", "--max-iterations", "1", runBrief)
	wantExit(t, res, 4)
	wantIn(t, "the run's output", r.outputs(res), "GATE DISPUTE T1 — the gate review upheld the gate; back to work")
	r.wantTask("T1", "pending", 1)
	if n := r.task("T1")["notes"]; n != "gate dispute upheld: "+rulingWhy {
		t.Errorf("notes = %q", n)
	}
	if r.iterations()[0]["outcome"] != "rejected" || r.gateDisputeRuling(1) != "uphold" {
		t.Errorf("iteration 1 = %v", r.iterations()[0])
	}

	res = r.vloop("run")
	wantExit(t, res, 10)
	wantIn(t, "the run's output", r.outputs(res), "GATE DISPUTE T1 — a second dispute on the same task; T1 awaits the operator")
	if r.rulingSessions() != 1 {
		t.Errorf("%d ruling sessions, want 1 (none for the second dispute)", r.rulingSessions())
	}
	r.wantTask("T1", "awaiting-operator", 1)
	task := r.task("T1")
	if c := task["escalation"].(map[string]any)["context"]; c != "run "+runID+", iteration 2; a second dispute on the same task" {
		t.Errorf("escalation.context = %v", c)
	}
	wantIn(t, "notes", task["notes"].(string), "gate disputed: the gate reads T1.out — the work writes T1.alt\na second dispute on the same task")
	if r.iterations()[1]["outcome"] != "needs_operator" || r.gateDisputeRuling(2) != "operator" {
		t.Errorf("iteration 2 = %v", r.iterations()[1])
	}
}

// TestGateRulingEscalated: an escalation, no ruling at all, and a replacement
// that changes neither the command nor the folder all go to the operator.
func TestGateRulingEscalated(t *testing.T) {
	t.Parallel()
	for _, k := range []struct{ name, body, why string }{
		{"escalate", rulingJSON("escalate", ""), "the gate review escalated: " + rulingWhy},
		{"no ruling", "", "the gate review escalated: the gate review left no valid ruling"},
		{"replace changing nothing", rulingJSON("replace", "test -f T1.out"), "the gate review escalated: " + rulingWhy},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			r := rulingRepo(t, k.body)
			res := r.vloop("run", runBrief)
			wantExit(t, res, 10)
			wantIn(t, "the run's output", r.outputs(res), "GATE DISPUTE T1 — the gate review escalated it; T1 awaits the operator")
			r.wantTask("T1", "awaiting-operator", 0)
			task := r.task("T1")
			wantIn(t, "notes", task["notes"].(string), "gate disputed: the gate reads T1.out — the work writes T1.alt\n"+k.why)
			if hist, _ := task["gate_history"].([]any); len(hist) != 0 {
				t.Errorf("gate_history = %v", hist)
			}
			if got := r.gateDisputeRuling(1); got != "escalate" {
				t.Errorf("gate_dispute.ruling = %v", got)
			}
			if r.iterations()[0]["outcome"] != "needs_operator" {
				t.Errorf("outcome = %v", r.iterations()[0]["outcome"])
			}
			r.wantClean()
		})
	}
}
