package main

import (
	"fmt"
	"strings"
	"testing"
)

// B52 E3: a work session's operator_request, ruled by the review.

const requestWork = `if [ "$PHASE" = work ] && [ "$TASK" = T1 ]; then
  printf '{"schema":"proposal/v1","task":"T1","outcome":"blocked","summary":"s","files":[],"verified":"v","notes":"n","operator_request":{"needed":"add the token","why":"S-2","done":"wired it","check":"vloop task gate T1","kind":"context-supply","automatable":"partly"}}\n' > .vloop/tmp/proposal.json
fi
`

func requestReview(ruling string) string {
	return fmt.Sprintf(`if [ "$PHASE" = review ]; then
  rm -f .vloop/tmp/verdict.json
  printf '{"schema":"request-ruling/v1","task":"T1","ruling":"%s","reason":"because"}\n' > .vloop/tmp/request-ruling.json
fi
`, ruling)
}

func TestRunOperatorRequest(t *testing.T) {
	t.Parallel()

	t.Run("concurred: awaiting, no attempt, no stall, exit 10, resume records it", func(t *testing.T) {
		r := newRunRepo(t)
		r.scripted(planJSON(t, planTask("T1", nil), planTask("T2", map[string]any{"depends_on": []string{"T1"}})), defaultScript+requestWork+requestReview("concur"))
		res := r.runWith(nil, "--stall-limit", "1", runBrief)
		wantExit(t, res, 10)
		r.wantTask("T1", "awaiting-operator", 0)
		r.wantIterations("T1:needs_operator")
		if r.reviewed("T1") != 1 {
			t.Errorf("reviews of T1 = %d, want 1", r.reviewed("T1"))
		}
		want := "operator request: add the token\nwhy: S-2\ncheck: vloop task gate T1\nkind: context-supply · automatable: partly\nthe review concurred: because"
		if got := r.task("T1")["notes"]; got != want {
			t.Errorf("notes = %q, want %q", got, want)
		}
		esc, _ := r.task("T1")["escalation"].(map[string]any)
		for k, v := range map[string]string{"source": "request", "summary": "T1 needed the operator: add the token", "trigger": "S-2",
			"kind": "context-supply", "automatable": "partly", "context": "run " + runID + ", iteration 1; the review concurred: because"} {
			if esc[k] != v {
				t.Errorf("escalation %s = %v, want %q", k, esc[k], v)
			}
		}
		if or, _ := r.iterations()[0]["operator_request"].(map[string]any); or["ruling"] != "concur" {
			t.Errorf("operator_request = %v", r.iterations()[0]["operator_request"])
		}
		out := r.outputs(res)
		for _, line := range []string{"   OPERATOR REQUEST T1 — the review concurred; T1 awaits the operator", "T1 awaits the operator — vloop task show T1"} {
			if !strings.Contains(out, line) {
				t.Errorf("output lacks %q:\n%s", line, out)
			}
		}
		if strings.Contains(out, "no recorded progress") {
			t.Errorf("a stall followed a concurred request:\n%s", out)
		}
		r.wantClean()

		rs := r.vloop("task", "resume", "T1", "--note", "done it")
		wantExit(t, rs, 0)
		r.wantTask("T1", "pending", 0)
		if _, has := r.task("T1")["escalation"]; has {
			t.Errorf("escalation survived resume")
		}
		if n, _ := r.task("T1")["notes"].(string); !strings.HasPrefix(n, "operator: done it\n\n") {
			t.Errorf("notes after resume = %q", n)
		}
	})

	for _, k := range []struct{ name, review string }{
		{"rejected", requestReview("reject")},
		{"no ruling", `if [ "$PHASE" = review ]; then rm -f .vloop/tmp/verdict.json; fi
`},
	} {
		t.Run(k.name+": back to work, one attempt, no escalation", func(t *testing.T) {
			r := newRunRepo(t)
			r.scripted(planJSON(t, planTask("T1", nil)), defaultScript+requestWork+k.review)
			res := r.runWith(nil, "--max-iterations", "1", runBrief)
			r.wantTask("T1", "pending", 1)
			r.wantIterations("T1:rejected")
			if n, _ := r.task("T1")["notes"].(string); !strings.HasPrefix(n, "operator request rejected: ") {
				t.Errorf("notes = %q", n)
			}
			if _, has := r.task("T1")["escalation"]; has {
				t.Errorf("a rejected request left an escalation")
			}
			if or, _ := r.iterations()[0]["operator_request"].(map[string]any); or["ruling"] != "reject" {
				t.Errorf("operator_request = %v", r.iterations()[0]["operator_request"])
			}
			if out := r.outputs(res); !strings.Contains(out, "   OPERATOR REQUEST T1 — the review rejected it; back to work") {
				t.Errorf("output:\n%s", out)
			}
		})
	}
}
