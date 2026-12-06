package main

import (
	"strings"
	"testing"
)

// B52 E1 by its halt path: run.gate-dispute = halt leaves the disputed task
// awaiting the operator, and the run ends with exit 10.

const awaitDispute = `if [ "$PHASE" = work ] && [ "$TASK" != T3 ]; then
  printf '{"schema":"proposal/v1","task":"%s","outcome":"blocked","summary":"s","files":[],"verified":"v","notes":"n","gate_dispute":{"reason":"the gate reads the wrong file","evidence":"a.txt is written to out/a.txt"}}\n' "$TASK" > .vloop/tmp/proposal.json
fi
`

func TestRunGateDisputeHalt(t *testing.T) {
	t.Parallel()
	const want = "gate disputed: the gate reads the wrong file — a.txt is written to out/a.txt\nrun.gate-dispute = halt"

	t.Run("a disputed task awaits the operator and the run ends with exit 10", func(t *testing.T) {
		r := newRunRepo(t)
		r.scripted(planJSON(t, planTask("T1", nil), planTask("T2", nil), planTask("T3", map[string]any{"depends_on": []string{"T1"}})), defaultScript+awaitDispute)
		res := r.runWith([]string{"VLOOP_RUN_GATE_DISPUTE=halt"}, "--stall-limit", "2", runBrief)
		wantExit(t, res, 10)
		r.wantStatus("blocked")
		r.wantTask("T1", "awaiting-operator", 0)
		r.wantTask("T2", "awaiting-operator", 0)
		r.wantTask("T3", "pending", 0)
		r.wantIterations("T1:needs_operator", "T2:needs_operator")
		if got := r.task("T1")["notes"]; got != want {
			t.Errorf("notes = %q, want %q", got, want)
		}
		esc, _ := r.task("T1")["escalation"].(map[string]any)
		for k, v := range map[string]string{"source": "dispute", "summary": "T1's gate was disputed: the gate reads the wrong file",
			"trigger": "a.txt is written to out/a.txt", "context": "run " + runID + ", iteration 1; run.gate-dispute = halt", "run": runID} {
			if esc[k] != v {
				t.Errorf("escalation %s = %v, want %q", k, esc[k], v)
			}
		}
		if esc["iteration"] != float64(1) || esc["kind"] != nil || esc["automatable"] != nil {
			t.Errorf("escalation = %v", esc)
		}
		out := r.outputs(res)
		for _, line := range []string{
			"   GATE DISPUTE T1 — awaits the operator (run.gate-dispute = halt)",
			"T1 awaits the operator — vloop task show T1; act, then vloop task resume T1 --note '<what you did>' or --decline '<why not>'",
			"T2 awaits the operator — vloop task show T2; act, then vloop task resume T2 --note '<what you did>' or --decline '<why not>'",
		} {
			if !strings.Contains(out, line) {
				t.Errorf("output lacks %q:\n%s", line, out)
			}
		}
		if strings.Contains(out, "no recorded progress") || r.reviewed("T1") != 0 {
			t.Errorf("a stall or a review followed a dispute:\n%s", out)
		}
		it := r.iterations()[0]
		if gd, _ := it["gate_dispute"].(map[string]any); gd["ruling"] != "operator" {
			t.Errorf("iteration record gate_dispute = %v", it["gate_dispute"])
		}
		r.wantClean()

		st := r.vloop("status")
		if !strings.Contains(st.out, "0/3 done · 0 blocked · 2 awaiting the operator · iteration 2") ||
			!strings.Contains(st.out, "awaiting-operator") {
			t.Errorf("status:\n%s", st.out)
		}
		js := r.vloop("status", "--json")
		if !strings.Contains(js.out, `"awaiting_operator":2`) {
			t.Errorf("status --json:\n%s", js.out)
		}
	})

	t.Run("status shows nothing new when no task awaits", func(t *testing.T) {
		r := newRunRepo(t)
		r.scripted(planJSON(t, planTask("T1", nil)), defaultScript)
		wantExit(t, r.vloop("run", runBrief), 0)
		st := r.vloop("status")
		if strings.Contains(st.out, "awaiting") {
			t.Errorf("status:\n%s", st.out)
		}
		if js := r.vloop("status", "--json"); !strings.Contains(js.out, `"awaiting_operator":0`) {
			t.Errorf("status --json:\n%s", js.out)
		}
	})
}
