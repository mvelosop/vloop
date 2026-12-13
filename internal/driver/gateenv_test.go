package driver

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/mvelosop/vloop/internal/state"
)

// Every gate the driver runs sees the two task ids and the rest of the
// environment, and never the plan's hash, whether it came from Iterator.Env or
// from the driver's own process.
func TestDriverGatesRunWithoutThePlanHash(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the gate is a POSIX shell command")
	}
	for name, run := range map[string]func(t *testing.T, it *Iterator, verify string){
		"task gate, Iterator.Env": func(t *testing.T, it *Iterator, verify string) {
			it.Env = os.Environ()
			it.plan.Tasks[0].Verify = verify
			if _, err := it.runGate(1, "T1", "T1"); err != nil {
				t.Fatal(err)
			}
		},
		"task gate, process environment": func(t *testing.T, it *Iterator, verify string) {
			it.plan.Tasks[0].Verify = verify
			if _, err := it.runGate(1, "T1", "T1"); err != nil {
				t.Fatal(err)
			}
		},
		"base gates": func(t *testing.T, it *Iterator, verify string) {
			it.plan.Tasks[0].Verify = verify
			pl := &Planner{Root: it.Root}
			if _, err := pl.baseGates(term{pl, it.r}, it.plan, it.gateTimeout()); err != nil {
				t.Fatal(err)
			}
		},
		"proposed gate, Iterator.Env": func(t *testing.T, it *Iterator, verify string) {
			it.Env = os.Environ()
			if _, _, err := it.runOnBase(&it.plan.Tasks[0], verify, nil); err != nil {
				t.Fatal(err)
			}
		},
		"proposed gate, process environment": func(t *testing.T, it *Iterator, verify string) {
			if _, _, err := it.runOnBase(&it.plan.Tasks[0], verify, nil); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(PlanHashEnv, "outer-hash")
			t.Setenv("VLOOP_KEPT", "kept")
			t.Setenv(PlanHashEnv+"_X", "longer")
			root := t.TempDir()
			for _, args := range [][]string{
				{"init", "-q"},
				{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
			} {
				if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			dir := filepath.Join(t.TempDir(), "run")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			it := &Iterator{Root: root, RunDir: dir, Budgets: Budgets{GateTimeout: 1},
				r:    &Runner{Root: root, RunDir: dir},
				plan: &state.Plan{Shell: "sh", Tasks: []state.Task{{ID: "T1"}}}}
			seen := filepath.Join(t.TempDir(), "seen")
			run(t, it, `printf "%s %s %s %s %s" "${VLOOP_PLAN_SHA256-absent}" "$VLOOP_ACTIVE_TASK" "$VLOOP_GATE_TASK" "$VLOOP_KEPT" "$VLOOP_PLAN_SHA256_X" > "`+seen+`"`)
			b, err := os.ReadFile(seen)
			if err != nil {
				t.Fatal(err)
			}
			if want := "absent T1 T1 kept longer"; string(b) != want {
				t.Errorf("the gate saw %q, want %q", b, want)
			}
		})
	}
}
