// The B55 gate harness: one program that plays two parts, chosen by the name
// it runs under.
//
//   - vloop: the vloop command tree of this checkout (the binary's entry
//     point, as cmd/vloop calls it).
//   - anything else: the oracle. Its arguments name the scenarios to run; each
//     builds its repositories in a temporary directory, and the oracle exits 1
//     when a scenario fails.
//
// The scenarios are the worked example of docs/briefs/
// B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief.md, block by
// block (v1), the driver's own lines for a plan with several shape problems
// (parity), the help text and the regenerated commands reference (help), and
// the verbatim sentences of S1 and G1 (s1). Nothing is written inside this
// repository; no agent and no network are reached.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mvelosop/vloop/internal/cli"
	"github.com/mvelosop/vloop/internal/config"
	"github.com/mvelosop/vloop/internal/driver"
	"github.com/mvelosop/vloop/internal/state"
)

func main() {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
	if name == "vloop" {
		os.Exit(cli.Execute(cli.Build{Version: "0.0.0", Commit: "gate"}, os.Args[1:], os.Stdout, os.Stderr))
	}
	os.Exit(oracle(os.Args[1:]))
}

var (
	self     string
	repoRoot string
	failures []string
	current  string
)

func fail(format string, a ...any) {
	failures = append(failures, current+": "+fmt.Sprintf(format, a...))
}

var scenarios = map[string]func(){
	"v1":     scenarioV1,
	"parity": scenarioParity,
	"help":   scenarioHelp,
	"s1":     scenarioS1,
}

func oracle(names []string) int {
	var err error
	if self, err = os.Executable(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if repoRoot, err = os.Getwd(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "name the scenarios to run")
		return 1
	}
	for _, name := range names {
		run, ok := scenarios[name]
		if !ok {
			fmt.Fprintln(os.Stderr, "unknown scenario", name)
			return 1
		}
		before := len(failures)
		current = name
		func() {
			defer func() {
				if r := recover(); r != nil {
					fail("panic: %v", r)
				}
			}()
			run()
		}()
		if len(failures) == before {
			fmt.Printf("ok   %s\n", name)
		} else {
			fmt.Printf("FAIL %s\n", name)
		}
	}
	for _, f := range failures {
		fmt.Println("  - " + f)
	}
	if len(failures) > 0 {
		return 1
	}
	return 0
}

// ---------------------------------------------------------------- fixtures

type fixture struct{ temp, home, work string }

func newFixture(platforms []string) *fixture {
	temp, err := os.MkdirTemp("", "vloop-b55-")
	must(err)
	if real, err := filepath.EvalSymlinks(temp); err == nil {
		temp = real
	}
	f := &fixture{temp: temp, home: filepath.Join(temp, "home"), work: filepath.Join(temp, "work")}
	must(os.MkdirAll(f.home, 0o755))
	must(os.MkdirAll(f.work, 0o755))
	git(f.work, "init", "-q")
	quoted := make([]string, len(platforms))
	for i, p := range platforms {
		quoted[i] = `"` + p + `"`
	}
	write(filepath.Join(f.work, ".vloop", "config.toml"),
		"shell = \"pwsh\"\nplatforms = ["+strings.Join(quoted, ", ")+"]\n\n[[check]]\n  name = \"go\"\n  paths = [\"**\"]\n  run = \"go version\"\n")
	return f
}

func (f *fixture) cleanup() { _ = os.RemoveAll(f.temp) }

type task struct {
	id, verify string
	dependsOn  []string
}

// plan writes .vloop/state/state.json holding the tasks given; every other
// field is a valid state/v2 value.
func (f *fixture) plan(tasks ...task) {
	type jtask struct {
		ID         string   `json:"id"`
		Title      string   `json:"title"`
		Goal       string   `json:"goal"`
		Kind       string   `json:"kind"`
		Fixtures   string   `json:"fixtures"`
		References []any    `json:"references"`
		DependsOn  []string `json:"depends_on"`
		Acceptance []string `json:"acceptance"`
		Verify     string   `json:"verify"`
		Status     string   `json:"status"`
		Attempts   int      `json:"attempts"`
		Notes      string   `json:"notes"`
	}
	var ts []jtask
	for _, t := range tasks {
		deps := t.dependsOn
		if deps == nil {
			deps = []string{}
		}
		ts = append(ts, jtask{
			ID: t.id, Title: "Do " + t.id, Goal: "A goal. It has two sentences.", Kind: "feature",
			References: []any{}, DependsOn: deps, Acceptance: []string{"It works."},
			Verify: t.verify, Status: "pending",
		})
	}
	doc := map[string]any{
		"schema": "state/v2", "run_id": "", "brief": "",
		"base":   "3f9c2ab41d7e5c0a8b6f1e2d3c4b5a69788796a5",
		"branch": "", "status": "planning", "iteration": 0,
		"created": "2026-12-10T20:00:00Z", "updated": "2026-12-10T20:00:00Z",
		"shell": "pwsh", "checks": []any{}, "gate_scratch": []any{},
		"gate_review": map[string]any{"rounds": 0, "verdict": ""},
		"tasks":       ts,
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	must(err)
	write(filepath.Join(f.work, ".vloop", "state", "state.json"), string(raw)+"\n")
}

func (f *fixture) gateFile(id, name, content string) {
	write(filepath.Join(f.work, filepath.FromSlash(state.GateFolder(id)), name), content)
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func (f *fixture) vloop() string {
	path := filepath.Join(f.temp, "bin", exeName("vloop"))
	if _, err := os.Stat(path); err != nil {
		must(os.MkdirAll(filepath.Dir(path), 0o755))
		raw, err := os.ReadFile(self)
		must(err)
		must(os.WriteFile(path, raw, 0o755))
	}
	return path
}

func (f *fixture) environ() []string {
	var env []string
	drop := map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if drop[up] || strings.HasPrefix(up, "VLOOP_") {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "HOME="+f.home, "USERPROFILE="+f.home)
}

type result struct {
	out, err string
	code     int
}

func (f *fixture) run(args ...string) result {
	cmd := exec.Command(f.vloop(), args...)
	cmd.Dir = f.work
	cmd.Env = f.environ()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			fail("running vloop %s: %v", strings.Join(args, " "), err)
			return result{code: -1}
		}
		code = exitErr.ExitCode()
	}
	return result{out: norm(stdout.String()), err: norm(stderr.String()), code: code}
}

func norm(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func write(path, content string) {
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	must(os.WriteFile(path, []byte(content), 0o644))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func git(dir string, args ...string) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("git %s: %v: %s", strings.Join(args, " "), err, out))
	}
}

// ---------------------------------------------------------------- assertions

type report struct {
	OK       *bool     `json:"ok"`
	Problems *[]string `json:"problems"`
	Warnings *[]string `json:"warnings"`
}

// expectText asserts the whole stdout of `vloop task validate` and its exit code.
func expectText(label string, r result, code int, lines ...string) {
	want := strings.Join(lines, "\n") + "\n"
	if r.out != want {
		fail("%s: vloop task validate printed\n%s\n    want\n%s", label, indent(r.out), indent(want))
	}
	if r.code != code {
		fail("%s: vloop task validate exited %d, want %d", label, r.code, code)
	}
}

// expectJSON asserts `vloop task validate --json`: ok, the problems exactly,
// the warnings exactly, and the exit code.
func expectJSON(label string, r result, code int, problems, warnings []string) {
	if r.code != code {
		fail("%s: vloop task validate --json exited %d, want %d", label, r.code, code)
	}
	var rep report
	if err := json.Unmarshal([]byte(r.out), &rep); err != nil {
		fail("%s: vloop task validate --json printed no JSON object (%v):\n%s", label, err, indent(r.out))
		return
	}
	if rep.OK == nil || rep.Problems == nil || rep.Warnings == nil {
		fail("%s: --json lacks ok, problems or warnings (or one is null):\n%s", label, indent(r.out))
		return
	}
	if *rep.OK != (len(problems) == 0) {
		fail("%s: --json ok is %v, want %v", label, *rep.OK, len(problems) == 0)
	}
	if !equal(*rep.Problems, problems) {
		fail("%s: --json problems are %q, want %q", label, *rep.Problems, problems)
	}
	if !equal(*rep.Warnings, warnings) {
		fail("%s: --json warnings are %q, want %q", label, *rep.Warnings, warnings)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func indent(s string) string {
	return "      | " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n      | ")
}

const cleanVerify = "pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1"

func shapeLine(id, file, command string, platforms []string) string {
	return "gate shape rejected: " + id + "  " + file + " calls " + command +
		", which is not on every platform in platforms (" + config.FormatPlatforms(platforms) +
		"); use a pwsh cmdlet or the project's own toolchain"
}

func strayLine(id string) string {
	return ".vloop/state/gates/" + id + " is a gate folder for " + id + ", which is not a task of the plan"
}

// ---------------------------------------------------------------- scenarios

// scenarioV1 is the worked example, block by block.
func scenarioV1() {
	mixed := []string{"macos", "windows"}

	// common.ps1 calling sh, on a mixed team: one shape problem, text and JSON.
	func() {
		f := newFixture(mixed)
		defer f.cleanup()
		f.plan(task{id: "T1", verify: cleanVerify})
		f.gateFile("T1", "gate.ps1", ". (Join-Path $PSScriptRoot \"common.ps1\")\n")
		f.gateFile("T1", "common.ps1", "sh -c \"echo hi\"\n")
		line := shapeLine("T1", ".vloop/state/gates/T1/common.ps1", "sh", mixed)
		expectText("common.ps1 calling sh", f.run("task", "validate"), 1, "✗ "+line, "1 problem(s)")
		expectJSON("common.ps1 calling sh", f.run("--json", "task", "validate"), 1, []string{line}, []string{})

		// The same helper made portable: plan ok.
		f.gateFile("T1", "common.ps1", "Write-Output hi\n")
		expectText("common.ps1 holding Write-Output hi", f.run("task", "validate"), 0, "plan ok")
		expectJSON("common.ps1 holding Write-Output hi", f.run("--json", "task", "validate"), 0, []string{}, []string{})

		// A gate folder for no task of the plan.
		f.gateFile("T9", "gate.ps1", "Write-Output hi\n")
		expectText("a stray folder T9", f.run("task", "validate"), 1, "✗ "+strayLine("T9"), "1 problem(s)")
		expectJSON("a stray folder T9", f.run("--json", "task", "validate"), 1, []string{strayLine("T9")}, []string{})
	}()

	// One platform: the helper calling sh is no problem.
	func() {
		f := newFixture([]string{"macos"})
		defer f.cleanup()
		f.plan(task{id: "T1", verify: cleanVerify})
		f.gateFile("T1", "gate.ps1", ". (Join-Path $PSScriptRoot \"common.ps1\")\n")
		f.gateFile("T1", "common.ps1", "sh -c \"echo hi\"\n")
		expectText("platforms = [macos], common.ps1 calling sh", f.run("task", "validate"), 0, "plan ok")
		expectJSON("platforms = [macos], common.ps1 calling sh", f.run("--json", "task", "validate"), 0, []string{}, []string{})
	}()

	// A structure problem hides the shape checks, as today.
	func() {
		f := newFixture(mixed)
		defer f.cleanup()
		f.plan(task{id: "T1", verify: cleanVerify, dependsOn: []string{"T7"}})
		f.gateFile("T1", "gate.ps1", ". (Join-Path $PSScriptRoot \"common.ps1\")\n")
		f.gateFile("T1", "common.ps1", "sh -c \"echo hi\"\n")
		f.gateFile("T9", "gate.ps1", "Write-Output hi\n")
		structure := "T1 depends on T7, which does not exist"
		expectText("a structure problem and common.ps1 calling sh", f.run("task", "validate"), 1, "✗ "+structure, "1 problem(s)")
		expectJSON("a structure problem and common.ps1 calling sh", f.run("--json", "task", "validate"), 1, []string{structure}, []string{})
	}()
}

// scenarioParity: a plan with several shape problems and two stray folders
// gets exactly the driver's lines, in the driver's order — GateShapeProblems
// word for word, then the stray folders — and a copied helper is a problem in
// every folder that holds it.
func scenarioParity() {
	mixed := []string{"windows", "macos"}
	f := newFixture(mixed)
	defer f.cleanup()
	f.plan(
		task{id: "T1", verify: "pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1"},
		task{id: "T2", verify: "grep -q ok out.txt", dependsOn: []string{"T1"}},
		task{id: "T3", verify: "git diff main -- internal", dependsOn: []string{"T2"}},
	)
	for _, id := range []string{"T1", "T2"} {
		f.gateFile(id, "gate.ps1", ". (Join-Path $PSScriptRoot \"common.ps1\")\n")
		f.gateFile(id, "common.ps1", "Write-Output start\nbash -c \"echo hi\"\n")
	}
	f.gateFile("T8", "note.txt", "left behind\n")
	f.gateFile("T9", "gate.ps1", "Write-Output hi\n")

	raw, err := os.ReadFile(filepath.Join(f.work, ".vloop", "state", "state.json"))
	must(err)
	var p state.Plan
	must(json.Unmarshal(raw, &p))
	want := driver.GateShapeProblems(f.work, &p)
	if len(want) < 4 {
		fail("the fixture should give at least four shape lines, the driver gives %q", want)
	}
	for _, id := range []string{"T1", "T2"} {
		l := shapeLine(id, ".vloop/state/gates/"+id+"/common.ps1", "bash", mixed)
		found := false
		for _, w := range want {
			found = found || w == l
		}
		if !found {
			fail("the driver's lines %q lack the copied helper's line %q", want, l)
		}
	}
	want = append(want, strayLine("T8"), strayLine("T9"))

	lines := make([]string, 0, len(want)+1)
	for _, w := range want {
		lines = append(lines, "✗ "+w)
	}
	lines = append(lines, fmt.Sprintf("%d problem(s)", len(want)))
	expectText("several shape problems and two stray folders", f.run("task", "validate"), 1, lines...)
	expectJSON("several shape problems and two stray folders", f.run("--json", "task", "validate"), 1, want, []string{})
}

const shortHelp = "Check the plan's structure and its gates' shape"

// scenarioHelp: the short help, in `vloop task --help` and the regenerated
// commands reference.
func scenarioHelp() {
	f := newFixture([]string{"macos"})
	defer f.cleanup()
	r := f.run("task", "--help")
	found := false
	for _, l := range strings.Split(r.out, "\n") {
		fields := strings.Fields(l)
		if len(fields) > 0 && fields[0] == "validate" {
			found = true
			if got := strings.Join(fields[1:], " "); got != shortHelp {
				fail("vloop task --help lists validate as %q, want %q", got, shortHelp)
			}
		}
	}
	if !found {
		fail("vloop task --help lists no validate command:\n%s", indent(r.out))
	}

	raw, err := os.ReadFile(filepath.Join(repoRoot, "docs", "guide", "commands.md"))
	if err != nil {
		fail("reading docs/guide/commands.md: %v", err)
		return
	}
	page := norm(string(raw))
	if page != cli.CommandsReference() {
		fail("docs/guide/commands.md is not the regenerated commands reference")
	}
	lines := strings.Split(page, "\n")
	section := false
	for i, l := range lines {
		if l == "## vloop task validate" {
			section = true
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
				j++
			}
			if j >= len(lines) || lines[j] != shortHelp {
				fail("docs/guide/commands.md's vloop task validate section does not open with %q", shortHelp)
			}
		}
	}
	if !section {
		fail("docs/guide/commands.md has no ## vloop task validate section")
	}
}

// squash collapses every run of white space to one space, so a sentence is
// found however the markdown wraps it.
func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

// scenarioS1: the verbatim sentences of S1 and G1, in their files.
func scenarioS1() {
	read := func(rel string) string {
		raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			fail("reading %s: %v", rel, err)
			return ""
		}
		return squash(norm(string(raw)))
	}

	skill := read("plugin/skills/plan/SKILL.md")
	rule := "never an M3 listed command. The rule covers every .ps1 file in the gate folder, a helper the gates share included: the driver checks each one and refuses the whole plan if one calls an M3 listed command."
	if !strings.Contains(skill, rule) {
		fail("plugin/skills/plan/SKILL.md: the sentence on helper scripts does not follow \"never an M3 listed command.\" verbatim")
	}
	step := "2. `vloop task validate` passes. It runs the gate-shape and stray-folder checks the driver applies when it accepts the plan; fix every problem it reports."
	if !strings.Contains(skill, step) {
		fail("plugin/skills/plan/SKILL.md: \"Before you finish\" step 2 is not the brief's sentence verbatim")
	} else if strings.Count(skill, "2. `vloop task validate` passes.") != 1 {
		fail("plugin/skills/plan/SKILL.md: step 2 appears more than once")
	}

	concepts := read("docs/guide/concepts.md")
	sentence := "refuse a result whose structure fails `vloop task validate`; the command also runs the gate-shape and stray-folder checks the driver applies when it accepts a plan."
	if !strings.Contains(concepts, sentence) {
		fail("docs/guide/concepts.md: the sentence naming vloop task validate is not the brief's verbatim")
	}
	if strings.Contains(concepts, "refuse a result that fails `vloop task validate`.") {
		fail("docs/guide/concepts.md still says \"refuse a result that fails `vloop task validate`.\"")
	}
}
