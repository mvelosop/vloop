// The B53 gate harness: one program that plays four parts, chosen by the name
// it runs under.
//
//   - vloop: the vloop command tree of this checkout, with the running module
//     version taken from B53_MODULE (the binary's entry point, as cmd/vloop and
//     the B44 integration test call it).
//   - go, claude, copilot: fakes that log every call to FAKE_LOG_DIR and answer
//     as the scenario's environment tells them. They never reach the network.
//   - anything else: the oracle. Its arguments name the scenarios to run; each
//     builds its homes and repositories in a temporary directory, and the
//     oracle exits 1 when a scenario fails.
//
// The scenarios are the worked example of docs/briefs/
// B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief.md,
// block by block, plus the guides and the commands reference. Nothing is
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
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/mvelosop/vloop/internal/cli"
)

func main() {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
	switch name {
	case "vloop":
		version := os.Getenv("B53_VERSION")
		if version == "" {
			version = "0.0.0"
		}
		os.Exit(cli.Execute(cli.Build{Version: version, Commit: "gate", Module: os.Getenv("B53_MODULE")}, os.Args[1:], os.Stdout, os.Stderr))
	case "go":
		os.Exit(fakeGo(os.Args[1:]))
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

func fakeGo(args []string) int {
	logCall("go", args)
	joined := strings.Join(args, " ")
	switch {
	case joined == "list -m -json -versions github.com/mvelosop/vloop":
		if msg := os.Getenv("FAKE_GO_FAIL"); msg != "" {
			fmt.Fprintln(os.Stderr, msg)
			return 1
		}
		versions := strings.Fields(os.Getenv("FAKE_GO_VERSIONS"))
		doc := map[string]any{"Path": "github.com/mvelosop/vloop"}
		if len(versions) > 0 {
			doc["Versions"] = versions
		}
		raw, _ := json.MarshalIndent(doc, "", "\t")
		fmt.Println(string(raw))
		return 0
	case joined == "list -m -json github.com/mvelosop/vloop@latest":
		if msg := os.Getenv("FAKE_GO_FAIL"); msg != "" {
			fmt.Fprintln(os.Stderr, msg)
			return 1
		}
		latest := ""
		for _, v := range strings.Fields(os.Getenv("FAKE_GO_VERSIONS")) {
			if !strings.Contains(v, "-") {
				latest = v
			}
		}
		fmt.Printf("{\"Path\":\"github.com/mvelosop/vloop\",\"Version\":%q}\n", latest)
		return 0
	case joined == "env GOBIN":
		fmt.Println(os.Getenv("FAKE_GOBIN"))
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected fake go arguments:", joined)
	return 1
}

func fakeClaude(args []string) int {
	logCall("claude", args)
	joined := strings.Join(args, " ")
	switch {
	case joined == "--version":
		fmt.Println("2.1.337 (Claude Code)")
		return 0
	case joined == "plugin list --json":
		list := os.Getenv("FAKE_CLAUDE_PLUGINS")
		if list == "" {
			list = "[]"
		}
		fmt.Println(list)
		return 0
	case len(args) == 4 && args[0] == "plugin" && args[1] == "marketplace" && args[2] == "add":
		mode := os.Getenv("FAKE_CLAUDE_ADD")
		switch {
		case strings.HasPrefix(mode, "fail:"):
			fmt.Fprintln(os.Stderr, strings.TrimPrefix(mode, "fail:"))
			return 1
		case mode == "register":
			repo, ref, _ := strings.Cut(args[3], "@")
			dir := os.Getenv("CLAUDE_CONFIG_DIR")
			file := filepath.Join(dir, "plugins", "known_marketplaces.json")
			known := map[string]any{}
			if raw, err := os.ReadFile(file); err == nil {
				_ = json.Unmarshal(raw, &known)
			}
			source := map[string]any{"source": "github", "repo": repo}
			if ref != "" {
				source["ref"] = ref
			}
			known["vloop"] = map[string]any{"source": source, "installLocation": filepath.Join(dir, "plugins", "marketplaces", "vloop"), "lastUpdated": "2026-12-07T10:00:00.000Z"}
			raw, _ := json.MarshalIndent(known, "", "  ")
			_ = os.MkdirAll(filepath.Dir(file), 0o755)
			if err := os.WriteFile(file, raw, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
		return 0
	case joined == "plugin marketplace update vloop":
		return 0
	case len(args) == 5 && args[0] == "plugin" && args[1] == "update" && args[2] == "vloop@vloop" && args[3] == "--scope":
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected fake claude arguments:", joined)
	return 1
}

func fakeCopilot(args []string) int {
	logCall("copilot", args)
	if strings.Join(args, " ") == "plugin list --json" {
		fmt.Println("[]")
		return 0
	}
	if strings.Join(args, " ") == "--version" {
		fmt.Println("GitHub Copilot CLI 1.0.114")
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
	"m1":       scenarioM1,
	"m2":       scenarioM2,
	"l1":       scenarioL1,
	"d1":       scenarioD1,
	"d1-real":  scenarioD1Real,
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
// it), a work directory, a folder of fakes put first on PATH, and the logs.
type fixture struct {
	temp, home, claudeDir, work, fake, logs string
	env                                     map[string]string
}

func newFixture(fakes ...string) *fixture {
	temp, err := os.MkdirTemp("", "vloop-b53-")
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
	f.env["FAKE_GOBIN"] = filepath.Join(f.home, "go", "bin")
	for _, name := range fakes {
		f.addFake(name)
	}
	return f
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

// hostPath is the real PATH without any directory that holds claude, copilot
// or go, so only the fixture's fakes answer to those names.
func hostPath() string {
	var keep []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		hidden := false
		for _, tool := range []string{"claude", "copilot", "go"} {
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
	drop := map[string]bool{"PATH": true, "HOME": true, "USERPROFILE": true, "CLAUDE_CONFIG_DIR": true, "COPILOT_HOME": true, "XDG_CONFIG_HOME": true}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if drop[up] || strings.HasPrefix(up, "VLOOP_") || strings.HasPrefix(up, "FAKE_") || strings.HasPrefix(up, "B53_") {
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

func (f *fixture) run(dir string, args ...string) result {
	cmd := exec.Command(f.vloop(), args...)
	cmd.Dir = dir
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
	var lines []string
	for _, l := range strings.Split(norm(string(raw)), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func (f *fixture) resetLogs() {
	must(os.RemoveAll(f.logs))
	must(os.MkdirAll(f.logs, 0o755))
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

func githubSource(ref string) string {
	if ref == "" {
		return `{"source": "github", "repo": "mvelosop/vloop"}`
	}
	return `{"source": "github", "repo": "mvelosop/vloop", "ref": "` + ref + `"}`
}

// pin writes Claude's user settings with the vloop entry's source.
func (f *fixture) pin(source string) {
	write(filepath.Join(f.claudeDir, "settings.json"), `{
  "theme": "dark",
  "extraKnownMarketplaces": {
    "other": {"source": {"source": "github", "repo": "someone/other", "ref": "v0.1.0"}},
    "vloop": {"source": `+source+`}
  }
}
`)
}

func (f *fixture) copilotPin(ref string) {
	write(filepath.Join(f.home, ".copilot", "settings.json"), `{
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

func (f *fixture) registeredRef() (string, bool) {
	raw, err := os.ReadFile(f.knownFile())
	if err != nil {
		return "", false
	}
	var doc map[string]struct {
		Source map[string]any `json:"source"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return "", false
	}
	ref, _ := doc["vloop"].Source["ref"].(string)
	return ref, true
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

func expectExact(what string, got result, code int, stdout, stderr string) {
	if got.code != code {
		fail("%s: exit %d, want %d (stdout %q, stderr %q)", what, got.code, code, got.out, got.err)
	}
	if got.out != stdout {
		fail("%s: stdout\n%s\nwant\n%s", what, got.out, stdout)
	}
	if got.err != stderr {
		fail("%s: stderr %q, want %q", what, got.err, stderr)
	}
}

func expectCalls(what string, got, want []string) {
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		fail("%s: calls\n  %s\nwant\n  %s", what, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func noCallMatching(what string, calls []string, prefixes ...string) {
	for _, c := range calls {
		for _, p := range prefixes {
			if strings.HasPrefix(c, p) {
				fail("%s: unexpected call %q", what, c)
			}
		}
	}
}

// reasonLine checks a line made of a pinned prefix, an unpinned reason and an
// optional pinned suffix: the reason is not empty and names no temporary path.
func reasonLine(what, line, prefix, suffix string, f *fixture) {
	if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, suffix) || len(line) < len(prefix)+len(suffix) {
		fail("%s: line %q, want %q<reason>%q", what, line, prefix, suffix)
		return
	}
	reason := strings.TrimSpace(line[len(prefix) : len(line)-len(suffix)])
	if reason == "" {
		fail("%s: the reason is empty in %q", what, line)
	}
	for _, tmp := range []string{f.temp, filepath.ToSlash(f.temp), os.TempDir()} {
		if tmp != "" && strings.Contains(reason, tmp) {
			fail("%s: the reason %q holds a temporary-directory path", what, reason)
		}
	}
}

// ---------------------------------------------------------------- M1

const doctorVersionRC10 = "0.15.0-rc.10"

func doctorFixture(withClaude bool) *fixture {
	var f *fixture
	if withClaude {
		f = newFixture("claude")
	} else {
		f = newFixture()
	}
	f.env["B53_MODULE"] = "v" + doctorVersionRC10
	f.env["B53_VERSION"] = doctorVersionRC10
	f.env["FAKE_CLAUDE_PLUGINS"] = `[{"id":"vloop@vloop","version":"` + doctorVersionRC10 + `","scope":"user","enabled":true}]`
	gitInit(f.work)
	return f
}

func gitInit(dir string) {
	cmd := exec.Command("git", "init", "-q", dir)
	if raw, err := cmd.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("git init: %v %s", err, raw))
	}
}

// rowAfterPlugin is the line that follows the plugin row, and whether that
// row passes.
func rowAfterPlugin(out string) (string, bool, bool) {
	ls := lines(out)
	for i, l := range ls {
		_, rest, ok := strings.Cut(l, " ")
		if ok && (rest == "plugin" || strings.HasPrefix(rest, "plugin ")) {
			next := ""
			if i+1 < len(ls) {
				next = ls[i+1]
			}
			return next, strings.HasPrefix(l, "✓ "), true
		}
	}
	return "", false, false
}

func marketplaceLines(out string) []string {
	var found []string
	for _, l := range lines(out) {
		for _, sym := range []string{"✓", "!", "✗", "-"} {
			if l == sym+" marketplace" || strings.HasPrefix(l, sym+" marketplace ") {
				found = append(found, l)
			}
		}
	}
	return found
}

func scenarioM1() {
	type m1case struct {
		name     string
		setup    func(f *fixture)
		want     string
		problem  bool
		jsonWant string
	}
	cases := []m1case{
		{
			name:    "pin v0.15.0-rc.10, registration stable",
			setup:   func(f *fixture) { f.pin(githubSource("v0.15.0-rc.10")); f.register("stable") },
			want:    "✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10",
			problem: true,
		},
		{
			name:  "pin v0.15.0-rc.10, registration v0.15.0-rc.10",
			setup: func(f *fixture) { f.pin(githubSource("v0.15.0-rc.10")); f.register("v0.15.0-rc.10") },
			want:  "✓ marketplace pinned v0.15.0-rc.10 · registered v0.15.0-rc.10",
		},
		{
			name:  "no user settings entry, registration stable",
			setup: func(f *fixture) { f.register("stable") },
			want:  "✓ marketplace pinned undeclared · registered stable",
		},
		{
			name:  "pin v0.15.0-rc.10, no registration",
			setup: func(f *fixture) { f.pin(githubSource("v0.15.0-rc.10")) },
			want:  "✓ marketplace pinned v0.15.0-rc.10 · registered not registered",
		},
		{
			name:    "pin unpinned, registration stable",
			setup:   func(f *fixture) { f.pin(githubSource("")); f.register("stable") },
			want:    "✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop",
			problem: true,
		},
		{
			name: "pin from another source, registration stable",
			setup: func(f *fixture) {
				f.pin(`{"source": "git", "url": "https://example.com/vloop.git"}`)
				f.register("stable")
			},
			want:    "✗ marketplace Claude ignores the vloop marketplace: the user settings say git https://example.com/vloop.git, it is registered as mvelosop/vloop@stable — make them agree: claude plugin marketplace remove vloop, then add it from the source the user settings name",
			problem: true,
		},
		{
			name: "the repository declares stable, pin and registration v0.15.0-rc.10",
			setup: func(f *fixture) {
				f.pin(githubSource("v0.15.0-rc.10"))
				f.register("v0.15.0-rc.10")
				write(filepath.Join(f.work, ".claude", "settings.json"), `{"extraKnownMarketplaces": {"vloop": {"source": `+githubSource("stable")+`}}, "enabledPlugins": {"vloop@vloop": true}}`+"\n")
			},
			want: "✓ marketplace pinned v0.15.0-rc.10 · registered v0.15.0-rc.10",
		},
		{
			name: "every session on copilot, pin v0.15.0-rc.10, registration stable",
			setup: func(f *fixture) {
				f.pin(githubSource("v0.15.0-rc.10"))
				f.register("stable")
				var b strings.Builder
				for _, k := range []string{"plan", "work", "review", "second-review", "gate-review", "verify", "review-brief"} {
					fmt.Fprintf(&b, "agent.%s = \"copilot\"\n", k)
				}
				write(filepath.Join(f.work, ".vloop", "config.toml"), b.String())
			},
			want:    "✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10",
			problem: true,
		},
	}
	for i, c := range cases {
		f := doctorFixture(true)
		c.setup(f)
		before := snapshot(f.home, f.work)
		got := f.run(f.work, "doctor")
		what := "doctor, " + c.name
		next, pluginPass, hasPlugin := rowAfterPlugin(got.out)
		switch {
		case !hasPlugin:
			fail("%s: no plugin row in\n%s", what, got.out)
		case next != c.want:
			fail("%s: the row after the plugin row is %q, want %q\n%s", what, next, c.want, got.out)
		}
		if n := len(marketplaceLines(got.out)); n != 1 {
			fail("%s: %d marketplace rows, want 1", what, n)
		}
		if i == 0 {
			if !pluginPass {
				fail("%s: the plugin row does not pass:\n%s", what, got.out)
			}
			if got.code != 1 {
				fail("%s: exit %d, want 1", what, got.code)
			}
		}
		if c.problem {
			if got.code != 1 {
				fail("%s: exit %d, want 1", what, got.code)
			}
			if !strings.Contains(got.out, "doctor: ") {
				fail("%s: no summary line", what)
			}
		}
		noCallMatching(what, f.calls("claude"), "plugin marketplace", "plugin install", "plugin update", "plugin uninstall", "-p", "--print")
		sameSnapshot(what, before, snapshot(f.home, f.work))

		if i == 0 {
			// --json carries the same row, as a problem, with the same message.
			j := f.run(f.work, "doctor", "--json")
			var doc struct {
				OK     bool `json:"ok"`
				Checks []struct {
					Name, Result, Message string
				} `json:"checks"`
			}
			if err := json.Unmarshal([]byte(j.out), &doc); err != nil {
				fail("doctor --json: %v\n%s", err, j.out)
			} else {
				found := false
				for k, ch := range doc.Checks {
					if ch.Name != "marketplace" {
						continue
					}
					found = true
					if ch.Result != "problem" || "✗ marketplace "+ch.Message != c.want {
						fail("doctor --json: marketplace %s %q", ch.Result, ch.Message)
					}
					if k == 0 || doc.Checks[k-1].Name != "plugin" {
						fail("doctor --json: the marketplace check does not follow the plugin check")
					}
				}
				if !found {
					fail("doctor --json: no marketplace check")
				}
				if doc.OK {
					fail("doctor --json: ok is true with the marketplace problem")
				}
			}
		}
		f.cleanup()
	}

	// a registration file that does not parse
	f := doctorFixture(true)
	f.pin(githubSource("v0.15.0-rc.10"))
	write(f.knownFile(), "{")
	got := f.run(f.work, "doctor")
	next, _, _ := rowAfterPlugin(got.out)
	reasonLine("doctor, known_marketplaces.json holding {", next, "! marketplace cannot read ~/.claude/plugins/known_marketplaces.json: ", "", f)
	f.cleanup()

	// claude not on PATH: no marketplace row
	f = doctorFixture(false)
	f.pin(githubSource("v0.15.0-rc.10"))
	f.register("stable")
	got = f.run(f.work, "doctor")
	if m := marketplaceLines(got.out); len(m) != 0 {
		fail("doctor, claude not on PATH: marketplace rows %q", m)
	}
	f.cleanup()
}

// ---------------------------------------------------------------- M2

const (
	m2Tag      = "v0.15.0-rc.10"
	m2UpToDate = "vloop v0.15.0-rc.10 is up to date (newest on the rc channel: v0.15.0-rc.10)"
	m2Updated  = "plugin claude (project): updated"
	m2Next     = "next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository"
	m2Still    = "! plugin claude: the marketplace is still registered at stable, not v0.15.0-rc.10 — Claude ignores it, plugin not updated; run claude plugin marketplace remove vloop, then claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"
	m2NoAdd    = "! plugin claude: cannot register the marketplace at v0.15.0-rc.10: network down — Claude ignores it, plugin not updated; run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"
)

func selfUpdateFixture(pin, registration, add string) *fixture {
	f := newFixture("go", "claude")
	f.env["B53_MODULE"] = m2Tag
	f.env["B53_VERSION"] = strings.TrimPrefix(m2Tag, "v")
	f.env["FAKE_GO_VERSIONS"] = "v0.13.0 v0.14.0 v0.15.0-rc.9 v0.15.0-rc.10"
	project := f.work
	if real, err := filepath.EvalSymlinks(project); err == nil {
		project = real
	}
	entry, _ := json.Marshal([]map[string]any{{"id": "vloop@vloop", "version": "0.15.0-rc.10", "scope": "project", "projectPath": project, "enabled": true}})
	f.env["FAKE_CLAUDE_PLUGINS"] = string(entry)
	f.env["FAKE_CLAUDE_ADD"] = add
	if pin != "" {
		f.pin(githubSource(pin))
	}
	switch registration {
	case "":
	case "{":
		write(f.knownFile(), "{")
	default:
		f.register(registration)
	}
	return f
}

type selfUpdateDoc struct {
	Schema  string `json:"schema"`
	Current string `json:"current"`
	Plugins []struct {
		Agent   string `json:"agent"`
		Scope   string `json:"scope"`
		Result  string `json:"result"`
		Message string `json:"message"`
		Ref     string `json:"ref"`
	} `json:"plugins"`
}

func validates(f *fixture, schema, content string) bool {
	file := filepath.Join(f.temp, "doc.json")
	write(file, content)
	r := f.run(f.work, "schema", "validate", schema, file)
	return r.code == 0
}

func scenarioM2() {
	list := "plugin list --json"
	add := "plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"
	update := "plugin update vloop@vloop --scope project"
	mupdate := "plugin marketplace update vloop"

	// P1.3: pin at the tag, registered at stable, the add registers.
	f := selfUpdateFixture(m2Tag, "stable", "register")
	got := f.run(f.work, "self-update")
	expectExact("P1.3 re-register", got, 0, strings.Join([]string{
		m2UpToDate,
		"plugin claude: marketplace registered again at v0.15.0-rc.10 (was stable)",
		m2Updated,
		m2Next,
	}, "\n")+"\n", "")
	expectCalls("P1.3 re-register", f.calls("claude"), []string{list, add, update})
	if ref, _ := f.registeredRef(); ref != m2Tag {
		fail("P1.3 re-register: the registration is at %q after the run", ref)
	}
	f.cleanup()

	// P1.3: the add exits 0 but does not register.
	f = selfUpdateFixture(m2Tag, "stable", "noop")
	got = f.run(f.work, "self-update")
	expectExact("P1.3 add does not register", got, 0, m2UpToDate+"\n"+m2Still+"\n", "")
	expectCalls("P1.3 add does not register", f.calls("claude"), []string{list, add})
	f.resetLogs()
	got = f.run(f.work, "self-update", "--json")
	m2JSON("P1.3 add does not register --json", f, got, strings.TrimPrefix(m2Still, "! plugin claude: "))
	f.cleanup()

	// P1.3: the add fails.
	f = selfUpdateFixture(m2Tag, "stable", "fail:network down")
	got = f.run(f.work, "self-update")
	expectExact("P1.3 add fails", got, 0, m2UpToDate+"\n"+m2NoAdd+"\n", "")
	expectCalls("P1.3 add fails", f.calls("claude"), []string{list, add})
	f.resetLogs()
	got = f.run(f.work, "self-update", "--json")
	m2JSON("P1.3 add fails --json", f, got, strings.TrimPrefix(m2NoAdd, "! plugin claude: "))
	f.cleanup()

	// P1.3: in step, B48's path unchanged.
	f = selfUpdateFixture(m2Tag, m2Tag, "register")
	got = f.run(f.work, "self-update")
	expectExact("P1.3 in step", got, 0, m2UpToDate+"\n"+m2Updated+"\n"+m2Next+"\n", "")
	expectCalls("P1.3 in step", f.calls("claude"), []string{list, mupdate, update})
	f.cleanup()

	// P1.4: the pin moves, the add registers.
	f = selfUpdateFixture("stable", "stable", "register")
	got = f.run(f.work, "self-update")
	expectExact("P1.4 pin moves", got, 0, strings.Join([]string{
		m2UpToDate,
		"plugin claude: marketplace pinned to v0.15.0-rc.10 (was stable)",
		m2Updated,
		m2Next,
	}, "\n")+"\n", "")
	expectCalls("P1.4 pin moves", f.calls("claude"), []string{list, add, update})
	f.cleanup()

	// P1.4: the pin moves, the add exits 0 but does not register.
	f = selfUpdateFixture("stable", "stable", "noop")
	got = f.run(f.work, "self-update")
	expectExact("P1.4 add does not register", got, 0, strings.Join([]string{
		m2UpToDate,
		"plugin claude: marketplace pinned to v0.15.0-rc.10 (was stable)",
		m2Still,
	}, "\n")+"\n", "")
	expectCalls("P1.4 add does not register", f.calls("claude"), []string{list, add})
	f.cleanup()

	// The registration cannot be read: B48's path as if in step.
	f = selfUpdateFixture(m2Tag, "{", "register")
	got = f.run(f.work, "self-update")
	ls := lines(got.out)
	if got.code != 0 || len(ls) != 4 || ls[0] != m2UpToDate || ls[2] != m2Updated || ls[3] != m2Next {
		fail("unreadable registration: exit %d, stdout\n%s", got.code, got.out)
	} else {
		reasonLine("unreadable registration", ls[1], "! plugin claude: cannot read ~/.claude/plugins/known_marketplaces.json: ", " — the registration is not checked", f)
	}
	expectCalls("unreadable registration", f.calls("claude"), []string{list, mupdate, update})
	f.resetLogs()
	got = f.run(f.work, "self-update", "--json")
	var doc selfUpdateDoc
	if err := json.Unmarshal([]byte(got.out), &doc); err != nil {
		fail("unreadable registration --json: %v\n%s", err, got.out)
	} else if len(doc.Plugins) != 1 || doc.Plugins[0].Agent != "claude" || doc.Plugins[0].Scope != "project" || doc.Plugins[0].Result != "updated" {
		fail("unreadable registration --json: plugins %+v, want the one update entry", doc.Plugins)
	}
	f.cleanup()
}

func m2JSON(what string, f *fixture, got result, message string) {
	if got.code != 0 {
		fail("%s: exit %d (stderr %q)", what, got.code, got.err)
	}
	if len(lines(got.out)) != 1 {
		fail("%s: stdout is not one line:\n%s", what, got.out)
	}
	var doc selfUpdateDoc
	if err := json.Unmarshal([]byte(got.out), &doc); err != nil {
		fail("%s: %v\n%s", what, err, got.out)
		return
	}
	if doc.Schema != "self-update/v1" {
		fail("%s: schema %q", what, doc.Schema)
	}
	var claude []int
	for i, p := range doc.Plugins {
		if p.Agent == "claude" {
			claude = append(claude, i)
		}
	}
	if len(claude) != 1 {
		fail("%s: %d claude entries, want 1: %+v", what, len(claude), doc.Plugins)
	} else {
		p := doc.Plugins[claude[0]]
		if p.Result != "failed" || p.Message != message || p.Ref != m2Tag || p.Scope != "" {
			fail("%s: claude entry %+v, want result failed, message %q, ref %s", what, p, message, m2Tag)
		}
	}
	if !validates(f, "self-update/v1", got.out) {
		fail("%s: the document does not validate against self-update/v1", what)
	}
	noCallMatching(what, f.calls("claude"), "plugin update", "plugin marketplace update", "plugin marketplace remove", "plugin install")
}

// ---------------------------------------------------------------- L1

const l1Versions = "v0.13.0 v0.14.0 v0.15.0-rc.9 v0.15.0-rc.10"

func listFixture(module string, copilot bool) *fixture {
	fakes := []string{"go", "claude"}
	if copilot {
		fakes = append(fakes, "copilot")
	}
	f := newFixture(fakes...)
	f.env["B53_MODULE"] = module
	f.env["B53_VERSION"] = strings.TrimPrefix(module, "v")
	f.env["FAKE_GO_VERSIONS"] = l1Versions
	return f
}

func scenarioL1() {
	versionLines := []string{
		"v0.15.0-rc.10  candidate  channel rc",
		"v0.15.0-rc.9   candidate  running",
		"v0.14.0        release    channel stable",
		"v0.13.0        release",
	}
	goCall := []string{"list -m -json -versions github.com/mvelosop/vloop"}

	// The worked example.
	f := listFixture("v0.15.0-rc.9", true)
	f.pin(githubSource("v0.15.0-rc.9"))
	f.register("stable")
	f.copilotPin("v0.15.0-rc.9")
	before := snapshot(f.home, f.work)
	got := f.run(f.work, "self-update", "--list")
	expectExact("--list", got, 0, strings.Join(append(append([]string{}, versionLines...),
		"claude marketplace: pinned v0.15.0-rc.9 · registered stable",
		"copilot marketplace: pinned v0.15.0-rc.9"), "\n")+"\n", "")
	expectCalls("--list: go", f.calls("go"), goCall)
	expectCalls("--list: claude", f.calls("claude"), nil)
	expectCalls("--list: copilot", f.calls("copilot"), nil)
	sameSnapshot("--list", before, snapshot(f.home, f.work))

	f.resetLogs()
	got = f.run(f.work, "self-update", "--list", "--json")
	if got.code != 0 || got.err != "" {
		fail("--list --json: exit %d, stderr %q", got.code, got.err)
	}
	if len(lines(got.out)) != 1 {
		fail("--list --json: stdout is not one line:\n%s", got.out)
	}
	var doc any
	if err := json.Unmarshal([]byte(got.out), &doc); err != nil {
		fail("--list --json: %v\n%s", err, got.out)
	} else {
		var want any
		must(json.Unmarshal([]byte(`{"schema":"self-update-list/v1","current":"v0.15.0-rc.9","stable":"v0.14.0","rc":"v0.15.0-rc.10",
			"versions":[{"version":"v0.15.0-rc.10","kind":"candidate"},{"version":"v0.15.0-rc.9","kind":"candidate"},
			{"version":"v0.14.0","kind":"release"},{"version":"v0.13.0","kind":"release"}],
			"marketplaces":[{"agent":"claude","pinned":"v0.15.0-rc.9","registered":"stable"},{"agent":"copilot","pinned":"v0.15.0-rc.9"}]}`), &want))
		if !reflect.DeepEqual(doc, want) {
			fail("--list --json: document\n%s\nwant the worked example's", got.out)
		}
	}
	if !validates(f, "self-update-list/v1", got.out) {
		fail("--list --json: the document does not validate against self-update-list/v1")
	}
	expectCalls("--list --json: go", f.calls("go"), goCall)
	expectCalls("--list --json: claude", f.calls("claude"), nil)
	expectCalls("--list --json: copilot", f.calls("copilot"), nil)
	sameSnapshot("--list --json", before, snapshot(f.home, f.work))

	// The schema is listed, and it rejects what the contract excludes.
	sl := f.run(f.work, "schema", "list")
	listed := false
	for _, l := range lines(sl.out) {
		for _, field := range strings.Fields(l) {
			if field == "self-update-list/v1" {
				listed = true
			}
		}
	}
	if !listed {
		fail("vloop schema list does not list self-update-list/v1:\n%s", sl.out)
	}
	for name, bad := range map[string]string{
		"a kind that is not release or candidate": `{"schema":"self-update-list/v1","current":"v0.15.0-rc.9","stable":"v0.14.0","rc":"v0.15.0-rc.10","versions":[{"version":"v0.15.0-rc.10","kind":"beta"}],"marketplaces":[]}`,
		"another schema name":                     `{"schema":"self-update/v1","current":"v0.15.0-rc.9","stable":"v0.14.0","rc":"v0.15.0-rc.10","versions":[],"marketplaces":[]}`,
		"no versions":                             `{"schema":"self-update-list/v1","current":"v0.15.0-rc.9","stable":"v0.14.0","rc":"v0.15.0-rc.10","marketplaces":[]}`,
	} {
		if validates(f, "self-update-list/v1", bad) {
			fail("self-update-list/v1 accepts a document with %s", name)
		}
	}
	f.cleanup()

	// The running version a channel targets carries both notes.
	f = listFixture("v0.15.0-rc.10", false)
	got = f.run(f.work, "self-update", "--list")
	if ls := lines(got.out); got.code != 0 || len(ls) == 0 || ls[0] != "v0.15.0-rc.10  candidate  running · channel rc" {
		fail("--list running rc.10: exit %d, stdout\n%s", got.code, got.out)
	}
	f.cleanup()

	// A checkout build is not refused.
	f = listFixture("", false)
	got = f.run(f.work, "self-update", "--list")
	expectExact("--list from a checkout build", got, 0, strings.Join([]string{
		"v0.15.0-rc.10  candidate  channel rc",
		"v0.15.0-rc.9   candidate",
		"v0.14.0        release    channel stable",
		"v0.13.0        release",
		"claude marketplace: pinned undeclared · registered not registered",
	}, "\n")+"\n", "")
	f.cleanup()

	// No Claude settings, no registration, copilot not on PATH.
	f = listFixture("v0.15.0-rc.9", false)
	got = f.run(f.work, "self-update", "--list")
	expectExact("--list, nothing declared", got, 0, strings.Join(append(append([]string{}, versionLines...),
		"claude marketplace: pinned undeclared · registered not registered"), "\n")+"\n", "")
	f.resetLogs()
	got = f.run(f.work, "self-update", "--list", "--json")
	var nd struct {
		Marketplaces []map[string]any `json:"marketplaces"`
	}
	if err := json.Unmarshal([]byte(got.out), &nd); err != nil || !reflect.DeepEqual(nd.Marketplaces, []map[string]any{{"agent": "claude", "pinned": "undeclared", "registered": "not registered"}}) {
		fail("--list --json, nothing declared: marketplaces %+v (%v)", nd.Marketplaces, err)
	}
	f.cleanup()

	// Neither agent on PATH: an empty marketplaces array.
	f = newFixture("go")
	f.env["B53_MODULE"] = "v0.15.0-rc.9"
	f.env["FAKE_GO_VERSIONS"] = l1Versions
	got = f.run(f.work, "self-update", "--list")
	expectExact("--list, no agent on PATH", got, 0, strings.Join(versionLines, "\n")+"\n", "")
	got = f.run(f.work, "self-update", "--list", "--json")
	var na map[string]any
	if err := json.Unmarshal([]byte(got.out), &na); err != nil {
		fail("--list --json, no agent: %v", err)
	} else if m, ok := na["marketplaces"].([]any); !ok || len(m) != 0 {
		fail("--list --json, no agent: marketplaces %v, want []", na["marketplaces"])
	}
	f.cleanup()

	// An unreadable settings file shows unreadable (<reason>).
	f = listFixture("v0.15.0-rc.9", false)
	// a directory where the settings file should be: it cannot be read
	must(os.MkdirAll(filepath.Join(f.claudeDir, "settings.json"), 0o755))
	f.register("stable")
	got = f.run(f.work, "self-update", "--list")
	ls := lines(got.out)
	if got.code != 0 || len(ls) != 5 {
		fail("--list, unreadable settings: exit %d, stdout\n%s", got.code, got.out)
	} else {
		reasonLine("--list, unreadable settings", ls[4], "claude marketplace: pinned unreadable (", ") · registered stable", f)
	}
	f.cleanup()

	// The flags.
	usage := "vloop: --list cannot be used with --check, --channel or --version\n"
	for _, extra := range [][]string{{"--check"}, {"--channel", "rc"}, {"--version", "v0.14.0"}} {
		f = listFixture("v0.15.0-rc.9", false)
		args := append([]string{"self-update", "--list"}, extra...)
		expectExact(strings.Join(args, " "), f.run(f.work, args...), 2, "", usage)
		f.cleanup()
	}
	// checked before go is looked for
	f = newFixture()
	f.env["B53_MODULE"] = "v0.15.0-rc.9"
	expectExact("--list --check without go", f.run(f.work, "self-update", "--list", "--check"), 2, "", usage)
	got = f.run(f.work, "self-update", "--list")
	if got.code != 1 || !strings.HasPrefix(got.err, "vloop: self-update needs go on PATH") {
		fail("--list without go: exit %d, stderr %q", got.code, got.err)
	}
	f.cleanup()

	// go list failing, and returning nothing.
	f = listFixture("v0.15.0-rc.9", false)
	f.env["FAKE_GO_FAIL"] = "proxy unreachable"
	expectExact("--list, go list fails", f.run(f.work, "self-update", "--list"), 1, "", "vloop: cannot list the versions: proxy unreachable\n")
	f.cleanup()
	f = listFixture("v0.15.0-rc.9", false)
	f.env["FAKE_GO_VERSIONS"] = ""
	expectExact("--list, no versions", f.run(f.work, "self-update", "--list"), 1, "", "vloop: cannot list the versions: go list returned no versions\n")
	f.cleanup()
}

// ---------------------------------------------------------------- D1

type record struct {
	path, agent, model, ended string
	used                      map[string]float64
}

func writeRecord(root string, r record) {
	doc := map[string]any{
		"schema":             "session/v3",
		"run_id":             "Bx",
		"iteration":          1,
		"phase":              strings.TrimSuffix(strings.SplitN(filepath.Base(r.path), "-", 2)[1], ".json"),
		"model":              r.model,
		"effort":             nil,
		"started":            r.ended,
		"ended":              r.ended,
		"duration_ms":        1000,
		"wall_ms":            1000,
		"cost_source":        "reported",
		"turns":              1,
		"is_error":           false,
		"permission_denials": []any{},
	}
	if r.agent != "" {
		doc["agent"] = r.agent
	} else {
		doc["schema"] = "session/v2"
	}
	used := map[string]any{}
	total := 0.0
	for id, cost := range r.used {
		used[id] = map[string]any{"input_tokens": 10, "output_tokens": 10, "cache_read_input_tokens": 0, "cache_creation_input_tokens": 0, "cost_usd": cost}
		total += cost
	}
	doc["models_used"] = used
	doc["cost_usd"] = total
	raw, _ := json.MarshalIndent(doc, "", "  ")
	write(filepath.Join(root, filepath.FromSlash(r.path)), string(raw)+"\n")
}

func plan(status string, tasks string) string {
	return `{
  "schema": "state/v2",
  "run_id": "B20990101-0000-bx",
  "brief": "docs/briefs/B20990101-0000-bx.loop-brief.md",
  "base": "0000000000000000000000000000000000000000",
  "branch": "B20990101-0000-bx",
  "status": "` + status + `",
  "iteration": 1,
  "created": "2026-12-01T10:00:00Z",
  "updated": "2026-12-01T10:00:00Z",
  "shell": "pwsh",
  "checks": [],
  "gate_scratch": [],
  "gate_review": {"rounds": 1, "verdict": "pass"},
  "tasks": [` + tasks + `]
}
`
}

func task(id, status, overrides string) string {
	return `{
      "id": "` + id + `", "title": "Task ` + id + `", "goal": "A goal. Two sentences.", "kind": "feature",
      "fixtures": "", "references": [], "depends_on": [], "acceptance": ["something"],
      "verify": "pwsh -NoProfile -Command exit 0", "status": "` + status + `", "attempts": 0, "notes": ""` + overrides + `
    }`
}

func d1Repo(f *fixture, planStatus string, records bool) {
	gitInit(f.work)
	write(filepath.Join(f.work, ".gitignore"), ".vloop/config.local.toml\n.vloop/tmp/\n")
	write(filepath.Join(f.work, ".vloop", "config.toml"), "model.work = \"opus\"\nrun.verify = \"false\"\n")
	write(filepath.Join(f.work, ".vloop", "config.local.toml"), "effort.plan = \"high\"\n")
	f.env["VLOOP_MODEL_REVIEW"] = "haiku"
	if records {
		writeRecord(f.work, record{".vloop/state/runs/Bx/1/sessions/001-work.json", "claude", "sonnet", "2026-12-01T10:00:00Z", map[string]float64{"claude-sonnet-5-5": 0.20, "claude-haiku-4-5": 0.01}})
		writeRecord(f.work, record{".vloop/state/runs/Bx/1/sessions/002-review.json", "", "sonnet", "2026-11-01T10:00:00Z", map[string]float64{"claude-sonnet-5": 0.30}})
		writeRecord(f.work, record{".vloop/state/brief-reviews/By/1/sessions/001-review-brief.json", "claude", "opus", "2026-11-20T10:00:00Z", map[string]float64{"claude-opus-5-5": 1.00}})
	}
	write(filepath.Join(f.work, ".vloop", "state", "state.json"), plan(planStatus,
		task("T1", "done", `, "effort": {"review": "low"}`)+", "+
			task("T2", "pending", `, "model": {"work": "sonnet"}, "effort": {"work": "high"}`)))
}

var d1Rows = []string{
	"✓ session plan claude (default) · model opus (default) → claude-opus-5-5, seen 2026-11-20 · effort high (local)",
	"✓ session gate-review claude (default) · model sonnet (default) → claude-sonnet-5-5, seen 2026-12-01 · effort not set (default)",
	"✓ session work claude (default) · model opus (file) → claude-opus-5-5, seen 2026-11-20 · effort not set (default)",
	"✓ session review claude (default) · model haiku (env) · effort not set (default)",
	"- session second-review off: run.second-review = off",
	"- session verify off: run.verify = false",
	"✓ session review-brief claude (default) · model opus (default) → claude-opus-5-5, seen 2026-11-20 · effort not set (default)",
}

const d1Overrides = "✓ session overrides T2 model.work = sonnet · T2 effort.work = high"

func isClaudeRow(l string) bool {
	for _, sym := range []string{"✓", "!", "✗", "-"} {
		if l == sym+" claude" || strings.HasPrefix(l, sym+" claude ") {
			return true
		}
	}
	return false
}

func sessionLines(out string) []string {
	var found []string
	for _, l := range lines(out) {
		for _, sym := range []string{"✓", "!", "✗", "-"} {
			if strings.HasPrefix(l, sym+" session ") {
				found = append(found, l)
			}
		}
	}
	return found
}

// expectSessionRows checks that the session rows are exactly want and come
// immediately before the claude row.
func expectSessionRows(what, out string, want []string) {
	ls := lines(out)
	idx := -1
	for i, l := range ls {
		if isClaudeRow(l) {
			idx = i
			break
		}
	}
	if idx < 0 {
		fail("%s: no claude row in\n%s", what, out)
		return
	}
	if got := sessionLines(out); strings.Join(got, "\n") != strings.Join(want, "\n") {
		fail("%s: session rows\n%s\nwant\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
		return
	}
	if idx < len(want) || strings.Join(ls[idx-len(want):idx], "\n") != strings.Join(want, "\n") {
		fail("%s: the session rows are not immediately before the claude row:\n%s", what, out)
	}
}

func d1Fixture() *fixture {
	f := newFixture()
	f.env["B53_MODULE"] = "v0.15.0-rc.10"
	f.env["B53_VERSION"] = "0.15.0-rc.10"
	return f
}

func scenarioD1() {
	// The worked example.
	f := d1Fixture()
	d1Repo(f, "running", true)
	before := snapshot(f.home, f.work)
	got := f.run(f.work, "doctor")
	expectSessionRows("doctor, the worked example", got.out, append(append([]string{}, d1Rows...), d1Overrides))
	sameSnapshot("doctor, the worked example", before, snapshot(f.home, f.work))

	// --json carries the same rows, by name.
	j := f.run(f.work, "doctor", "--json")
	var doc struct {
		Checks []struct{ Name, Result, Message string } `json:"checks"`
	}
	if err := json.Unmarshal([]byte(j.out), &doc); err != nil {
		fail("doctor --json: %v", err)
	} else {
		var got []string
		symbol := map[string]string{"pass": "✓", "warning": "!", "problem": "✗", "n/a": "-"}
		for _, c := range doc.Checks {
			if strings.HasPrefix(c.Name, "session ") {
				got = append(got, symbol[c.Result]+" "+c.Name+" "+c.Message)
			}
		}
		want := append(append([]string{}, d1Rows...), d1Overrides)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			fail("doctor --json: session checks\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}

	// Records that cannot be used are skipped, each alone.
	writeRecord(f.work, record{".vloop/state/runs/Bx/2/sessions/001-work.json", "claude", "sonnet", "not a time", map[string]float64{"claude-sonnet-9": 5}})
	writeRecord(f.work, record{".vloop/state/runs/Bx/2/sessions/002-work.json", "claude", "sonnet", "2026-12-05T10:00:00Z", map[string]float64{}})
	write(filepath.Join(f.work, ".vloop", "state", "runs", "Bx", "2", "sessions", "003-work.json"), "{")
	got = f.run(f.work, "doctor")
	expectSessionRows("doctor, with records to skip", got.out, append(append([]string{}, d1Rows...), d1Overrides))
	f.cleanup()

	// A complete plan lists no overrides.
	f = d1Fixture()
	d1Repo(f, "complete", true)
	got = f.run(f.work, "doctor")
	expectSessionRows("doctor, the plan complete", got.out, d1Rows)
	f.cleanup()

	// No session records: no model id.
	f = d1Fixture()
	d1Repo(f, "running", false)
	got = f.run(f.work, "doctor")
	var bare []string
	for _, r := range d1Rows {
		if i := strings.Index(r, " → "); i >= 0 {
			r = r[:i] + r[strings.Index(r, " · effort"):]
		}
		bare = append(bare, r)
	}
	expectSessionRows("doctor, no records", got.out, append(bare, d1Overrides))
	f.cleanup()

	// A Copilot kind whose record's model is already its id.
	f = d1Fixture()
	gitInit(f.work)
	write(filepath.Join(f.work, ".vloop", "config.toml"), "agent.work = \"copilot\"\nmodel.work = \"mai-code-2\"\n")
	writeRecord(f.work, record{".vloop/state/runs/Bx/1/sessions/001-work.json", "copilot", "mai-code-2", "2026-12-01T10:00:00Z", map[string]float64{"mai-code-2": 0.5}})
	got = f.run(f.work, "doctor")
	want := "✓ session work copilot (file) · model mai-code-2 (file) · effort not set (default)"
	found := false
	for _, l := range sessionLines(got.out) {
		if l == want {
			found = true
		}
	}
	if !found {
		fail("doctor, a Copilot kind: no row %q in\n%s", want, got.out)
	}
	f.cleanup()
}

// scenarioD1Real runs doctor on this repository and checks the work row
// against the newest Claude sonnet record of the tree.
func scenarioD1Real() {
	type rec struct {
		ended time.Time
		id    string
	}
	var newest *rec
	_ = filepath.WalkDir(filepath.Join(repoRoot, ".vloop", "state"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".json" || filepath.Base(filepath.Dir(path)) != "sessions" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var doc struct {
			Agent      *string                    `json:"agent"`
			Model      string                     `json:"model"`
			Ended      string                     `json:"ended"`
			ModelsUsed map[string]json.RawMessage `json:"models_used"`
		}
		if json.Unmarshal(raw, &doc) != nil {
			return nil
		}
		agent := "claude"
		if doc.Agent != nil {
			agent = *doc.Agent
		}
		if agent != "claude" || doc.Model != "sonnet" || len(doc.ModelsUsed) == 0 {
			return nil
		}
		ended, err := time.Parse(time.RFC3339, doc.Ended)
		if err != nil {
			return nil
		}
		ids := make([]string, 0, len(doc.ModelsUsed))
		for id := range doc.ModelsUsed {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		best, bestCost := "", -1.0
		for _, id := range ids {
			var u struct {
				Cost float64 `json:"cost_usd"`
			}
			_ = json.Unmarshal(doc.ModelsUsed[id], &u)
			if u.Cost > bestCost {
				best, bestCost = id, u.Cost
			}
		}
		if newest == nil || ended.After(newest.ended) {
			newest = &rec{ended, best}
		}
		return nil
	})
	if newest == nil {
		fail("this repository has no Claude sonnet session record")
		return
	}
	f := newFixture()
	defer f.cleanup()
	got := f.run(f.temp, "-C", repoRoot, "doctor")
	prefix := "✓ session work claude (default) · model sonnet (default)"
	if newest.id != "sonnet" {
		prefix += " → " + newest.id + ", seen " + newest.ended.UTC().Format("2006-01-02")
	}
	prefix += " · effort "
	for _, l := range lines(got.out) {
		if strings.HasPrefix(l, prefix) {
			return
		}
	}
	fail("vloop -C <this repository> doctor: no row starting %q in\n%s", prefix, got.out)
}

// ---------------------------------------------------------------- G1

var spaces = regexp.MustCompile(`\s+`)

func flat(s string) string { return spaces.ReplaceAllString(s, " ") }

func scenarioGuide() {
	raw, err := os.ReadFile(filepath.Join(repoRoot, "docs", "guide", "concepts.md"))
	if err != nil {
		fail("%v", err)
		return
	}
	text := norm(string(raw))
	start := strings.Index(text, "### Trying a release candidate")
	if start < 0 {
		fail("concepts.md has no \"Trying a release candidate\" section")
		return
	}
	section := text[start+3:]
	if end := regexp.MustCompile(`\n#{2,3} `).FindStringIndex(section); end != nil {
		section = section[:end[0]]
	}
	section = flat(section)
	for _, want := range []string{
		"vloop self-update --list",
		`Marketplace "vloop" is added but ignored`,
		"claude plugin marketplace add mvelosop/vloop@",
	} {
		if !strings.Contains(section, want) {
			fail("concepts.md, \"Trying a release candidate\": no %q", want)
		}
	}

	p := strings.Index(text, "`vloop doctor` checks the setup without writing anything")
	if p < 0 {
		fail("concepts.md has no doctor paragraph")
		return
	}
	para := text[p:]
	if end := strings.Index(para, "\n\n"); end >= 0 {
		para = para[:end]
	}
	para = flat(para)
	for _, want := range []string{"`session", "session overrides", "`marketplace`"} {
		if !strings.Contains(para, want) {
			fail("concepts.md, the doctor paragraph: no %q", want)
		}
	}
	if s, c := strings.Index(para, "`session"), strings.Index(para, "`claude`"); s < 0 || c < 0 || s > c {
		fail("concepts.md, the doctor paragraph: the session rows are not listed before `claude`")
	}
	if m, pl := strings.Index(para, "`marketplace`"), strings.Index(para, "`plugin`"); m < 0 || pl < 0 || m < pl {
		fail("concepts.md, the doctor paragraph: the marketplace row is not listed after `plugin`")
	}
}

// scenarioCommands checks that docs/guide/commands.md is what the binary
// generates, and that it documents --list.
func scenarioCommands() {
	tmp, err := os.MkdirTemp("", "vloop-b53-docs-")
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
	if !strings.Contains(string(committed), "--list") {
		fail("docs/guide/commands.md does not document --list")
	}
}
