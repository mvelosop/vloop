package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// The worked example of B53 (L1, M1, M2, D1), line by line, against a built
// binary. One program (testdata/b53role) plays vloop and, copied under the
// names go, claude and copilot, the fakes that log their calls. HOME,
// USERPROFILE and CLAUDE_CONFIG_DIR are inside a temporary directory, the
// VLOOP_ variables are unset, and nothing reaches the network, a real agent or
// the real user settings.

type b53Env struct {
	t                                 *testing.T
	role                              string
	temp, home, claudeDir, work, fake string
	logs                              string
	env                               map[string]string
}

var b53Built string

func b53Role(t *testing.T) string {
	t.Helper()
	if b53Built != "" {
		return b53Built
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "vloop-b53-role-")
	if err != nil {
		t.Fatal(err)
	}
	name := "role"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	out := filepath.Join(dir, name)
	if raw, err := exec.Command(realGo, "build", "-buildvcs=false", "-o", out, "./testdata/b53role").CombinedOutput(); err != nil {
		t.Fatalf("build b53role: %v\n%s", err, raw)
	}
	b53Built = out
	return out
}

func b53Exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func newB53(t *testing.T, fakes ...string) *b53Env {
	t.Helper()
	role := b53Role(t)
	temp := t.TempDir()
	if real, err := filepath.EvalSymlinks(temp); err == nil {
		temp = real
	}
	e := &b53Env{
		t: t, role: role, temp: temp,
		home:      filepath.Join(temp, "home"),
		claudeDir: filepath.Join(temp, "home", ".claude"),
		work:      filepath.Join(temp, "work"),
		fake:      filepath.Join(temp, "fake"),
		logs:      filepath.Join(temp, "logs"),
		env:       map[string]string{},
	}
	for _, d := range []string{e.home, e.work, e.fake, e.logs, filepath.Join(temp, "bin")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(role)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range fakes {
		if err := os.WriteFile(filepath.Join(e.fake, b53Exe(name)), raw, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(e.vloop(), raw, 0o755); err != nil {
		t.Fatal(err)
	}
	e.env["FAKE_LOG_DIR"] = e.logs
	e.env["FAKE_GOBIN"] = filepath.Join(e.home, "go", "bin")
	return e
}

func (e *b53Env) vloop() string { return filepath.Join(e.temp, "bin", b53Exe("vloop")) }

// b53HostPath is the real PATH without a directory holding go, claude or
// copilot, so only the fakes answer to those names.
func b53HostPath() string {
	var keep []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		hidden := dir == ""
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

func (e *b53Env) environ() []string {
	drop := map[string]bool{"PATH": true, "HOME": true, "USERPROFILE": true, "CLAUDE_CONFIG_DIR": true, "COPILOT_HOME": true, "XDG_CONFIG_HOME": true, "APPDATA": true}
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if drop[up] || strings.HasPrefix(up, "VLOOP_") || strings.HasPrefix(up, "FAKE_") || strings.HasPrefix(up, "B53_") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "PATH="+e.fake+string(os.PathListSeparator)+b53HostPath(),
		"HOME="+e.home, "USERPROFILE="+e.home, "APPDATA="+e.home,
		"XDG_CONFIG_HOME="+filepath.Join(e.home, ".config"), "CLAUDE_CONFIG_DIR="+e.claudeDir)
	for k, v := range e.env {
		env = append(env, k+"="+v)
	}
	return env
}

func (e *b53Env) run(args ...string) result {
	e.t.Helper()
	cmd := exec.Command(e.vloop(), args...)
	cmd.Dir = e.work
	cmd.Env = e.environ()
	var o, er bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &er
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			e.t.Fatalf("run %v: %v", args, err)
		}
		code = ee.ExitCode()
	}
	return result{strings.ReplaceAll(o.String(), "\r\n", "\n"), strings.ReplaceAll(er.String(), "\r\n", "\n"), code}
}

func (e *b53Env) calls(tool string) []string {
	raw, err := os.ReadFile(filepath.Join(e.logs, tool+".log"))
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (e *b53Env) resetLogs() {
	e.t.Helper()
	if err := os.RemoveAll(e.logs); err != nil {
		e.t.Fatal(err)
	}
	if err := os.MkdirAll(e.logs, 0o755); err != nil {
		e.t.Fatal(err)
	}
}

func b53Write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func b53Source(ref string) string {
	if ref == "" {
		return `{"source": "github", "repo": "mvelosop/vloop"}`
	}
	return `{"source": "github", "repo": "mvelosop/vloop", "ref": "` + ref + `"}`
}

func (e *b53Env) pin(ref string) {
	b53Write(e.t, filepath.Join(e.claudeDir, "settings.json"),
		`{"extraKnownMarketplaces": {"vloop": {"source": `+b53Source(ref)+`}}}`+"\n")
}

func (e *b53Env) copilotPin(ref string) {
	b53Write(e.t, filepath.Join(e.home, ".copilot", "settings.json"),
		`{"extraKnownMarketplaces": {"vloop": {"source": `+b53Source(ref)+`}}}`+"\n")
}

func (e *b53Env) known() string {
	return filepath.Join(e.claudeDir, "plugins", "known_marketplaces.json")
}

func (e *b53Env) register(ref string) {
	b53Write(e.t, e.known(), `{"vloop": {"source": `+b53Source(ref)+
		`, "installLocation": "`+filepath.ToSlash(filepath.Join(e.claudeDir, "plugins", "marketplaces", "vloop"))+
		`", "lastUpdated": "2026-12-01T10:00:00.000Z"}}`+"\n")
}

func (e *b53Env) registeredRef() string {
	raw, err := os.ReadFile(e.known())
	if err != nil {
		return ""
	}
	var doc map[string]struct {
		Source map[string]any `json:"source"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return ""
	}
	ref, _ := doc["vloop"].Source["ref"].(string)
	return ref
}

// b53Snapshot is every file under the roots and its bytes.
func b53Snapshot(roots ...string) map[string]string {
	files := map[string]string{}
	for _, root := range roots {
		_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() {
				raw, _ := os.ReadFile(path)
				files[path] = string(raw)
			}
			return nil
		})
	}
	return files
}

func b53Lines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func b53Expect(t *testing.T, what string, got result, code int, stdout, stderr string) {
	t.Helper()
	if got.code != code || got.out != stdout || got.err != stderr {
		t.Fatalf("%s: got code=%d out=%q err=%q\nwant code=%d out=%q err=%q", what, got.code, got.out, got.err, code, stdout, stderr)
	}
}

func b53Calls(t *testing.T, what string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("%s: calls\n  %s\nwant\n  %s", what, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// b53Reason checks prefix<reason>suffix: the reason is not empty and holds no
// temporary-directory path.
func b53Reason(t *testing.T, e *b53Env, line, prefix, suffix string) {
	t.Helper()
	if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, suffix) || len(line) <= len(prefix)+len(suffix) {
		t.Fatalf("line %q, want %q<reason>%q", line, prefix, suffix)
	}
	reason := line[len(prefix) : len(line)-len(suffix)]
	if strings.TrimSpace(reason) == "" || strings.Contains(reason, e.temp) || strings.Contains(reason, filepath.ToSlash(e.temp)) {
		t.Fatalf("reason %q is empty or holds a temporary path", reason)
	}
}

// ---------------------------------------------------------------- L1

func TestB53WorkedExampleL1(t *testing.T) {
	const versions = "v0.13.0 v0.14.0 v0.15.0-rc.9 v0.15.0-rc.10"
	goCall := []string{"list -m -json -versions github.com/mvelosop/vloop"}
	versionLines := []string{
		"v0.15.0-rc.10  candidate  channel rc",
		"v0.15.0-rc.9   candidate  running",
		"v0.14.0        release    channel stable",
		"v0.13.0        release",
	}
	newL1 := func(fakes ...string) *b53Env {
		e := newB53(t, fakes...)
		e.env["B53_MODULE"] = "v0.15.0-rc.9"
		e.env["B53_VERSION"] = "0.15.0-rc.9"
		e.env["FAKE_GO_VERSIONS"] = versions
		return e
	}

	e := newL1("go", "claude", "copilot")
	e.pin("v0.15.0-rc.9")
	e.register("stable")
	e.copilotPin("v0.15.0-rc.9")
	before := b53Snapshot(e.home, e.work)

	got := e.run("self-update", "--list")
	b53Expect(t, "--list", got, 0, strings.Join(append(append([]string{}, versionLines...),
		"claude marketplace: pinned v0.15.0-rc.9 · registered stable",
		"copilot marketplace: pinned v0.15.0-rc.9"), "\n")+"\n", "")
	b53Calls(t, "--list go", e.calls("go"), goCall)
	b53Calls(t, "--list claude", e.calls("claude"), nil)
	b53Calls(t, "--list copilot", e.calls("copilot"), nil)

	e.resetLogs()
	got = e.run("self-update", "--list", "--json")
	if got.code != 0 || got.err != "" || len(b53Lines(got.out)) != 1 {
		t.Fatalf("--list --json: %+v", got)
	}
	var doc, want any
	if err := json.Unmarshal([]byte(got.out), &doc); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"schema":"self-update-list/v1","current":"v0.15.0-rc.9","stable":"v0.14.0","rc":"v0.15.0-rc.10",
		"versions":[{"version":"v0.15.0-rc.10","kind":"candidate"},{"version":"v0.15.0-rc.9","kind":"candidate"},
		{"version":"v0.14.0","kind":"release"},{"version":"v0.13.0","kind":"release"}],
		"marketplaces":[{"agent":"claude","pinned":"v0.15.0-rc.9","registered":"stable"},{"agent":"copilot","pinned":"v0.15.0-rc.9"}]}`), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc, want) {
		t.Fatalf("--list --json document\n%s", got.out)
	}
	file := filepath.Join(e.temp, "doc.json")
	b53Write(t, file, got.out)
	if v := e.run("schema", "validate", "self-update-list/v1", file); v.code != 0 {
		t.Fatalf("the document does not validate: %+v", v)
	}
	b53Calls(t, "--list --json go", e.calls("go"), goCall)
	b53Calls(t, "--list --json claude", e.calls("claude"), nil)
	b53Calls(t, "--list --json copilot", e.calls("copilot"), nil)
	if after := b53Snapshot(e.home, e.work); !reflect.DeepEqual(before, after) {
		t.Fatalf("--list wrote a file: before %v after %v", before, after)
	}

	// no Claude settings, no registration, copilot not on PATH
	e = newL1("go", "claude")
	got = e.run("self-update", "--list")
	b53Expect(t, "--list, nothing declared", got, 0, strings.Join(append(append([]string{}, versionLines...),
		"claude marketplace: pinned undeclared · registered not registered"), "\n")+"\n", "")

	// --list with --check, --channel or --version
	usage := "vloop: --list cannot be used with --check, --channel or --version\n"
	for _, extra := range [][]string{{"--check"}, {"--channel", "rc"}, {"--version", "v0.14.0"}} {
		e = newL1("go", "claude")
		b53Expect(t, strings.Join(extra, " "), e.run(append([]string{"self-update", "--list"}, extra...)...), 2, "", usage)
	}

	// go list fails
	e = newL1("go", "claude")
	e.env["FAKE_GO_FAIL"] = "proxy unreachable"
	b53Expect(t, "--list, go list fails", e.run("self-update", "--list"), 1, "", "vloop: cannot list the versions: proxy unreachable\n")
}

// ---------------------------------------------------------------- M1

func TestB53WorkedExampleM1(t *testing.T) {
	const tag = "0.15.0-rc.10"
	newM1 := func(withClaude bool) *b53Env {
		var e *b53Env
		if withClaude {
			e = newB53(t, "claude")
		} else {
			e = newB53(t)
		}
		e.env["B53_MODULE"] = "v" + tag
		e.env["B53_VERSION"] = tag
		e.env["FAKE_CLAUDE_PLUGINS"] = `[{"id":"vloop@vloop","version":"` + tag + `","scope":"user","enabled":true}]`
		if raw, err := exec.Command("git", "init", "-q", e.work).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, raw)
		}
		return e
	}
	rowAfterPlugin := func(out string) string {
		ls := b53Lines(out)
		for i, l := range ls {
			if _, rest, ok := strings.Cut(l, " "); ok && (rest == "plugin" || strings.HasPrefix(rest, "plugin ")) && i+1 < len(ls) {
				if !strings.HasPrefix(l, "✓ ") {
					t.Fatalf("the plugin row does not pass: %q", l)
				}
				return ls[i+1]
			}
		}
		t.Fatalf("no plugin row in\n%s", out)
		return ""
	}

	e := newM1(true)
	e.pin("v0.15.0-rc.10")
	e.register("stable")
	before := b53Snapshot(e.home, e.work)
	got := e.run("doctor")
	if got.code != 1 {
		t.Fatalf("doctor exit %d\n%s", got.code, got.out)
	}
	if row := rowAfterPlugin(got.out); row != "✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10" {
		t.Fatalf("row after the plugin row: %q", row)
	}
	for _, c := range e.calls("claude") {
		if strings.HasPrefix(c, "plugin marketplace") || strings.HasPrefix(c, "plugin install") || strings.HasPrefix(c, "plugin update") {
			t.Fatalf("doctor made the call %q", c)
		}
	}
	if after := b53Snapshot(e.home, e.work); !reflect.DeepEqual(before, after) {
		t.Fatalf("doctor wrote a file")
	}

	e = newM1(true)
	e.pin("v0.15.0-rc.10")
	e.register("v0.15.0-rc.10")
	if row := rowAfterPlugin(e.run("doctor").out); row != "✓ marketplace user v0.15.0-rc.10 · project undeclared · registered v0.15.0-rc.10" {
		t.Fatalf("in step: %q", row)
	}

	e = newM1(true)
	e.register("stable")
	if row := rowAfterPlugin(e.run("doctor").out); row != "✓ marketplace user undeclared · project undeclared · registered stable" {
		t.Fatalf("no settings entry: %q", row)
	}

	e = newM1(true)
	e.pin("v0.15.0-rc.10")
	b53Write(t, e.known(), "{")
	b53Reason(t, e, rowAfterPlugin(e.run("doctor").out), "! marketplace cannot read ~/.claude/plugins/known_marketplaces.json: ", "")

	e = newM1(false)
	e.pin("v0.15.0-rc.10")
	e.register("stable")
	for _, l := range b53Lines(e.run("doctor").out) {
		if strings.Contains(l, " marketplace") {
			t.Fatalf("claude not on PATH, yet a marketplace row: %q", l)
		}
	}
}

// ---------------------------------------------------------------- M2

func TestB53WorkedExampleM2(t *testing.T) {
	const (
		tag      = "v0.15.0-rc.10"
		upToDate = "vloop v0.15.0-rc.10 is up to date (newest on the rc channel: v0.15.0-rc.10)"
		updated  = "plugin claude (project): updated"
		next     = "next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository"
		still    = "! plugin claude: the marketplace is still registered at stable, not v0.15.0-rc.10 — Claude ignores it, plugin not updated; run claude plugin marketplace remove vloop, then claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"
		noAdd    = "! plugin claude: cannot register the marketplace at v0.15.0-rc.10: network down — Claude ignores it, plugin not updated; run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"
		list     = "plugin list --json"
		add      = "plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"
		update   = "plugin update vloop@vloop --scope project"
		mupdate  = "plugin marketplace update vloop"
	)
	newM2 := func(pin, registration, addMode string) *b53Env {
		e := newB53(t, "go", "claude")
		e.env["B53_MODULE"] = tag
		e.env["B53_VERSION"] = strings.TrimPrefix(tag, "v")
		e.env["FAKE_GO_VERSIONS"] = "v0.13.0 v0.14.0 v0.15.0-rc.9 v0.15.0-rc.10"
		project := e.work
		if real, err := filepath.EvalSymlinks(project); err == nil {
			project = real
		}
		entry, _ := json.Marshal([]map[string]any{{"id": "vloop@vloop", "version": "0.15.0-rc.10", "scope": "project", "projectPath": project, "enabled": true}})
		e.env["FAKE_CLAUDE_PLUGINS"] = string(entry)
		e.env["FAKE_CLAUDE_ADD"] = addMode
		if pin != "" {
			e.pin(pin)
		}
		switch registration {
		case "":
		case "{":
			b53Write(t, e.known(), "{")
		default:
			e.register(registration)
		}
		return e
	}
	join := func(ls ...string) string { return strings.Join(ls, "\n") + "\n" }

	e := newM2(tag, "stable", "register")
	b53Expect(t, "re-register", e.run("self-update"), 0, join(upToDate, "plugin claude: marketplace registered again at v0.15.0-rc.10 (was stable)", updated, next), "")
	b53Calls(t, "re-register", e.calls("claude"), []string{list, add, update})
	if ref := e.registeredRef(); ref != tag {
		t.Fatalf("registered at %q after the run", ref)
	}

	e = newM2(tag, "stable", "noop")
	b53Expect(t, "add does not register", e.run("self-update"), 0, join(upToDate, still), "")
	b53Calls(t, "add does not register", e.calls("claude"), []string{list, add})

	e = newM2(tag, "stable", "fail:network down")
	b53Expect(t, "add fails", e.run("self-update"), 0, join(upToDate, noAdd), "")
	b53Calls(t, "add fails", e.calls("claude"), []string{list, add})
	e.resetLogs()
	got := e.run("self-update", "--json")
	var doc struct {
		Schema  string `json:"schema"`
		Plugins []struct {
			Agent, Scope, Result, Message, Ref string
		} `json:"plugins"`
	}
	if err := json.Unmarshal([]byte(got.out), &doc); err != nil || got.code != 0 || len(b53Lines(got.out)) != 1 {
		t.Fatalf("--json: %v %+v", err, got)
	}
	var claude int
	for _, p := range doc.Plugins {
		if p.Agent == "claude" {
			claude++
			if p.Result != "failed" || p.Ref != tag || p.Message != strings.TrimPrefix(noAdd, "! plugin claude: ") {
				t.Fatalf("claude entry %+v", p)
			}
		}
	}
	if claude != 1 || doc.Schema != "self-update/v1" {
		t.Fatalf("--json document %s", got.out)
	}
	file := filepath.Join(e.temp, "doc.json")
	b53Write(t, file, got.out)
	if v := e.run("schema", "validate", "self-update/v1", file); v.code != 0 {
		t.Fatalf("the document does not validate: %+v", v)
	}
	for _, c := range e.calls("claude") {
		if strings.HasPrefix(c, "plugin update") {
			t.Fatalf("plugin updated after a failed add: %q", c)
		}
	}

	e = newM2(tag, tag, "register")
	b53Expect(t, "in step", e.run("self-update"), 0, join(upToDate, updated, next), "")
	b53Calls(t, "in step", e.calls("claude"), []string{list, mupdate, update})

	e = newM2("stable", "stable", "register")
	b53Expect(t, "pin moves", e.run("self-update"), 0, join(upToDate, "plugin claude: marketplace pinned to v0.15.0-rc.10 (was stable)", updated, next), "")

	e = newM2("stable", "stable", "noop")
	b53Expect(t, "pin moves, add does not register", e.run("self-update"), 0, join(upToDate, "plugin claude: marketplace pinned to v0.15.0-rc.10 (was stable)", still), "")

	e = newM2(tag, "{", "register")
	got = e.run("self-update")
	ls := b53Lines(got.out)
	if got.code != 0 || len(ls) != 4 || ls[0] != upToDate || ls[2] != updated || ls[3] != next {
		t.Fatalf("unreadable registration: %+v", got)
	}
	b53Reason(t, e, ls[1], "! plugin claude: cannot read ~/.claude/plugins/known_marketplaces.json: ", " — the registration is not checked")
	b53Calls(t, "unreadable registration", e.calls("claude"), []string{list, mupdate, update})
}

// ---------------------------------------------------------------- D1

func b53Record(t *testing.T, root, rel, agent, model, ended string, used map[string]float64) {
	t.Helper()
	doc := map[string]any{
		"schema": "session/v3", "run_id": "Bx", "iteration": 1,
		"phase": strings.TrimSuffix(strings.SplitN(filepath.Base(rel), "-", 2)[1], ".json"),
		"model": model, "effort": nil, "started": ended, "ended": ended,
		"duration_ms": 1000, "wall_ms": 1000, "cost_source": "reported", "turns": 1,
		"is_error": false, "permission_denials": []any{},
	}
	if agent != "" {
		doc["agent"] = agent
	} else {
		doc["schema"] = "session/v2"
	}
	models := map[string]any{}
	total := 0.0
	for id, cost := range used {
		models[id] = map[string]any{"input_tokens": 10, "output_tokens": 10, "cache_read_input_tokens": 0, "cache_creation_input_tokens": 0, "cost_usd": cost}
		total += cost
	}
	doc["models_used"] = models
	doc["cost_usd"] = total
	raw, _ := json.MarshalIndent(doc, "", "  ")
	b53Write(t, filepath.Join(root, filepath.FromSlash(rel)), string(raw)+"\n")
}

func b53Plan(status string) string {
	task := func(id, st, overrides string) string {
		return fmt.Sprintf(`{"id": %q, "title": "Task %s", "goal": "A goal. Two sentences.", "kind": "feature",
      "fixtures": "", "references": [], "depends_on": [], "acceptance": ["something"],
      "verify": "pwsh -NoProfile -Command exit 0", "status": %q, "attempts": 0, "notes": ""%s}`, id, id, st, overrides)
	}
	return `{"schema": "state/v2", "run_id": "B20990101-0000-bx", "brief": "docs/briefs/B20990101-0000-bx.loop-brief.md",
  "base": "0000000000000000000000000000000000000000", "branch": "B20990101-0000-bx", "status": "` + status + `",
  "iteration": 1, "created": "2026-12-01T10:00:00Z", "updated": "2026-12-01T10:00:00Z", "shell": "pwsh", "checks": [],
  "gate_scratch": [], "gate_review": {"rounds": 1, "verdict": "pass"},
  "tasks": [` + task("T1", "done", `, "effort": {"review": "low"}`) + `, ` + task("T2", "pending", `, "model": {"work": "sonnet"}, "effort": {"work": "high"}`) + `]}
`
}

func TestB53WorkedExampleD1(t *testing.T) {
	rows := []string{
		"✓ session plan claude (default) · model opus (default) → claude-opus-5-5, seen 2026-11-20 · effort high (local)",
		"✓ session gate-review claude (default) · model sonnet (default) → claude-sonnet-5-5, seen 2026-12-01 · effort not set (default)",
		"✓ session work claude (default) · model opus (file) → claude-opus-5-5, seen 2026-11-20 · effort not set (default)",
		"✓ session review claude (default) · model haiku (env) · effort not set (default)",
		"- session second-review off: run.second-review = off",
		"- session verify off: run.verify = false",
		"✓ session review-brief claude (default) · model opus (default) → claude-opus-5-5, seen 2026-11-20 · effort not set (default)",
	}
	overrides := "✓ session overrides T2 model.work = sonnet · T2 effort.work = high"
	setup := func(planStatus string, records bool) *b53Env {
		e := newB53(t)
		e.env["B53_MODULE"] = "v0.15.0-rc.10"
		e.env["B53_VERSION"] = "0.15.0-rc.10"
		e.env["VLOOP_MODEL_REVIEW"] = "haiku"
		if raw, err := exec.Command("git", "init", "-q", e.work).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, raw)
		}
		b53Write(t, filepath.Join(e.work, ".gitignore"), ".vloop/config.local.toml\n.vloop/tmp/\n")
		b53Write(t, filepath.Join(e.work, ".vloop", "config.toml"), "model.work = \"opus\"\nrun.verify = \"false\"\n")
		b53Write(t, filepath.Join(e.work, ".vloop", "config.local.toml"), "effort.plan = \"high\"\n")
		if records {
			b53Record(t, e.work, ".vloop/state/runs/Bx/1/sessions/001-work.json", "claude", "sonnet", "2026-12-01T10:00:00Z", map[string]float64{"claude-sonnet-5-5": 0.20, "claude-haiku-4-5": 0.01})
			b53Record(t, e.work, ".vloop/state/runs/Bx/1/sessions/002-review.json", "", "sonnet", "2026-11-01T10:00:00Z", map[string]float64{"claude-sonnet-5": 0.30})
			b53Record(t, e.work, ".vloop/state/brief-reviews/By/1/sessions/001-review-brief.json", "claude", "opus", "2026-11-20T10:00:00Z", map[string]float64{"claude-opus-5-5": 1.00})
		}
		b53Write(t, filepath.Join(e.work, ".vloop", "state", "state.json"), b53Plan(planStatus))
		return e
	}
	// the session rows, and that they sit immediately before the claude row
	check := func(what, out string, want []string) {
		t.Helper()
		ls := b53Lines(out)
		claude := -1
		var got []string
		for i, l := range ls {
			for _, sym := range []string{"✓", "!", "✗", "-"} {
				if strings.HasPrefix(l, sym+" session ") {
					got = append(got, l)
				}
				if claude < 0 && (l == sym+" claude" || strings.HasPrefix(l, sym+" claude ")) {
					claude = i
				}
			}
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("%s: session rows\n%s\nwant\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		if claude < len(want) || strings.Join(ls[claude-len(want):claude], "\n") != strings.Join(want, "\n") {
			t.Fatalf("%s: the session rows are not immediately before the claude row:\n%s", what, out)
		}
	}

	e := setup("running", true)
	before := b53Snapshot(e.home, e.work)
	check("the worked example", e.run("doctor").out, append(append([]string{}, rows...), overrides))
	if after := b53Snapshot(e.home, e.work); !reflect.DeepEqual(before, after) {
		t.Fatalf("doctor wrote a file")
	}

	e = setup("complete", true)
	check("plan complete", e.run("doctor").out, rows)

	e = setup("running", false)
	var bare []string
	for _, r := range rows {
		if i := strings.Index(r, " → "); i >= 0 {
			r = r[:i] + r[strings.Index(r, " · effort"):]
		}
		bare = append(bare, r)
	}
	check("no records", e.run("doctor").out, append(bare, overrides))

	// a Copilot kind whose record's model is already its id
	e = newB53(t)
	if raw, err := exec.Command("git", "init", "-q", e.work).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, raw)
	}
	b53Write(t, filepath.Join(e.work, ".vloop", "config.toml"), "agent.work = \"copilot\"\nmodel.work = \"mai-code-2\"\n")
	b53Record(t, e.work, ".vloop/state/runs/Bx/1/sessions/001-work.json", "copilot", "mai-code-2", "2026-12-01T10:00:00Z", map[string]float64{"mai-code-2": 0.5})
	want := "✓ session work copilot (file) · model mai-code-2 (file) · effort not set (default)"
	if out := e.run("doctor").out; !strings.Contains("\n"+out, "\n"+want+"\n") {
		t.Fatalf("no row %q in\n%s", want, out)
	}
}
