// The B59 gate oracle: the worked example of
// docs/briefs/B20261213-1215-b59-i192-i173-i134-i54-before-v0-15.loop-brief.md,
// block by block, and the brief's pinned texts.
//
// Usage, from the repository root: go run oracle.go <gate folder> <scenario>...
//
// It builds this checkout's vloop (./cmd/vloop) into a temporary directory and
// drives the binary, in scratch repositories it builds under that directory,
// with a fake home and no VLOOP_* variable of the caller's. It reads the
// repository's files for the texts and the fences, and the gate folder for the
// base copies it compares them with. Nothing is written inside this
// repository; no agent and no network are reached.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

var (
	repoRoot string
	gateDir  string
	temp     string
	vloopBin string
	failures []string
	current  string
)

func fail(format string, a ...any) {
	failures = append(failures, current+": "+fmt.Sprintf(format, a...))
}

var scenarios = map[string]func(){
	"b1": scenarioB1, // R1: comments are not commands
	"b2": scenarioB2, // R2: a gate runs without the plan hash
	"b3": scenarioB3, // R3: the fences have no Write(...) rules
	"b4": scenarioB4, // R5.1, R5.2: the templates, brief new, the copies gone
	"b5": scenarioB5, // R5.4: brief check and the executive summary
	"b6": scenarioB6, // R6: the CLAUDE.md section says it is rewritten
	"r4": scenarioR4, // R4: operate's templates, verbatim
	"r5": scenarioR5, // R5.3: create-brief's text, verbatim
	"g1": scenarioG1, // G1: the texts, and no stale names
}

// needsVloop names the scenarios that drive the binary.
var needsVloop = map[string]bool{"b1": true, "b2": true, "b4": true, "b5": true, "b6": true}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: oracle <gate folder> <scenario>...")
		os.Exit(2)
	}
	var err error
	if repoRoot, err = os.Getwd(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	gateDir = os.Args[1]
	names := os.Args[2:]
	for _, n := range names {
		if _, ok := scenarios[n]; !ok {
			fmt.Fprintln(os.Stderr, "unknown scenario", n)
			os.Exit(2)
		}
	}
	if temp, err = os.MkdirTemp("", "vloop-b59-oracle-"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if real, err := filepath.EvalSymlinks(temp); err == nil {
		temp = real
	}
	code := run(names)
	_ = os.RemoveAll(temp)
	os.Exit(code)
}

func run(names []string) int {
	for _, n := range names {
		if needsVloop[n] {
			vloopBin = filepath.Join(temp, "bin", exeName("vloop"))
			cmd := exec.Command("go", "build", "-buildvcs=false", "-o", vloopBin, "./cmd/vloop")
			cmd.Dir = repoRoot
			if out, err := cmd.CombinedOutput(); err != nil {
				fmt.Printf("FAIL building ./cmd/vloop: %v\n%s\n", err, out)
				return 1
			}
			break
		}
	}
	for _, name := range names {
		before := len(failures)
		current = name
		func() {
			defer func() {
				if r := recover(); r != nil {
					fail("panic: %v", r)
				}
			}()
			scenarios[name]()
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

// ---------------------------------------------------------------- helpers

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func write(path, content string) {
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	must(os.WriteFile(path, []byte(content), 0o644))
}

func readRepo(rel string) (string, bool) {
	raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	if err != nil {
		return "", false
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n"), true
}

func exists(rel string) bool {
	_, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	return err == nil
}

var spaces = regexp.MustCompile(`\s+`)

// squash collapses runs of whitespace, as the brief's texts are compared.
func squash(s string) string { return strings.TrimSpace(spaces.ReplaceAllString(s, " ")) }

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		out = append(out, strings.TrimRight(l, " \t\r"))
	}
	return out
}

// hasLine reports whether a line of s, trimmed, is want.
func hasLine(s, want string) bool {
	for _, l := range lines(s) {
		if strings.TrimSpace(l) == want {
			return true
		}
	}
	return false
}

func indent(s string) string {
	return "      | " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n      | ")
}

// repo is a scratch git repository with a fake home of its own.
type repo struct{ home, work string }

var repoCount int

func newRepo(files map[string]string) *repo {
	repoCount++
	base := filepath.Join(temp, fmt.Sprintf("r%02d", repoCount))
	r := &repo{home: filepath.Join(base, "home"), work: filepath.Join(base, "work")}
	must(os.MkdirAll(r.home, 0o755))
	must(os.MkdirAll(r.work, 0o755))
	cmd := exec.Command("git", "init", "-q", r.work)
	cmd.Env = r.environ()
	if out, err := cmd.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("git init: %v: %s", err, out))
	}
	for rel, content := range files {
		write(filepath.Join(r.work, filepath.FromSlash(rel)), content)
	}
	return r
}

// environ is the caller's environment without any VLOOP_* variable, with the
// fake home and no colour.
func (r *repo) environ(extra ...string) []string {
	drop := map[string]bool{
		"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true, "APPDATA": true,
		"CLAUDE_CONFIG_DIR": true, "NO_COLOR": true, "GIT_CONFIG_GLOBAL": true,
		"GIT_CONFIG_NOSYSTEM": true, "GIT_TERMINAL_PROMPT": true,
	}
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if drop[up] || strings.HasPrefix(up, "VLOOP_") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HOME="+r.home, "USERPROFILE="+r.home, "XDG_CONFIG_HOME="+filepath.Join(r.home, ".config"),
		"APPDATA="+r.home, "CLAUDE_CONFIG_DIR="+filepath.Join(r.home, ".claude"), "NO_COLOR=1",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	return append(env, extra...)
}

type result struct {
	out, err string
	code     int
}

func (r *repo) vloop(extraEnv []string, args ...string) result {
	cmd := exec.Command(vloopBin, args...)
	cmd.Dir = r.work
	cmd.Env = r.environ(extraEnv...)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			panic(fmt.Sprintf("running vloop %s: %v", strings.Join(args, " "), err))
		}
		code = ee.ExitCode()
	}
	norm := func(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
	return result{norm(o.String()), norm(e.String()), code}
}

func (r *repo) read(rel string) string {
	raw, err := os.ReadFile(filepath.Join(r.work, filepath.FromSlash(rel)))
	must(err)
	return string(raw)
}

func describe(res result) string {
	return fmt.Sprintf("exit %d\n    stdout:\n%s\n    stderr:\n%s", res.code, indent(res.out), indent(res.err))
}

const checkBlock = "\n[[check]]\n  name = \"go\"\n  paths = [\"**\"]\n  run = \"go version\"\n"

// planJSON is a valid state/v2 plan with one task, T1, and the verify given.
func planJSON(verify string) string {
	doc := map[string]any{
		"schema": "state/v2", "run_id": "", "brief": "",
		"base":   "3f9c2ab41d7e5c0a8b6f1e2d3c4b5a69788796a5",
		"branch": "", "status": "planning", "iteration": 0,
		"created": "2026-12-13T12:00:00Z", "updated": "2026-12-13T12:00:00Z",
		"shell": "pwsh", "checks": []any{}, "gate_scratch": []any{},
		"gate_review": map[string]any{"rounds": 0, "verdict": ""},
		"tasks": []any{map[string]any{
			"id": "T1", "title": "Do T1", "goal": "A goal. It has two sentences.", "kind": "feature",
			"fixtures": "", "references": []any{}, "depends_on": []any{},
			"acceptance": []any{"It works."}, "verify": verify,
			"status": "pending", "attempts": 0, "notes": "",
		}},
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	must(err)
	return string(raw) + "\n"
}

// ---------------------------------------------------------------- block 1

const shapeLine = "gate shape rejected: T1  .vloop/state/gates/T1/check.ps1 calls bash, which is not on every platform in platforms (macos, windows); use a pwsh cmdlet or the project's own toolchain"

const gateVerify = "pwsh -NoProfile -File .vloop/state/gates/T1/check.ps1"

func scenarioB1() {
	type c struct {
		label, content, verify string
		refused                bool
	}
	cases := []c{
		// block 1, row by row
		{"shebang", "#!/usr/bin/env pwsh\nWrite-Output ok", gateVerify, false},
		{"line comment", "# runs a step (bash x.sh)\nWrite-Output ok", gateVerify, false},
		{"block comment", "<#\nbash x.sh runs first\n#>\nWrite-Output ok", gateVerify, false},
		{"# in a quoted string", "Write-Output 'a # (bash x.sh)'", gateVerify, false},
		{"a call after a comment line", "# a note\n& bash x.sh", gateVerify, true},
		{"# inside a word", "Write-Output a#b (bash x.sh)", gateVerify, true},
		// R1's rules beyond the rows: a comment ends with its line, a block
		// comment with its #>, and the verify command is read the same way
		{"a call on the line after an end-of-line comment", "Write-Output ok # note\nbash x.sh", gateVerify, true},
		{"a call after a closed block comment", "<#\nnote\n#>\n& bash x.sh", gateVerify, true},
		{"a comment in the verify command", "Write-Output ok", gateVerify + " # see (bash x.sh)", false},
	}
	for _, x := range cases {
		r := newRepo(map[string]string{
			".vloop/config.toml":              "shell = \"pwsh\"\nplatforms = [\"macos\", \"windows\"]\n" + checkBlock,
			".vloop/state/state.json":         planJSON(x.verify),
			".vloop/state/gates/T1/check.ps1": x.content,
		})
		res := r.vloop(nil, "task", "validate")
		if !x.refused {
			if res.code != 0 || strings.Contains(res.out+res.err, "gate shape rejected") {
				fail("%s: %q: want exit 0 and no \"gate shape rejected\", got %s", x.label, x.content, describe(res))
			}
			continue
		}
		found := false
		for _, l := range lines(res.out) {
			if strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "✗")) == shapeLine {
				found = true
			}
		}
		if res.code != 1 || !found {
			fail("%s: %q: want exit 1 and the line %q on stdout, got %s", x.label, x.content, shapeLine, describe(res))
		}
	}
}

// ---------------------------------------------------------------- block 2

func scenarioB2() {
	verify := "if ($env:VLOOP_PLAN_SHA256) { 'leaked'; exit 3 }; 'clean'"
	plan := planJSON(verify)
	r := newRepo(map[string]string{
		".vloop/config.toml":      "shell = \"pwsh\"\n" + checkBlock,
		".vloop/state/state.json": plan,
	})
	sum := sha256.Sum256([]byte(r.read(".vloop/state/state.json")))
	digest := hex.EncodeToString(sum[:])

	res := r.vloop([]string{"VLOOP_PLAN_SHA256=" + digest}, "task", "gate", "T1")
	if res.code != 0 || !hasLine(res.out, "clean") || hasLine(res.out, "leaked") {
		fail("the right hash: want exit 0, a stdout line \"clean\" and none \"leaked\", got %s", describe(res))
	}

	res = r.vloop([]string{"VLOOP_PLAN_SHA256=" + strings.Repeat("0", 64)}, "task", "gate", "T1")
	both := res.out + res.err
	if res.code != 1 || !strings.Contains(both, "the plan was changed during this session") ||
		hasLine(both, "clean") || hasLine(both, "leaked") {
		fail("64 zeros: want exit 1, \"the plan was changed during this session\", and neither \"clean\" nor \"leaked\", got %s", describe(res))
	}
}

// ---------------------------------------------------------------- block 3

var fences = []string{"gate-review.json", "plan.json", "review-brief.json", "review.json", "verify.json", "work.json"}

// dropWrites is v with every string entry starting "Write(" removed from
// every list, at any depth, the rest in order.
func dropWrites(v any) any {
	switch x := v.(type) {
	case []any:
		out := []any{}
		for _, e := range x {
			if s, ok := e.(string); ok && strings.HasPrefix(s, "Write(") {
				continue
			}
			out = append(out, dropWrites(e))
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			out[k] = dropWrites(e)
		}
		return out
	}
	return v
}

func writeEntries(v any) []string {
	var out []string
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok && strings.HasPrefix(s, "Write(") {
				out = append(out, s)
			}
			out = append(out, writeEntries(e)...)
		}
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, writeEntries(x[k])...)
		}
	}
	return out
}

func scenarioB3() {
	got, err := filepath.Glob(filepath.Join(repoRoot, "fence", "*.json"))
	must(err)
	var names []string
	for _, p := range got {
		names = append(names, filepath.Base(p))
	}
	sort.Strings(names)
	if strings.Join(names, " ") != strings.Join(fences, " ") {
		fail("fence/*.json is %v, want the six files %v", names, fences)
	}
	for _, name := range fences {
		curText, ok := readRepo("fence/" + name)
		if !ok {
			fail("fence/%s is missing", name)
			continue
		}
		baseRaw, err := os.ReadFile(filepath.Join(gateDir, "fence-base", name))
		must(err)
		var cur, base any
		if err := json.Unmarshal([]byte(curText), &cur); err != nil {
			fail("fence/%s is not JSON: %v", name, err)
			continue
		}
		must(json.Unmarshal(baseRaw, &base))
		if w := writeEntries(cur); len(w) > 0 {
			fail("fence/%s still holds %d entries starting \"Write(\": %v", name, len(w), w)
		}
		if !reflect.DeepEqual(dropWrites(cur), dropWrites(base)) {
			fail("fence/%s is not its base version minus its \"Write(\" entries, in the same order", name)
		}
	}
}

// ---------------------------------------------------------------- block 4

func scenarioB4() {
	for _, lang := range []string{"en", "es"} {
		want, err := os.ReadFile(filepath.Join(gateDir, "brief-"+lang+".md"))
		must(err)
		got, ok := readRepo("internal/brief/templates/" + lang + ".md")
		if !ok {
			fail("internal/brief/templates/%s.md is missing", lang)
		} else if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
			fail("internal/brief/templates/%s.md is not byte-equal to the base's plugin/skills/create-brief/templates/brief-%s.md", lang, lang)
		}
	}
	for _, gone := range []string{"plugin/skills/create-brief/templates", "internal/cli/plugin_templates_test.go"} {
		if exists(gone) {
			fail("%s still exists", gone)
		}
	}

	type c struct{ lang, heading, goal string }
	for _, x := range []c{{"en", "## Executive summary", "**The goal:**"}, {"es", "## Resumen ejecutivo", "**El objetivo:**"}} {
		r := newRepo(map[string]string{".vloop/config.toml": "language = \"" + x.lang + "\"\n" + checkBlock})
		res := r.vloop(nil, "brief", "new", "demo")
		if res.code != 0 {
			fail("%s: vloop brief new demo: want exit 0, got %s", x.lang, describe(res))
			continue
		}
		rel := strings.TrimSpace(lines(res.out)[0])
		raw, err := os.ReadFile(filepath.Join(r.work, filepath.FromSlash(rel)))
		if err != nil {
			fail("%s: vloop brief new demo printed %q, which cannot be read: %v", x.lang, rel, err)
			continue
		}
		hasHeading, hasGoal := false, false
		for _, l := range lines(string(raw)) {
			if strings.TrimSpace(l) == x.heading {
				hasHeading = true
			}
			if strings.HasPrefix(l, x.goal) {
				hasGoal = true
			}
		}
		if !hasHeading || !hasGoal {
			fail("%s: the brief vloop brief new wrote lacks the line %q (%v) or a line starting %q (%v)", x.lang, x.heading, hasHeading, x.goal, hasGoal)
		}
	}
}

// ---------------------------------------------------------------- block 5

const enRest = `## What it is

A thing.

## Why this shape, and what was rejected

Because.

## Binding references

- ` + "`docs/x.md`" + ` — the error contract

## Behaviour contract

An unknown id exits 1 with a message.

## Worked example — the happy path

` + "```" + `
$ a
ok
` + "```" + `

## Out of scope

- one
- two

## Constraints

- Go.

## Shape

6 to 9 tasks.
`

const esRest = `## Qué es

Una cosa.

## Por qué esta forma, y qué se descartó

Porque sí.

## Referencias vinculantes

- ` + "`docs/x.md`" + ` — el contrato de errores

## Contrato de comportamiento

Un id desconocido termina con código de salida 1.

## Ejemplo trabajado — el caso feliz

` + "```" + `
$ a
ok
` + "```" + `

## Fuera de alcance

- uno
- dos

## Restricciones

- Go.

## Forma

6 a 9 tareas.
`

func frontmatter(desc, seeds string) string {
	return "---\nname: demo.loop-brief\ndescription: " + desc + "\nkind: brief\nstatus: ready\ncreated: 2026-12-13\nseeds: " + seeds + "\ndepends-on: []\n---\n# Brief demo\n\n"
}

const passLine = "✓ has an executive summary with its goal"

func scenarioB5() {
	enFM := frontmatter("Build a", "A run that builds a")
	esFM := frontmatter("Construir a", "Una ejecución que construye a")
	enSummary := "## Executive summary\n\nToday a is missing.\n\n**The goal:** a exists.\n\n- **R1 — a.** It matters.\n\nNothing else changes.\n\n"
	esSummary := "## Resumen ejecutivo\n\nHoy falta a.\n\n**El objetivo:** a existe.\n\n- **R1 — a.** Importa.\n\nNada más cambia.\n\n"
	enNoGoal := "## Executive summary\n\nToday a is missing.\n\n- **R1 — a.** It matters.\n\n"
	esNoGoal := "## Resumen ejecutivo\n\nHoy falta a.\n\n- **R1 — a.** Importa.\n\n"
	// the goal line only outside the summary: B-4, the rule reads the summary
	enGoalElsewhere := strings.Replace(enRest, "A thing.\n", "A thing.\n\n**The goal:** a exists.\n", 1)

	type c struct {
		label, lang, text, want string
		zeroWarnings            bool
	}
	cases := []c{
		{"en, with its summary and goal line", "en", enFM + enSummary + enRest, passLine, true},
		{"en, without the section", "en", enFM + enRest, "! no executive summary — nothing states the goal in a minute", false},
		{"en, the section without its goal line", "en", enFM + enNoGoal + enRest, "! executive summary has no **The goal:** line", false},
		{"en, the goal line outside the section only", "en", enFM + enNoGoal + enGoalElsewhere, "! executive summary has no **The goal:** line", false},
		{"es, with its summary and goal line", "es", esFM + esSummary + esRest, passLine, true},
		{"es, the section without its goal line", "es", esFM + esNoGoal + esRest, "! executive summary has no **El objetivo:** line", false},
	}
	for _, x := range cases {
		r := newRepo(map[string]string{
			".vloop/config.toml":             "language = \"" + x.lang + "\"\n" + checkBlock,
			"docs/x.md":                      "# x\n",
			"docs/briefs/demo.loop-brief.md": x.text,
		})
		res := r.vloop(nil, "brief", "check", "docs/briefs/demo.loop-brief.md")
		if res.code != 0 || !hasLine(res.out, x.want) {
			fail("%s: want exit 0 and the line %q, got %s", x.label, x.want, describe(res))
			continue
		}
		if !x.zeroWarnings {
			continue
		}
		if !hasLine(res.out, "ok, 0 warning(s)") {
			fail("%s: want 0 warnings, got %s", x.label, describe(res))
		}
		// the summary's line comes first among the section checks
		ls := lines(res.out)
		for i, l := range ls {
			if strings.TrimSpace(l) == "✓ frontmatter is valid" {
				if i+1 >= len(ls) || strings.TrimSpace(ls[i+1]) != passLine {
					fail("%s: the line after \"✓ frontmatter is valid\" is not %q:\n%s", x.label, passLine, indent(res.out))
				}
			}
		}
	}
}

// ---------------------------------------------------------------- block 6

// baseSection is the base's Section(version) up to its last line, verbatim.
const baseSection = `<!-- vloop:begin -->
## vloop

Sessions started by the vloop loop (plan, gate review, work, review, second review, verify) follow these rules:

1. Use repo-relative paths only, in files, logs and commit messages.
2. A work session does one task and stops; it does not start the next one.
3. Sessions never commit, set a task status or move git refs; the driver does.
4. A task is done only when its gate passes and the review passes it.
5. Halting cleanly with an account of what blocked you is a success; faking progress is the only failure.

In an interactive session you are the operator's hands: follow the operator's playbook (/vloop:operate), not these session rules. To write a brief, follow /vloop:create-brief; to review one, run /vloop:review-brief in a separate session. If /vloop:operate is not available, the vloop plugin is not loaded: say so, give the user the ways to load it (in Claude Code, claude plugin install vloop@vloop --scope project, after claude plugin marketplace add mvelosop/vloop@stable if Claude does not know the marketplace, or claude --plugin-dir "$(vloop plugin path)"; in Copilot CLI, trust this folder, since .claude/settings.json declares the plugin, or copilot plugin install vloop@vloop after copilot plugin marketplace add mvelosop/vloop#stable, or copilot --plugin-dir "$(vloop plugin path)"), and meanwhile work from vloop --help.

When the default branch has moved, the current plan — .vloop/state/state.json, .vloop/state/plan.md and .vloop/state/gates/ — is one unit, and the work branch's survives whole: never mixed with the default branch's, never replaced by it. Bring the default branch into the work branch with a merge, not a rebase, and keep those three from the work branch; /vloop:operate has the commands. The squash then carries the branch's plan to the default branch. The run records beside them (the run, journal, metrics and brief-review folders, .vloop/interventions/ and .vloop/defects/) are named for their brief, run or date and do not conflict.

`

const newLast = "Written by vloop %s. `vloop upgrade` rewrites this section, from its vloop:begin comment to its vloop:end comment, so edits here are lost; put your own rules outside it."

func scenarioB6() {
	mine := "# Mine\n\nKeep this.\n"
	r := newRepo(map[string]string{"CLAUDE.md": mine})
	v := r.vloop(nil, "version")
	f := strings.Fields(v.out)
	if v.code != 0 || len(f) < 2 || f[0] != "vloop" {
		fail("vloop version: want exit 0 and \"vloop <version> ...\", got %s", describe(v))
		return
	}
	version := f[1]
	res := r.vloop(nil, "init")
	if res.code != 0 {
		fail("vloop init: want exit 0, got %s", describe(res))
		return
	}
	md := strings.ReplaceAll(r.read("CLAUDE.md"), "\r\n", "\n")
	last := fmt.Sprintf(newLast, version)
	ls := lines(md)
	end := -1
	for i, l := range ls {
		if l == "<!-- vloop:end -->" {
			end = i
		}
	}
	if end < 1 || ls[end-1] != last {
		got := ""
		if end >= 1 {
			got = ls[end-1]
		}
		fail("the line right before <!-- vloop:end --> is %q, want %q", got, last)
	}
	if !strings.HasPrefix(md, mine) {
		fail("CLAUDE.md does not start with %q, byte for byte:\n%s", mine, indent(md))
	}
	want := mine + "\n" + baseSection + last + "\n<!-- vloop:end -->\n"
	if md != want {
		fail("CLAUDE.md is not the kept text, a blank line, and the base's section with only its last line changed:\n%s\n    want\n%s", indent(md), indent(want))
	}
}

// ---------------------------------------------------------------- R4

func need(ok bool, format string, a ...any) {
	if !ok {
		fail(format, a...)
	}
}

func scenarioR4() {
	const path = "plugin/skills/operate/SKILL.md"
	raw, ok := readRepo(path)
	if !ok {
		fail("%s is missing", path)
		return
	}
	s := squash(raw)
	r41 := squash("--recommended <n> --why '<why you recommended it>' \\\n  --decided-option <n> --decided '<what they decided, in their terms>' \\")
	r42 := "`<n>` is the option's number, in the order of the `--option`s, from 1."
	r43 := "With `--kind verification-finding`, add `--origin <brief|plan|work|env>`; vloop refuses `--origin` with any other kind."
	decisionEnd := squash("--context '<run, iteration, task; commit or files; triggering output, briefly; what changed>'\n```")
	interventionEnd := squash("--automation '<what would automate it>'\n```")

	need(strings.Contains(s, r41), "%s: R4.1, the decision template does not read %q", path, r41)
	need(!strings.Contains(s, "<which option you recommended>") && !strings.Contains(s, "<the option they took>"),
		"%s: R4.1, the decision template still names the option's text", path)
	need(strings.Contains(s, r42), "%s: R4.2 sentence missing: %q", path, r42)
	need(strings.Contains(s, decisionEnd+" "+r42), "%s: R4.2 does not start the paragraph right after the decision template", path)
	need(strings.Contains(s, r43), "%s: R4.3 sentence missing: %q", path, r43)
	need(strings.Contains(s, interventionEnd+" "+r43+" `automatable` answers"),
		"%s: R4.3 is not a paragraph of its own right after the intervention template, before \"`automatable` answers\"", path)
}

// ---------------------------------------------------------------- R5.3

func scenarioR5() {
	const path = "plugin/skills/create-brief/SKILL.md"
	raw, ok := readRepo(path)
	if !ok {
		fail("%s is missing", path)
		return
	}
	s := squash(raw)
	para := "The file next to this one, `guidelines.md`, is part of the skill: what makes a brief good. Read it before you write. The brief's shape is the template `vloop brief new` writes."
	step := "Fill it following the template it wrote and `guidelines.md`."
	need(strings.Contains(s, para), "%s: R5.3 paragraph missing: %q", path, para)
	need(strings.Contains(s, para+" ## 0. What the operator hands you"),
		"%s: R5.3 paragraph is not where \"The two files next to this one\" was, right before \"## 0. What the operator hands you\"", path)
	need(!strings.Contains(s, "The two files next to this one"), "%s: the old paragraph is still there", path)
	need(strings.Contains(s, "2. "+step), "%s: step 4 does not read %q", path, "2. "+step)
	need(!strings.Contains(raw, "templates/brief-"), "%s: still names templates/brief-", path)
}

// ---------------------------------------------------------------- G1

func scenarioG1() {
	type t struct{ path, anchor, text, where string }
	texts := []t{
		{
			"docs/domain/briefing/brief.md",
			"| --- | --- | --- |",
			"| Executive summary | Resumen ejecutivo | a missing section is a warning, and so is one with no **The goal:** (**El objetivo:**) line |",
			"the Sections table's first row, before \"What it is\"",
		},
		{
			"docs/domain/execution/task.md",
			"checked against `VLOOP_PLAN_SHA256`.",
			"A gate itself runs without `VLOOP_PLAN_SHA256`, so a `vloop` it runs in a scratch repository plans freely.",
			"right after \"checked against `VLOOP_PLAN_SHA256`.\"",
		},
		{
			"docs/guide/concepts.md",
			"checked with `vloop brief check`.",
			"It opens with an executive summary: the problem, a **The goal:** line and one bullet per item; `brief check` warns when either is missing.",
			"right after the sentence ending \"checked with `vloop brief check`.\"",
		},
	}
	for _, x := range texts {
		raw, ok := readRepo(x.path)
		if !ok {
			fail("%s is missing", x.path)
			continue
		}
		s := squash(raw)
		if !strings.Contains(s, x.text) {
			fail("%s: text missing (verbatim, whitespace collapsed): %q", x.path, x.text)
			continue
		}
		need(strings.Contains(s, x.anchor+" "+x.text), "%s: the text is not %s", x.path, x.where)
	}
	if raw, ok := readRepo("docs/domain/briefing/brief.md"); ok {
		need(strings.Contains(squash(raw), texts[0].text+" | What it is | Qué es |"),
			"docs/domain/briefing/brief.md: the new row is not right before the \"What it is\" row")
	}

	// no text names the skill's template copies or the fences' Write rules
	stale := []string{"create-brief/templates", "templates/brief-", "brief-en.md", "brief-es.md", "Write(.", "Write(~"}
	cmd := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard", "-z", "--", "docs", "README.md", "plugin")
	cmd.Dir = repoRoot
	out, err := cmd.Output()
	must(err)
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel == "" || strings.HasPrefix(rel, "docs/design-notes/") || strings.HasPrefix(rel, "docs/briefs/") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		for _, term := range stale {
			if strings.Contains(string(raw), term) {
				fail("%s names %q", rel, term)
			}
		}
	}
}
