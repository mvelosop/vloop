package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The worked example of B54 (M3, P2, C2), line by line, against a built binary.
// It uses B53's program (testdata/b53role) as vloop and as the fake claude,
// copilot and gh, which log their calls. HOME, USERPROFILE and
// CLAUDE_CONFIG_DIR are inside a temporary directory, the VLOOP_ variables are
// unset, and nothing reaches the network, a real agent or the real user
// settings.

const (
	b54Version = "0.15.0-rc.10"
	b54Tag     = "v" + b54Version
	b54Ignored = "✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10"
	b54InStep  = "✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10"
)

// newB54 is a git repository that declares one check, with claude (and any
// other named fake) on PATH and the plugin installed at the binary's version.
func newB54(t *testing.T, fakes ...string) *b53Env {
	t.Helper()
	e := newB53(t, append([]string{"go", "gh"}, fakes...)...)
	e.env["B53_MODULE"] = b54Tag
	e.env["B53_VERSION"] = b54Version
	e.env["FAKE_CLAUDE_PLUGINS"] = `[{"id":"vloop@vloop","version":"` + b54Version + `","scope":"user","enabled":true}]`
	e.env["FAKE_COPILOT_PLUGINS"] = `[{"name":"vloop","version":"` + b54Version + `","enabled":true}]`
	// no login and no real service: tokens are empty, the APIs a closed port
	for _, k := range []string{"COPILOT_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"} {
		e.env[k] = ""
	}
	e.env["VLOOP_COPILOT_API_URL"] = "http://127.0.0.1:1"
	e.env["VLOOP_GITHUB_API_URL"] = "http://127.0.0.1:1"
	// an identity of its own, so that doctor's git row is no problem
	for _, args := range [][]string{
		{"init", "-q", e.work},
		{"-C", e.work, "config", "user.name", "t"},
		{"-C", e.work, "config", "user.email", "t@example.com"},
	} {
		if raw, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, raw)
		}
	}
	b54Config(t, e, "")
	return e
}

func b54Config(t *testing.T, e *b53Env, keys string) {
	t.Helper()
	b53Write(t, filepath.Join(e.work, ".vloop", "config.toml"),
		keys+"shell = \"pwsh\"\n\n[[check]]\n  name = \"go\"\n  paths = [\"**\"]\n  run = \"go version\"\n")
}

// b54Declare writes the repository's .claude/settings.json declaring ref; ""
// writes it with no marketplace entry.
func b54Declare(t *testing.T, e *b53Env, ref string) {
	t.Helper()
	content := `{"enabledPlugins": {"vloop@vloop": true}}`
	if ref != "" {
		content = `{"extraKnownMarketplaces": {"vloop": {"source": ` + b53Source(ref) + `}}, "enabledPlugins": {"vloop@vloop": true}}`
	}
	b53Write(t, filepath.Join(e.work, ".claude", "settings.json"), content+"\n")
}

// b54Doctor runs doctor and asserts that it wrote no file and asked the agents
// for nothing but their version and plugin list.
func b54Doctor(t *testing.T, e *b53Env) result {
	t.Helper()
	e.resetLogs()
	before := b53Snapshot(e.home, e.work)
	got := e.run("doctor")
	if after := b53Snapshot(e.home, e.work); !reflect.DeepEqual(before, after) {
		t.Fatalf("doctor wrote a file:\n%s", got.out)
	}
	for _, tool := range []string{"claude", "copilot"} {
		for _, c := range e.calls(tool) {
			if c != "--version" && c != "plugin list --json" {
				t.Fatalf("doctor made the %s call %q", tool, c)
			}
		}
	}
	return got
}

// b54Row is the one row of the given name, whatever its result, and the line
// after it.
func b54Row(t *testing.T, out, name string) (row, next string) {
	t.Helper()
	ls := b53Lines(out)
	found := 0
	for i, l := range ls {
		_, rest, _ := strings.Cut(l, " ")
		if rest != name && !strings.HasPrefix(rest, name+" ") {
			continue
		}
		found++
		row = l
		if i+1 < len(ls) {
			next = ls[i+1]
		}
	}
	if found != 1 {
		t.Fatalf("%d %q rows in\n%s", found, name, out)
	}
	return row, next
}

func b54Expect(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s:\n  %q\nwant\n  %q", what, got, want)
	}
}

func TestB54WorkedExampleM3(t *testing.T) {
	cases := []struct {
		name, pin, declare, registration string
		brokenDeclaration                bool
		code                             int
		want                             string
	}{
		{"in step", b54Tag, "stable", b54Tag, false, 0, b54InStep},
		{"registration stable", b54Tag, "stable", "stable", false, 1, b54Ignored},
		{"no declaration", "stable", "", "stable", false, 0, "✓ marketplace user stable · project undeclared · registered stable"},
		{"unreadable declaration", b54Tag, "", b54Tag, true, 0, "! marketplace cannot read .claude/settings.json: unexpected end of JSON input"},
		{"unreadable declaration hides no problem", b54Tag, "", "stable", true, 1, b54Ignored},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newB54(t, "claude")
			e.pin(c.pin)
			e.register(c.registration)
			if c.brokenDeclaration {
				b53Write(t, filepath.Join(e.work, ".claude", "settings.json"), "{")
			} else {
				b54Declare(t, e, c.declare)
			}
			got := b54Doctor(t, e)
			_, next := b54Row(t, got.out, "plugin")
			b54Expect(t, "the row after the plugin row", next, c.want)
			b54Row(t, got.out, "marketplace")
			if got.code != c.code {
				t.Fatalf("exit %d, want %d\n%s", got.code, c.code, got.out)
			}
		})
	}
}

func TestB54WorkedExampleP2(t *testing.T) {
	const ignored = "Marketplace vloop is added but ignored. Its source doesn't match its extraKnownMarketplaces entry in user or managed settings. Re-add the marketplace from the source that entry lists, or change the entry."
	notFound := []map[string]any{{"type": "marketplace-not-found", "marketplace": "vloop"}}
	const notLoaded = "✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: its marketplace is ignored — see the marketplace row"
	cases := []struct {
		name, registration string
		errors             []string
		details            []map[string]any
		code               int
		plugin, market     string
		summary            string
	}{
		{"ignored marketplace, two problems", "stable", []string{ignored}, notFound, 1, notLoaded, b54Ignored, "doctor: 2 problem(s), "},
		{"another load error", b54Tag, []string{"Plugin manifest is invalid"}, nil, 1,
			"✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: Plugin manifest is invalid", b54InStep, "doctor: 1 problem(s), "},
		{"empty errors", b54Tag, []string{}, nil, 0, "✓ plugin 0.15.0-rc.10 (project)", b54InStep, "doctor: 0 problem(s), "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newB54(t, "claude")
			e.pin(b54Tag)
			e.register(c.registration)
			b54Declare(t, e, "stable")
			entry := map[string]any{"id": "vloop@vloop", "version": b54Version, "scope": "project", "projectPath": e.work, "enabled": true, "errors": c.errors}
			if c.details != nil {
				entry["errorDetails"] = c.details
			}
			raw, err := json.Marshal([]map[string]any{entry})
			if err != nil {
				t.Fatal(err)
			}
			e.env["FAKE_CLAUDE_PLUGINS"] = string(raw)
			got := b54Doctor(t, e)
			row, next := b54Row(t, got.out, "plugin")
			b54Expect(t, "the plugin row", row, c.plugin)
			b54Expect(t, "the row after the plugin row", next, c.market)
			ls := b53Lines(got.out)
			if got.code != c.code || !strings.HasPrefix(ls[len(ls)-1], c.summary) {
				t.Fatalf("exit %d, want %d and a summary starting %q\n%s", got.code, c.code, c.summary, got.out)
			}
		})
	}
}

func TestB54WorkedExampleC2(t *testing.T) {
	const (
		shown  = "✓ copilot plugin 0.15.0-rc.10"
		levels = "✓ copilot marketplace user v0.15.0-rc.10 · project stable"
	)
	cases := []struct {
		name          string
		inUse, onPath bool
		settings      string // Copilot's user settings
		plugin, want  string
	}{
		{"pinned and declared", true, true, `{"extraKnownMarketplaces": {"vloop": {"source": ` + b53Source(b54Tag) + `}}}`, shown, levels},
		{"no entry in the user settings", true, true, `{}`, shown, "✓ copilot marketplace user undeclared · project stable"},
		{"no session in use", false, true, `{"extraKnownMarketplaces": {"vloop": {"source": ` + b53Source(b54Tag) + `}}}`,
			"- copilot plugin 0.15.0-rc.10 · no session in use runs on copilot", levels},
		{"unreadable user settings", true, true, `{`, shown, "! copilot marketplace cannot read ~/.copilot/settings.json: unexpected end of JSON input"},
		{"copilot cannot be run", true, false, `{}`, "- copilot plugin", "- copilot marketplace"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fakes := []string{"claude"}
			if c.onPath {
				fakes = append(fakes, "copilot")
			}
			e := newB54(t, fakes...)
			if c.inUse {
				b54Config(t, e, "agent.work = \"copilot\"\n")
			}
			e.pin(b54Tag)
			e.register(b54Tag)
			b54Declare(t, e, "stable")
			b53Write(t, filepath.Join(e.home, ".copilot", "settings.json"), c.settings+"\n")
			if _, err := os.Stat(filepath.Join(e.fake, b53Exe("copilot"))); (err == nil) != c.onPath {
				t.Fatalf("the fake copilot is not as the case says: %v", err)
			}
			got := b54Doctor(t, e)
			row, next := b54Row(t, got.out, "copilot plugin")
			b54Expect(t, "the copilot plugin row", row, c.plugin)
			b54Expect(t, "the row after the copilot plugin row", next, c.want)
			b54Row(t, got.out, "copilot marketplace")
		})
	}
}
