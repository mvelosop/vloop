// The B52 gate harness: one program that plays three parts, chosen by the name
// it runs under.
//
//   - claude: a stub agent. It answers --version and plugin list, and plays
//     every session as the case's script (FAKE_DIR/script.json) tells it: the
//     plan (FAKE_DIR/plan.json's tasks), the gate review of the plan, work,
//     review, and the gate review's ruling on a dispute (/vloop:gate-review
//     <id>), recording what that ruling session was given.
//   - vloop: the vloop command tree of this checkout.
//   - anything else: the oracle. Its arguments name the scenarios to run; each
//     builds its repositories in a temporary directory, and the oracle exits 1
//     when a scenario fails.
//
// The scenarios are the brief's worked example (docs/briefs/
// B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes.loop-brief.md),
// block by block, plus its records, configuration and documents. Nothing is
// written inside this repository; no real agent and no network is reached.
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
	gateVer   = "1.0.0"
	// checkRun is the fixture's one check, named go: distinctive text, so that
	// only a replacement that copies it holds it.
	checkRun = "Write-Output check-ok"
)

func main() {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	switch name {
	case "claude":
		os.Exit(stub(os.Args[1:]))
	case "vloop":
		os.Exit(cli.Execute(cli.Build{Version: gateVer, Commit: "gate"}, os.Args[1:], os.Stdout, os.Stderr))
	default:
		os.Exit(oracle(os.Args[1:]))
	}
}

// ---------------------------------------------------------------- the stub

// action is what one session does. A work session writes Files, then a
// proposal with Outcome and, when given, a gate_dispute or an
// operator_request. A review writes a verdict/v1 with Verdict ("none" writes
// none) and, when given, request-ruling.json. A ruling session writes
// gate-ruling.json from GateRuling and Folder under
// .vloop/tmp/gate-ruling/<id>/.
type action struct {
	Files         map[string]string `json:"files"`
	Outcome       string            `json:"outcome"`
	Dispute       map[string]string `json:"dispute"`
	Request       map[string]string `json:"request"`
	Verdict       string            `json:"verdict"`
	RequestRuling map[string]string `json:"request_ruling"`
	GateRuling    map[string]string `json:"gate_ruling"`
	Folder        map[string]string `json:"folder"`
	SleepMS       int               `json:"sleep_ms"`
}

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
	cmd, arg, _ := strings.Cut(prompt, " ")
	arg = strings.TrimSpace(arg)
	phase := strings.TrimPrefix(cmd, "/vloop:")
	if phase == "gate-review" && arg != "" {
		phase = "ruling"
	}
	key := phase
	if arg != "" && phase != "plan" {
		key += " " + arg
	}
	n := bump(filepath.Join(dir, "count."+strings.ReplaceAll(key, " ", "_")))
	appendLine(filepath.Join(dir, "sessions.log"), fmt.Sprintf("%s %d", key, n))
	script := map[string]action{}
	if raw, err := os.ReadFile(filepath.Join(dir, "script.json")); err == nil {
		_ = json.Unmarshal(raw, &script)
	}
	a, scripted := script[fmt.Sprintf("%s %d", key, n)]
	if a.SleepMS > 0 {
		time.Sleep(time.Duration(a.SleepMS) * time.Millisecond)
	}
	_ = os.MkdirAll(filepath.FromSlash(".vloop/tmp"), 0o755)
	switch phase {
	case "plan":
		writePlan(dir)
	case "gate-review":
		writeJSON(".vloop/tmp/gate-verdict.json", map[string]any{"schema": "gate-verdict/v2", "verdict": "PASS", "tasks": []any{}, "notes": "none"})
	case "work":
		if !scripted {
			a = action{Files: map[string]string{"out/" + arg + ".txt": "done\n"}, Outcome: "done"}
		}
		files := []string{}
		for p, content := range a.Files {
			writeFile(p, content)
			files = append(files, p)
		}
		sort.Strings(files)
		p := map[string]any{"schema": "proposal/v1", "task": arg, "outcome": a.Outcome, "summary": "stub work on " + arg,
			"files": files, "verified": "v", "notes": "none"}
		if a.Dispute != nil {
			p["gate_dispute"] = a.Dispute
		}
		if a.Request != nil {
			p["operator_request"] = a.Request
		}
		writeJSON(".vloop/tmp/proposal.json", p)
	case "review":
		v := a.Verdict
		if v == "" {
			v = "PASS"
		}
		if v != "none" {
			writeJSON(".vloop/tmp/verdict.json", map[string]any{"schema": "verdict/v1", "task": arg, "verdict": v,
				"criteria": []any{map[string]any{"criterion": "c", "met": v == "PASS", "evidence": "e"}}, "findings": []any{}, "notes": "none"})
		}
		if a.RequestRuling != nil {
			r := map[string]any{"schema": "request-ruling/v1", "task": arg}
			for k, x := range a.RequestRuling {
				r[k] = x
			}
			writeJSON(".vloop/tmp/request-ruling.json", r)
		}
	case "ruling":
		// What the driver gave the ruling session, kept for the oracle.
		tag := fmt.Sprintf("%s-%d", arg, n)
		if raw, err := os.ReadFile(filepath.FromSlash(".vloop/tmp/gate-dispute.json")); err == nil {
			_ = os.WriteFile(filepath.Join(dir, "dispute-"+tag+".json"), raw, 0o644)
		}
		if raw, err := os.ReadFile(filepath.FromSlash(".vloop/tmp/gate-dispute.log")); err == nil {
			_ = os.WriteFile(filepath.Join(dir, "dispute-"+tag+".log"), raw, 0o644)
		}
		if a.GateRuling != nil {
			r := map[string]any{"schema": "gate-ruling/v1", "task": arg}
			for k, x := range a.GateRuling {
				r[k] = x
			}
			writeJSON(".vloop/tmp/gate-ruling.json", r)
		}
		for p, content := range a.Folder {
			writeFile(".vloop/tmp/gate-ruling/"+arg+"/"+p, content)
		}
	case "verify":
	default:
		fmt.Fprintln(os.Stderr, "stub claude: unrecognised prompt: "+prompt)
		return 64
	}
	fmt.Printf(`{"type":"result","subtype":"success","is_error":false,"duration_ms":1000,"num_turns":3,"total_cost_usd":0.1,"session_id":"stub","permission_denials":[],"modelUsage":{"%s":{"costUSD":0.1}}}`+"\n", model)
	return 0
}

// planTask is one task of the plan the stub plan session writes.
type planTask struct {
	ID   string   `json:"id"`
	Deps []string `json:"deps"`
}

// gateScript is every fixture task's gate: it passes once out/<id>.txt exists.
func gateScript(id string) string {
	return "if (Test-Path out/" + id + ".txt) { exit 0 }\nWrite-Output \"out/" + id + ".txt is missing\"\nexit 1\n"
}

func gateCommand(id string) string {
	return "pwsh -NoProfile -File .vloop/state/gates/" + id + "/gate.ps1"
}

func writePlan(dir string) {
	var ts []planTask
	raw, _ := os.ReadFile(filepath.Join(dir, "plan.json"))
	_ = json.Unmarshal(raw, &ts)
	head, _ := runIn(".", nil, "git", "rev-parse", "HEAD")
	now := time.Now().UTC().Format(time.RFC3339)
	var tasks []any
	for _, t := range ts {
		deps := t.Deps
		if deps == nil {
			deps = []string{}
		}
		tasks = append(tasks, map[string]any{
			"id": t.ID, "title": "Do " + t.ID, "goal": "A goal. It has two sentences.", "kind": "feature",
			"fixtures": "", "references": []any{}, "depends_on": deps,
			"acceptance": []string{"It is done"}, "verify": gateCommand(t.ID),
			"status": "pending", "attempts": 0, "notes": "",
		})
		writeFile(".vloop/state/gates/"+t.ID+"/gate.ps1", gateScript(t.ID))
	}
	writeJSON(".vloop/state/state.json", map[string]any{
		"schema": "state/v2", "run_id": "", "brief": "", "base": head, "branch": "",
		"status": "planning", "iteration": 0, "created": now, "updated": now, "shell": "pwsh",
		"checks": []any{}, "gate_scratch": []any{}, "gate_review": map[string]any{"rounds": 0, "verdict": ""},
		"tasks": tasks,
	})
}

func writeFile(rel, content string) {
	p := filepath.FromSlash(rel)
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, []byte(content), 0o644)
}

func writeJSON(rel string, v any) {
	raw, _ := json.MarshalIndent(v, "", "  ")
	writeFile(rel, string(raw)+"\n")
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

// ---------------------------------------------------------------- the oracle

type harness struct {
	temp, bin, vloop, gitDir, pwshDir string
	repoRoot, gateDir                 string
}

type result struct {
	out, err string
	code     int
}

// all is stdout and stderr, as lines.
func (r result) all() string { return r.out + "\n" + r.err }

type failure struct{ msg string }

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
	// T1 — the records
	"schemas": scenarioSchemas,
	"config":  scenarioConfig,
	// T2 — E1, with the halt path of E4
	"halt":         scenarioHalt,
	"halt-env":     scenarioHaltEnv,
	"halt-nostall": scenarioHaltNoStall,
	"status-zero":  scenarioStatusZero,
	"help":         scenarioHelp,
	// T3 — E2
	"resume-dispute": scenarioResumeDispute,
	"resume-errors":  scenarioResumeErrors,
	"reset":          scenarioReset,
	"fence":          scenarioFence,
	// T4 — E3
	"request-concur":  scenarioRequestConcur,
	"request-reject":  scenarioRequestReject,
	"request-nostall": scenarioRequestNoStall,
	"resume-request":  scenarioResumeRequest,
	// T5 — E4 and E5
	"replaced":           scenarioReplaced,
	"replace-after-fail": scenarioReplaceAfterFail,
	"refused":            scenarioRefused,
	"upheld-second":      scenarioUpheldSecond,
	"escalated":          scenarioEscalated,
	// T6 — E6
	"metrics":      scenarioMetrics,
	"metrics-none": scenarioMetricsNone,
	"m4":           scenarioM4,
}

func oracle(args []string) int {
	names := args
	if len(names) == 0 {
		for n := range scenarios {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	h, err := newHarness()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate harness:", err)
		return 2
	}
	defer os.RemoveAll(h.temp)
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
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
			sem <- struct{}{}
			defer func() { <-sem }()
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
	temp, err := os.MkdirTemp("", "vloop-b52-gate-")
	if err != nil {
		return nil, err
	}
	if r, err := filepath.EvalSymlinks(temp); err == nil {
		temp = r
	}
	h := &harness{temp: temp, bin: filepath.Join(temp, "bin"), gateDir: os.Getenv("B52_GATE_DIR")}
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

// kase is one repository of a scenario: the repository, a home and the stub's
// folder.
type kase struct {
	h                     *harness
	dir, repo, home, fake string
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
			strings.HasPrefix(u, "COPILOT") || strings.HasPrefix(u, "FAKE_") || strings.HasPrefix(u, "B52_") ||
			u == "GH_TOKEN" || u == "GITHUB_TOKEN" ||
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
		"FAKE_DIR="+c.fake,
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

func (c *kase) exists(rel string) bool {
	_, err := os.Stat(filepath.Join(c.repo, filepath.FromSlash(rel)))
	return err == nil
}

func briefText() string {
	return strings.Join([]string{
		"---", "name: B20990101-0000-b.loop-brief", "description: Build a demo", "kind: brief", "status: ready",
		"created: 2099-01-01", "seeds: A run that builds a demo", "depends-on: []", "---",
		"# Brief", "", "## What it is", "", "A thing.", "",
		"## Why this shape, and what was rejected", "", "Because.", "",
		"## Binding references", "", "- `docs/x.md` — the error contract", "",
		"## Behaviour contract", "", "An unknown id exits 1.", "",
		"## Worked example", "", "```", "$ demo", "ok", "```", "",
		"## Out of scope", "", "- one", "- two", "",
		"## Constraints", "", "- Go.", "",
		"## Shape", "", "2 to 4 tasks.", "",
	}, "\n")
}

// newCase is a repository on main with the ready brief, one check named go and
// the verify session off, a home that trusts it, and the stub's plan.
func (h *harness) newCase(extraConfig string, tasks ...planTask) *kase {
	d := h.newDir()
	c := &kase{h: h, dir: d, repo: filepath.Join(d, "repo"), home: filepath.Join(d, "home"), fake: filepath.Join(d, "fake")}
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
	c.git("init", "-q", "-b", "main")
	if r := c.vloop(nil, "init"); r.code != 0 {
		fail("vloop init: %+v", r)
	}
	c.write(".vloop/config.toml", "shell = \"pwsh\"\nrun.verify = \"false\"\n"+extraConfig+
		"\n[[check]]\nname = \"go\"\npaths = [\"**\"]\nrun = \""+checkRun+"\"\n")
	c.write("docs/x.md", "x\n")
	c.write(briefPath, briefText())
	c.git("add", "-A")
	c.git("commit", "-q", "-m", "base: brief B")
	raw, _ = json.Marshal(tasks)
	if err := os.WriteFile(filepath.Join(c.fake, "plan.json"), raw, 0o644); err != nil {
		fail("%v", err)
	}
	return c
}

func (c *kase) script(s map[string]action) {
	raw, _ := json.Marshal(s)
	if err := os.WriteFile(filepath.Join(c.fake, "script.json"), raw, 0o644); err != nil {
		fail("%v", err)
	}
}

func (c *kase) run(extra []string, args ...string) result {
	return c.vloop(extra, append([]string{"run"}, args...)...)
}

// count is how many sessions of a key ("work T1", "review T3", "ruling T1")
// started.
func (c *kase) count(key string) int {
	raw, _ := os.ReadFile(filepath.Join(c.fake, "count."+strings.ReplaceAll(key, " ", "_")))
	n, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	return n
}

func (c *kase) plan() map[string]any {
	s, ok := c.read(".vloop/state/state.json")
	need(ok, "no .vloop/state/state.json")
	var p map[string]any
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		fail("state.json is not JSON: %v", err)
	}
	return p
}

func (c *kase) task(id string) map[string]any {
	ts, _ := c.plan()["tasks"].([]any)
	for _, t := range ts {
		m, _ := t.(map[string]any)
		if m["id"] == id {
			return m
		}
	}
	fail("the plan has no task %s", id)
	return nil
}

// iterations are the plan's iteration records, from every run folder, in
// iteration order.
func (c *kase) iterations() []map[string]any {
	files, _ := filepath.Glob(filepath.Join(c.repo, ".vloop", "state", "runs", runID, "*", "iterations.jsonl"))
	var out []map[string]any
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		for _, l := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
			if strings.TrimSpace(l) == "" {
				continue
			}
			m := map[string]any{}
			if err := json.Unmarshal([]byte(l), &m); err != nil {
				fail("an iteration record is not JSON: %v\n%s", err, l)
			}
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return num(out[i]["iteration"]) < num(out[j]["iteration"]) })
	return out
}

// iteration is the record of iteration n, checked against its own schema.
func (c *kase) iteration(n int) map[string]any {
	for _, r := range c.iterations() {
		if num(r["iteration"]) == n {
			c.validate(fmt.Sprint(r["schema"]), r, true, fmt.Sprintf("iteration %d's record", n))
			return r
		}
	}
	fail("no iteration record %d", n)
	return nil
}

// validate runs vloop schema validate on v, written to a temporary file.
func (c *kase) validate(name string, v any, valid bool, what string) {
	raw, _ := json.Marshal(v)
	f := filepath.Join(c.dir, fmt.Sprintf("validate-%d.json", time.Now().UnixNano()))
	if err := os.WriteFile(f, raw, 0o644); err != nil {
		fail("%v", err)
	}
	r := c.vloop(nil, "schema", "validate", name, f)
	if valid {
		need(r.code == 0, "%s does not validate as %s: %s %s", what, name, r.out, r.err)
	} else {
		need(r.code == 1, "%s validates as %s (exit %d), and must not: %s %s", what, name, r.code, r.out, r.err)
	}
}

func num(v any) int {
	f, _ := v.(float64)
	return int(f)
}

func obj(v any, what string) map[string]any {
	m, ok := v.(map[string]any)
	need(ok, "%s is not an object: %v", what, v)
	return m
}

func lines(s string) []string { return strings.Split(s, "\n") }

func hasLine(s, want string) bool {
	for _, l := range lines(s) {
		if strings.TrimRight(l, " ") == want {
			return true
		}
	}
	return false
}

func hasTrimmedLine(s, want string) bool {
	for _, l := range lines(s) {
		if strings.TrimSpace(l) == want {
			return true
		}
	}
	return false
}

func lineIndex(s, want string) int {
	for i, l := range lines(s) {
		if strings.TrimRight(l, " ") == want {
			return i
		}
	}
	return -1
}

func needLine(r result, want, what string) {
	need(hasLine(r.all(), want), "%s: the run's output lacks the line\n%q\nstdout:\n%s\nstderr:\n%s", what, want, r.out, r.err)
}

func awaitsLine(id string) string {
	return id + " awaits the operator — vloop task show " + id + "; act, then vloop task resume " + id + " --note '<what you did>' or --decline '<why not>'"
}

const (
	reason   = "the gate reads out/T1.txt; the brief names out/T1.alt"
	evidence = "the work writes out/T1.alt, as the brief says"
	ruleWhy  = "the ruling's reason, threaded by the test"
)

func disputeNote(r, e string) string { return "gate disputed: " + r + " — " + e }

// needNotes says the notes start with the dispute and end with the tail.
func needNotes(notes, head, tail, what string) {
	need(strings.HasPrefix(notes, head), "%s: the notes do not start with %q:\n%s", what, head, notes)
	need(strings.HasSuffix(strings.TrimRight(notes, "\n"), tail), "%s: the notes do not end with %q:\n%s", what, tail, notes)
}

// needAwaiting checks a task left awaiting the operator by a dispute or a
// request: status, attempts, escalation and the iteration record.
func (c *kase) needAwaiting(id string, iter int, source, summary, trigger, why, what string) map[string]any {
	t := c.task(id)
	equal(t["status"], "awaiting-operator", what+": "+id+"'s status")
	equal(num(t["attempts"]), 0, what+": "+id+"'s attempts")
	e := obj(t["escalation"], what+": "+id+"'s escalation")
	equal(e["source"], source, what+": escalation.source")
	equal(e["summary"], summary, what+": escalation.summary")
	equal(e["trigger"], trigger, what+": escalation.trigger")
	equal(e["context"], fmt.Sprintf("run %s, iteration %d; %s", runID, iter, why), what+": escalation.context")
	equal(e["run"], runID, what+": escalation.run")
	equal(num(e["iteration"]), iter, what+": escalation.iteration")
	rec := c.iteration(iter)
	equal(rec["task"], id, what+": the iteration record's task")
	equal(rec["outcome"], "needs_operator", what+": the iteration record's outcome")
	return e
}

func (c *kase) needAllCommitted(what string) {
	equal(c.git("status", "--porcelain"), "", what+": git status --porcelain after the run")
}

// status checks vloop status's first line and --json's awaiting_operator.
func (c *kase) status(first string, awaiting int, what string) {
	s := c.vloop(nil, "status")
	equal(s.code, 0, what+": vloop status exit code ("+s.err+")")
	equal(lines(s.out)[0], first, what+": vloop status's first line")
	j := c.vloop(nil, "status", "--json")
	equal(j.code, 0, what+": vloop status --json exit code ("+j.err+")")
	var m map[string]any
	if err := json.Unmarshal([]byte(j.out), &m); err != nil {
		fail("%s: status --json is not JSON: %v", what, err)
	}
	v, ok := m["awaiting_operator"]
	need(ok, "%s: status --json has no awaiting_operator:\n%s", what, j.out)
	equal(num(v), awaiting, what+": status --json awaiting_operator")
}

func dispute() map[string]string { return map[string]string{"reason": reason, "evidence": evidence} }

// disputing is a work session that writes out/<id>.alt and disputes its gate.
func disputing(id string) action {
	return action{Files: map[string]string{"out/" + id + ".alt": "done\n"}, Outcome: "blocked", Dispute: dispute()}
}

// altGate is a replacement gate that passes once out/<id>.alt exists.
func altGate(id string) string {
	return "if (Test-Path out/" + id + ".alt) { exit 0 }\nWrite-Output \"out/" + id + ".alt is missing\"\nexit 1\n"
}

// ---------------------------------------------------------------- T1: records

// [schemas] Every sample under samples/ validates, or not, as its name says:
// <schema name with - for />.<valid|invalid>.<label>.json.
func scenarioSchemas(h *harness) {
	c := h.newCase("")
	l := c.vloop(nil, "schema", "list")
	equal(l.code, 0, "vloop schema list exit code")
	for _, s := range []string{"gate-ruling/v1", "request-ruling/v1"} {
		need(hasLine(l.out, s), "vloop schema list lacks the line %q:\n%s", s, l.out)
	}
	files, _ := filepath.Glob(filepath.Join(h.gateDir, "samples", "*.json"))
	need(len(files) > 10, "the gate's samples are missing (%d found under %s)", len(files), h.gateDir)
	var bad []string
	for _, f := range files {
		parts := strings.SplitN(filepath.Base(f), ".", 3)
		i := strings.LastIndex(parts[0], "-")
		name := parts[0][:i] + "/" + parts[0][i+1:]
		r := c.vloop(nil, "schema", "validate", name, f)
		want := 0
		if parts[1] == "invalid" {
			want = 1
		}
		if r.code != want {
			bad = append(bad, fmt.Sprintf("%s: exit %d, want %d (%s%s)", filepath.Base(f), r.code, want, r.out, r.err))
		}
	}
	need(len(bad) == 0, "samples judged wrongly:\n%s", strings.Join(bad, "\n"))
}

// [config] run.gate-dispute: auto by default, halt from the file, the local
// file or the environment, anything else refused.
func scenarioConfig(h *harness) {
	c := h.newCase("")
	g := c.vloop(nil, "config", "get", "run.gate-dispute")
	equal(g.code, 0, "config get run.gate-dispute exit code ("+g.err+")")
	equal(g.out, "auto", "config get run.gate-dispute, unset")
	s := c.vloop(nil, "config", "set", "run.gate-dispute", "sometimes")
	equal(s.code, 2, "config set run.gate-dispute sometimes exit code")
	equal(s.err, `vloop: invalid value "sometimes" for run.gate-dispute: want one of auto, halt`, "config set run.gate-dispute sometimes stderr")
	s = c.vloop(nil, "config", "set", "run.gate-dispute", "halt")
	equal(s.code, 0, "config set run.gate-dispute halt exit code ("+s.err+")")
	equal(c.vloop(nil, "config", "get", "run.gate-dispute").out, "halt", "config get after set halt")
	equal(c.vloop([]string{"VLOOP_RUN_GATE_DISPUTE=auto"}, "config", "get", "run.gate-dispute").out, "auto", "config get with VLOOP_RUN_GATE_DISPUTE=auto")

	l := h.newCase("")
	s = l.vloop(nil, "config", "set", "--local", "run.gate-dispute", "halt")
	equal(s.code, 0, "config set --local run.gate-dispute halt exit code ("+s.err+")")
	equal(l.vloop(nil, "config", "get", "run.gate-dispute").out, "halt", "config get after set --local halt")

	e := h.newCase("")
	equal(e.vloop([]string{"VLOOP_RUN_GATE_DISPUTE=halt"}, "config", "get", "run.gate-dispute").out, "halt", "config get with VLOOP_RUN_GATE_DISPUTE=halt")
	bad := e.vloop([]string{"VLOOP_RUN_GATE_DISPUTE=sometimes"}, "config", "get", "run.gate-dispute")
	ref := e.vloop([]string{"VLOOP_RUN_SECOND_REVIEW=sometimes"}, "config", "get", "run.second-review")
	need(bad.code != 0, "VLOOP_RUN_GATE_DISPUTE=sometimes is not refused: %+v", bad)
	equal(bad.code, ref.code, "VLOOP_RUN_GATE_DISPUTE=sometimes is refused as VLOOP_RUN_SECOND_REVIEW=sometimes is (exit code)")

	doc, err := os.ReadFile(filepath.Join(h.repoRoot, "docs", "guide", "configuration.md"))
	need(err == nil, "docs/guide/configuration.md: %v", err)
	row := ""
	for _, ln := range lines(strings.ReplaceAll(string(doc), "\r\n", "\n")) {
		if strings.HasPrefix(ln, "| `run.gate-dispute` |") {
			row = ln
		}
	}
	need(row != "", "docs/guide/configuration.md has no row for run.gate-dispute")
	cells := strings.Split(row, "|")
	need(len(cells) > 6, "the run.gate-dispute row has too few cells: %s", row)
	equal(strings.TrimSpace(cells[2]), "`auto`", "the run.gate-dispute row's default")
	need(strings.Contains(row, "`halt`") && strings.Contains(row, "`VLOOP_RUN_GATE_DISPUTE`"), "the run.gate-dispute row names neither halt nor VLOOP_RUN_GATE_DISPUTE: %s", row)
}

// ---------------------------------------------------------------- T2: E1

// [TestB52DisputeHalt] run.gate-dispute = halt: no ruling, the task awaits the
// operator, exit 10.
func scenarioHalt(h *harness) {
	c := h.newCase("run.gate-dispute = \"halt\"\n", planTask{ID: "T1"}, planTask{ID: "T2", Deps: []string{"T1"}})
	c.script(map[string]action{"work T1 1": disputing("T1")})
	r := c.run(nil, briefPath)
	equal(r.code, 10, "vloop run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	needLine(r, "   GATE DISPUTE T1 — awaits the operator (run.gate-dispute = halt)", "halt")
	needLine(r, awaitsLine("T1"), "halt")
	equal(c.count("ruling T1"), 0, "gate review sessions ruling on T1")
	equal(c.count("review T1"), 0, "review sessions of T1")
	equal(c.plan()["status"], "blocked", "the plan's status at exit 10")
	e := c.needAwaiting("T1", 1, "dispute", "T1's gate was disputed: "+reason, evidence, "run.gate-dispute = halt", "halt")
	_, hasKind := e["kind"]
	_, hasAuto := e["automatable"]
	need(!hasKind && !hasAuto, "a dispute's escalation carries kind or automatable: %v", e)
	needNotes(c.task("T1")["notes"].(string), disputeNote(reason, evidence), "run.gate-dispute = halt", "halt")
	equal(obj(c.iteration(1)["gate_dispute"], "iteration 1's gate_dispute")["ruling"], "operator", "iteration 1's gate_dispute.ruling")
	c.needAllCommitted("halt")
	c.status(runID+" — blocked · 0/2 done · 0 blocked · 1 awaiting the operator · iteration 1", 1, "halt")
	s := c.vloop(nil, "status")
	found := false
	for _, l := range lines(s.out)[1:] {
		found = found || (strings.Contains(l, "T1") && strings.Contains(l, "awaiting-operator"))
	}
	need(found, "vloop status shows no line for T1 with the status awaiting-operator:\n%s", s.out)
}

// The environment sets halt as well.
func scenarioHaltEnv(h *harness) {
	c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2", Deps: []string{"T1"}})
	c.script(map[string]action{"work T1 1": disputing("T1")})
	r := c.run([]string{"VLOOP_RUN_GATE_DISPUTE=halt"}, briefPath)
	equal(r.code, 10, "vloop run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	needLine(r, "   GATE DISPUTE T1 — awaits the operator (run.gate-dispute = halt)", "halt from the environment")
	equal(c.count("ruling T1"), 0, "gate review sessions ruling on T1")
}

// [TestB52NoStall, under halt] two tasks awaiting, stall limit 2: exit 10.
func scenarioHaltNoStall(h *harness) {
	c := h.newCase("run.gate-dispute = \"halt\"\n", planTask{ID: "T1"}, planTask{ID: "T2"},
		planTask{ID: "T3", Deps: []string{"T1"}}, planTask{ID: "T4", Deps: []string{"T2"}})
	c.script(map[string]action{"work T1 1": disputing("T1"), "work T2 1": disputing("T2")})
	r := c.run(nil, "--stall-limit", "2", briefPath)
	equal(r.code, 10, "vloop run exit code, not 3 (stdout: "+r.out+"\nstderr: "+r.err+")")
	i1, i2 := lineIndex(r.all(), awaitsLine("T1")), lineIndex(r.all(), awaitsLine("T2"))
	need(i1 >= 0 && i2 > i1, "the run does not print T1's then T2's awaiting line, in plan order:\n%s\n%s", r.out, r.err)
	for _, l := range lines(r.all()) {
		need(!strings.HasPrefix(strings.TrimSpace(l), "no recorded progress"), "an iteration that left its task awaiting the operator counted as a stall: %q", l)
	}
	c.needAwaiting("T2", 2, "dispute", "T2's gate was disputed: "+reason, evidence, "run.gate-dispute = halt", "no stall")
	c.status(runID+" — blocked · 0/4 done · 0 blocked · 2 awaiting the operator · iteration 2", 2, "no stall")
}

// With nobody awaiting the operator, status prints nothing new and --json 0.
func scenarioStatusZero(h *harness) {
	c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2"})
	r := c.run(nil, "--max-iterations", "1", briefPath)
	equal(r.code, 4, "vloop run --max-iterations 1 exit code (stderr: "+r.err+")")
	c.status(runID+" — halted · 1/2 done · 0 blocked · iteration 1", 0, "nobody awaiting")
}

func scenarioHelp(h *harness) {
	c := h.newCase("")
	r := c.vloop(nil, "run", "--help")
	equal(r.code, 0, "vloop run --help exit code")
	flat := strings.Join(strings.Fields(r.out), " ")
	need(strings.Contains(flat, "10 needs the operator"), "vloop run --help does not list 10 needs the operator:\n%s", r.out)
}

// ---------------------------------------------------------------- T3: E2

// haltedCase is TestB52DisputeHalt's repository after its run: T1 awaits the
// operator.
func (h *harness) haltedCase() *kase {
	c := h.newCase("run.gate-dispute = \"halt\"\n", planTask{ID: "T1"}, planTask{ID: "T2", Deps: []string{"T1"}})
	c.script(map[string]action{"work T1 1": disputing("T1")})
	r := c.run(nil, briefPath)
	equal(r.code, 10, "the halted run's exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	return c
}

var reRecorded = regexp.MustCompile(`^(T[0-9]+) resumed — pending; recorded (\.vloop/interventions/(I[^/ ]+)\.md)$`)

// resume runs vloop task resume and returns the recorded intervention as
// vloop intervention show --json prints it.
func (c *kase) resume(id string, args ...string) map[string]any {
	head := c.git("rev-parse", "HEAD")
	r := c.vloop(nil, append([]string{"task", "resume", id}, args...)...)
	equal(r.code, 0, "vloop task resume "+id+" exit code (stderr: "+r.err+")")
	m := reRecorded.FindStringSubmatch(r.out)
	need(m != nil && m[1] == id, "vloop task resume %s printed %q, not %q", id, r.out, id+" resumed — pending; recorded .vloop/interventions/I<stamp>-<slug>.md")
	need(c.exists(m[2]), "the printed intervention %s does not exist", m[2])
	equal(c.git("rev-parse", "HEAD"), head, "HEAD after vloop task resume (it commits nothing)")
	s := c.vloop(nil, "intervention", "show", m[3], "--json")
	equal(s.code, 0, "vloop intervention show "+m[3]+" --json exit code ("+s.err+")")
	var in map[string]any
	if err := json.Unmarshal([]byte(s.out), &in); err != nil {
		fail("intervention show --json is not JSON: %v\n%s", err, s.out)
	}
	return in
}

func needIntervention(in map[string]any, want map[string]string, what string) {
	for k, v := range want {
		got, _ := in[k].(string)
		equal(got, v, what+": the intervention's "+k)
	}
}

// [TestB52ResumeDispute] a dispute answered with --note, and with --decline.
func scenarioResumeDispute(h *harness) {
	ctx := "run " + runID + ", iteration 1; run.gate-dispute = halt"
	c := h.haltedCase()
	old := c.task("T1")["notes"].(string)
	in := c.resume("T1", "--note", "gate replaced with vloop task verify")
	needIntervention(in, map[string]string{"phase": "halt", "by": "operator", "kind": "verification-finding", "origin": "plan",
		"automatable": "partly", "summary": "T1's gate was disputed: " + reason, "trigger": evidence, "context": ctx,
		"done": "gate replaced with vloop task verify"}, "resume --note on a dispute")
	t := c.task("T1")
	equal(t["status"], "pending", "T1's status after resume")
	equal(num(t["attempts"]), 0, "T1's attempts after resume")
	equal(t["notes"], "operator: gate replaced with vloop task verify\n\n"+old, "T1's notes after resume --note")
	_, has := t["escalation"]
	need(!has, "T1 still has an escalation after resume: %v", t["escalation"])

	d := h.haltedCase()
	old = d.task("T1")["notes"].(string)
	in = d.resume("T1", "--decline", "the gate is right")
	needIntervention(in, map[string]string{"phase": "halt", "by": "operator", "kind": "decision", "origin": "",
		"automatable": "no", "summary": "T1's gate was disputed: " + reason, "trigger": evidence, "context": ctx,
		"done": "declined: the gate is right"}, "resume --decline on a dispute")
	t = d.task("T1")
	equal(t["status"], "pending", "T1's status after resume --decline")
	equal(num(t["attempts"]), 0, "T1's attempts after resume --decline")
	equal(t["notes"], "operator declined: the gate is right\n\n"+old, "T1's notes after resume --decline")
	_, has = t["escalation"]
	need(!has, "T1 still has an escalation after resume --decline")
}

// [TestB52Resume, its refusals]
func scenarioResumeErrors(h *harness) {
	c := h.haltedCase()
	const usage = "vloop: give exactly one of --note and --decline"
	for _, args := range [][]string{{}, {"--note", "a", "--decline", "b"}, {"--note", ""}, {"--decline", ""}} {
		r := c.vloop(nil, append([]string{"task", "resume", "T1"}, args...)...)
		equal(r.code, 2, fmt.Sprintf("vloop task resume T1 %q exit code", args))
		equal(r.err, usage, fmt.Sprintf("vloop task resume T1 %q stderr", args))
	}
	r := c.vloop(nil, "task", "resume", "T2", "--note", "x")
	equal(r.code, 1, "vloop task resume T2 (pending) exit code")
	equal(r.err, "vloop: T2 is pending, not awaiting the operator", "vloop task resume T2 (pending) stderr")
	u := c.vloop(nil, "task", "resume", "T9", "--note", "x")
	ref := c.vloop(nil, "task", "show", "T9")
	need(u.code != 0, "vloop task resume T9 (unknown) exits 0")
	equal(u.code, ref.code, "vloop task resume T9 exits as vloop task show T9 does")
	c.resume("T1", "--note", "granted")
	r = c.vloop(nil, "task", "resume", "T1", "--note", "again")
	equal(r.code, 1, "vloop task resume T1 a second time exit code")
	equal(r.err, "vloop: T1 is pending, not awaiting the operator", "vloop task resume T1 a second time stderr")
}

// vloop task reset clears an awaiting task, recording nothing.
func scenarioReset(h *harness) {
	c := h.haltedCase()
	before, _ := filepath.Glob(filepath.Join(c.repo, ".vloop", "interventions", "I*.md"))
	r := c.vloop(nil, "task", "reset", "T1")
	equal(r.code, 0, "vloop task reset T1 exit code ("+r.err+")")
	t := c.task("T1")
	equal(t["status"], "pending", "T1's status after reset")
	_, has := t["escalation"]
	need(!has, "T1 still has an escalation after reset")
	after, _ := filepath.Glob(filepath.Join(c.repo, ".vloop", "interventions", "I*.md"))
	equal(len(after), len(before), "intervention records after vloop task reset")
}

// The fences deny vloop task resume to every session.
func scenarioFence(h *harness) {
	c := h.newCase("")
	for _, p := range []string{"plan", "work", "review", "second-review", "gate-review", "verify", "review-brief"} {
		r := c.vloop(nil, "fence", "check", "--phase", p, "--root", ".", "--tool", "bash", "vloop task resume T1 --note x")
		equal(r.code, 1, p+" fence: vloop task resume exit code ("+r.out+")")
		need(strings.HasPrefix(r.out, "deny: "), "%s fence does not deny vloop task resume: %s", p, r.out)
	}
}

// ---------------------------------------------------------------- T4: E3

func request() map[string]string {
	return map[string]string{
		"needed":      "add the deploy token as DEPLOY_TOKEN in the repository's secrets",
		"why":         "S-2: a session may not read or write credentials",
		"done":        "the deploy step reads DEPLOY_TOKEN and is otherwise complete",
		"check":       "vloop task gate T3 passes",
		"kind":        "context-supply",
		"automatable": "partly",
	}
}

func requesting(id string) action {
	return action{Files: map[string]string{"out/" + id + ".req": "partial\n"}, Outcome: "blocked", Request: request()}
}

// requestCase is TestB52RequestConcurred's repository after its run.
func (h *harness) requestCase() (*kase, result) {
	c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2"}, planTask{ID: "T3"}, planTask{ID: "T4", Deps: []string{"T3"}})
	c.script(map[string]action{
		"work T3 1":   requesting("T3"),
		"review T3 1": {Verdict: "none", RequestRuling: map[string]string{"ruling": "concur", "reason": ruleWhy}},
	})
	return c, c.run(nil, briefPath)
}

// [TestB52RequestConcurred]
func scenarioRequestConcur(h *harness) {
	c, r := h.requestCase()
	q := request()
	equal(r.code, 10, "vloop run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	needLine(r, "   OPERATOR REQUEST T3 — the review concurred; T3 awaits the operator", "concur")
	needLine(r, awaitsLine("T3"), "concur")
	equal(c.count("review T3"), 1, "review sessions of T3 (/vloop:review T3)")
	equal(c.count("second-review T3"), 0, "second reviews of T3")
	e := c.needAwaiting("T3", 3, "request", "T3 needed the operator: "+q["needed"], q["why"], "the review concurred: "+ruleWhy, "concur")
	equal(e["kind"], q["kind"], "concur: escalation.kind")
	equal(e["automatable"], q["automatable"], "concur: escalation.automatable")
	equal(c.task("T3")["notes"], strings.Join([]string{
		"operator request: " + q["needed"], "why: " + q["why"], "check: " + q["check"],
		"kind: " + q["kind"] + " · automatable: " + q["automatable"], "the review concurred: " + ruleWhy}, "\n"), "T3's notes")
	equal(obj(c.iteration(3)["operator_request"], "iteration 3's operator_request")["ruling"], "concur", "iteration 3's operator_request.ruling")
	equal(c.git("ls-files", "out/T3.req"), "out/T3.req", "the request's work is committed with the iteration")
	c.needAllCommitted("concur")
	c.status(runID+" — blocked · 2/4 done · 0 blocked · 1 awaiting the operator · iteration 3", 1, "concur")
}

// [TestB52RequestRejected] a reject, and a missing ruling, which is a reject.
func scenarioRequestReject(h *harness) {
	for _, k := range []struct {
		name   string
		review action
		notes  string
	}{
		{"reject", action{Verdict: "none", RequestRuling: map[string]string{"ruling": "reject", "reason": ruleWhy}}, "operator request rejected: " + ruleWhy},
		{"no ruling", action{Verdict: "none"}, ""},
	} {
		c := h.newCase("", planTask{ID: "T3"}, planTask{ID: "T4"})
		c.script(map[string]action{"work T3 1": requesting("T3"), "review T3 1": k.review})
		r := c.run(nil, "--max-iterations", "1", briefPath)
		equal(r.code, 4, k.name+": vloop run --max-iterations 1 exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
		needLine(r, "   OPERATOR REQUEST T3 — the review rejected it; back to work", k.name)
		t := c.task("T3")
		equal(t["status"], "pending", k.name+": T3's status")
		equal(num(t["attempts"]), 1, k.name+": T3's attempts")
		notes, _ := t["notes"].(string)
		if k.notes != "" {
			equal(notes, k.notes, k.name+": T3's notes")
		} else {
			need(strings.HasPrefix(notes, "operator request rejected: "), "%s: T3's notes: %q", k.name, notes)
		}
		_, has := t["escalation"]
		need(!has, "%s: a rejected request left an escalation", k.name)
		rec := c.iteration(1)
		equal(rec["outcome"], "rejected", k.name+": iteration 1's outcome")
		equal(obj(rec["operator_request"], "iteration 1's operator_request")["ruling"], "reject", k.name+": iteration 1's operator_request.ruling")
	}
}

// [TestB52NoStall] concurred requests on T1 and T2, stall limit 2: exit 10.
func scenarioRequestNoStall(h *harness) {
	concur := action{Verdict: "none", RequestRuling: map[string]string{"ruling": "concur", "reason": ruleWhy}}
	c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2"},
		planTask{ID: "T3", Deps: []string{"T1"}}, planTask{ID: "T4", Deps: []string{"T2"}})
	c.script(map[string]action{"work T1 1": requesting("T1"), "review T1 1": concur, "work T2 1": requesting("T2"), "review T2 1": concur})
	r := c.run(nil, "--stall-limit", "2", briefPath)
	equal(r.code, 10, "vloop run exit code, not 3 (stdout: "+r.out+"\nstderr: "+r.err+")")
	i1, i2 := lineIndex(r.all(), awaitsLine("T1")), lineIndex(r.all(), awaitsLine("T2"))
	need(i1 >= 0 && i2 > i1, "the run does not print T1's then T2's awaiting line, in plan order:\n%s\n%s", r.out, r.err)
}

// [TestB52Resume] a concurred request answered with --note.
func scenarioResumeRequest(h *harness) {
	c, r := h.requestCase()
	equal(r.code, 10, "the request's run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	q := request()
	in := c.resume("T3", "--note", "granted the token")
	needIntervention(in, map[string]string{"phase": "halt", "by": "operator", "kind": q["kind"], "automatable": q["automatable"],
		"origin": "", "summary": "T3 needed the operator: " + q["needed"], "trigger": q["why"],
		"context": "run " + runID + ", iteration 3; the review concurred: " + ruleWhy, "done": "granted the token"}, "resume a request")
	t := c.task("T3")
	equal(t["status"], "pending", "T3's status after resume")
	_, has := t["escalation"]
	need(!has, "T3 still has an escalation after resume")
	need(strings.HasPrefix(t["notes"].(string), "operator: granted the token\n\n"), "T3's notes after resume: %q", t["notes"])
}

// ---------------------------------------------------------------- T5: E4, E5

func ruling(kind, verify string) map[string]string {
	m := map[string]string{"ruling": kind, "reason": ruleWhy}
	if verify != "" {
		m["verify"] = verify
	}
	return m
}

// [TestB52DisputeReplaced]
func scenarioReplaced(h *harness) {
	c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2"})
	c.script(map[string]action{
		"work T1 1":   disputing("T1"),
		"ruling T1 1": {GateRuling: ruling("replace", gateCommand("T1")), Folder: map[string]string{"gate.ps1": altGate("T1")}},
	})
	r := c.run(nil, briefPath)
	equal(r.code, 0, "vloop run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	needLine(r, "   GATE DISPUTE T1 — the gate review replaced the gate; it fails without the task's work and passes with it", "replaced")
	need(hasTrimmedLine(r.all(), "gate replaced by the loop: T1 — "+ruleWhy), "the end of the run does not list %q:\n%s\n%s", "gate replaced by the loop: T1 — "+ruleWhy, r.out, r.err)
	need(strings.Contains(strings.Join(lines(c.readCalls()), "\n"), "/vloop:gate-review T1"), "no session was started with /vloop:gate-review T1")
	equal(c.count("ruling T1"), 1, "ruling sessions on T1")
	in := c.disputeInput("T1-1")
	equal(in["task"], "T1", "gate-dispute.json task")
	equal(in["reason"], reason, "gate-dispute.json reason")
	equal(in["evidence"], evidence, "gate-dispute.json evidence")
	equal(in["verify"], gateCommand("T1"), "gate-dispute.json verify")
	equal(num(in["exit"]), 1, "gate-dispute.json exit (the gate run on the work)")
	log, err := os.ReadFile(filepath.Join(c.fake, "dispute-T1-1.log"))
	need(err == nil && strings.Contains(string(log), "out/T1.txt is missing"), "gate-dispute.log does not hold the gate's output: %q", string(log))
	t := c.task("T1")
	equal(t["status"], "done", "T1's status")
	equal(c.count("review T1"), 1, "review sessions of T1 after the replacement")
	hist, _ := t["gate_history"].([]any)
	equal(len(hist), 1, "T1's gate_history entries")
	g := obj(hist[0], "gate_history[0]")
	equal(g["by"], "loop", "gate_history[0].by")
	equal(g["reason"], "gate review: "+ruleWhy, "gate_history[0].reason")
	equal(t["verify"], gateCommand("T1"), "T1's verify")
	got, _ := c.read(".vloop/state/gates/T1/gate.ps1")
	equal(got, altGate("T1"), "T1's gate folder holds the replacement")
	equal(obj(c.iteration(1)["gate_dispute"], "iteration 1's gate_dispute")["ruling"], "replace", "iteration 1's gate_dispute.ruling")
	equal(c.iteration(1)["outcome"], "done", "iteration 1's outcome")
	c.needAllCommitted("replaced")
	c.validate("state/v2", c.plan(), true, "the plan after a loop replacement")
}

func (c *kase) readCalls() string {
	raw, _ := os.ReadFile(filepath.Join(c.fake, "calls.log"))
	return string(raw)
}

func (c *kase) disputeInput(tag string) map[string]any {
	raw, err := os.ReadFile(filepath.Join(c.fake, "dispute-"+tag+".json"))
	need(err == nil, "the ruling session %s found no .vloop/tmp/gate-dispute.json", tag)
	m := map[string]any{}
	if err := json.Unmarshal(raw, &m); err != nil {
		fail("gate-dispute.json is not JSON: %v\n%s", err, raw)
	}
	return m
}

// replaceAfterFailCase: T1's first iteration fails its gate with out/T1.alt
// committed; its second disputes and the ruling replaces the gate with one
// that checks out/T1.alt. Only a checkout from before T1's first iteration
// lacks it.
func (h *harness) replaceAfterFailCase() (*kase, result) {
	c := h.newCase("", planTask{ID: "T1"})
	c.script(map[string]action{
		"work T1 1":   {Files: map[string]string{"out/T1.alt": "done\n"}, Outcome: "done"},
		"work T1 2":   {Files: map[string]string{"out/T1.alt": "done again\n"}, Outcome: "blocked", Dispute: dispute(), SleepMS: 1500},
		"ruling T1 1": {GateRuling: ruling("replace", gateCommand("T1")), Folder: map[string]string{"gate.ps1": altGate("T1")}},
	})
	return c, c.run(nil, briefPath)
}

// E5's third condition: the tree before the task's first iteration, not HEAD.
func scenarioReplaceAfterFail(h *harness) {
	c, r := h.replaceAfterFailCase()
	equal(r.code, 0, "vloop run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	needLine(r, "   GATE DISPUTE T1 — the gate review replaced the gate; it fails without the task's work and passes with it", "replace after a gate failure")
	equal(c.task("T1")["status"], "done", "T1's status")
	equal(c.iteration(1)["outcome"], "gate_failed", "iteration 1's outcome")
}

// [TestB52ReplacementRefused] one case per condition, each exit 10.
func scenarioRefused(h *harness) {
	shape := "has a shape problem: gate shape rejected: T1  diffs against main rather than HEAD; a gate re-runs for the life of the plan and that baseline decays on the next commit"
	for _, k := range []struct {
		name, verify, gate, problem string
	}{
		{"exit 0", gateCommand("T1"), "exit 0\n", "passes without the task's work"},
		{"writes a file", gateCommand("T1"), "Set-Content -Path stray.txt -Value x\nexit 1\n", "changes the tree without the task's work"},
		{"holds the check", checkRun + "; " + gateCommand("T1"), altGate("T1"), "runs the check go"},
		{"fails on the work", gateCommand("T1"), "exit 1\n", "fails on the work"},
		{"fixed ref", "git diff --quiet main -- out; " + gateCommand("T1"), altGate("T1"), shape},
	} {
		c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2", Deps: []string{"T1"}})
		c.script(map[string]action{
			"work T1 1":   disputing("T1"),
			"ruling T1 1": {GateRuling: ruling("replace", k.verify), Folder: map[string]string{"gate.ps1": k.gate}},
		})
		r := c.run(nil, briefPath)
		equal(r.code, 10, k.name+": vloop run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
		needLine(r, "   GATE DISPUTE T1 — the replacement gate "+k.problem+"; T1 awaits the operator", k.name)
		t := c.task("T1")
		hist, _ := t["gate_history"].([]any)
		equal(len(hist), 0, k.name+": T1's gate_history entries")
		equal(t["verify"], gateCommand("T1"), k.name+": T1's verify")
		got, _ := c.read(".vloop/state/gates/T1/gate.ps1")
		equal(got, gateScript("T1"), k.name+": T1's gate.ps1 is restored")
		entries, _ := os.ReadDir(filepath.Join(c.repo, ".vloop", "state", "gates", "T1"))
		equal(len(entries), 1, k.name+": files in T1's gate folder")
		need(!c.exists("stray.txt"), "%s: the replacement's file reached the working tree", k.name)
		c.needAwaiting("T1", 1, "dispute", "T1's gate was disputed: "+reason, evidence, "the replacement gate "+k.problem, k.name)
		needNotes(t["notes"].(string), disputeNote(reason, evidence), "the replacement gate "+k.problem, k.name)
		equal(obj(c.iteration(1)["gate_dispute"], "iteration 1's gate_dispute")["ruling"], "operator", k.name+": iteration 1's gate_dispute.ruling")
		c.needAllCommitted(k.name)
	}
}

// [TestB52DisputeUpheld] then [TestB52SecondDispute], across two runs.
func scenarioUpheldSecond(h *harness) {
	c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2"})
	c.script(map[string]action{
		"work T2 1":   disputing("T2"),
		"ruling T2 1": {GateRuling: ruling("uphold", "")},
		"work T2 2":   disputing("T2"),
	})
	r := c.run(nil, "--max-iterations", "2", briefPath)
	equal(r.code, 4, "the first run's exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	needLine(r, "   GATE DISPUTE T2 — the gate review upheld the gate; back to work", "upheld")
	t := c.task("T2")
	equal(t["status"], "pending", "T2's status after the uphold")
	equal(num(t["attempts"]), 1, "T2's attempts after the uphold")
	equal(t["notes"], "gate dispute upheld: "+ruleWhy, "T2's notes after the uphold")
	rec := c.iteration(2)
	equal(rec["outcome"], "rejected", "iteration 2's outcome")
	equal(obj(rec["gate_dispute"], "iteration 2's gate_dispute")["ruling"], "uphold", "iteration 2's gate_dispute.ruling")

	r = c.run(nil)
	equal(r.code, 10, "the resumed run's exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	needLine(r, "   GATE DISPUTE T2 — a second dispute on the same task; T2 awaits the operator", "second dispute")
	equal(c.count("ruling T2"), 1, "ruling sessions on T2 (none for the second dispute)")
	t = c.task("T2")
	equal(t["status"], "awaiting-operator", "T2's status after the second dispute")
	equal(num(t["attempts"]), 1, "T2's attempts after the second dispute")
	e := obj(t["escalation"], "T2's escalation")
	equal(e["context"], "run "+runID+", iteration 3; a second dispute on the same task", "T2's escalation.context")
	needNotes(t["notes"].(string), disputeNote(reason, evidence), "a second dispute on the same task", "second dispute")
	rec = c.iteration(3)
	equal(rec["outcome"], "needs_operator", "iteration 3's outcome")
	equal(obj(rec["gate_dispute"], "iteration 3's gate_dispute")["ruling"], "operator", "iteration 3's gate_dispute.ruling")
}

// [TestB52DisputeEscalated] escalate; no ruling file; a replace that changes
// neither the command nor the folder.
func scenarioEscalated(h *harness) {
	for _, k := range []struct {
		name string
		a    action
		why  string
	}{
		{"escalate", action{GateRuling: ruling("escalate", "")}, "the gate review escalated: " + ruleWhy},
		{"no ruling", action{}, ""},
		{"replace changing nothing", action{GateRuling: ruling("replace", gateCommand("T1"))}, ""},
	} {
		c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2", Deps: []string{"T1"}})
		c.script(map[string]action{"work T1 1": disputing("T1"), "ruling T1 1": k.a})
		r := c.run(nil, briefPath)
		equal(r.code, 10, k.name+": vloop run exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
		needLine(r, "   GATE DISPUTE T1 — the gate review escalated it; T1 awaits the operator", k.name)
		equal(c.count("ruling T1"), 1, k.name+": ruling sessions on T1")
		t := c.task("T1")
		equal(t["status"], "awaiting-operator", k.name+": T1's status")
		equal(num(t["attempts"]), 0, k.name+": T1's attempts")
		hist, _ := t["gate_history"].([]any)
		equal(len(hist), 0, k.name+": T1's gate_history entries")
		rec := c.iteration(1)
		equal(rec["outcome"], "needs_operator", k.name+": iteration 1's outcome")
		equal(obj(rec["gate_dispute"], "iteration 1's gate_dispute")["ruling"], "escalate", k.name+": iteration 1's gate_dispute.ruling")
		if k.why != "" {
			c.needAwaiting("T1", 1, "dispute", "T1's gate was disputed: "+reason, evidence, k.why, k.name)
			needNotes(t["notes"].(string), disputeNote(reason, evidence), k.why, k.name)
		}
		c.needAllCommitted(k.name)
	}
}

// ---------------------------------------------------------------- T6: E6

// One replace, one uphold, one concurred request.
func scenarioMetrics(h *harness) {
	c := h.newCase("", planTask{ID: "T1"}, planTask{ID: "T2"}, planTask{ID: "T3"}, planTask{ID: "T4", Deps: []string{"T3"}})
	c.script(map[string]action{
		"work T1 1":   disputing("T1"),
		"ruling T1 1": {GateRuling: ruling("replace", gateCommand("T1")), Folder: map[string]string{"gate.ps1": altGate("T1")}},
		"work T2 1":   disputing("T2"),
		"ruling T2 1": {GateRuling: ruling("uphold", "")},
		"work T3 1":   requesting("T3"),
		"review T3 1": {Verdict: "none", RequestRuling: map[string]string{"ruling": "concur", "reason": ruleWhy}},
	})
	r := c.run(nil, briefPath)
	equal(r.code, 10, "the run's exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	esc := c.escalations()
	gd := obj(esc["gate_disputes"], "escalations.gate_disputes")
	or := obj(esc["operator_requests"], "escalations.operator_requests")
	equal(fmt.Sprintf("%d %d %d %d", num(gd["raised"]), num(gd["replaced"]), num(gd["upheld"]), num(gd["to_operator"])), "2 1 1 0", "escalations.gate_disputes raised replaced upheld to_operator")
	equal(fmt.Sprintf("%d %d %d", num(or["raised"]), num(or["concurred"]), num(or["rejected"])), "1 1 0", "escalations.operator_requests raised concurred rejected")
	t := c.vloop(nil, "metrics", runID)
	equal(t.code, 0, "vloop metrics exit code ("+t.err+")")
	want := " escalations  gate disputes 2 (replaced 1 · upheld 1 · to the operator 0) · operator requests 1 (concurred 1 · rejected 0)"
	i := lineIndex(t.out, want)
	need(i > 0, "vloop metrics lacks the line %q:\n%s", want, t.out)
	need(strings.HasPrefix(lines(t.out)[i-1], " defects"), "the escalations line does not follow the defects line:\n%s", t.out)
}

func (c *kase) escalations() map[string]any {
	j := c.vloop(nil, "metrics", runID, "--json")
	equal(j.code, 0, "vloop metrics --json exit code ("+j.err+")")
	var m map[string]any
	if err := json.Unmarshal([]byte(j.out), &m); err != nil {
		fail("vloop metrics --json is not one JSON object: %v\n%s", err, j.out)
	}
	return obj(m["escalations"], "metrics --json escalations")
}

// A brief with no dispute and no request: zeros, and no text line.
func scenarioMetricsNone(h *harness) {
	c := h.newCase("", planTask{ID: "T1"})
	r := c.run(nil, briefPath)
	equal(r.code, 0, "the run's exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	esc := c.escalations()
	gd := obj(esc["gate_disputes"], "escalations.gate_disputes")
	or := obj(esc["operator_requests"], "escalations.operator_requests")
	for _, k := range []string{"raised", "replaced", "upheld", "to_operator"} {
		v, ok := gd[k]
		need(ok, "escalations.gate_disputes has no %s", k)
		equal(num(v), 0, "escalations.gate_disputes."+k)
	}
	for _, k := range []string{"raised", "concurred", "rejected"} {
		v, ok := or[k]
		need(ok, "escalations.operator_requests has no %s", k)
		equal(num(v), 0, "escalations.operator_requests."+k)
	}
	t := c.vloop(nil, "metrics", runID)
	for _, l := range lines(t.out) {
		need(!strings.HasPrefix(strings.TrimSpace(l), "escalations"), "vloop metrics prints an escalations line with nothing raised: %q", l)
	}
}

// M-4: a gate failure before a loop replacement is the plan's.
func scenarioM4(h *harness) {
	c, r := h.replaceAfterFailCase()
	equal(r.code, 0, "the run's exit code (stdout: "+r.out+"\nstderr: "+r.err+")")
	m := c.vloop(nil, "defect", "list", "--matrix", "--brief", runID)
	equal(m.code, 0, "vloop defect list --matrix exit code ("+m.err+")")
	row := func(origin string) []string {
		for _, l := range lines(m.out) {
			f := strings.Fields(l)
			if len(f) == 5 && f[0] == origin {
				return f
			}
		}
		fail("vloop defect list --matrix has no row %s:\n%s", origin, m.out)
		return nil
	}
	equal(row("plan")[1], "1", "the matrix's plan × gate count (the gate failure before the loop's replacement)")
	equal(row("work")[1], "0", "the matrix's work × gate count")
}
