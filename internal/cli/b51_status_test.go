package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// B51 V3: what status and doctor print for a plan with no tasks.

const emptyPlanBrief = "docs/briefs/B20260101-0900-a.loop-brief.md"

func emptyPlanDoc(status string) string {
	return `{"schema":"state/v2","run_id":"B20260101-0900-a","brief":"` + emptyPlanBrief + `",` +
		`"base":"0123456789abcdef0123456789abcdef01234567","branch":"B20260101-0900-a","status":"` + status + `",` +
		`"iteration":0,"created":"2026-01-01T09:00:00Z","updated":"2026-01-01T09:00:00Z","shell":"sh",` +
		`"checks":[],"gate_scratch":[],"gate_review":{"rounds":0,"verdict":""},"tasks":[]}` + "\n"
}

func TestStatusEmptyPlan(t *testing.T) {
	for status, want := range map[string]string{
		"planning": "B20260101-0900-a — planning · no tasks yet\n",
		"halted":   "B20260101-0900-a — halted · no tasks yet · vloop run plans it again\n",
	} {
		t.Run(status, func(t *testing.T) {
			root := statusRepo(t, emptyPlanDoc(status))
			code, out, errOut := run(t, "-C", root, "status")
			if code != 0 || out != want || errOut != "" {
				t.Errorf("code %d out %q err %q, want %q", code, out, errOut, want)
			}
			code, out, _ = run(t, "-C", root, "status", "--json")
			wantJSON := `{"run_id":"B20260101-0900-a","status":"` + status +
				`","iteration":0,"done":0,"total":0,"blocked":0,"awaiting_operator":0,"tasks":[]}` + "\n"
			if code != 0 || out != wantJSON {
				t.Errorf("code %d json %q, want %q", code, out, wantJSON)
			}
			if code, out, errOut := run(t, "-C", root, "task", "validate"); code != 0 {
				t.Errorf("task validate: code %d out %q err %q", code, out, errOut)
			}

			plantLock(t, root, os.Getpid(), `"phase":"plan","session_started":"`+time.Now().UTC().Format(time.RFC3339)+`","spent":0`)
			code, out, _ = run(t, "-C", root, "status")
			rest, ok := strings.CutPrefix(out, want)
			if code != 0 || !ok || !regexp.MustCompile(`^running: plan for 0m0[0-2]s · \$0\.00 of \$\d+\.\d\d\n$`).MatchString(rest) {
				t.Errorf("with a live run: code %d out %q", code, out)
			}
		})
	}
}

func TestDoctorEmptyPlan(t *testing.T) {
	e := newDoctorEnv(t)
	e.git("checkout", "-q", "-b", "B20260101-0900-a")
	e.write(emptyPlanBrief, "x\n")
	for _, k := range []struct{ status, result, message, line string }{
		{"planning", resPass, "planning " + emptyPlanBrief + " — no tasks yet",
			"✓ plan planning " + emptyPlanBrief + " — no tasks yet\n"},
		{"halted", resWarning, "halted while planning " + emptyPlanBrief + " — vloop run plans it again",
			"! plan halted while planning " + emptyPlanBrief + " — vloop run plans it again\n"},
	} {
		e.write(".vloop/state/state.json", emptyPlanDoc(k.status))
		if c := e.want("plan", k.result); c.Message != k.message {
			t.Errorf("%s: plan message %q, want %q", k.status, c.Message, k.message)
		}
		e.want("branch", resPass)
		if out, _ := e.run("doctor"); !strings.Contains(out, "\n"+k.line) {
			t.Errorf("%s: doctor lacks %q:\n%s", k.status, k.line, out)
		}
	}
}
