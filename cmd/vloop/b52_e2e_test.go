package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// B52, the worked example's blocks, one end-to-end test each, with its own
// repository and stub agents: a plan of four tasks, T4 depending on T3. Every
// line the example gives is asserted whole; <reason> is the stub ruling's.

const (
	b52Awaits = "vloop task show %[1]s; act, then vloop task resume %[1]s --note '<what you did>' or --decline '<why not>'"
	b52Why    = rulingWhy
)

func b52Plan(t *testing.T, over map[string]map[string]any) string {
	t.Helper()
	mk := func(id string, o map[string]any) map[string]any {
		m := map[string]any{}
		for k, v := range o {
			m[k] = v
		}
		for k, v := range over[id] {
			m[k] = v
		}
		return planTask(id, m)
	}
	return planJSON(t, mk("T1", nil), mk("T2", nil), mk("T3", nil), mk("T4", map[string]any{"depends_on": []string{"T3"}}))
}

// b52Lines fails unless every want is a whole line of the output.
func b52Lines(t *testing.T, out string, want ...string) {
	t.Helper()
	have := map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		have[l] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("no line %q in:\n%s", w, out)
		}
	}
}

func b52Dispute(t *testing.T, body string) *runRepo {
	t.Helper()
	r := newRunRepo(t)
	r.scripted(b52Plan(t, nil), rulingScript(body))
	return r
}

func (r *runRepo) b52Gate(id string) []any {
	r.t.Helper()
	h, _ := r.task(id)["gate_history"].([]any)
	return h
}

func TestB52DisputeReplaced(t *testing.T) {
	t.Parallel()
	r := b52Dispute(t, rulingJSON("replace", "test -f T1.alt"))
	res := r.vloop("run", runBrief)
	wantExit(t, res, 0)
	b52Lines(t, r.outputs(res),
		"   GATE DISPUTE T1 — the gate review replaced the gate; it fails without the task's work and passes with it",
		"gate replaced by the loop: T1 — "+b52Why)
	r.wantTask("T1", "done", 0)
	h := r.b52Gate("T1")
	if len(h) != 1 {
		t.Fatalf("gate_history = %v", h)
	}
	if e := h[0].(map[string]any); e["by"] != "loop" || e["reason"] != "gate review: "+b52Why {
		t.Errorf("gate_history[0] = %v", e)
	}
	if got := r.gateDisputeRuling(1); got != "replace" {
		t.Errorf("iteration record gate_dispute.ruling = %v", got)
	}
	if got := r.iterations()[0]["outcome"]; got != "done" {
		t.Errorf("iteration 1 outcome = %v", got)
	}
	if r.reviewed("T1") != 1 {
		t.Errorf("reviews of T1 = %d, want 1", r.reviewed("T1"))
	}
	r.wantClean()
}

func TestB52ReplacementRefused(t *testing.T) {
	t.Parallel()
	for _, k := range []struct{ name, verify, problem string }{
		{"exit 0", "exit 0", "the replacement gate passes without the task's work; T1 awaits the operator"},
		{"writes a file then exit 1", "touch stray.txt; exit 1", "the replacement gate changes the tree without the task's work; T1 awaits the operator"},
		{"the plan's check run text", "true # go run ./tools/check; test -f T1.alt", "the replacement gate runs the check go; T1 awaits the operator"},
		{"fails on the base and the work", "test -f T1.never", "the replacement gate fails on the work; T1 awaits the operator"},
		{"a fixed-ref diff", "git diff --quiet main -- . ; test -f T1.alt",
			"the replacement gate has a shape problem: gate shape rejected: T1  diffs against main rather than HEAD; a gate re-runs for the life of the plan and that baseline decays on the next commit; T1 awaits the operator"},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			r := newRunRepo(t)
			if k.name == "the plan's check run text" {
				// The check go's run text is a no-op carrying the repository's own command.
				r.write(".vloop/config.toml", "[[check]]\nname = \"go\"\npaths = [\"**\"]\nrun = \"true # go run ./tools/check\"\n")
				r.commitAll("harness: the go check")
			}
			r.scripted(b52Plan(t, nil), rulingScript(rulingJSON("replace", k.verify)))
			res := r.vloop("run", runBrief)
			wantExit(t, res, 10)
			b52Lines(t, r.outputs(res), "   GATE DISPUTE T1 — "+k.problem)
			if h := r.b52Gate("T1"); len(h) != 0 {
				t.Errorf("gate_history = %v, want empty", h)
			}
			if v := r.task("T1")["verify"]; v != "test -f T1.out" {
				t.Errorf("verify = %v", v)
			}
			if r.has("stray.txt") || r.has(".vloop/state/gates/T1/gate.sh") {
				t.Error("the replacement reached the tree")
			}
			r.wantTask("T1", "awaiting-operator", 0)
			if r.iterations()[0]["outcome"] != "needs_operator" {
				t.Errorf("outcome = %v", r.iterations()[0]["outcome"])
			}
		})
	}
}

func TestB52DisputeUpheld(t *testing.T) {
	t.Parallel()
	r := b52Dispute(t, rulingJSON("uphold", ""))
	res := r.vloop("run", "--max-iterations", "1", runBrief)
	wantExit(t, res, 4)
	b52Lines(t, r.outputs(res), "   GATE DISPUTE T1 — the gate review upheld the gate; back to work")
	r.wantTask("T1", "pending", 1)
	if n := r.task("T1")["notes"]; n != "gate dispute upheld: "+b52Why {
		t.Errorf("notes = %q", n)
	}
}

func TestB52SecondDispute(t *testing.T) {
	t.Parallel()
	r := b52Dispute(t, rulingJSON("uphold", ""))
	wantExit(t, r.vloop("run", "--max-iterations", "1", runBrief), 4)
	res := r.vloop("run")
	wantExit(t, res, 10)
	b52Lines(t, r.outputs(res), "   GATE DISPUTE T1 — a second dispute on the same task; T1 awaits the operator")
	r.wantTask("T1", "awaiting-operator", 1)
}

func TestB52DisputeEscalated(t *testing.T) {
	t.Parallel()
	for _, k := range []struct{ name, body string }{
		{"escalate", rulingJSON("escalate", "")},
		{"no ruling", ""},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			r := b52Dispute(t, k.body)
			res := r.vloop("run", runBrief)
			wantExit(t, res, 10)
			b52Lines(t, r.outputs(res), "   GATE DISPUTE T1 — the gate review escalated it; T1 awaits the operator")
			r.wantTask("T1", "awaiting-operator", 0)
			if got := r.gateDisputeRuling(1); got != "escalate" {
				t.Errorf("gate_dispute.ruling = %v", got)
			}
		})
	}
}

func TestB52DisputeHalt(t *testing.T) {
	t.Parallel()
	r := b52Dispute(t, rulingJSON("replace", "test -f T1.alt"))
	res := r.runWith([]string{"VLOOP_RUN_GATE_DISPUTE=halt"}, runBrief)
	wantExit(t, res, 10)
	b52Lines(t, r.outputs(res), "   GATE DISPUTE T1 — awaits the operator (run.gate-dispute = halt)")
	if r.rulingSessions() != 0 {
		t.Errorf("%d gate review session(s) started", r.rulingSessions())
	}
	r.wantTask("T1", "awaiting-operator", 0)
}

// b52Request is the work script of a run whose T3 asks the operator for one
// action; the review of T3 rules as given.
func b52Request(ids []string, ruling string) string {
	cond := make([]string, len(ids))
	for i, id := range ids {
		cond[i] = `[ "$TASK" = ` + id + ` ]`
	}
	any := strings.Join(cond, " || ")
	return defaultScript + fmt.Sprintf(`if [ "$PHASE" = work ] && { %[1]s; }; then
  printf '{"schema":"proposal/v1","task":"%%s","outcome":"blocked","summary":"s","files":[],"verified":"v","notes":"n","operator_request":{"needed":"add the token","why":"S-2","done":"wired it","check":"vloop task gate %%s","kind":"context-supply","automatable":"partly"}}\n' "$TASK" "$TASK" > .vloop/tmp/proposal.json
fi
if [ "$PHASE" = review ] && { %[1]s; }; then
  rm -f .vloop/tmp/verdict.json
  printf '{"schema":"request-ruling/v1","task":"%%s","ruling":"%[2]s","reason":"%[3]s"}\n' "$TASK" > .vloop/tmp/request-ruling.json
fi
`, any, ruling, b52Why)
}

func b52Requested(t *testing.T) (*runRepo, result) {
	t.Helper()
	r := newRunRepo(t)
	r.scripted(b52Plan(t, nil), b52Request([]string{"T3"}, "concur"))
	res := r.vloop("run", runBrief)
	return r, res
}

func TestB52RequestConcurred(t *testing.T) {
	t.Parallel()
	r, res := b52Requested(t)
	wantExit(t, res, 10)
	r.wantTask("T1", "done", 0)
	r.wantTask("T2", "done", 0)
	r.wantTask("T3", "awaiting-operator", 0)
	r.wantTask("T4", "pending", 0)
	r.wantIterations("T1:done", "T2:done", "T3:needs_operator")
	b52Lines(t, r.outputs(res),
		"   OPERATOR REQUEST T3 — the review concurred; T3 awaits the operator",
		"T3 awaits the operator — "+fmt.Sprintf(b52Awaits, "T3"))
	st := r.vloop("status")
	wantExit(t, st, 0)
	b52Lines(t, st.out, runID+" — blocked · 2/4 done · 0 blocked · 1 awaiting the operator · iteration 3")
}

func TestB52RequestRejected(t *testing.T) {
	t.Parallel()
	r := newRunRepo(t)
	r.scripted(b52Plan(t, nil), b52Request([]string{"T3"}, "reject"))
	res := r.vloop("run", "--max-iterations", "3", runBrief)
	b52Lines(t, r.outputs(res), "   OPERATOR REQUEST T3 — the review rejected it; back to work")
	r.wantTask("T3", "pending", 1)
	if n := r.task("T3")["notes"]; n != "operator request rejected: "+b52Why {
		t.Errorf("notes = %q", n)
	}
}

func TestB52NoStall(t *testing.T) {
	t.Parallel()
	r := newRunRepo(t)
	plan := planJSON(t, planTask("T1", nil), planTask("T2", nil),
		planTask("T3", map[string]any{"depends_on": []string{"T1", "T2"}}), planTask("T4", map[string]any{"depends_on": []string{"T1"}}))
	r.scripted(plan, b52Request([]string{"T1", "T2"}, "concur"))
	res := r.runWith(nil, "--stall-limit", "2", runBrief)
	wantExit(t, res, 10)
	r.wantTask("T1", "awaiting-operator", 0)
	r.wantTask("T2", "awaiting-operator", 0)
	if strings.Contains(r.outputs(res), "no recorded progress") {
		t.Errorf("a stall followed:\n%s", r.outputs(res))
	}
}

var b52Resumed = regexp.MustCompile(`^(T\d) resumed — pending; recorded (\.vloop/interventions/I[^/ ]+\.md)\n$`)

func TestB52Resume(t *testing.T) {
	t.Parallel()
	r, _ := b52Requested(t)
	res := r.vloop("task", "resume", "T3", "--note", "granted the token")
	wantExit(t, res, 0)
	m := b52Resumed.FindStringSubmatch(res.out)
	if m == nil || m[1] != "T3" {
		t.Fatalf("resume printed %q", res.out)
	}
	rec := r.read(filepath.ToSlash(m[2]))
	for _, w := range []string{"phase: halt", "by: operator", "kind: context-supply", "automatable: partly", "granted the token"} {
		if !strings.Contains(rec, w) {
			t.Errorf("the intervention lacks %q:\n%s", w, rec)
		}
	}
	r.wantTask("T3", "pending", 0)
	if _, has := r.task("T3")["escalation"]; has {
		t.Error("T3 still has an escalation")
	}

	again := r.vloop("task", "resume", "T3", "--note", "again")
	wantExit(t, again, 1)
	b52Lines(t, again.err, "vloop: T3 is pending, not awaiting the operator")
	none := r.vloop("task", "resume", "T3")
	wantExit(t, none, 2)
	b52Lines(t, none.err, "vloop: give exactly one of --note and --decline")
}

func TestB52ResumeDispute(t *testing.T) {
	t.Parallel()
	escalated := func(t *testing.T) *runRepo {
		r := b52Dispute(t, rulingJSON("escalate", ""))
		wantExit(t, r.vloop("run", runBrief), 10)
		return r
	}
	t.Run("note", func(t *testing.T) {
		t.Parallel()
		r := escalated(t)
		res := r.vloop("task", "resume", "T1", "--note", "gate replaced with vloop task verify")
		wantExit(t, res, 0)
		m := b52Resumed.FindStringSubmatch(res.out)
		if m == nil {
			t.Fatalf("resume printed %q", res.out)
		}
		rec := r.read(m[2])
		for _, w := range []string{"kind: verification-finding", "origin: plan", "automatable: partly", "gate replaced with vloop task verify"} {
			if !strings.Contains(rec, w) {
				t.Errorf("the intervention lacks %q:\n%s", w, rec)
			}
		}
	})
	t.Run("decline", func(t *testing.T) {
		t.Parallel()
		r := escalated(t)
		res := r.vloop("task", "resume", "T1", "--decline", "the gate is right")
		wantExit(t, res, 0)
		m := b52Resumed.FindStringSubmatch(res.out)
		if m == nil {
			t.Fatalf("resume printed %q", res.out)
		}
		rec := r.read(m[2])
		for _, w := range []string{"kind: decision", "automatable: no", "declined: the gate is right"} {
			if !strings.Contains(rec, w) {
				t.Errorf("the intervention lacks %q:\n%s", w, rec)
			}
		}
		if strings.Contains(rec, "origin:") {
			t.Errorf("a declined dispute has an origin:\n%s", rec)
		}
	})
}
