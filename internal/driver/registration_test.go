package driver

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const regTarget = "mvelosop/vloop@v0.15.0-rc.11"

func regJSON(source string) string { return `{"vloop":{"source":` + source + `}}` }

const (
	regBefore = `{"source":"github","repo":"mvelosop/vloop","ref":"v0.15.0-rc.11"}`
	regStable = `{"source":"github","repo":"mvelosop/vloop","ref":"stable"}`
)

// regFixture is a Runner whose stub claude, as a session, moves the
// registration per MOVE ("stable", "remove" or none), and, as
// `plugin marketplace add <repo>@<ref>`, appends its argument to adds and
// writes the ref per ADD ("" writes it, "fail" prints boom on stderr and exits
// 1, "noop" exits 0, "hang" sleeps). The registration is in the Runner's Env,
// not the process's.
func regFixture(t *testing.T, registration, move, add string) (*Runner, *bytes.Buffer, string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("stub claude is a POSIX script")
	}
	r, _, log := fixture(t, "")
	cfg, _ := filepath.EvalSymlinks(t.TempDir())
	file := filepath.Join(cfg, "plugins", "known_marketplaces.json")
	if registration != "" {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(registration), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	adds := filepath.Join(cfg, "adds")
	script := `#!/bin/sh
f="$CLAUDE_CONFIG_DIR/plugins/known_marketplaces.json"
if [ "$1" = plugin ]; then
  echo "$4 in $(pwd) KEEP=$KEEP" >> "$CLAUDE_CONFIG_DIR/adds"
  case "$ADD" in
    fail) echo boom >&2; exit 1;;
    noop) exit 0;;
    hang) sleep 30; exit 0;;
  esac
  printf '{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"%s"}}}' "${4#*@}" > "$f"
  exit 0
fi
case "$MOVE" in
  stable) printf '{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"stable"}}}' > "$f";;
  remove) rm -f "$f";;
esac
echo '{"type":"result","is_error":false,"total_cost_usd":0.1,"num_turns":1,"duration_ms":1,"permission_denials":[]}'
exit ${STUB_EXIT:-0}
`
	if err := os.WriteFile(r.Claude, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	r.Env = append(r.Env, "CLAUDE_CONFIG_DIR="+cfg, "MOVE="+move, "ADD="+add)
	return r, log, file, adds
}

func readFileOr(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

func TestRegistrationRestoredAfterAMovingSession(t *testing.T) {
	for _, phase := range []string{PhasePlan, PhaseWork, PhaseReview, PhaseSecondReview, PhaseGateReview, PhaseVerify, PhaseReviewBrief} {
		r, log, file, adds := regFixture(t, regJSON(regBefore), "stable", "")
		if _, err := r.Run(Spec{Phase: phase, Iteration: 1, Arg: "T1", Model: "sonnet"}); err != nil {
			t.Fatal(err)
		}
		want := "marketplace: restored Claude's vloop registration to " + regTarget + " after the " + phase + " session moved it to mvelosop/vloop@stable\n"
		if log.String() != want {
			t.Errorf("%s: log %q, want %q", phase, log.String(), want)
		}
		if got := readFileOr(t, file); !strings.Contains(got, `"ref":"v0.15.0-rc.11"`) {
			t.Errorf("%s: registration %s", phase, got)
		}
		root, _ := filepath.EvalSymlinks(r.Root)
		if got := readFileOr(t, adds); got != regTarget+" in "+root+" KEEP=1\n" {
			t.Errorf("%s: add ran as %q (want the session's folder and environment)", phase, got)
		}
	}
}

func TestRegistrationRestoredWhenSessionFails(t *testing.T) {
	r, log, _, adds := regFixture(t, regJSON(regBefore), "stable", "")
	r.Env = append(r.Env, "STUB_EXIT=3")
	res, err := r.Run(Spec{Phase: PhaseWork, Iteration: 1, Arg: "T1", Model: "sonnet"})
	if err != nil || res.ExitCode != 3 {
		t.Fatalf("%+v %v", res, err)
	}
	if !strings.Contains(log.String(), "restored") || readFileOr(t, adds) == "" {
		t.Errorf("log %q", log.String())
	}
}

func TestRegistrationRemovedIsNamedNotRegistered(t *testing.T) {
	r, log, file, _ := regFixture(t, regJSON(regBefore), "remove", "")
	if _, err := r.Run(Spec{Phase: PhaseVerify, Iteration: 1, Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	want := "marketplace: restored Claude's vloop registration to " + regTarget + " after the verify session moved it to not registered\n"
	if log.String() != want || !strings.Contains(readFileOr(t, file), "v0.15.0-rc.11") {
		t.Errorf("log %q", log.String())
	}
}

func TestRegistrationNothingMovedWritesNothing(t *testing.T) {
	r, log, _, adds := regFixture(t, regJSON(regBefore), "", "")
	if _, err := r.Run(Spec{Phase: PhaseWork, Iteration: 1, Arg: "T1", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if log.Len() != 0 || readFileOr(t, adds) != "" {
		t.Errorf("log %q adds %q", log.String(), readFileOr(t, adds))
	}
}

func TestRegistrationNotRestorable(t *testing.T) {
	for name, reg := range map[string]string{
		"no file":      "",
		"no entry":     `{"other":{"source":{"source":"github","repo":"x/y","ref":"v1"}}}`,
		"other source": regJSON(`{"source":"git","url":"https://example.com/v.git","ref":"v1"}`),
		"other repo":   regJSON(`{"source":"github","repo":"x/y","ref":"v1"}`),
		"no ref":       regJSON(`{"source":"github","repo":"mvelosop/vloop"}`),
		"malformed":    `{`,
	} {
		r, log, _, adds := regFixture(t, reg, "stable", "")
		if _, err := r.Run(Spec{Phase: PhaseWork, Iteration: 1, Arg: "T1", Model: "sonnet"}); err != nil {
			t.Fatal(err)
		}
		if log.Len() != 0 || readFileOr(t, adds) != "" {
			t.Errorf("%s: log %q adds %q", name, log.String(), readFileOr(t, adds))
		}
	}
}

func TestRegistrationReadFromRunnerEnvNotProcess(t *testing.T) {
	r, log, _, adds := regFixture(t, "", "stable", "")
	// The process's environment holds a restorable registration; the Runner's
	// holds none, so nothing is restored.
	proc := t.TempDir()
	if err := os.MkdirAll(filepath.Join(proc, "plugins"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proc, "plugins", "known_marketplaces.json"), []byte(regJSON(regBefore)), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", proc)
	if _, err := r.Run(Spec{Phase: PhaseWork, Iteration: 1, Arg: "T1", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if log.Len() != 0 || readFileOr(t, adds) != "" {
		t.Errorf("log %q", log.String())
	}
}

func TestRegistrationFailedLines(t *testing.T) {
	cases := []struct{ name, add, reason string }{
		{"command failed", "fail", "boom"},
		{"still moved", "noop", "still registered as mvelosop/vloop@stable"},
	}
	for _, c := range cases {
		r, log, _, _ := regFixture(t, regJSON(regBefore), "stable", c.add)
		res, err := r.Run(Spec{Phase: PhaseReview, Iteration: 1, Arg: "T1", Model: "sonnet"})
		if err != nil || !res.Recorded || res.ExitCode != 0 {
			t.Fatalf("%s: session result changed: %+v %v", c.name, res, err)
		}
		want := "warning: marketplace: cannot restore Claude's vloop registration to " + regTarget + ": " + c.reason + " — run claude plugin marketplace add " + regTarget + "\n"
		if log.String() != want {
			t.Errorf("%s: log %q, want %q", c.name, log.String(), want)
		}
	}
}

func TestRegistrationRestoreTimesOut(t *testing.T) {
	old := restoreTimeout
	restoreTimeout = time.Second
	defer func() { restoreTimeout = old }()
	r, log, _, _ := regFixture(t, regJSON(regBefore), "stable", "hang")
	start := time.Now()
	if _, err := r.Run(Spec{Phase: PhaseWork, Iteration: 1, Arg: "T1", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	want := "warning: marketplace: cannot restore Claude's vloop registration to " + regTarget + ": timed out after 1s — run claude plugin marketplace add " + regTarget + "\n"
	if log.String() != want || time.Since(start) > 20*time.Second {
		t.Errorf("log %q after %s", log.String(), time.Since(start))
	}
}

func TestRegistrationLinesGoToNoticeNotTheLog(t *testing.T) {
	r, log, _, _ := regFixture(t, regJSON(regBefore), "stable", "")
	var notice bytes.Buffer
	r.Notice = &notice
	if _, err := r.Run(Spec{Phase: PhaseReviewBrief, Iteration: 1, Arg: "b", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if log.Len() != 0 || !strings.HasPrefix(notice.String(), "marketplace: restored ") {
		t.Errorf("log %q notice %q", log.String(), notice.String())
	}
}

func TestRegistrationConfigDirAndHomeFallback(t *testing.T) {
	r, log, _, adds := regFixture(t, "", "stable", "")
	home, _ := filepath.EvalSymlinks(t.TempDir())
	file := filepath.Join(home, ".claude", "plugins", "known_marketplaces.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(regJSON(regBefore)), 0o644); err != nil {
		t.Fatal(err)
	}
	// An empty CLAUDE_CONFIG_DIR is unset: the home's .claude is the folder.
	r.Env = append(r.Env, "CLAUDE_CONFIG_DIR=", "HOME="+home, "USERPROFILE="+home)
	// The stub keeps its files under CLAUDE_CONFIG_DIR, so point it at the home's.
	script, _ := os.ReadFile(r.Claude)
	script = []byte(strings.ReplaceAll(string(script), "$CLAUDE_CONFIG_DIR", home+"/.claude"))
	if err := os.WriteFile(r.Claude, script, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Run(Spec{Phase: PhaseWork, Iteration: 1, Arg: "T1", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "restored") {
		t.Errorf("log %q adds %q", log.String(), readFileOr(t, adds))
	}
}

func TestRegistrationNoEnvironmentNoFile(t *testing.T) {
	r, log, _, adds := regFixture(t, regJSON(regBefore), "stable", "")
	r.Env = []string{"PATH=" + os.Getenv("PATH"), "MOVE=stable"}
	if _, err := r.Run(Spec{Phase: PhaseWork, Iteration: 1, Arg: "T1", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if log.Len() != 0 || readFileOr(t, adds) != "" {
		t.Errorf("log %q", log.String())
	}
}
