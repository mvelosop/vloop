package cli

import (
	"strings"
	"testing"
)

// refCases are a candidate, a release and builds that are neither, with the
// marketplace ref each prints and the version its advice names, "" for none.
var refCases = []struct{ module, version, ref, advised string }{
	{"v0.15.0-rc.8", "0.15.0-rc.8", "v0.15.0-rc.8", "0.15.0-rc.8"},
	{"v0.15.0", "0.15.0", "stable", "0.15.0"},
	{"", "0.15.0-rc.8", "stable", ""},
	{"v0.15.0-rc.8.0.20261204094055-abcdef123456", "0.15.0-rc.8", "stable", ""},
	{"v0.15.0-rc.8+dirty", "0.15.0-rc.8", "stable", ""},
}

func TestDoctorNotAvailableNamesTheMatchingPlugin(t *testing.T) {
	e := newDoctorEnv(t)
	e.plugins = "[]"
	e.claude(true)
	e.copilotList("[]", "")
	for _, c := range refCases {
		e.build = Build{Version: c.version, Commit: "c010", Module: c.module}
		last := ""
		if c.advised != "" {
			last = "; if that installs another version than " + c.advised + ", run vloop self-update here"
		}
		what := "module " + c.module
		e.wantRow(what, "plugin", resWarning, `/vloop:operate is not available in your interactive sessions — claude plugin install vloop@vloop --scope project installs it for this repository (after claude plugin marketplace add mvelosop/vloop@`+c.ref+` if claude does not know the marketplace), or claude --plugin-dir "$(vloop plugin path)" for one session`+last)
		e.wantRow(what, "copilot plugin", resWarning, `/vloop:operate is not available in your copilot sessions — trusting this folder in copilot installs it when .claude/settings.json declares it (vloop init writes the declaration), or copilot plugin install vloop@vloop (after copilot plugin marketplace add mvelosop/vloop#`+c.ref+`), or copilot --plugin-dir "$(vloop plugin path)" for one session`+last)
	}
}

func TestInitNextStepsNameTheMatchingPlugin(t *testing.T) {
	for _, c := range refCases {
		d := initRepo(t, nil)
		out, errs, code := runPluginCLI(t, Build{Version: c.version, Commit: "c010", Module: c.module}, d, "init")
		if code != 0 || errs != "" {
			t.Fatalf("module %q: code %d, stderr %q", c.module, code, errs)
		}
		advice := ""
		if c.advised != "" {
			advice = "  if either installs another version than " + c.advised + ": vloop self-update, here\n"
		}
		want := "next:\n" +
			"  vloop doctor\n" +
			"  get /vloop:operate for your Claude Code sessions in this repository, once:\n" +
			"    claude plugin marketplace add mvelosop/vloop@" + c.ref + "\n" +
			"    claude plugin install vloop@vloop --scope project\n" +
			"  or, for one session: claude --plugin-dir \"$(vloop plugin path)\"\n" +
			"  for Copilot CLI: trust this folder in copilot (the plugin is declared in .claude/settings.json), or once:\n" +
			"    copilot plugin marketplace add mvelosop/vloop#" + c.ref + "\n" +
			"    copilot plugin install vloop@vloop\n" +
			"  or, for one session: copilot --plugin-dir \"$(vloop plugin path)\"\n" +
			advice +
			"  then ask Claude Code for what you want (\"run the brief docs/briefs/<name>\"); /vloop:operate drives vloop\n"
		at := strings.Index(out, "next:\n")
		if at < 0 || out[at:] != want {
			t.Errorf("module %q: output\n%s\nwant it to end with\n%s", c.module, out, want)
		}
		if got := readFile(t, d, settingsRef); !strings.Contains(got, `"ref": "stable"`) {
			t.Errorf("module %q: settings = %q", c.module, got)
		}
		claudeMD := readFile(t, d, "CLAUDE.md")
		for _, add := range []string{"claude plugin marketplace add mvelosop/vloop@stable", "copilot plugin marketplace add mvelosop/vloop#stable"} {
			if !strings.Contains(claudeMD, add) {
				t.Errorf("module %q: CLAUDE.md lacks %q", c.module, add)
			}
		}
	}
}
