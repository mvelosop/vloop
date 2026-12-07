package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/mvelosop/vloop/internal/state"
)

// awaitingRepo is a plan whose T2 awaits the operator with the given escalation.
func awaitingRepo(t *testing.T, esc state.Escalation) string {
	t.Helper()
	root := amendRepo(t, "")
	p, err := state.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	task := p.Find("T2")
	task.Status, task.Attempts, task.Notes, task.Escalation = "awaiting-operator", 2, "old notes", &esc
	b, err := state.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state.Path(root), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

var dispute = state.Escalation{Source: "dispute", Summary: "T2's gate was disputed: wrong", Trigger: "the clause",
	Context: "run r, iteration 3; run.gate-dispute = halt", Run: "r", Iteration: 3}

var request = state.Escalation{Source: "request", Summary: "T2 needed the operator: grant a token", Trigger: "the loop cannot",
	Context: "run r, iteration 3; the review concurred: ok", Kind: "context-supply", Automatable: "partly", Run: "r", Iteration: 3}

var recordedRe = regexp.MustCompile(`^T2 resumed — pending; recorded (\.vloop/interventions/I[^/ ]+\.md)\n$`)

func resumed(t *testing.T, root string, args ...string) string {
	t.Helper()
	code, out, errOut := run(t, append([]string{"-C", root, "task", "resume", "T2"}, args...)...)
	m := recordedRe.FindStringSubmatch(out)
	if code != 0 || errOut != "" || m == nil {
		t.Fatalf("resume %v: code %d out %q err %q", args, code, out, errOut)
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(m[1])))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTaskResumeUsageAndRefusals(t *testing.T) {
	root := awaitingRepo(t, dispute)
	usage := "vloop: give exactly one of --note and --decline"
	for _, args := range [][]string{{"T2"}, {"T2", "--note", "a", "--decline", "b"}, {"T2", "--note", ""}, {"T2", "--decline", ""}} {
		refuse(t, root, 2, usage, append([]string{"task", "resume"}, args...)...)
	}
	refuse(t, root, 1, "vloop: T1 is done, not awaiting the operator", "task", "resume", "T1", "--note", "x")
	refuse(t, root, 1, "vloop: no task T9", "task", "resume", "T9", "--note", "x")
}

func TestTaskResumeDisputeNote(t *testing.T) {
	root := awaitingRepo(t, dispute)
	rec := resumed(t, root, "--note", "gate replaced")
	for _, w := range []string{"phase: halt", "kind: verification-finding", "automatable: partly", "by: operator", "origin: plan",
		"T2's gate was disputed: wrong", "**Trigger.** the clause", "**Done.** gate replaced", "**Context.** run r, iteration 3; run.gate-dispute = halt"} {
		if !strings.Contains(rec, w) {
			t.Errorf("the intervention lacks %q:\n%s", w, rec)
		}
	}
	p, _ := state.Load(root)
	task := p.Find("T2")
	if task.Status != "pending" || task.Attempts != 2 || task.Escalation != nil || task.Notes != "operator: gate replaced\n\nold notes" {
		t.Fatalf("T2 after resume: %+v", task)
	}
}

func TestTaskResumeDisputeDecline(t *testing.T) {
	root := awaitingRepo(t, dispute)
	rec := resumed(t, root, "--decline", "the gate is right")
	for _, w := range []string{"kind: decision", "automatable: no", "**Done.** declined: the gate is right"} {
		if !strings.Contains(rec, w) {
			t.Errorf("the intervention lacks %q:\n%s", w, rec)
		}
	}
	if strings.Contains(rec, "origin:") {
		t.Errorf("a declined dispute has an origin:\n%s", rec)
	}
	p, _ := state.Load(root)
	if n := p.Find("T2").Notes; n != "operator declined: the gate is right\n\nold notes" {
		t.Fatalf("notes %q", n)
	}
}

func TestTaskResumeRequest(t *testing.T) {
	root := awaitingRepo(t, request)
	rec := resumed(t, root, "--note", "granted")
	for _, w := range []string{"kind: context-supply", "automatable: partly", "phase: halt", "T2 needed the operator: grant a token", "**Done.** granted"} {
		if !strings.Contains(rec, w) {
			t.Errorf("the intervention lacks %q:\n%s", w, rec)
		}
	}
	if strings.Contains(rec, "origin:") {
		t.Errorf("a request has an origin:\n%s", rec)
	}
}

func TestTaskResetAwaitingOperator(t *testing.T) {
	root := awaitingRepo(t, dispute)
	code, _, errOut := run(t, "-C", root, "task", "reset", "T2")
	if code != 0 {
		t.Fatalf("reset: %d %s", code, errOut)
	}
	p, _ := state.Load(root)
	if task := p.Find("T2"); task.Status != "pending" || task.Attempts != 0 || task.Escalation != nil {
		t.Fatalf("T2 after reset: %+v", task)
	}
	if _, err := os.Stat(filepath.Join(root, ".vloop", "interventions")); err == nil {
		t.Fatal("reset recorded an intervention")
	}
}
