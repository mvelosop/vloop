// The B57 gate oracle (standard library only). It drives a vloop binary built
// from this checkout against fixtures it builds itself, in temporary
// directories: a home folder (HOME and USERPROFILE point at it) whose
// .claude.json trusts the fixture repository, a Claude config folder
// (CLAUDE_CONFIG_DIR) holding plugins/known_marketplaces.json, a git
// repository initialised with vloop init and holding one brief, and a stub
// claude first on PATH. The stub is this same program, copied under the name
// claude: nothing reads or writes the real ~/.claude/, no agent starts and
// nothing reaches the network.
//
// Usage: oracle <vloop binary> <repository root> <scenario>...
//
// Scenarios, from docs/briefs/B20261211-1901-b57-restore-marketplace-registration.loop-brief.md:
//
//   - restore: R1 through vloop brief review -- the worked example's brief
//     review lines one by one, plus the contract's edges (a session that
//     removes the entry, an add that succeeds but leaves the entry moved, no
//     CLAUDE_CONFIG_DIR, a registration with no ref).
//   - b6src: R2, read from cmd/vloop/b6_e2e_test.go's source: the refs
//     closure leaves out refs/remotes/ and still compares HEAD, the refs and
//     the hooks, and the comment above it says why.
//   - docs: G1's verbatim sentences, compared with runs of whitespace
//     collapsed.
//
// The stub claude, by its arguments:
//
//   - --version: prints a version, exits 0.
//   - -p <prompt> ...: a session. Per STUB_MOVE it rewrites the vloop entry's
//     ref to stable ("stable"), removes the entry ("remove") or leaves it
//     (""); writes a PASS brief-review/v1 report to .vloop/tmp/brief-review.json
//     for the brief its prompt names; prints a result record; exits 0.
//   - plugin marketplace add <repo>@<ref>: per STUB_ADD writes that ref
//     (""), prints boom on standard error and exits 1 without writing
//     ("fail"), or exits 0 without writing ("noop").
//   - anything else: an error on standard error, exit 1.
//
// Every call is appended to STUB_LOG as one JSON line: its arguments, its
// working folder and the CLAUDE_CONFIG_DIR it saw.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	pinRef   = "v0.15.0-rc.11"
	briefRel = "docs/briefs/B20990101-0000-gate.loop-brief.md"
)

var (
	vloopBin string
	repoRoot string
	failures []string
	current  string
)

func fail(format string, a ...any) {
	failures = append(failures, current+": "+fmt.Sprintf(format, a...))
}

var scenarios = map[string]func(){
	"restore": scenarioRestore,
	"b6src":   scenarioB6Source,
	"docs":    scenarioDocs,
}

func main() {
	if name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe"); name == "claude" {
		os.Exit(stub(os.Args[1:]))
	}
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: oracle <vloop binary> <repository root> <scenario>...")
		os.Exit(1)
	}
	vloopBin, repoRoot = os.Args[1], os.Args[2]
	for _, name := range os.Args[3:] {
		run, ok := scenarios[name]
		if !ok {
			fmt.Fprintln(os.Stderr, "unknown scenario", name)
			os.Exit(1)
		}
		current = name
		run()
	}
	if len(failures) > 0 {
		for _, f := range failures {
			fmt.Fprintln(os.Stderr, "FAIL", f)
		}
		fmt.Fprintf(os.Stderr, "%d failure(s)\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("ok:", strings.Join(os.Args[3:], ", "))
}

// ---------------------------------------------------------------- the stub

type call struct {
	Args   []string `json:"args"`
	Dir    string   `json:"dir"`
	Config string   `json:"config"`
	Home   string   `json:"home"`
}

// stubRegistration is the registration file as Claude finds it under the
// stub's environment.
func stubRegistration() string {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		home := os.Getenv("HOME")
		if home == "" {
			home = os.Getenv("USERPROFILE")
		}
		dir = filepath.Join(home, ".claude")
	}
	return filepath.Join(dir, "plugins", "known_marketplaces.json")
}

func stub(args []string) int {
	wd, _ := os.Getwd()
	if p := os.Getenv("STUB_LOG"); p != "" {
		line, _ := json.Marshal(call{Args: args, Dir: wd, Config: os.Getenv("CLAUDE_CONFIG_DIR"), Home: os.Getenv("HOME")})
		if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			f.Write(append(line, '\n'))
			f.Close()
		}
	}
	joined := strings.Join(args, " ")
	switch {
	case joined == "--version":
		fmt.Println("2.1.345 (Claude Code)")
		return 0
	case len(args) >= 2 && args[0] == "-p":
		return stubSession(args[1])
	case len(args) == 4 && args[0] == "plugin" && args[1] == "marketplace" && args[2] == "add":
		switch os.Getenv("STUB_ADD") {
		case "fail":
			fmt.Fprintln(os.Stderr, "boom")
			return 1
		case "noop":
			return 0
		}
		repo, ref, _ := strings.Cut(args[3], "@")
		if err := writeEntry(stubRegistration(), repo, ref); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected stub claude arguments:", joined)
	return 1
}

func stubSession(prompt string) int {
	file := stubRegistration()
	switch os.Getenv("STUB_MOVE") {
	case "stable":
		known := readKnown(file)
		if e, ok := known["vloop"].(map[string]any); ok {
			if s, ok := e["source"].(map[string]any); ok {
				s["ref"] = "stable"
			}
		}
		writeKnown(file, known)
	case "remove":
		known := readKnown(file)
		delete(known, "vloop")
		writeKnown(file, known)
	}
	fields := strings.Fields(prompt)
	name := strings.TrimSuffix(filepath.Base(fields[len(fields)-1]), ".md")
	report, _ := json.Marshal(map[string]any{"schema": "brief-review/v1", "brief": name, "verdict": "PASS", "findings": []any{}})
	_ = os.MkdirAll(filepath.Join(".vloop", "tmp"), 0o755)
	if err := os.WriteFile(filepath.Join(".vloop", "tmp", "brief-review.json"), report, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(`{"type":"result","subtype":"success","is_error":false,"duration_ms":10,"num_turns":1,"total_cost_usd":0,"permission_denials":[]}`)
	return 0
}

func readKnown(file string) map[string]any {
	known := map[string]any{}
	if raw, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(raw, &known)
	}
	return known
}

func writeKnown(file string, known map[string]any) error {
	raw, err := json.MarshalIndent(known, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, raw, 0o644)
}

// writeEntry registers the vloop marketplace at github repo@ref, as Claude's
// add does (no ref member when ref is empty).
func writeEntry(file, repo, ref string) error {
	known := readKnown(file)
	source := map[string]any{"source": "github", "repo": repo}
	if ref != "" {
		source["ref"] = ref
	}
	known["vloop"] = map[string]any{"source": source,
		"installLocation": filepath.Join(filepath.Dir(file), "marketplaces", "vloop"),
		"lastUpdated":     "2026-12-11T10:00:00.000Z"}
	return writeKnown(file, known)
}

// ---------------------------------------------------------------- fixtures

type fixture struct {
	base, home, config, repo, bin, log string
	env                                []string
}

// newFixture builds one home, one Claude config folder and one repository.
// With noConfigDir, CLAUDE_CONFIG_DIR is left unset, so Claude's files are
// under the (temporary) home. The temporary directory is resolved first
// (macOS reaches it through /var -> /private/var).
func newFixture(noConfigDir bool, extra ...string) (*fixture, error) {
	base, err := os.MkdirTemp("", "b57-gate-")
	if err != nil {
		return nil, err
	}
	if base, err = filepath.EvalSymlinks(base); err != nil {
		return nil, err
	}
	f := &fixture{base: base, home: filepath.Join(base, "home"), config: filepath.Join(base, "claude-config"),
		bin: filepath.Join(base, "bin"), log: filepath.Join(base, "stub.log")}
	f.repo = filepath.Join(base, "repo")
	for _, d := range []string{f.home, f.config, f.repo, f.bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	if err := copySelf(filepath.Join(f.bin, "claude"+exeSuffix())); err != nil {
		return nil, err
	}
	for _, kv := range os.Environ() {
		k := strings.ToUpper(strings.SplitN(kv, "=", 2)[0])
		switch {
		case k == "HOME", k == "USERPROFILE", k == "PATH", k == "XDG_CONFIG_HOME",
			strings.HasPrefix(k, "CLAUDE"), strings.HasPrefix(k, "STUB_"),
			strings.HasPrefix(k, "VLOOP_"), strings.HasPrefix(k, "GIT_"):
			continue
		}
		f.env = append(f.env, kv)
	}
	f.env = append(f.env, "HOME="+f.home, "USERPROFILE="+f.home,
		"PATH="+f.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_NOSYSTEM=1", "STUB_LOG="+f.log)
	if noConfigDir {
		f.config = filepath.Join(f.home, ".claude")
	} else {
		f.env = append(f.env, "CLAUDE_CONFIG_DIR="+f.config)
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "gate"},
		{"config", "user.email", "gate@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		if out, err := f.git(args...); err != nil {
			return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	if code, out, errOut := f.vloop("init"); code != 0 {
		return nil, fmt.Errorf("vloop init exited %d: %s%s", code, out, errOut)
	}
	brief := strings.Join([]string{
		"---", "name: B20990101-0000-gate.loop-brief", "description: A gate fixture", "kind: brief",
		"status: ready", "created: 2099-01-01", "seeds: the B57 gate", "depends-on: []", "---",
		"# Brief", "", "## What it is", "", "A fixture.", "",
	}, "\n") + "\n"
	p := filepath.Join(f.repo, filepath.FromSlash(briefRel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(p, []byte(brief), 0o644); err != nil {
		return nil, err
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "fixture"}} {
		if out, err := f.git(args...); err != nil {
			return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	trust, _ := json.Marshal(map[string]any{"projects": map[string]any{f.repo: map[string]any{"hasTrustDialogAccepted": true}}})
	if err := os.WriteFile(filepath.Join(f.home, ".claude.json"), trust, 0o644); err != nil {
		return nil, err
	}
	f.env = append(f.env, extra...)
	return f, nil
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func copySelf(dst string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	in, err := os.Open(self)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func (f *fixture) close() { os.RemoveAll(f.base) }

func (f *fixture) registration() string {
	return filepath.Join(f.config, "plugins", "known_marketplaces.json")
}

func (f *fixture) git(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", f.repo}, args...)...)
	cmd.Env = f.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// vloop runs the binary in the repository: exit code, stdout, stderr.
func (f *fixture) vloop(args ...string) (int, string, string) {
	cmd := exec.Command(vloopBin, args...)
	cmd.Dir = f.repo
	cmd.Env = f.env
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = -1
			errOut.WriteString("\n(could not run: " + err.Error() + ")")
		}
	}
	return code, out.String(), errOut.String()
}

func (f *fixture) calls() []call {
	raw, _ := os.ReadFile(f.log)
	var cs []call
	for _, l := range strings.Split(string(raw), "\n") {
		var c call
		if strings.TrimSpace(l) != "" && json.Unmarshal([]byte(l), &c) == nil {
			cs = append(cs, c)
		}
	}
	return cs
}

func (f *fixture) adds() []call {
	var r []call
	for _, c := range f.calls() {
		if len(c.Args) >= 3 && c.Args[0] == "plugin" && c.Args[1] == "marketplace" && c.Args[2] == "add" {
			r = append(r, c)
		}
	}
	return r
}

func (f *fixture) sessions() int {
	n := 0
	for _, c := range f.calls() {
		if len(c.Args) > 0 && c.Args[0] == "-p" {
			n++
		}
	}
	return n
}

// entry is the vloop entry's source as the registration file holds it.
type entry struct {
	exists            bool
	source, repo, ref string
}

func (f *fixture) entry() entry {
	known := readKnown(f.registration())
	e, ok := known["vloop"].(map[string]any)
	if !ok {
		return entry{}
	}
	s, _ := e["source"].(map[string]any)
	str := func(k string) string { v, _ := s[k].(string); return v }
	return entry{exists: true, source: str("source"), repo: str("repo"), ref: str("ref")}
}

func lines(out string) []string {
	var r []string
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(l); t != "" {
			r = append(r, t)
		}
	}
	return r
}

// marketplaceLines are the lines that mention "marketplace:".
func marketplaceLines(out string) []string {
	var r []string
	for _, l := range lines(out) {
		if strings.Contains(l, "marketplace:") {
			r = append(r, l)
		}
	}
	return r
}

func samePath(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 != nil || err2 != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(ra), filepath.Clean(rb))
	}
	return filepath.Clean(ra) == filepath.Clean(rb)
}

// ---------------------------------------------------------------- restore

const (
	restored = "marketplace: restored Claude's vloop registration to mvelosop/vloop@" + pinRef +
		" after the review-brief session moved it to "
	failedPrefix = "warning: marketplace: cannot restore Claude's vloop registration to mvelosop/vloop@" + pinRef + ": "
	failedSuffix = " — run claude plugin marketplace add mvelosop/vloop@" + pinRef
)

type restoreCase struct {
	name        string
	noConfigDir bool   // CLAUDE_CONFIG_DIR unset: the file is under the home
	register    string // "pin", "noref" or "" (no file)
	move        string // STUB_MOVE
	add         string // STUB_ADD
	want        string // the one marketplace line on stderr; "" for none
	wantRef     string // the entry's ref afterwards (when the entry should exist)
	wantAdd     bool   // the stub's add was called once with the before ref
}

func scenarioRestore() {
	cases := []restoreCase{
		{name: "the session moves it to stable", register: "pin", move: "stable",
			want: restored + "mvelosop/vloop@stable", wantRef: pinRef, wantAdd: true},
		{name: "the session does not move it", register: "pin",
			wantRef: pinRef},
		{name: "no registration file", register: ""},
		{name: "the session moves it; the add fails with boom", register: "pin", move: "stable", add: "fail",
			want: failedPrefix + "boom" + failedSuffix, wantRef: "stable", wantAdd: true},
		{name: "the session moves it; the add succeeds but leaves it moved", register: "pin", move: "stable", add: "noop",
			want: failedPrefix + "still registered as mvelosop/vloop@stable" + failedSuffix, wantRef: "stable", wantAdd: true},
		{name: "the session removes the entry", register: "pin", move: "remove",
			want: restored + "not registered", wantRef: pinRef, wantAdd: true},
		{name: "no CLAUDE_CONFIG_DIR: the registration under the home", noConfigDir: true, register: "pin", move: "stable",
			want: restored + "mvelosop/vloop@stable", wantRef: pinRef, wantAdd: true},
		{name: "a registration with no ref is not restorable", register: "noref", move: "stable",
			wantRef: "stable"},
	}
	codes := map[string]int{}
	for _, c := range cases {
		code, ok := runRestoreCase(c)
		if ok {
			codes[c.name] = code
		}
	}
	// A failed restore changes no exit code: compare with the restored case.
	ref, ok := codes[cases[0].name]
	if !ok {
		return
	}
	for _, name := range []string{cases[1].name, cases[3].name, cases[4].name} {
		if code, ok := codes[name]; ok && code != ref {
			fail("%s: exit %d, but %d when the restore succeeds", name, code, ref)
		}
	}
}

func runRestoreCase(c restoreCase) (int, bool) {
	f, err := newFixture(c.noConfigDir, "STUB_MOVE="+c.move, "STUB_ADD="+c.add)
	if err != nil {
		fail("%s: building the fixture: %v", c.name, err)
		return 0, false
	}
	defer f.close()
	switch c.register {
	case "pin":
		err = writeEntry(f.registration(), "mvelosop/vloop", pinRef)
	case "noref":
		err = writeEntry(f.registration(), "mvelosop/vloop", "")
	}
	if err != nil {
		fail("%s: writing the registration: %v", c.name, err)
		return 0, false
	}
	code, out, errOut := f.vloop("brief", "review", briefRel)
	if f.sessions() != 1 {
		fail("%s: want one stub claude session, got %d (exit %d)\nstdout:\n%s\nstderr:\n%s", c.name, f.sessions(), code, out, errOut)
		return 0, false
	}
	if !strings.Contains(out, "verdict: PASS") {
		fail("%s: the stub session's PASS report was not printed (exit %d)\nstdout:\n%s\nstderr:\n%s", c.name, code, out, errOut)
		return 0, false
	}
	if ml := marketplaceLines(out); len(ml) > 0 {
		fail("%s: standard output has marketplace lines %q", c.name, ml)
	}
	ml := marketplaceLines(errOut)
	switch {
	case c.want == "" && len(ml) > 0:
		fail("%s: want no marketplace line on standard error, got %q", c.name, ml)
	case c.want != "" && (len(ml) != 1 || ml[0] != c.want):
		fail("%s: want on standard error the one line\n  %s\ngot %q\nstderr:\n%s", c.name, c.want, ml, errOut)
	}
	adds := f.adds()
	if !c.wantAdd {
		if len(adds) > 0 {
			fail("%s: the stub's add was called: %v", c.name, adds[0].Args)
		}
	} else if len(adds) != 1 {
		fail("%s: want the stub's add called once, got %d call(s)", c.name, len(adds))
	} else {
		a := adds[0]
		if want := "plugin marketplace add mvelosop/vloop@" + pinRef; strings.Join(a.Args, " ") != want {
			fail("%s: the add was %q, want %q", c.name, strings.Join(a.Args, " "), want)
		}
		if !samePath(a.Dir, f.repo) {
			fail("%s: the add ran in %s, not in the session's working folder", c.name, a.Dir)
		}
		wantConfig := ""
		if !c.noConfigDir {
			wantConfig = f.config
		}
		if a.Config != wantConfig || a.Home != f.home {
			fail("%s: the add ran with CLAUDE_CONFIG_DIR=%q HOME=%q, not the session's environment", c.name, a.Config, a.Home)
		}
	}
	if c.register != "" {
		e := f.entry()
		if !e.exists || e.source != "github" || e.repo != "mvelosop/vloop" || e.ref != c.wantRef {
			fail("%s: the registration afterwards is %+v, want github mvelosop/vloop@%s", c.name, e, c.wantRef)
		}
	}
	return code, true
}

// ---------------------------------------------------------------- b6src

func scenarioB6Source() {
	const rel = "cmd/vloop/b6_e2e_test.go"
	path := filepath.Join(repoRoot, filepath.FromSlash(rel))
	src, err := os.ReadFile(path)
	if err != nil {
		fail("reading %s: %v", rel, err)
		return
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		fail("parsing %s: %v", rel, err)
		return
	}
	var fn *ast.FuncDecl
	for _, d := range file.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "TestWorkedExampleB6RealData" {
			fn = fd
		}
	}
	if fn == nil || fn.Body == nil {
		fail("%s has no TestWorkedExampleB6RealData", rel)
		return
	}
	var stmt ast.Node
	var lit *ast.FuncLit
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if lit != nil {
			return false
		}
		switch s := n.(type) {
		case *ast.AssignStmt:
			for i, l := range s.Lhs {
				if id, ok := l.(*ast.Ident); ok && id.Name == "refs" && i < len(s.Rhs) {
					if fl, ok := s.Rhs[i].(*ast.FuncLit); ok {
						stmt, lit = s, fl
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range s.Names {
				if id.Name == "refs" && i < len(s.Values) {
					if fl, ok := s.Values[i].(*ast.FuncLit); ok {
						stmt, lit = s, fl
					}
				}
			}
		}
		return true
	})
	if lit == nil {
		fail("TestWorkedExampleB6RealData has no refs closure")
		return
	}
	body := string(src[fset.Position(lit.Pos()).Offset:fset.Position(lit.End()).Offset])
	for _, want := range []struct{ text, what string }{
		{`"rev-parse"`, "HEAD (git rev-parse HEAD)"},
		{`"HEAD"`, "HEAD (git rev-parse HEAD)"},
		{`for-each-ref`, "the refs (git for-each-ref)"},
		{`hooks`, "the hooks"},
		{`refs/remotes`, "a filter that leaves out refs/remotes/"},
	} {
		if !strings.Contains(body, want.text) {
			fail("the refs closure does not show %s: %s is not in it", want.what, want.text)
		}
	}
	// The comment that ends just above the closure's statement.
	start := fset.Position(stmt.Pos()).Line
	var above string
	for _, cg := range file.Comments {
		if cg.Pos() < fn.Body.Lbrace || cg.End() > stmt.Pos() {
			continue
		}
		if fset.Position(cg.End()).Line >= start-1 {
			above = strings.ToLower(strings.Join(strings.Fields(cg.Text()), " "))
		}
	}
	if above == "" {
		fail("no comment directly above the refs closure")
		return
	}
	if !strings.Contains(above, "remote") || !strings.Contains(above, "fetch") || !strings.Contains(above, "push") {
		fail("the comment above the refs closure does not say why remote-tracking refs are left out (pushes and fetches): %q", above)
	}
}

// ---------------------------------------------------------------- docs

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

func scenarioDocs() {
	read := func(rel string) string {
		raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			fail("reading %s: %v", rel, err)
			return ""
		}
		return collapse(string(raw))
	}
	check := func(rel, anchor, sentence string) {
		text := read(rel)
		if text == "" {
			return
		}
		if !strings.Contains(text, anchor+" "+sentence) {
			if strings.Contains(text, sentence) {
				fail("%s has the sentence, but not right after %q", rel, anchor)
			} else {
				fail("%s lacks the sentence %q", rel, sentence)
			}
		}
	}
	check("docs/domain/execution/session.md",
		"is reverted after the session, with a warning.",
		"After a Claude session, the driver also puts Claude's vloop marketplace registration back at the ref it had before the session, when the session moved it (anthropics/claude-code#116220), and logs that it did.")
	check("docs/guide/concepts.md",
		"By hand, `claude plugin marketplace add mvelosop/vloop@<tag>` fixes it.",
		"A Claude session that vloop starts can move the registration to the repository's declaration (anthropics/claude-code#116220); vloop puts it back after each session and says so in the run log, or on standard error in a brief review.")
}
