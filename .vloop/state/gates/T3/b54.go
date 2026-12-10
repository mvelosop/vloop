// The B54 gate harness: one program that plays three parts, chosen by the name
// it runs under.
//
//   - vloop: the vloop command tree of this checkout, with the running version
//     taken from B54_VERSION and the module from B54_MODULE (the binary's entry
//     point, as cmd/vloop calls it).
//   - claude, copilot: fakes that log every call to FAKE_LOG_DIR and answer as
//     the scenario's environment tells them. They never reach the network.
//   - anything else: the oracle. Its arguments name the scenarios to run; each
//     builds its homes and repositories in a temporary directory, and the
//     oracle exits 1 when a scenario fails.
//
// The scenarios are the worked example of docs/briefs/
// B20261210-2129-b54-i216-marketplace-levels.loop-brief.md, block by block
// (M3, P2, C2), plus the guide and the commands reference (G2). Nothing is
// written inside this repository; no real agent, no real user settings and no
// network are reached.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/mvelosop/vloop/internal/cli"
)

func main() {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
	switch name {
	case "vloop":
		version := os.Getenv("B54_VERSION")
		if version == "" {
			version = "0.0.0"
		}
		os.Exit(cli.Execute(cli.Build{Version: version, Commit: "gate", Module: os.Getenv("B54_MODULE")}, os.Args[1:], os.Stdout, os.Stderr))
	case "claude":
		os.Exit(fakeClaude(os.Args[1:]))
	case "copilot":
		os.Exit(fakeCopilot(os.Args[1:]))
	}
	os.Exit(oracle(os.Args[1:]))
}

// ---------------------------------------------------------------- the fakes

func logCall(tool string, args []string) {
	dir := os.Getenv("FAKE_LOG_DIR")
	if dir == "" {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, tool+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
	if err != nil {
		return
	}
	fmt.Fprintln(f, strings.Join(args, " "))
	_ = f.Close()
}

func fakeClaude(args []string) int {
	logCall("claude", args)
	switch strings.Join(args, " ") {
	case "--version":
		fmt.Println("2.1.341 (Claude Code)")
		return 0
	case "plugin list --json":
		list := os.Getenv("FAKE_CLAUDE_PLUGINS")
		if list == "" {
			list = "[]"
		}
		fmt.Println(list)
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected fake claude arguments:", strings.Join(args, " "))
	return 1
}

func fakeCopilot(args []string) int {
	logCall("copilot", args)
	switch strings.Join(args, " ") {
	case "--version":
		fmt.Println("GitHub Copilot CLI 1.0.114")
		return 0
	case "plugin list --json":
		list := os.Getenv("FAKE_COPILOT_PLUGINS")
		if list == "" {
			list = "[]"
		}
		fmt.Println(list)
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected fake copilot arguments:", strings.Join(args, " "))
	return 1
}

// ---------------------------------------------------------------- the oracle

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
	"m3":       scenarioM3,
	"p2":       scenarioP2,
	"c2":       scenarioC2,
	"guide":    scenarioGuide,
	"commands": scenarioCommands,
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
		run()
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

// fixture is one case: a home (HOME, USERPROFILE, CLAUDE_CONFIG_DIR inside
// it), a work repository, a folder of fakes put first on PATH, and the logs.
type fixture struct {
	temp, home, claudeDir, work, fake, logs string
	env                                     map[string]string
}

const version = "0.15.0-rc.10"

func newFixture(fakes ...string) *fixture {
	temp, err := os.MkdirTemp("", "vloop-b54-")
	if err != nil {
		panic(err)
	}
	if real, err := filepath.EvalSymlinks(temp); err == nil {
		temp = real
	}
	f := &fixture{
		temp:      temp,
		home:      filepath.Join(temp, "home"),
		claudeDir: filepath.Join(temp, "home", ".claude"),
		work:      filepath.Join(temp, "work"),
		fake:      filepath.Join(temp, "fake"),
		logs:      filepath.Join(temp, "logs"),
		env:       map[string]string{},
	}
	for _, d := range []string{f.home, f.work, f.fake, f.logs} {
		must(os.MkdirAll(d, 0o755))
	}
	f.env["HOME"] = f.home
	f.env["USERPROFILE"] = f.home
	f.env["CLAUDE_CONFIG_DIR"] = f.claudeDir
	f.env["FAKE_LOG_DIR"] = f.logs
	f.env["B54_MODULE"] = "v" + version
	f.env["B54_VERSION"] = version
	f.env["FAKE_CLAUDE_PLUGINS"] = `[{"id":"vloop@vloop","version":"` + version + `","scope":"user","enabled":true}]`
	for _, name := range fakes {
		f.addFake(name)
	}
	gitInit(f.work)
	f.config("")
	return f
}

// config writes the repository's .vloop/config.toml: keys, then one check, so
// that doctor's git and checks rows are no problem and a problem count is the
// rows a scenario judges.
func (f *fixture) config(keys string) {
	write(filepath.Join(f.work, ".vloop", "config.toml"), keys+"\nshell = \"pwsh\"\n\n[[check]]\n  name = \"go\"\n  paths = [\"**\"]\n  run = \"go version\"\n")
}

func (f *fixture) cleanup() { _ = os.RemoveAll(f.temp) }

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func (f *fixture) addFake(name string) {
	raw, err := os.ReadFile(self)
	must(err)
	must(os.WriteFile(filepath.Join(f.fake, exeName(name)), raw, 0o755))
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

// hostPath is the real PATH without any directory that holds claude, copilot,
// go or gh, so only the fixture's fakes answer to the agents' names and no
// login is read.
func hostPath() string {
	var keep []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		hidden := false
		for _, tool := range []string{"claude", "copilot", "go", "gh"} {
			for _, ext := range []string{"", ".exe", ".cmd", ".bat", ".ps1"} {
				if st, err := os.Stat(filepath.Join(dir, tool+ext)); err == nil && !st.IsDir() {
					hidden = true
				}
			}
		}
		if !hidden {
			keep = append(keep, dir)
		}
	}
	return strings.Join(keep, string(os.PathListSeparator))
}

func (f *fixture) environ() []string {
	var env []string
	drop := map[string]bool{"PATH": true, "HOME": true, "USERPROFILE": true, "CLAUDE_CONFIG_DIR": true, "COPILOT_HOME": true, "XDG_CONFIG_HOME": true,
		"COPILOT_GITHUB_TOKEN": true, "GH_TOKEN": true, "GITHUB_TOKEN": true}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if drop[up] || strings.HasPrefix(up, "VLOOP_") || strings.HasPrefix(up, "FAKE_") || strings.HasPrefix(up, "B54_") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "PATH="+f.fake+string(os.PathListSeparator)+hostPath())
	for k, v := range f.env {
		env = append(env, k+"="+v)
	}
	return env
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

func (f *fixture) calls(tool string) []string {
	raw, err := os.ReadFile(filepath.Join(f.logs, tool+".log"))
	if err != nil {
		return nil
	}
	var ls []string
	for _, l := range strings.Split(norm(string(raw)), "\n") {
		if l != "" {
			ls = append(ls, l)
		}
	}
	return ls
}

func write(path, content string) {
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	must(os.WriteFile(path, []byte(content), 0o644))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func gitInit(dir string) {
	for _, args := range [][]string{
		{"init", "-q", dir},
		{"-C", dir, "config", "user.name", "Gate"},
		{"-C", dir, "config", "user.email", "gate@example.com"},
	} {
		if raw, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			panic(fmt.Sprintf("git %s: %v %s", strings.Join(args, " "), err, raw))
		}
	}
}

func githubSource(ref string) string {
	if ref == "" {
		return `{"source": "github", "repo": "mvelosop/vloop"}`
	}
	return `{"source": "github", "repo": "mvelosop/vloop", "ref": "` + ref + `"}`
}

// pin writes Claude's user settings with the vloop entry's source.
func (f *fixture) pin(ref string) {
	write(filepath.Join(f.claudeDir, "settings.json"), `{
  "theme": "dark",
  "extraKnownMarketplaces": {
    "other": {"source": {"source": "github", "repo": "someone/other", "ref": "v0.1.0"}},
    "vloop": {"source": `+githubSource(ref)+`}
  }
}
`)
}

// declare writes the repository's .claude/settings.json declaring ref; ""
// writes the file with no marketplace entry.
func (f *fixture) declare(ref string) {
	path := filepath.Join(f.work, ".claude", "settings.json")
	if ref == "" {
		write(path, `{"enabledPlugins": {"vloop@vloop": true}}`+"\n")
		return
	}
	write(path, `{
  "extraKnownMarketplaces": {
    "vloop": {"source": `+githubSource(ref)+`}
  },
  "enabledPlugins": {"vloop@vloop": true}
}
`)
}

func (f *fixture) declarationFile() string {
	return filepath.Join(f.work, ".claude", "settings.json")
}

func (f *fixture) copilotSettings() string {
	return filepath.Join(f.home, ".copilot", "settings.json")
}

// copilotPin writes Copilot's user settings; "" writes them with no
// extraKnownMarketplaces.
func (f *fixture) copilotPin(ref string) {
	if ref == "" {
		write(f.copilotSettings(), `{"theme": "dark"}`+"\n")
		return
	}
	write(f.copilotSettings(), `{
  "extraKnownMarketplaces": {
    "vloop": {"source": `+githubSource(ref)+`}
  }
}
`)
}

func (f *fixture) knownFile() string {
	return filepath.Join(f.claudeDir, "plugins", "known_marketplaces.json")
}

// register writes Claude's registration of the vloop marketplace.
func (f *fixture) register(ref string) {
	write(f.knownFile(), `{
  "claude-plugins-official": {
    "source": {"source": "github", "repo": "anthropics/claude-plugins-official"},
    "installLocation": "`+filepath.ToSlash(filepath.Join(f.claudeDir, "plugins", "marketplaces", "claude-plugins-official"))+`",
    "lastUpdated": "2026-12-01T10:00:00.000Z"
  },
  "vloop": {
    "source": `+githubSource(ref)+`,
    "installLocation": "`+filepath.ToSlash(filepath.Join(f.claudeDir, "plugins", "marketplaces", "vloop"))+`",
    "lastUpdated": "2026-12-01T10:00:00.000Z"
  }
}
`)
}

// allSessionsOn writes a repository config that runs every session on agent.
func (f *fixture) allSessionsOn(agent string) {
	var b strings.Builder
	for _, k := range []string{"plan", "work", "review", "second-review", "gate-review", "verify", "review-brief"} {
		fmt.Fprintf(&b, "agent.%s = %q\n", k, agent)
	}
	f.config(b.String())
}

// snapshot is every file under the roots (except .git) and its bytes.
func snapshot(roots ...string) map[string]string {
	files := map[string]string{}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() && d.Name() == ".git" {
				return filepath.SkipDir
			}
			if !d.IsDir() {
				raw, _ := os.ReadFile(path)
				files[path] = string(raw)
			}
			return nil
		})
	}
	return files
}

func sameSnapshot(what string, before, after map[string]string) {
	for path, content := range after {
		old, ok := before[path]
		switch {
		case !ok:
			fail("%s: %s was written", what, path)
		case old != content:
			fail("%s: %s was changed", what, path)
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			fail("%s: %s was removed", what, path)
		}
	}
}

func lines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// rowIs reports whether a doctor output line is the row named name, whatever
// its result ("✓ copilot plugin 1.0" is the row "copilot plugin").
func rowIs(line, name string) bool {
	for _, sym := range []string{"✓", "!", "✗", "-"} {
		if line == sym+" "+name || strings.HasPrefix(line, sym+" "+name+" ") {
			return true
		}
	}
	return false
}

// rowsNamed is every line of the doctor output that is a row named name.
func rowsNamed(out, name string) []string {
	var found []string
	for _, l := range lines(out) {
		if rowIs(l, name) {
			found = append(found, l)
		}
	}
	return found
}

// rowAfter is the line that follows the one row named name, and that row.
func rowAfter(out, name string) (row, next string, ok bool) {
	ls := lines(out)
	for i, l := range ls {
		if rowIs(l, name) {
			if i+1 < len(ls) {
				next = ls[i+1]
			}
			return l, next, true
		}
	}
	return "", "", false
}

// summary is doctor's last line.
func summary(out string) string {
	ls := lines(out)
	if len(ls) == 0 {
		return ""
	}
	return ls[len(ls)-1]
}

// noAgentWrites fails when an agent was asked anything but its version and
// plugin list: doctor's rows start no session, install, update nor register.
func noAgentWrites(what string, f *fixture) {
	for _, tool := range []string{"claude", "copilot"} {
		for _, c := range f.calls(tool) {
			if c != "--version" && c != "plugin list --json" {
				fail("%s: unexpected %s call %q", what, tool, c)
			}
		}
	}
}

type jsonCheck struct {
	Name, Result, Message string
}

func doctorJSON(what string, f *fixture) ([]jsonCheck, bool) {
	j := f.run("doctor", "--json")
	var doc struct {
		OK     bool        `json:"ok"`
		Checks []jsonCheck `json:"checks"`
	}
	if err := json.Unmarshal([]byte(j.out), &doc); err != nil {
		fail("%s: doctor --json: %v\n%s", what, err, j.out)
		return nil, false
	}
	return doc.Checks, true
}

func jsonCheckNamed(checks []jsonCheck, name string) (jsonCheck, int) {
	for i, c := range checks {
		if c.Name == name {
			return c, i
		}
	}
	return jsonCheck{}, -1
}

const ignoredMarketplace = "✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"

// ---------------------------------------------------------------- M3

func scenarioM3() {
	type m3case struct {
		name  string
		setup func(f *fixture)
		want  string
		code  int // -1: not judged
	}
	cases := []m3case{
		{
			name:  "user v0.15.0-rc.10, declaration stable, registration v0.15.0-rc.10",
			setup: func(f *fixture) { f.pin("v0.15.0-rc.10"); f.declare("stable"); f.register("v0.15.0-rc.10") },
			want:  "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
			code:  -1,
		},
		{
			name:  "user v0.15.0-rc.10, declaration stable, registration stable",
			setup: func(f *fixture) { f.pin("v0.15.0-rc.10"); f.declare("stable"); f.register("stable") },
			want:  ignoredMarketplace,
			code:  1,
		},
		{
			name:  "user stable, no declaration entry, registration stable",
			setup: func(f *fixture) { f.pin("stable"); f.declare(""); f.register("stable") },
			want:  "✓ marketplace user stable · project undeclared · registered stable",
			code:  -1,
		},
		{
			name:  "user stable, no .claude/settings.json, registration stable",
			setup: func(f *fixture) { f.pin("stable"); f.register("stable") },
			want:  "✓ marketplace user stable · project undeclared · registered stable",
			code:  -1,
		},
		{
			name: "declaration holding {, user and registration v0.15.0-rc.10",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				write(f.declarationFile(), "{")
				f.register("v0.15.0-rc.10")
			},
			want: "! marketplace cannot read .claude/settings.json: unexpected end of JSON input",
			code: -1,
		},
		{
			name: "declaration holding {, user v0.15.0-rc.10, registration stable",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				write(f.declarationFile(), "{")
				f.register("stable")
			},
			want: ignoredMarketplace,
			code: 1,
		},
		{
			name: "user settings and declaration both holding {",
			setup: func(f *fixture) {
				write(filepath.Join(f.claudeDir, "settings.json"), "{")
				write(f.declarationFile(), "{")
				f.register("stable")
			},
			want: "! marketplace cannot read ~/.claude/settings.json: unexpected end of JSON input",
			code: -1,
		},
		{
			name: "registration and declaration both holding {",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				write(f.declarationFile(), "{")
				write(f.knownFile(), "{")
			},
			want: "! marketplace cannot read ~/.claude/plugins/known_marketplaces.json: unexpected end of JSON input",
			code: -1,
		},
		{
			name: "declaration stable differs from user and registration v0.15.0-rc.10 — no warning",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.declare("stable")
				f.register("v0.15.0-rc.10")
			},
			want: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
			code: -1,
		},
		{
			name: "user v0.15.0-rc.10, declaration v0.15.0-rc.10, registration stable — still the registration against the user",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.declare("v0.15.0-rc.10")
				f.register("stable")
			},
			want: ignoredMarketplace,
			code: 1,
		},
		{
			name: "user v0.15.0-rc.10, declaration stable, registration not registered",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.declare("stable")
			},
			want: "✓ marketplace user v0.15.0-rc.10 · project stable · registered not registered",
			code: -1,
		},
		{
			name: "declaration unpinned",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				write(f.declarationFile(), `{"extraKnownMarketplaces": {"vloop": {"source": `+githubSource("")+`}}}`+"\n")
				f.register("v0.15.0-rc.10")
			},
			want: "✓ marketplace user v0.15.0-rc.10 · project unpinned · registered v0.15.0-rc.10",
			code: -1,
		},
	}
	for i, c := range cases {
		f := newFixture("claude")
		c.setup(f)
		before := snapshot(f.home, f.work)
		got := f.run("doctor")
		what := "doctor, " + c.name
		_, next, ok := rowAfter(got.out, "plugin")
		switch {
		case !ok:
			fail("%s: no plugin row in\n%s", what, got.out)
		case next != c.want:
			fail("%s: the row after the plugin row is\n  %q\nwant\n  %q\n%s", what, next, c.want, got.out)
		}
		if n := len(rowsNamed(got.out, "marketplace")); n != 1 {
			fail("%s: %d marketplace rows, want 1", what, n)
		}
		if c.code >= 0 && got.code != c.code {
			fail("%s: exit %d, want %d", what, got.code, c.code)
		}
		noAgentWrites(what, f)
		sameSnapshot(what, before, snapshot(f.home, f.work))

		if i == 0 || i == 1 || i == 4 {
			// --json carries the same row, with the same message.
			checks, ok := doctorJSON(what, f)
			if ok {
				ch, k := jsonCheckNamed(checks, "marketplace")
				sym := map[string]string{"pass": "✓", "warning": "!", "problem": "✗"}[ch.Result]
				if k < 0 {
					fail("%s: doctor --json has no marketplace check", what)
				} else if sym+" marketplace "+ch.Message != c.want {
					fail("%s: doctor --json: marketplace %s %q", what, ch.Result, ch.Message)
				}
			}
		}
		f.cleanup()
	}

	// claude not on PATH: no marketplace row
	f := newFixture()
	f.pin("v0.15.0-rc.10")
	f.declare("stable")
	f.register("stable")
	if m := rowsNamed(f.run("doctor").out, "marketplace"); len(m) != 0 {
		fail("doctor, claude not on PATH: marketplace rows %q", m)
	}
	f.cleanup()
}

// ---------------------------------------------------------------- P2

const ignoredError = "Marketplace vloop is added but ignored. Its source doesn't match its extraKnownMarketplaces entry in user or managed settings. Re-add the marketplace from the source that entry lists, or change the entry."

// projectEntry is a project-scoped plugin list entry for the fixture's
// repository, with extra members (each a `"key": value` pair) appended.
func (f *fixture) projectEntry(ver string, extra ...string) string {
	project, _ := json.Marshal(f.work)
	members := []string{`"id":"vloop@vloop"`, `"version":"` + ver + `"`, `"scope":"project"`, `"projectPath":` + string(project), `"enabled":true`}
	members = append(members, extra...)
	return "[{" + strings.Join(members, ",") + "}]"
}

func scenarioP2() {
	ignoredErrors := `"errors":[` + mustJSON(ignoredError) + `]`
	type p2case struct {
		name   string
		setup  func(f *fixture)
		plugin string
		market string // "" : not judged
		count  string // summary prefix, "" : not judged
	}
	cases := []p2case{
		{
			name: "errors with marketplace-not-found, registration in step",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.declare("stable")
				f.register("v0.15.0-rc.10")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry(version, ignoredErrors, `"errorDetails":[{"type":"marketplace-not-found","marketplace":"vloop","registrationHidden":"declaration"}]`)
			},
			plugin: "✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: its marketplace is ignored — see the marketplace row",
			market: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
			count:  "doctor: 1 problem(s), ",
		},
		{
			name: "errors with marketplace-not-found, registration stable: two problems",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.declare("stable")
				f.register("stable")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry(version, ignoredErrors, `"errorDetails":[{"type":"marketplace-not-found","marketplace":"vloop"}]`)
			},
			plugin: "✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: its marketplace is ignored — see the marketplace row",
			market: ignoredMarketplace,
			count:  "doctor: 2 problem(s), ",
		},
		{
			name: "errors without errorDetails",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.register("v0.15.0-rc.10")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry(version, `"errors":["Plugin manifest is invalid"]`)
			},
			plugin: "✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: Plugin manifest is invalid",
			count:  "doctor: 1 problem(s), ",
		},
		{
			name: "two errors, errorDetails of another type: the first error",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.register("v0.15.0-rc.10")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry(version, `"errors":["Plugin manifest is invalid","Second error"]`, `"errorDetails":[{"type":"manifest-invalid"}]`)
			},
			plugin: "✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: Plugin manifest is invalid",
		},
		{
			name: "errors and another version than the binary: the load failure first",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.register("v0.15.0-rc.10")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry("0.15.0-rc.9", `"errors":["Plugin manifest is invalid"]`)
			},
			plugin: "✗ plugin 0.15.0-rc.9 (project) · Claude does not load it: Plugin manifest is invalid",
		},
		{
			name: "errors empty, the binary's version",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.register("v0.15.0-rc.10")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry(version, `"errors":[]`)
			},
			plugin: "✓ plugin 0.15.0-rc.10 (project)",
		},
		{
			name: "no errors member, the binary's version",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.register("v0.15.0-rc.10")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry(version)
			},
			plugin: "✓ plugin 0.15.0-rc.10 (project)",
		},
		{
			name: "no session in use runs on claude: the n/a row is unchanged",
			setup: func(f *fixture) {
				f.pin("v0.15.0-rc.10")
				f.register("v0.15.0-rc.10")
				f.allSessionsOn("copilot")
				f.env["FAKE_CLAUDE_PLUGINS"] = f.projectEntry(version, ignoredErrors, `"errorDetails":[{"type":"marketplace-not-found","marketplace":"vloop"}]`)
			},
			plugin: "- plugin 0.15.0-rc.10 (project) · no session in use runs on claude",
		},
	}
	for i, c := range cases {
		f := newFixture("claude")
		c.setup(f)
		before := snapshot(f.home, f.work)
		got := f.run("doctor")
		what := "doctor, " + c.name
		rows := rowsNamed(got.out, "plugin")
		if len(rows) != 1 || rows[0] != c.plugin {
			fail("%s: plugin rows %q, want [%q]\n%s", what, rows, c.plugin, got.out)
		}
		if c.market != "" {
			if _, next, _ := rowAfter(got.out, "plugin"); next != c.market {
				fail("%s: the row after the plugin row is %q, want %q", what, next, c.market)
			}
		}
		if strings.HasPrefix(c.plugin, "✗ ") && got.code != 1 {
			fail("%s: exit %d, want 1", what, got.code)
		}
		if c.count != "" && !strings.HasPrefix(summary(got.out), c.count) {
			fail("%s: summary %q, want it to start %q\n%s", what, summary(got.out), c.count, got.out)
		}
		noAgentWrites(what, f)
		sameSnapshot(what, before, snapshot(f.home, f.work))

		if i == 1 {
			checks, ok := doctorJSON(what, f)
			if ok {
				ch, k := jsonCheckNamed(checks, "plugin")
				if k < 0 || ch.Result != "problem" || "✗ plugin "+ch.Message != c.plugin {
					fail("%s: doctor --json: plugin %s %q", what, ch.Result, ch.Message)
				}
			}
		}
		f.cleanup()
	}
}

func mustJSON(s string) string {
	raw, err := json.Marshal(s)
	must(err)
	return string(raw)
}

// ---------------------------------------------------------------- C2

func scenarioC2() {
	copilotEntry := `[{"name":"vloop","version":"` + version + `","enabled":true}]`
	type c2case struct {
		name   string
		inUse  bool // a session runs on copilot
		fake   bool // copilot is on PATH
		setup  func(f *fixture)
		plugin string // the copilot plugin row, "" when it is not printed
		want   string // the copilot marketplace row, "" when it is not printed
		market string // the (Claude) marketplace row
	}
	cases := []c2case{
		{
			name: "copilot in use, Copilot pin v0.15.0-rc.10, declaration stable", inUse: true, fake: true,
			setup:  func(f *fixture) { f.copilotPin("v0.15.0-rc.10"); f.declare("stable") },
			plugin: "✓ copilot plugin 0.15.0-rc.10",
			want:   "✓ copilot marketplace user v0.15.0-rc.10 · project stable",
			market: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
		},
		{
			name: "copilot in use, no extraKnownMarketplaces in Copilot's settings", inUse: true, fake: true,
			setup:  func(f *fixture) { f.copilotPin(""); f.declare("stable") },
			plugin: "✓ copilot plugin 0.15.0-rc.10",
			want:   "✓ copilot marketplace user undeclared · project stable",
			market: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
		},
		{
			name: "copilot in use, no Copilot settings, no declaration", inUse: true, fake: true,
			setup:  func(f *fixture) {},
			plugin: "✓ copilot plugin 0.15.0-rc.10",
			want:   "✓ copilot marketplace user undeclared · project undeclared",
			market: "✓ marketplace user v0.15.0-rc.10 · project undeclared · registered v0.15.0-rc.10",
		},
		{
			name: "copilot installed, no session in use runs on it", fake: true,
			setup:  func(f *fixture) { f.copilotPin("v0.15.0-rc.10"); f.declare("stable") },
			plugin: "- copilot plugin 0.15.0-rc.10 · no session in use runs on copilot",
			want:   "✓ copilot marketplace user v0.15.0-rc.10 · project stable",
			market: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
		},
		{
			name: "Copilot user settings holding {", inUse: true, fake: true,
			setup:  func(f *fixture) { write(f.copilotSettings(), "{"); f.declare("stable") },
			plugin: "✓ copilot plugin 0.15.0-rc.10",
			want:   "! copilot marketplace cannot read ~/.copilot/settings.json: unexpected end of JSON input",
			market: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
		},
		{
			name: "declaration holding {", inUse: true, fake: true,
			setup:  func(f *fixture) { f.copilotPin("v0.15.0-rc.10"); write(f.declarationFile(), "{") },
			plugin: "✓ copilot plugin 0.15.0-rc.10",
			want:   "! copilot marketplace cannot read .claude/settings.json: unexpected end of JSON input",
			market: "! marketplace cannot read .claude/settings.json: unexpected end of JSON input",
		},
		{
			name: "both holding {: Copilot's named", inUse: true, fake: true,
			setup:  func(f *fixture) { write(f.copilotSettings(), "{"); write(f.declarationFile(), "{") },
			plugin: "✓ copilot plugin 0.15.0-rc.10",
			want:   "! copilot marketplace cannot read ~/.copilot/settings.json: unexpected end of JSON input",
			market: "! marketplace cannot read .claude/settings.json: unexpected end of JSON input",
		},
		{
			name: "copilot cannot be run", inUse: true,
			setup:  func(f *fixture) { f.copilotPin("v0.15.0-rc.10"); f.declare("stable") },
			plugin: "- copilot plugin",
			want:   "- copilot marketplace",
			market: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
		},
		{
			name:   "copilot neither installed nor in use",
			setup:  func(f *fixture) { f.copilotPin("v0.15.0-rc.10"); f.declare("stable") },
			market: "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10",
		},
	}
	for _, c := range cases {
		f := newFixture("claude")
		if c.fake {
			f.addFake("copilot")
		}
		f.env["FAKE_COPILOT_PLUGINS"] = copilotEntry
		f.pin("v0.15.0-rc.10")
		f.register("v0.15.0-rc.10")
		if c.inUse {
			f.config("agent.work = \"copilot\"")
		}
		c.setup(f)
		before := snapshot(f.home, f.work)
		got := f.run("doctor")
		what := "doctor, " + c.name
		rows := rowsNamed(got.out, "copilot marketplace")
		if c.want == "" {
			if len(rows) != 0 {
				fail("%s: copilot marketplace rows %q, want none", what, rows)
			}
		} else {
			row, next, ok := rowAfter(got.out, "copilot plugin")
			switch {
			case !ok:
				fail("%s: no copilot plugin row in\n%s", what, got.out)
			case row != c.plugin:
				fail("%s: the copilot plugin row is %q, want %q\n%s", what, row, c.plugin, got.out)
			case next != c.want:
				fail("%s: the row after the copilot plugin row is\n  %q\nwant\n  %q\n%s", what, next, c.want, got.out)
			}
			if len(rows) != 1 {
				fail("%s: %d copilot marketplace rows, want 1", what, len(rows))
			}
		}
		// the marketplace row is unaffected by Copilot's levels
		if m := rowsNamed(got.out, "marketplace"); len(m) != 1 || m[0] != c.market {
			fail("%s: marketplace rows %q, want [%q]", what, m, c.market)
		}
		noAgentWrites(what, f)
		sameSnapshot(what, before, snapshot(f.home, f.work))
		if c.want != "" && strings.HasPrefix(c.want, "✓ ") {
			checks, ok := doctorJSON(what, f)
			if ok {
				ch, k := jsonCheckNamed(checks, "copilot marketplace")
				if k < 0 || ch.Result != "pass" || "✓ copilot marketplace "+ch.Message != c.want {
					fail("%s: doctor --json: copilot marketplace %s %q", what, ch.Result, ch.Message)
				}
			}
		}
		f.cleanup()
	}
}

// ---------------------------------------------------------------- G2

var spaces = regexp.MustCompile(`\s+`)

func flat(s string) string { return spaces.ReplaceAllString(s, " ") }

func scenarioGuide() {
	raw, err := os.ReadFile(filepath.Join(repoRoot, "docs", "guide", "concepts.md"))
	if err != nil {
		fail("%v", err)
		return
	}
	text := norm(string(raw))
	start := strings.Index(text, "**Three things name the marketplace")
	if start < 0 {
		fail("concepts.md has no \"Three things name the marketplace\" bullet")
		return
	}
	bullet := text[start:]
	if end := regexp.MustCompile(`\n(- |\n)`).FindStringIndex(bullet); end != nil {
		bullet = bullet[:end[0]]
	}
	bullet = flat(bullet)
	for _, want := range []string{
		"`marketplace`",
		"managed",
		"Claude does not load it",
		"copilot marketplace",
		`Marketplace "vloop" is added but ignored`,
		"claude plugin marketplace add mvelosop/vloop@",
		"vloop self-update --list",
	} {
		if !strings.Contains(bullet, want) {
			fail("concepts.md, the \"Three things name the marketplace\" bullet: no %q", want)
		}
	}
}

// scenarioCommands checks that docs/guide/commands.md is what the binary
// generates.
func scenarioCommands() {
	tmp, err := os.MkdirTemp("", "vloop-b54-docs-")
	must(err)
	defer os.RemoveAll(tmp)
	out := filepath.Join(tmp, "commands.md")
	cmd := exec.Command("go", "run", "./cmd/gendocs", out)
	cmd.Dir = repoRoot
	if raw, err := cmd.CombinedOutput(); err != nil {
		fail("go run ./cmd/gendocs: %v\n%s", err, raw)
		return
	}
	generated, _ := os.ReadFile(out)
	committed, err := os.ReadFile(filepath.Join(repoRoot, "docs", "guide", "commands.md"))
	if err != nil {
		fail("%v", err)
		return
	}
	if norm(string(generated)) != norm(string(committed)) {
		fail("docs/guide/commands.md is not what the binary generates — regenerate it")
	}
}
