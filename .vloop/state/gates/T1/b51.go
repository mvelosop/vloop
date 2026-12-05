// The B51 gate harness: one program that plays three parts, chosen by the name
// it runs under.
//
//   - claude: a stub agent. It answers --version and plugin list, and plays the
//     plan and gate-review sessions as the FAKE_* environment tells it, after
//     recording what the plan session sees (FAKE_DIR/plan-<n>.json).
//   - vloop: the vloop command tree of this checkout.
//   - anything else: the oracle. Its arguments name the scenarios to run; it
//     builds every case in a temporary directory, with a bare repository as
//     origin, and exits 1 when a scenario fails.
//
// The scenarios are the brief's worked example (docs/briefs/
// B20261205-0915-b51-i209-plan-start-and-merge.loop-brief.md), one per block,
// plus the texts of V3, the paragraph of V5 and the documents of V5, V6 and V7.
// Nothing is written inside this repository; no real agent and no network is
// reached.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mvelosop/vloop/internal/cli"
)

const (
	runID     = "B20990101-0000-b"
	briefPath = "docs/briefs/B20990101-0000-b.loop-brief.md"
	oldBrief  = "docs/briefs/A.loop-brief.md"
	gateVer   = "1.0.0"
)

func main() {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	switch name {
	case "claude":
		os.Exit(stub(os.Args[1:]))
	case "vloop":
		v := os.Getenv("VLOOP_GATE_VERSION")
		if v == "" {
			v = gateVer
		}
		os.Exit(cli.Execute(cli.Build{Version: v, Commit: "gate"}, os.Args[1:], os.Stdout, os.Stderr))
	default:
		os.Exit(oracle(os.Args[1:]))
	}
}

// ---------------------------------------------------------------- the stub

func stub(args []string) int {
	dir := os.Getenv("FAKE_DIR")
	appendLine(filepath.Join(dir, "calls.log"), strings.Join(args, " "))
	if len(args) > 0 && args[0] == "--version" {
		fmt.Println("2.0.0 (Claude Code)")
		return 0
	}
	if len(args) > 0 && args[0] == "plugin" {
		fmt.Printf(`[{"id":"vloop@vloop","version":"%s","enabled":true}]`+"\n", gateVer)
		return 0
	}
	prompt, model := "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-p":
			if i+1 < len(args) {
				prompt = args[i+1]
				i++
			}
		case "--model":
			if i+1 < len(args) {
				model = args[i+1]
				i++
			}
		}
	}
	cmd, _, _ := strings.Cut(prompt, " ")
	exit := 0
	switch cmd {
	case "/vloop:plan":
		n := bump(filepath.Join(dir, "count.plan"))
		observe(filepath.Join(dir, fmt.Sprintf("plan-%d.json", n)))
		for _, g := range splitNonEmpty(os.Getenv("FAKE_PLAN_GIT"), ";") {
			_, _ = runIn(".", nil, "git", strings.Fields(g)...)
		}
		switch os.Getenv("FAKE_PLAN") {
		case "keep":
		case "remove":
			_ = os.Remove(filepath.FromSlash(".vloop/state/state.json"))
		case "fail":
			exit = 3
		default:
			writePlan()
		}
	case "/vloop:gate-review":
		bump(filepath.Join(dir, "count.gate-review"))
		switch os.Getenv("FAKE_GATE_REVIEW") {
		case "fail":
			exit = 3
		case "sleep":
			time.Sleep(3 * time.Minute)
		default:
			_ = os.MkdirAll(filepath.FromSlash(".vloop/tmp"), 0o755)
			_ = os.WriteFile(filepath.FromSlash(".vloop/tmp/gate-verdict.json"),
				[]byte(`{"schema":"gate-verdict/v2","verdict":"PASS","tasks":[],"notes":"none"}`+"\n"), 0o644)
		}
	default:
		fmt.Fprintln(os.Stderr, "stub claude: unrecognised prompt: "+prompt)
		return 64
	}
	fmt.Printf(`{"type":"result","subtype":"success","is_error":%t,"duration_ms":1000,"num_turns":3,"total_cost_usd":0.1,"session_id":"stub","permission_denials":[],"modelUsage":{"%s":{"costUSD":0.1}}}`+"\n", exit != 0, model)
	return exit
}

// observe records what the plan session sees when it starts.
func observe(path string) {
	o := map[string]any{}
	o["head_subject"], _ = runIn(".", nil, "git", "log", "-1", "--format=%s")
	o["head"], _ = runIn(".", nil, "git", "rev-parse", "HEAD")
	o["head_parent"], _ = runIn(".", nil, "git", "rev-parse", "HEAD^")
	o["branch"], _ = runIn(".", nil, "git", "rev-parse", "--abbrev-ref", "HEAD")
	paths, _ := runIn(".", nil, "git", "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")
	o["head_paths"] = splitNonEmpty(paths, "\n")
	o["plan_md"] = exists(".vloop/state/plan.md")
	o["gates"] = exists(".vloop/state/gates")
	if raw, err := os.ReadFile(filepath.FromSlash(".vloop/state/state.json")); err == nil {
		o["state"] = string(raw)
	}
	vloop := os.Getenv("FAKE_VLOOP")
	for _, c := range [][]string{{"status"}, {"status", "--json"}, {"doctor", "--json"}, {"task", "validate"}} {
		out, code := runSplit(vloop, c...)
		o[strings.Join(c, " ")] = map[string]any{"out": out, "code": code}
	}
	raw, _ := json.MarshalIndent(o, "", "  ")
	_ = os.WriteFile(path, raw, 0o644)
}

// writePlan writes a two-task plan whose gates fail on the base.
func writePlan() {
	head, _ := runIn(".", nil, "git", "rev-parse", "HEAD")
	now := time.Now().UTC().Format(time.RFC3339)
	task := func(id string) map[string]any {
		return map[string]any{
			"id": id, "title": "Do " + id, "goal": "A goal. It has two sentences.", "kind": "feature",
			"fixtures": "", "references": []any{}, "depends_on": []any{},
			"acceptance": []string{"It is done"}, "verify": "exit 1",
			"status": "pending", "attempts": 0, "notes": "",
		}
	}
	plan := map[string]any{
		"schema": "state/v2", "run_id": "", "brief": "", "base": head, "branch": "",
		"status": "planning", "iteration": 0, "created": now, "updated": now, "shell": "pwsh",
		"checks": []any{}, "gate_scratch": []any{}, "gate_review": map[string]any{"rounds": 0, "verdict": ""},
		"tasks": []any{task("T1"), task("T2")},
	}
	raw, _ := json.MarshalIndent(plan, "", "  ")
	_ = os.MkdirAll(filepath.FromSlash(".vloop/state"), 0o755)
	_ = os.WriteFile(filepath.FromSlash(".vloop/state/state.json"), append(raw, '\n'), 0o644)
}

func bump(path string) int {
	raw, _ := os.ReadFile(path)
	n, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	n++
	_ = os.WriteFile(path, []byte(strconv.Itoa(n)), 0o644)
	return n
}

func appendLine(path, line string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		fmt.Fprintln(f, line)
		_ = f.Close()
	}
}

func exists(rel string) bool {
	_, err := os.Stat(filepath.FromSlash(rel))
	return err == nil
}

func splitNonEmpty(s, sep string) []string {
	var out []string
	for _, p := range strings.Split(s, sep) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// runIn runs a command in dir and returns its trimmed stdout.
func runIn(dir string, env []string, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	if env != nil {
		c.Env = env
	}
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return strings.TrimSpace(string(out)), fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), nil
}

func runSplit(name string, args ...string) (string, int) {
	c := exec.Command(name, args...)
	var o bytes.Buffer
	c.Stdout = &o
	c.Stderr = &o
	code := 0
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			code = -1
		}
	}
	return strings.TrimRight(strings.ReplaceAll(o.String(), "\r\n", "\n"), "\n"), code
}

// ---------------------------------------------------------------- the oracle

type harness struct {
	temp, bin, vloop, gitDir, pwshDir string
	repoRoot                          string
}

type result struct {
	out, err string
	code     int
}

type failure struct{ msg string }

// fail stops the scenario.
func fail(format string, a ...any) { panic(failure{fmt.Sprintf(format, a...)}) }

func need(cond bool, format string, a ...any) {
	if !cond {
		fail(format, a...)
	}
}

func equal(actual, expected any, what string) {
	if fmt.Sprint(actual) != fmt.Sprint(expected) {
		fail("%s\nexpected: <%v>\nactual:   <%v>", what, expected, actual)
	}
}

var scenarios = map[string]func(h *harness){
	"start":           scenarioStart,
	"base-check-halt": scenarioBaseCheckHalt,
	"no-plan-halt":    scenarioNoPlanHalt,
	"acceptance-halt": scenarioAcceptanceHalt,
	"exit9":           scenarioExit9,
	"push":            scenarioPush,
	"guard":           scenarioGuard,
	"status-doctor":   scenarioStatusDoctor,
	"section":         scenarioSection,
	"docs":            scenarioDocs,
}

// withV3 makes the run scenarios assert V3's texts too: what status and doctor
// print for the empty plan. Only the close gate passes --v3; V3 is its own task.
var withV3 bool

func oracle(args []string) int {
	var names []string
	for _, a := range args {
		if a == "--v3" {
			withV3 = true
		} else {
			names = append(names, a)
		}
	}
	if len(names) == 0 {
		for n := range scenarios {
			names = append(names, n)
		}
		sort.Strings(names)
	}
	h, err := newHarness()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate harness:", err)
		return 2
	}
	defer os.RemoveAll(h.temp)
	var mu sync.Mutex
	var wg sync.WaitGroup
	failed := map[string]string{}
	for _, n := range names {
		f, ok := scenarios[n]
		if !ok {
			fmt.Fprintln(os.Stderr, "gate harness: no scenario", n)
			return 2
		}
		wg.Add(1)
		go func(n string, f func(*harness)) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					msg := fmt.Sprint(r)
					if ff, ok := r.(failure); ok {
						msg = ff.msg
					}
					mu.Lock()
					failed[n] = msg
					mu.Unlock()
				}
			}()
			f(h)
		}(n, f)
	}
	wg.Wait()
	sort.Strings(names)
	for _, n := range names {
		if msg, ok := failed[n]; ok {
			fmt.Printf("FAIL %s: %s\n", n, msg)
		} else {
			fmt.Printf("ok   %s\n", n)
		}
	}
	if len(failed) > 0 {
		return 1
	}
	return 0
}

func newHarness() (*harness, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	temp, err := os.MkdirTemp("", "vloop-b51-gate-")
	if err != nil {
		return nil, err
	}
	if r, err := filepath.EvalSymlinks(temp); err == nil {
		temp = r
	}
	h := &harness{temp: temp, bin: filepath.Join(temp, "bin")}
	h.repoRoot, _ = os.Getwd()
	if err := os.MkdirAll(h.bin, 0o755); err != nil {
		return nil, err
	}
	sfx := ""
	if runtime.GOOS == "windows" {
		sfx = ".exe"
	}
	raw, err := os.ReadFile(self)
	if err != nil {
		return nil, err
	}
	for _, n := range []string{"claude", "vloop"} {
		if err := os.WriteFile(filepath.Join(h.bin, n+sfx), raw, 0o755); err != nil {
			return nil, err
		}
	}
	h.vloop = filepath.Join(h.bin, "vloop"+sfx)
	git, err := exec.LookPath("git")
	if err != nil {
		return nil, err
	}
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		return nil, err
	}
	h.gitDir, h.pwshDir = filepath.Dir(git), filepath.Dir(pwsh)
	return h, nil
}

// kase is one repository of a scenario: the run's repository, its bare origin,
// a home and the stub's folder.
type kase struct {
	h                     *harness
	dir, repo, home, fake string
	origin                string
}

var caseCount int
var caseMu sync.Mutex

func (h *harness) newDir() string {
	caseMu.Lock()
	caseCount++
	d := filepath.Join(h.temp, fmt.Sprintf("case-%d", caseCount))
	caseMu.Unlock()
	for _, s := range []string{"repo", "home", "fake"} {
		if err := os.MkdirAll(filepath.Join(d, s), 0o755); err != nil {
			fail("%v", err)
		}
	}
	return d
}

// env is the environment of every command a case runs: the stub first on PATH,
// then git and pwsh; a home of its own; nothing of the machine's vloop, git or
// agent settings.
func (c *kase) env(extra ...string) []string {
	var env []string
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		u := strings.ToUpper(k)
		if strings.HasPrefix(u, "VLOOP_") || strings.HasPrefix(u, "GIT_") || strings.HasPrefix(u, "CLAUDE") ||
			strings.HasPrefix(u, "COPILOT") || strings.HasPrefix(u, "FAKE_") || u == "GH_TOKEN" || u == "GITHUB_TOKEN" ||
			u == "PATH" || u == "HOME" || u == "USERPROFILE" || u == "XDG_CONFIG_HOME" || u == "APPDATA" || u == "LOCALAPPDATA" {
			continue
		}
		env = append(env, e)
	}
	sep := string(os.PathListSeparator)
	env = append(env,
		"PATH="+c.h.bin+sep+c.h.gitDir+sep+c.h.pwshDir,
		"HOME="+c.home, "USERPROFILE="+c.home, "XDG_CONFIG_HOME="+filepath.Join(c.home, ".config"),
		"APPDATA="+filepath.Join(c.home, "AppData", "Roaming"), "LOCALAPPDATA="+filepath.Join(c.home, "AppData", "Local"),
		"GIT_CONFIG_GLOBAL="+filepath.Join(c.home, "gitconfig"), "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0",
		"FAKE_DIR="+c.fake, "FAKE_VLOOP="+c.h.vloop, "VLOOP_GATE_VERSION="+gateVer,
		"VLOOP_COPILOT_API_URL=http://127.0.0.1:9", "VLOOP_GITHUB_API_URL=http://127.0.0.1:9")
	return append(env, extra...)
}

func (c *kase) git(args ...string) string {
	out, err := runIn(c.repo, c.env(), "git", args...)
	if err != nil {
		fail("%v", err)
	}
	return out
}

// gitTry runs git and reports whether it succeeded.
func (c *kase) gitTry(args ...string) (string, bool) {
	out, err := runIn(c.repo, c.env(), "git", args...)
	return out, err == nil
}

func (c *kase) vloop(extra []string, args ...string) result {
	cmd := exec.Command(c.h.vloop, args...)
	cmd.Dir = c.repo
	cmd.Env = c.env(extra...)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			fail("vloop %v: %v", args, err)
		}
		code = ee.ExitCode()
	}
	norm := func(s string) string { return strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n") }
	return result{norm(o.String()), norm(e.String()), code}
}

func (c *kase) write(rel, content string) {
	p := filepath.Join(c.repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		fail("%v", err)
	}
}

func (c *kase) read(rel string) (string, bool) {
	raw, err := os.ReadFile(filepath.Join(c.repo, filepath.FromSlash(rel)))
	return strings.ReplaceAll(string(raw), "\r\n", "\n"), err == nil
}

func configText(check string) string {
	return "shell = \"pwsh\"\n\n[[check]]\nname = \"all\"\npaths = [\"**\"]\nrun = \"" + check + "\"\n"
}

func briefText(status string) string {
	return strings.Join([]string{
		"---", "name: B20990101-0000-b.loop-brief", "description: Build a demo", "kind: brief", "status: " + status,
		"created: 2099-01-01", "seeds: A run that builds a demo", "depends-on: []", "---",
		"# Brief", "", "## What it is", "", "A thing.", "",
		"## Why this shape, and what was rejected", "", "Because.", "",
		"## Binding references", "", "- `docs/x.md` — the error contract", "",
		"## Behaviour contract", "", "An unknown id exits 1.", "",
		"## Worked example", "", "```", "$ demo", "ok", "```", "",
		"## Out of scope", "", "- one", "- two", "",
		"## Constraints", "", "- Go.", "",
		"## Shape", "", "2 to 3 tasks.", "",
	}, "\n")
}

// oldPlan is brief A's accepted, complete plan: two tasks, both done.
func oldPlan() string {
	task := func(id string) map[string]any {
		return map[string]any{
			"id": id, "title": "Old " + id, "goal": "An old goal. Done long ago.", "kind": "feature",
			"fixtures": "", "references": []any{}, "depends_on": []any{},
			"acceptance": []string{"It was done"}, "verify": "exit 0",
			"status": "done", "attempts": 1, "notes": "",
		}
	}
	plan := map[string]any{
		"schema": "state/v2", "run_id": "A", "brief": oldBrief, "base": "0000000000000000000000000000000000000000",
		"branch": "A", "status": "complete", "iteration": 2, "created": "2098-01-01T00:00:00Z", "updated": "2098-01-02T00:00:00Z",
		"shell": "pwsh", "checks": []any{}, "gate_scratch": []any{}, "gate_review": map[string]any{"rounds": 1, "verdict": "PASS"},
		"tasks": []any{task("T1"), task("T2")},
	}
	raw, _ := json.MarshalIndent(plan, "", "  ")
	return string(raw) + "\n"
}

// newCase is the worked example's harness: main holds brief A's complete plan
// and the ready brief B, one check running checkRun, a bare origin that has
// main, and a home that trusts the repository.
func (h *harness) newCase(checkRun string) *kase {
	d := h.newDir()
	c := &kase{h: h, dir: d, repo: filepath.Join(d, "repo"), home: filepath.Join(d, "home"), fake: filepath.Join(d, "fake"),
		origin: filepath.Join(d, "origin.git")}
	if err := os.WriteFile(filepath.Join(c.home, "gitconfig"), []byte("[user]\n\tname = gate\n\temail = gate@example.com\n"), 0o644); err != nil {
		fail("%v", err)
	}
	trust := map[string]any{}
	for _, k := range []string{c.repo, filepath.ToSlash(c.repo)} {
		trust[k] = map[string]any{"hasTrustDialogAccepted": true}
	}
	raw, _ := json.Marshal(map[string]any{"projects": trust})
	if err := os.WriteFile(filepath.Join(c.home, ".claude.json"), raw, 0o644); err != nil {
		fail("%v", err)
	}
	if _, err := runIn(d, c.env(), "git", "init", "-q", "--bare", c.origin); err != nil {
		fail("%v", err)
	}
	c.git("init", "-q", "-b", "main")
	if r := c.vloop(nil, "init"); r.code != 0 {
		fail("vloop init: %+v", r)
	}
	c.write(".vloop/config.toml", configText(checkRun))
	c.write("docs/x.md", "x\n")
	c.write(briefPath, briefText("ready"))
	c.write(".vloop/state/state.json", oldPlan())
	c.write(".vloop/state/plan.md", "# Plan — A\n")
	c.write(".vloop/state/gates/T1/gate.ps1", "exit 0\n")
	c.write(".vloop/state/gates/T2/gate.ps1", "exit 0\n")
	c.git("add", "-A")
	c.git("commit", "-q", "-m", "base: brief A's plan and brief B")
	c.git("remote", "add", "origin", c.origin)
	c.git("push", "-q", "origin", "main")
	return c
}

// seen is what the n-th plan session recorded when it started.
func (c *kase) seen(n int) map[string]any {
	raw, err := os.ReadFile(filepath.Join(c.fake, fmt.Sprintf("plan-%d.json", n)))
	if err != nil {
		fail("plan session %d did not run or recorded nothing: %v", n, err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(raw, &m); err != nil {
		fail("%v", err)
	}
	return m
}

func seenOut(m map[string]any, cmd string) (string, int) {
	v, _ := m[cmd].(map[string]any)
	out, _ := v["out"].(string)
	code, _ := v["code"].(float64)
	return out, int(code)
}

func (c *kase) count(phase string) int {
	raw, _ := os.ReadFile(filepath.Join(c.fake, "count."+phase))
	n, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	return n
}

func lines(s string) []string { return strings.Split(s, "\n") }

func hasLine(s, want string) bool {
	for _, l := range lines(s) {
		if l == want {
			return true
		}
	}
	return false
}

func lineIndex(s, want string) int {
	for i, l := range lines(s) {
		if l == want {
			return i
		}
	}
	return -1
}

func hasPrefixLine(s, prefix string) bool {
	for _, l := range lines(s) {
		if strings.HasPrefix(l, prefix) {
			return true
		}
	}
	return false
}

func (c *kase) subject() string { return c.git("log", "-1", "--format=%s") }

// branchSubjects are the subjects of the commits on HEAD that main lacks,
// oldest first.
func (c *kase) branchSubjects() []string {
	out := c.git("log", "--reverse", "--format=%s", "main..HEAD")
	return splitNonEmpty(out, "\n")
}

const (
	createdLine = "created and switched to branch " + runID
	resetLine   = "the plan A was for " + oldBrief + " — you asked for " + briefPath + ": resetting and planning fresh"
	startSubj   = "[vloop] start " + runID
	planSubj    = "[vloop] plan " + runID
	haltedSubj  = "[vloop] halted " + runID
	planningSt  = runID + " — planning · no tasks yet"
	haltedSt    = runID + " — halted · no tasks yet · vloop run plans it again"
	planningDoc = "✓ plan planning " + briefPath + " — no tasks yet"
	haltedDoc   = "! plan halted while planning " + briefPath + " — vloop run plans it again"
)

var symbols = map[string]string{"pass": "✓", "warning": "!", "problem": "✗", "n/a": "-"}

// doctorPlanRow is the plan row of a doctor --json document, as its text form
// prints it.
func doctorPlanRow(doc string) string {
	var d struct {
		Checks []struct {
			Name, Result, Message string
		} `json:"checks"`
	}
	if err := json.Unmarshal([]byte(doc), &d); err != nil {
		fail("doctor --json is not JSON: %v\n%s", err, doc)
	}
	var rows []string
	for _, ch := range d.Checks {
		if ch.Name == "plan" {
			l := symbols[ch.Result] + " plan"
			if ch.Message != "" {
				l += " " + ch.Message
			}
			rows = append(rows, l)
		}
	}
	need(len(rows) == 1, "doctor --json has %d plan rows:\n%s", len(rows), doc)
	return rows[0]
}

// emptyStatusJSON checks the shape of status --json for an empty plan.
func emptyStatusJSON(doc, status, what string) {
	var s map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(doc)), &s); err != nil {
		fail("%s: status --json is not JSON: %v\n%s", what, err, doc)
	}
	equal(s["run_id"], runID, what+": status --json run_id")
	equal(s["status"], status, what+": status --json status")
	equal(s["total"], 0, what+": status --json total")
	equal(s["done"], 0, what+": status --json done")
	tasks, ok := s["tasks"].([]any)
	need(ok && len(tasks) == 0, "%s: status --json tasks is not []: %s", what, doc)
}

// checkStatusAfterHalt asserts what status and doctor print for the empty plan
// a halt while planning left, with no run holding the lock.
func (c *kase) checkHaltedEmpty(what string) {
	need(c.git("rev-parse", "--abbrev-ref", "HEAD") == runID, "%s: HEAD is not on branch %s", what, runID)
	equal(c.subject(), haltedSubj, what+": the last commit's subject")
	st, _ := c.read(".vloop/state/state.json")
	var p map[string]any
	if err := json.Unmarshal([]byte(st), &p); err != nil {
		fail("%s: the committed plan is not JSON: %v", what, err)
	}
	equal(p["status"], "halted", what+": the plan's status")
	tasks, _ := p["tasks"].([]any)
	equal(len(tasks), 0, what+": the plan's tasks")
	equal(p["brief"], briefPath, what+": the plan's brief")
	equal(c.git("status", "--porcelain", "--", ".vloop/state"), "", what+": .vloop/state/ is committed")
	if withV3 {
		s := c.vloop(nil, "status")
		equal(s.code, 0, what+": vloop status exit code ("+s.err+")")
		equal(s.out, haltedSt, what+": vloop status")
		dj := c.vloop(nil, "doctor", "--json")
		equal(doctorPlanRow(dj.out), haltedDoc, what+": doctor's plan row")
		dt := c.vloop(nil, "doctor")
		need(hasLine(dt.out, haltedDoc), "%s: vloop doctor's text lacks the line %q:\n%s", what, haltedDoc, dt.out)
	}
}

// ---------------------------------------------------------------- scenarios

// [TestB51StartCommit]
func scenarioStart(h *harness) {
	c := h.newCase("exit 0")
	mainBefore := c.git("rev-parse", "main")
	r := c.vloop(nil, "run", "--plan-only", briefPath)
	equal(r.code, 0, "vloop run exit code (stderr: "+r.err+")")
	ci, ri := lineIndex(r.out, createdLine), lineIndex(r.out, resetLine)
	need(ci >= 0, "stdout lacks the line %q:\n%s", createdLine, r.out)
	need(ri > ci, "stdout lacks the line %q after the branch line:\n%s", resetLine, r.out)

	s := c.seen(1)
	equal(s["head_subject"], startSubj, "the plan session sees git log -1 --format=%s")
	if withV3 {
		st, _ := seenOut(s, "status")
		equal(lines(st)[0], planningSt, "the plan session sees vloop status's first line")
		need(len(lines(st)) == 2 && strings.HasPrefix(lines(st)[1], "running: plan"), "vloop status during planning prints one line and the running line:\n%s", st)
		dj, _ := seenOut(s, "doctor --json")
		equal(doctorPlanRow(dj), planningDoc, "the plan session sees doctor's plan row")
	}
	equal(s["plan_md"], false, "the plan session sees .vloop/state/plan.md")
	equal(s["gates"], false, "the plan session sees .vloop/state/gates/")
	for _, p := range s["head_paths"].([]any) {
		need(strings.HasPrefix(p.(string), ".vloop/state/"), "the start commit holds %s, outside .vloop/state/", p)
	}
	need(len(s["head_paths"].([]any)) > 0, "the start commit holds no path")
	raw, _ := s["state"].(string)
	var p map[string]any
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		fail("the plan session sees no state.json as JSON: %v\n%s", err, raw)
	}
	equal(p["schema"], "state/v2", "the empty plan's schema")
	equal(p["run_id"], runID, "the empty plan's run_id")
	equal(p["brief"], briefPath, "the empty plan's brief")
	equal(p["branch"], runID, "the empty plan's branch")
	equal(p["status"], "planning", "the empty plan's status")
	equal(p["iteration"], 0, "the empty plan's iteration")
	equal(p["shell"], "pwsh", "the empty plan's shell")
	equal(p["base"], s["head_parent"], "the empty plan's base (HEAD^, the commit the run started from)")
	equal(p["base"], mainBefore, "the empty plan's base (main)")
	tasks, ok := p["tasks"].([]any)
	need(ok && len(tasks) == 0, "the empty plan's tasks are not []")
	checks, _ := p["checks"].([]any)
	need(len(checks) == 1, "the empty plan's checks are not the config's one check: %v", p["checks"])
	gr, _ := p["gate_review"].(map[string]any)
	need(gr != nil && fmt.Sprint(gr["rounds"]) == "0" && gr["verdict"] == "", "the empty plan's gate_review: %v", p["gate_review"])
	for _, k := range []string{"created", "updated"} {
		v, _ := p[k].(string)
		t, err := time.Parse(time.RFC3339, v)
		need(err == nil && time.Since(t) < 10*time.Minute && time.Since(t) > -time.Minute, "the empty plan's %s is not now: %q", k, v)
	}
	vs, vcode := seenOut(s, "task validate")
	equal(vcode, 0, "vloop task validate on the empty plan exit code ("+vs+")")
	sj, _ := seenOut(s, "status --json")
	emptyStatusJSON(sj, "planning", "during planning")

	equal(c.subject(), planSubj, "the last commit's subject after the run")
	equal(strings.Join(c.branchSubjects(), " | "), startSubj+" | "+planSubj, "the commits on the branch")
	equal(c.git("rev-parse", "main"), mainBefore, "main has moved")
	equal(c.count("plan"), 1, "plan sessions")
}

// [TestB51BaseCheckHalt]
func scenarioBaseCheckHalt(h *harness) {
	c := h.newCase("exit 1")
	mainBefore := c.git("rev-parse", "main")
	r := c.vloop(nil, "run", "--plan-only", briefPath)
	equal(r.code, 1, "vloop run exit code (stdout: "+r.out+" stderr: "+r.err+")")
	need(hasLine(r.out, createdLine), "stdout lacks the line %q:\n%s", createdLine, r.out)
	need(hasPrefixLine(r.err, "vloop: check all fails on the base — fix it before planning: "), "stderr lacks the base-check halt:\n%s", r.err)
	equal(c.count("plan"), 0, "plan sessions")
	c.checkHaltedEmpty("after the base check failed")
	sj := c.vloop(nil, "status", "--json")
	emptyStatusJSON(sj.out, "halted", "after the halt")
	equal(c.git("rev-parse", "main"), mainBefore, "main has moved")

	// A draft brief is refused as a fresh plan of a draft brief is.
	c.write(briefPath, briefText("draft"))
	c.git("commit", "-q", "-am", "draft again")
	want := h.draftRefusal()
	r = c.vloop(nil, "run", "--plan-only")
	equal(r.code, 1, "vloop run on a draft brief exit code (stderr: "+r.err+")")
	equal(r.err, want, "vloop run on a draft brief: stderr")
	equal(c.count("plan"), 0, "plan sessions after the draft refusal")

	// Ready again, the check fixed: planned again from the start.
	c.write(briefPath, briefText("ready"))
	c.write(".vloop/config.toml", configText("exit 0"))
	c.git("commit", "-q", "-am", "ready, and the check fixed")
	r = c.vloop(nil, "run", "--plan-only")
	equal(r.code, 0, "vloop run on the started plan exit code (stdout: "+r.out+" stderr: "+r.err+")")
	equal(c.count("plan"), 1, "plan sessions when the started plan is planned again")
	equal(c.subject(), planSubj, "the last commit's subject")
	starts := 0
	for _, s := range c.branchSubjects() {
		if s == startSubj {
			starts++
		}
	}
	equal(starts, 1, "start commits on the branch")
	need(!strings.Contains(r.out, "resuming acceptance"), "the started plan resumed acceptance:\n%s", r.out)
}

// draftRefusal is what vloop run prints for a fresh plan of the draft brief.
func (h *harness) draftRefusal() string {
	c := h.newCase("exit 0")
	c.write(briefPath, briefText("draft"))
	c.git("commit", "-q", "-am", "draft")
	r := c.vloop(nil, "run", "--plan-only", briefPath)
	need(r.code == 1, "a fresh plan of a draft brief: exit %d, stderr %s", r.code, r.err)
	return r.err
}

// [TestB51NoPlanHalt], and the plan session that removes the plan or fails.
func scenarioNoPlanHalt(h *harness) {
	for _, mode := range []string{"keep", "remove"} {
		c := h.newCase("exit 0")
		r := c.vloop([]string{"FAKE_PLAN=" + mode}, "run", "--plan-only", briefPath)
		equal(r.code, 1, mode+": vloop run exit code (stderr: "+r.err+")")
		need(hasLine(r.err, "vloop: planning produced no .vloop/state/state.json"), "%s: stderr lacks the no-plan halt:\n%s", mode, r.err)
		c.checkHaltedEmpty(mode + ": after a plan session that produced no plan")
		equal(c.count("gate-review"), 0, mode+": gate reviews")
	}
	c := h.newCase("exit 0")
	r := c.vloop([]string{"FAKE_PLAN=fail"}, "run", "--plan-only", briefPath)
	equal(r.code, 1, "a failing plan session: vloop run exit code (stderr: "+r.err+")")
	need(hasPrefixLine(r.err, "vloop: planning session failed (claude exited 3)"), "a failing plan session: stderr:\n%s", r.err)
	c.checkHaltedEmpty("after a failing plan session")
	r = c.vloop(nil, "run", "--plan-only")
	equal(r.code, 0, "planning the started plan again: exit code (stdout: "+r.out+" stderr: "+r.err+")")
	equal(c.count("plan"), 2, "plan sessions")
	equal(c.subject(), planSubj, "the last commit's subject")
}

// [TestB51AcceptanceHalt]. A gate review that exits non-zero is a FAIL verdict
// sent back to the planner, not a halt; one that times out halts (exit 7).
func scenarioAcceptanceHalt(h *harness) {
	c := h.newCase("exit 0")
	r := c.vloop([]string{"FAKE_GATE_REVIEW=sleep", "VLOOP_RUN_SESSION_TIMEOUT=1"}, "run", "--plan-only", briefPath)
	equal(r.code, 7, "vloop run exit code (stderr: "+r.err+")")
	need(hasPrefixLine(r.err, "vloop: gate review session timed out after "), "stderr lacks the gate review's timeout:\n%s", r.err)
	equal(c.subject(), haltedSubj, "the last commit's subject")
	s := c.vloop(nil, "status")
	equal(lines(s.out)[0], runID+" — halted · 0/2 done · 0 blocked · iteration 0", "vloop status's first line")
	equal(len(lines(s.out)), 3, "vloop status's lines (one per task after the first)")
	equal(c.git("status", "--porcelain", "--", ".vloop/state"), "", ".vloop/state/ is committed")
	r = c.vloop(nil, "run", "--plan-only")
	equal(r.code, 0, "resuming exit code (stdout: "+r.out+" stderr: "+r.err+")")
	equal(c.count("plan"), 1, "plan sessions (acceptance resumes, no plan session)")
	equal(c.count("gate-review"), 2, "gate review sessions")
	equal(c.subject(), planSubj, "the last commit's subject")
}

// The exit-9 halts of [TestB51GuardStillHalts] that V2 owns: nothing committed.
func scenarioExit9(h *harness) {
	for _, k := range []struct{ git, line string }{
		{"config core.hooksPath x", "vloop: plan changed .git/config (core.hookspath) — nothing was committed; restore it, then re-run"},
		{"branch other HEAD", "vloop: REFS MOVED plan — the planning session changed git refs; nothing was committed"},
	} {
		c := h.newCase("exit 0")
		r := c.vloop([]string{"FAKE_PLAN_GIT=" + k.git}, "run", "--plan-only", briefPath)
		equal(r.code, 9, k.git+": vloop run exit code (stderr: "+r.err+")")
		need(hasLine(r.err, k.line), "%s: stderr lacks %q:\n%s", k.git, k.line, r.err)
		equal(c.subject(), startSubj, k.git+": the last commit's subject")
		equal(strings.Join(c.branchSubjects(), " | "), startSubj, k.git+": the commits on the branch")
	}
}

// [TestB51PushDuringRun]
func scenarioPush(h *harness) {
	c := h.newCase("git push -q -u origin " + runID)
	// origin gains a branch this clone has not fetched: the plan session's
	// fetch creates its remote-tracking ref.
	c.git("push", "-q", "origin", "main:refs/heads/elsewhere")
	c.git("update-ref", "-d", "refs/remotes/origin/elsewhere")
	r := c.vloop([]string{"FAKE_PLAN_GIT=fetch -q origin"}, "run", "--plan-only", briefPath)
	equal(r.code, 0, "vloop run exit code (stdout: "+r.out+" stderr: "+r.err+")")
	equal(c.subject(), planSubj, "the last commit's subject")
	_, ok := c.gitTry("rev-parse", "-q", "--verify", "refs/remotes/origin/"+runID)
	need(ok, "refs/remotes/origin/%s does not exist", runID)
	equal(c.git("config", "branch."+runID+".remote"), "origin", "branch."+runID+".remote")
	_, ok = c.gitTry("rev-parse", "-q", "--verify", "refs/remotes/origin/elsewhere")
	need(ok, "the plan session's fetch did not create refs/remotes/origin/elsewhere")
	equal(c.count("plan"), 1, "plan sessions")
}

// [TestB51GuardStillHalts]
func scenarioGuard(h *harness) {
	for _, k := range []struct{ git, line string }{
		{"config core.hooksPath x", "vloop: plan changed .git/config (core.hookspath) — nothing was committed; restore it, then re-run"},
		{"branch other HEAD", "vloop: REFS MOVED plan — the planning session changed git refs; nothing was committed"},
		{"config branch." + runID + ".rebase true", "vloop: plan changed .git/config (branch." + runID + ".rebase) — nothing was committed; restore it, then re-run"},
		{"config remote.origin.url elsewhere", "vloop: plan changed .git/config (remote.origin.url) — nothing was committed; restore it, then re-run"},
		{"tag t1 HEAD", "vloop: REFS MOVED plan — the planning session changed git refs; nothing was committed"},
	} {
		c := h.newCase("exit 0")
		c.git("push", "-q", "origin", "main:refs/heads/elsewhere")
		c.git("update-ref", "-d", "refs/remotes/origin/elsewhere")
		r := c.vloop([]string{"FAKE_PLAN_GIT=fetch -q origin;" + k.git}, "run", "--plan-only", briefPath)
		equal(r.code, 9, k.git+": vloop run exit code (stderr: "+r.err+")")
		need(hasLine(r.err, k.line), "%s: stderr lacks %q:\n%s", k.git, k.line, r.err)
		need(!strings.Contains(r.err, "refs/remotes/"), "%s: the halt names a remote-tracking ref:\n%s", k.git, r.err)
	}
}

// emptyPlan is V1's empty plan, as a state/v2 document.
func emptyPlan(status, base string) string {
	plan := map[string]any{
		"schema": "state/v2", "run_id": runID, "brief": briefPath, "base": base, "branch": runID,
		"status": status, "iteration": 0, "created": "2099-01-01T00:00:00Z", "updated": "2099-01-01T00:00:00Z",
		"shell": "pwsh", "checks": []any{map[string]any{"name": "all", "paths": []string{"**"}, "run": "exit 0"}},
		"gate_scratch": []any{}, "gate_review": map[string]any{"rounds": 0, "verdict": ""}, "tasks": []any{},
	}
	raw, _ := json.MarshalIndent(plan, "", "  ")
	return string(raw) + "\n"
}

// V3's texts, on an empty plan written as V1 describes it.
func scenarioStatusDoctor(h *harness) {
	for _, k := range []struct{ status, line, doc string }{
		{"planning", planningSt, planningDoc},
		{"halted", haltedSt, haltedDoc},
	} {
		c := h.newCase("exit 0")
		c.git("switch", "-q", "-c", runID)
		base := c.git("rev-parse", "HEAD")
		c.git("rm", "-q", "-r", "--", ".vloop/state/plan.md", ".vloop/state/gates")
		c.write(".vloop/state/state.json", emptyPlan(k.status, base))
		c.git("add", "-A")
		c.git("commit", "-q", "-m", "an empty plan")
		s := c.vloop(nil, "status")
		equal(s.code, 0, k.status+": vloop status exit code ("+s.err+")")
		equal(s.out, k.line, k.status+": vloop status")
		sj := c.vloop(nil, "status", "--json")
		equal(sj.code, 0, k.status+": vloop status --json exit code")
		emptyStatusJSON(sj.out, k.status, k.status)
		dj := c.vloop(nil, "doctor", "--json")
		equal(doctorPlanRow(dj.out), k.doc, k.status+": doctor's plan row")
		dt := c.vloop(nil, "doctor")
		need(hasLine(dt.out, k.doc), "%s: vloop doctor's text lacks the line %q:\n%s", k.status, k.doc, dt.out)
		v := c.vloop(nil, "task", "validate")
		equal(v.code, 0, k.status+": vloop task validate exit code ("+v.out+v.err+")")
	}
}

const paragraph = "When the default branch has moved, the current plan — .vloop/state/state.json, .vloop/state/plan.md and .vloop/state/gates/ — is one unit, and the work branch's survives whole: never mixed with the default branch's, never replaced by it. Bring the default branch into the work branch with a merge, not a rebase, and keep those three from the work branch; /vloop:operate has the commands. The squash then carries the branch's plan to the default branch. The run records beside them (the run, journal, metrics and brief-review folders, .vloop/interventions/ and .vloop/defects/) are named for their brief, run or date and do not conflict."

// checkSection asserts V5's paragraph, once, between the interactive paragraph
// and the Written by line, separated by blank lines.
func checkSection(text, what string) {
	ls := lines(text)
	count := 0
	for _, l := range ls {
		if strings.Contains(l, "When the default branch has moved, the current plan") {
			count++
		}
	}
	equal(count, 1, what+": occurrences of V5's paragraph in CLAUDE.md")
	at := -1
	for i, l := range ls {
		if strings.HasPrefix(l, "In an interactive session you are the operator's hands") {
			at = i
		}
	}
	need(at >= 0 && at+4 < len(ls), "%s: no interactive paragraph in CLAUDE.md:\n%s", what, text)
	equal(ls[at+1], "", what+": the line after the interactive paragraph")
	equal(ls[at+2], paragraph, what+": V5's paragraph")
	equal(ls[at+3], "", what+": the line after V5's paragraph")
	need(strings.HasPrefix(ls[at+4], "Written by vloop "), "%s: the line after V5's paragraph's blank line is %q", what, ls[at+4])
}

// initRepo is a git repository that vloop init, at version, set up.
func (h *harness) initRepo(version string) *kase {
	d := h.newDir()
	c := &kase{h: h, dir: d, repo: filepath.Join(d, "repo"), home: filepath.Join(d, "home"), fake: filepath.Join(d, "fake")}
	if err := os.WriteFile(filepath.Join(c.home, "gitconfig"), []byte("[user]\n\tname = gate\n\temail = gate@example.com\n"), 0o644); err != nil {
		fail("%v", err)
	}
	c.git("init", "-q", "-b", "main")
	c.write("README.md", "# A project\n")
	c.git("add", "-A")
	c.git("commit", "-q", "-m", "a project")
	if r := c.vloop([]string{"VLOOP_GATE_VERSION=" + version}, "init"); r.code != 0 {
		fail("vloop init %s: %+v", version, r)
	}
	c.git("add", "-A")
	c.git("commit", "-q", "-m", "vloop init")
	return c
}

// [TestB51Section]
func scenarioSection(h *harness) {
	c := h.initRepo(gateVer)
	text, ok := c.read("CLAUDE.md")
	need(ok, "vloop init wrote no CLAUDE.md")
	checkSection(text, "vloop init")

	c = h.initRepo("0.0.1")
	text, _ = c.read("CLAUDE.md")

	// An older version's section: the paragraph not there, another version.
	var kept []string
	ls := lines(text)
	for i := 0; i < len(ls); i++ {
		if strings.Contains(ls[i], "When the default branch has moved, the current plan") {
			i++ // and its blank line
			continue
		}
		kept = append(kept, ls[i])
	}
	old := strings.Join(kept, "\n")
	need(!strings.Contains(old, "When the default branch has moved"), "the older section still holds the paragraph")
	c.write("CLAUDE.md", "# My project\n\nOur own text.\n\n"+old[strings.Index(old, "<!-- vloop:begin -->"):])
	c.git("add", "-A")
	c.git("commit", "-q", "-m", "an older section")
	r := c.vloop(nil, "upgrade", "--yes")
	equal(r.code, 0, "vloop upgrade exit code (stdout: "+r.out+" stderr: "+r.err+")")
	text, _ = c.read("CLAUDE.md")
	need(strings.Contains(text, "Written by vloop "+gateVer+"."), "vloop upgrade did not rewrite the section:\n%s", text)
	checkSection(text, "vloop upgrade")
	need(strings.HasPrefix(text, "# My project\n\nOur own text.\n\n"), "vloop upgrade changed the text outside the section:\n%s", text)
}

// ---- the documents (V5's playbook step, V6, V7)

func (h *harness) doc(rel string) string {
	raw, err := os.ReadFile(filepath.Join(h.repoRoot, filepath.FromSlash(rel)))
	if err != nil {
		fail("%v", err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// section is the text from the heading line that starts with prefix to the
// next heading of the same or a higher level.
func section(text, prefix, what string) string {
	ls := lines(text)
	start, level := -1, 0
	fence := false
	for i, l := range ls {
		if strings.HasPrefix(l, "```") {
			fence = !fence
		}
		if fence {
			continue
		}
		if start < 0 && strings.HasPrefix(l, prefix) {
			start, level = i, len(l)-len(strings.TrimLeft(l, "#"))
			continue
		}
		if start >= 0 && strings.HasPrefix(l, "#") {
			if lv := len(l) - len(strings.TrimLeft(l, "#")); lv <= level && strings.HasPrefix(l[lv:], " ") {
				return strings.Join(ls[start:i], "\n")
			}
		}
	}
	need(start >= 0, "%s: no heading starting %q", what, prefix)
	return strings.Join(ls[start:], "\n")
}

var spaces = regexp.MustCompile(`\s+`)

// flat is text with markdown's line wrapping undone.
func flat(s string) string { return spaces.ReplaceAllString(s, " ") }

// has reports whether text holds want with markdown's line wrapping undone
// on both sides, so a phrase wrapped across lines still matches.
func has(text, want string) bool { return strings.Contains(flat(text), flat(want)) }

// offset is the offset of want in text's flat form, or -1.
func offset(text, want string) int { return strings.Index(flat(text), flat(want)) }

func needText(sec, want, what string) {
	need(has(sec, want), "%s lacks %q", what, want)
}

// needLines asserts that the lines appear, trimmed, consecutively, in order.
func needLines(sec string, want []string, what string) int {
	ls := lines(sec)
	for i := 0; i+len(want) <= len(ls); i++ {
		ok := true
		for j, w := range want {
			if strings.TrimSpace(ls[i+j]) != w {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	fail("%s lacks the lines, in order and consecutive:\n%s", what, strings.Join(want, "\n"))
	return -1
}

func scenarioDocs(h *harness) {
	// Every phrase below is matched on flat text: the documents are
	// hard-wrapped, and a correct one may wrap inside any phrase.
	op := h.doc("plugin/skills/operate/SKILL.md")
	opening := op[:strings.Index(op, "\n## 1.")]
	needText(opening, "go-ahead, every time.", "the playbook's opening rule")
	need(has(opening, "pushing its work branch") && has(opening, "draft pull request"),
		"the playbook's opening rule does not say the go-ahead to run covers pushing the work branch and opening its draft pull request")

	s1 := section(op, "## 1.", "the playbook")
	run := offset(s1, "vloop run")
	push := offset(s1, "git push -u origin <run id>")
	need(run >= 0 && push > run, "the playbook's section 1 lacks `git push -u origin <run id>` after `vloop run`")
	need(has(s1, "gh pr create --draft --head <run id>"), "the playbook's section 1 lacks `gh pr create --draft --head <run id>`")
	need(has(s1, "Closes #<n>"), "the playbook's section 1 lacks `Closes #<n>`")
	need(has(s1, "Pull request linked to issue"), "the playbook's section 1 does not name the \"Pull request linked to issue\" workflow")
	need(has(s1, "— planning"), "the playbook's section 1 does not wait for `vloop status` to show `<run id> — planning`")

	s5 := section(op, "## 5.", "the playbook")
	cmds := []string{
		"git merge --no-ff --no-commit <default branch>",
		"git rm -rqf --ignore-unmatch -- .vloop/state/state.json .vloop/state/plan.md .vloop/state/gates",
		"git checkout HEAD -- .vloop/state",
		"git commit --no-edit",
	}
	from := needLines(s5, cmds, "the playbook's section 5")
	needText(s5, "When the default branch has moved, or the pull request conflicts, bring it in first — a merge, never a rebase — and keep the work branch's current plan whole:", "the playbook's section 5")
	needText(s5, "Resolve any other conflict before the commit. Then check the outcome, not the flags: the first line of `vloop status` names the work branch's run id.", "the playbook's section 5")
	need(offset(strings.Join(lines(s5)[from:], "\n"), "squash-merge") > 0, "the playbook's section 5 has no squash-merge after the merge commands")
	need(has(s5, "gh pr ready <run id>"), "the playbook's section 5 lacks `gh pr ready <run id>`")

	dm := h.doc("docs/domain/domain-model.md")
	s2 := ""
	for _, l := range lines(section(dm, "### Sessions", "the domain model")) {
		if strings.HasPrefix(l, "- **S-2**") {
			s2 = l
		} else if s2 != "" && (strings.HasPrefix(l, "- **") || l == "") {
			break
		} else if s2 != "" {
			s2 += " " + l
		}
	}
	for _, w := range []string{"refs/remotes/", "branch.<name>.remote", "branch.<name>.merge"} {
		need(has(s2, w), "S-2 does not name %s", w)
	}
	r2 := section(dm, "### Runs", "the domain model")
	r2 = r2[strings.Index(r2, "- **R-2**"):]
	r2 = r2[:strings.Index(r2[2:], "- **")+2]
	need(has(r2, "base check"), "R-2's note does not say the work branch is made before the base checks")

	plan := h.doc("docs/domain/execution/plan.md")
	need(has(plan, "[vloop] start") || has(plan, "start commit"), "docs/domain/execution/plan.md does not say the lifecycle starts with the start commit")
	for _, w := range [][2]string{{"planning", "halted"}, {"halted", "planning"}} {
		need(has(plan, w[0]+" --> "+w[1]) || has(plan, w[0]+" → "+w[1]),
			"docs/domain/execution/plan.md's lifecycle lacks %s → %s", w[0], w[1])
	}
	runDoc := h.doc("docs/domain/execution/run.md")
	for _, w := range []string{"[vloop] start <run id>", "[vloop] halted <run id>", "refs/remotes/", "branch.<name>.remote", "branch.<name>.merge"} {
		need(has(runDoc, w), "docs/domain/execution/run.md lacks %q", w)
	}
	concepts := h.doc("docs/guide/concepts.md")
	row9 := ""
	for _, l := range lines(concepts) {
		if strings.HasPrefix(strings.TrimSpace(l), "| 9 ") || strings.HasPrefix(strings.TrimSpace(l), "| `9`") {
			row9 = l
		}
	}
	need(row9 != "", "docs/guide/concepts.md has no exit-code row 9")
	for _, w := range []string{"refs/remotes/", "branch.<name>.remote", "branch.<name>.merge"} {
		need(has(row9, w), "docs/guide/concepts.md's exit-code row 9 does not name %s", w)
	}
	need(strings.Count(concepts, "refs/remotes/") >= 2, "docs/guide/concepts.md names refs/remotes/ only in the exit-code table, not in the exit 9 paragraph")
	need(has(concepts, "[vloop] start") || has(concepts, "empty plan"), "docs/guide/concepts.md does not say a run starts with an empty plan committed")
}
