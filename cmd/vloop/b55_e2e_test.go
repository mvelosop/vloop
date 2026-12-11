package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mvelosop/vloop/internal/config"
)

// The worked example of B55, block by block and line by line, against the
// built binary. HOME and USERPROFILE are a temporary directory, the VLOOP_
// variables are unset, and nothing reaches an agent or the network.

// b55Run runs the binary on repo and returns whole stdout, stderr and the exit
// code, with line endings normalised.
func b55Run(t *testing.T, repo, home string, args ...string) result {
	t.Helper()
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if up == "HOME" || up == "USERPROFILE" || up == "XDG_CONFIG_HOME" || strings.HasPrefix(up, "VLOOP_") {
			continue
		}
		env = append(env, kv)
	}
	cmd := exec.Command(binPath, append([]string{"-C", repo}, args...)...)
	cmd.Env = append(env, "HOME="+home, "USERPROFILE="+home)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	code := 0
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("run %v: %v", args, err)
		}
		code = exit.ExitCode()
	}
	norm := func(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
	return result{norm(out.String()), norm(errOut.String()), code}
}

func b55Write(t *testing.T, repo, rel, content string) {
	t.Helper()
	b53Write(t, filepath.Join(repo, filepath.FromSlash(rel)), content)
}

// b55Repo is a repository on the platforms given, shell pwsh, with a plan of
// one task T1 depending on the tasks named, and a T1 gate whose helper calls
// sh.
func b55Repo(t *testing.T, platforms []string, dependsOn ...string) (repo, home string) {
	t.Helper()
	repo, home = t.TempDir(), t.TempDir()
	if raw, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, raw)
	}
	quoted, err := json.Marshal(platforms)
	if err != nil {
		t.Fatal(err)
	}
	b55Write(t, repo, ".vloop/config.toml", "shell = \"pwsh\"\nplatforms = "+string(quoted)+
		"\n\n[[check]]\n  name = \"go\"\n  paths = [\"**\"]\n  run = \"go version\"\n")
	deps, err := json.Marshal(append([]string{}, dependsOn...))
	if err != nil {
		t.Fatal(err)
	}
	b55Write(t, repo, ".vloop/state/state.json", `{
  "schema": "state/v2", "run_id": "", "brief": "",
  "base": "3f9c2ab41d7e5c0a8b6f1e2d3c4b5a69788796a5",
  "branch": "", "status": "planning", "iteration": 0,
  "created": "2026-12-10T20:00:00Z", "updated": "2026-12-10T20:00:00Z",
  "shell": "pwsh", "checks": [], "gate_scratch": [],
  "gate_review": {"rounds": 0, "verdict": ""},
  "tasks": [{
    "id": "T1", "title": "Do T1", "goal": "A goal. It has two sentences.", "kind": "feature",
    "fixtures": "", "references": [], "depends_on": `+string(deps)+`, "acceptance": ["It works."],
    "verify": "pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1",
    "status": "pending", "attempts": 0, "notes": ""
  }]
}
`)
	b55Write(t, repo, ".vloop/state/gates/T1/gate.ps1", ". (Join-Path $PSScriptRoot \"common.ps1\")\n")
	b55Write(t, repo, ".vloop/state/gates/T1/common.ps1", "sh -c \"echo hi\"\n")
	return repo, home
}

// b55Validate asserts both forms of `vloop task validate`: the whole text
// output, the --json object (no warnings) and the exit code, which is 1 when
// there is a problem and 0 otherwise.
func b55Validate(t *testing.T, repo, home string, problems ...string) {
	t.Helper()
	code, text := 0, "plan ok\n"
	if len(problems) > 0 {
		code, text = 1, ""
		for _, p := range problems {
			text += "✗ " + p + "\n"
		}
		// every block of the worked example has at most one problem
		text += "1 problem(s)\n"
	}
	got := b55Run(t, repo, home, "task", "validate")
	if got.out != text || got.err != "" || got.code != code {
		t.Fatalf("task validate: code %d out %q err %q, want code %d out %q", got.code, got.out, got.err, code, text)
	}

	got = b55Run(t, repo, home, "--json", "task", "validate")
	var report map[string]any
	if err := json.Unmarshal([]byte(got.out), &report); err != nil {
		t.Fatalf("task validate --json: %v in %q (stderr %q)", err, got.out, got.err)
	}
	listed := []any{}
	for _, p := range problems {
		listed = append(listed, p)
	}
	want := map[string]any{"ok": len(problems) == 0, "problems": listed, "warnings": []any{}}
	if !reflect.DeepEqual(report, want) || got.err != "" || got.code != code {
		t.Fatalf("task validate --json: code %d %q err %q, want code %d %v", got.code, got.out, got.err, code, want)
	}
}

func TestB55WorkedExample(t *testing.T) {
	mixed := []string{"macos", "windows"}
	shape := "gate shape rejected: T1  .vloop/state/gates/T1/common.ps1 calls sh, which is not on every platform in platforms (" +
		config.FormatPlatforms(mixed) + "); use a pwsh cmdlet or the project's own toolchain"
	stray := ".vloop/state/gates/T9 is a gate folder for T9, which is not a task of the plan"

	repo, home := b55Repo(t, mixed)
	b55Validate(t, repo, home, shape)

	b55Write(t, repo, ".vloop/state/gates/T1/common.ps1", "Write-Output hi\n")
	b55Validate(t, repo, home)

	b55Write(t, repo, ".vloop/state/gates/T9/gate.ps1", "Write-Output hi\n")
	b55Validate(t, repo, home, stray)

	repo, home = b55Repo(t, []string{"macos"})
	b55Validate(t, repo, home)

	// a structure problem is reported alone
	repo, home = b55Repo(t, mixed, "T7")
	b55Validate(t, repo, home, "T1 depends on T7, which does not exist")
}
