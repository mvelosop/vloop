package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const allOnCopilotConfig = "[agent]\nplan = \"copilot\"\ngate-review = \"copilot\"\nwork = \"copilot\"\nreview = \"copilot\"\nverify = \"copilot\"\nreview-brief = \"copilot\"\n\n" + doctorCheckConfig

// rows is doctor --json's checks, in order.
func (e *doctorEnv) rows() []doctorCheck {
	e.t.Helper()
	out, _ := e.run("--json", "doctor")
	var doc struct{ Checks []doctorCheck }
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		e.t.Fatalf("doctor --json: %v\n%s", err, out)
	}
	return doc.Checks
}

func (e *doctorEnv) wantRow(what, name, result, msg string) {
	e.t.Helper()
	if c, _ := e.check(name); c.Result != result || c.Message != msg {
		e.t.Errorf("%s: %s = %s %q, want %s %q", what, name, c.Result, c.Message, result, msg)
	}
}

func hasRow(rows []doctorCheck, name string) bool {
	for _, c := range rows {
		if c.Name == name {
			return true
		}
	}
	return false
}

func claudeEntry(version, scope, projectPath string) string {
	m := map[string]any{"id": "vloop@vloop", "version": version, "enabled": true}
	if scope != "" {
		m["scope"] = scope
	}
	if projectPath != "" {
		m["projectPath"] = projectPath
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func copilotEntry(version string) string {
	return `{"name":"vloop","version":"` + version + `","enabled":true}`
}

func TestDoctorVloopRow(t *testing.T) {
	e := newDoctorEnv(t)
	const pseudo = "v0.1.1-0.20260101000000-abcdef123456"
	for _, c := range []struct{ module, commit, want string }{
		{"v0.1.0", "unknown", "0.1.0"},
		{"v0.1.0", "c010", "0.1.0"},
		{"v0.1.0-rc.1", "", "0.1.0"},
		{"", "c010", "0.1.0 (commit c010)"},
		{pseudo, "c010", "0.1.0 (commit c010)"},
		{pseudo, "unknown", "0.1.0 (module " + pseudo + ")"},
		{"v0.1.0+dirty", "", "0.1.0 (module v0.1.0+dirty)"},
		{"", "", "0.1.0 (commit unknown)"},
		{"", "unknown", "0.1.0 (commit unknown)"},
	} {
		e.build.Module, e.build.Commit = c.module, c.commit
		first := e.rows()[0]
		if want := (doctorCheck{"vloop", resPass, c.want}); first != want {
			t.Errorf("module %q, commit %q: first row %+v, want %+v", c.module, c.commit, first, want)
		}
	}
	e.write(".vloop/config.toml", "language = \n")
	if first := e.rows()[0]; first.Name != "vloop" || first.Result != resPass {
		t.Errorf("unreadable config: first row %+v", first)
	}
}

func TestDoctorPluginInEffect(t *testing.T) {
	e := newDoctorEnv(t)
	here := claudeEntry("0.0.9", "project", e.repo)
	there := claudeEntry("0.0.9", "project", t.TempDir())
	user := claudeEntry("0.1.0", "user", "")
	for _, c := range []struct{ list, result, msg string }{
		{"[" + here + "," + user + "]", resWarning, oldPluginMsg},
		{"[" + user + "," + here + "]", resPass, "0.1.0 (user)"},
		{"[" + there + "," + user + "]", resPass, "0.1.0 (user)"},
		{"[" + claudeEntry("0.1.0", "project", e.repo) + "]", resPass, "0.1.0 (project)"},
		{"[" + claudeEntry("0.1.0", "local", e.repo) + "]", resPass, "0.1.0 (local)"},
		{"[" + claudeEntry("0.1.0", "", "") + "]", resPass, "0.1.0"},
		{`[{"id":"vloop@vloop","version":"0.0.9","enabled":false},` + user + "]", resPass, "0.1.0 (user)"},
	} {
		e.plugins = c.list
		e.claude(true)
		e.wantRow(c.list, "plugin", c.result, c.msg)
	}
}

func TestDoctorCopilotPluginInEffect(t *testing.T) {
	e := newDoctorEnv(t)
	for _, c := range []struct{ list, result, msg string }{
		{"[" + copilotEntry("0.1.0") + "]", resPass, "0.1.0"},
		{"[" + copilotEntry("0.0.9") + "," + copilotEntry("0.1.0") + "]", resWarning, oldCopilotMsg},
		{"[" + copilotEntry("0.1.0") + "," + copilotEntry("0.0.9") + "]", resPass, "0.1.0"},
		{`[{"name":"vloop","version":"0.0.9","enabled":false},` + copilotEntry("0.1.0") + "]", resPass, "0.1.0"},
	} {
		e.copilotList(c.list, "")
		e.wantRow(c.list, "copilot plugin", c.result, c.msg)
	}
}

func TestDoctorCopilotNotInUse(t *testing.T) {
	e := newDoctorEnv(t)
	e.copilotList("["+copilotEntry("0.0.9")+"]", "")
	e.write(".vloop/config.toml", doctorCheckConfig)
	e.wantRow("listed", "copilot plugin", resNA, "0.0.9 · no session in use runs on copilot")
	rows := e.rows()
	for i, c := range rows {
		if c.Name == "marketplace" && (i+1 >= len(rows) || rows[i+1].Name != "copilot plugin") {
			t.Errorf("copilot plugin is not right after marketplace: %v", rows)
		}
	}
	for _, c := range []struct{ list, errText string }{
		{`[]`, ""},
		{`[{"name":"vloop","version":"0.1.0","enabled":false}]`, ""},
		{"garbage", ""},
		{`[]`, "boom"},
	} {
		e.copilotList(c.list, c.errText)
		e.write(".vloop/config.toml", doctorCheckConfig)
		if rows := e.rows(); hasRow(rows, "copilot plugin") {
			t.Errorf("list %s, error %q: a copilot plugin row: %v", c.list, c.errText, rows)
		}
	}
	e.copilotList("["+copilotEntry("0.1.0")+"]", "")
	e.write(".vloop/config.toml", "language = \n")
	if rows := e.rows(); hasRow(rows, "copilot plugin") {
		t.Errorf("unreadable config: a copilot plugin row: %v", rows)
	}
	if got := e.copilotCwds(); len(got) != 0 {
		t.Errorf("copilot plugin list ran with an unreadable config: %v", got)
	}
}

func TestDoctorClaudeNotInUse(t *testing.T) {
	e := newDoctorEnv(t)
	e.write(".vloop/config.toml", allOnCopilotConfig)
	for _, c := range []struct{ list, errText, want string }{
		{"[" + claudeEntry("0.0.9", "user", "") + "]", "", "0.0.9 (user) · " + claudeNotInUse},
		{"[" + claudeEntry("0.1.0", "", "") + "]", "", "0.1.0 · " + claudeNotInUse},
		{"[" + claudeEntry("0.0.9", "project", t.TempDir()) + "]", "", claudeNotInUse},
		{`[]`, "", claudeNotInUse},
		{`[]`, "boom", claudeNotInUse},
		{"garbage", "", claudeNotInUse},
	} {
		e.plugins, e.pluginErr = c.list, c.errText
		e.claude(true)
		e.wantRow(c.list+" "+c.errText, "plugin", resNA, c.want)
	}
	e.plugins, e.pluginErr = "["+claudeEntry("0.1.0", "user", "")+"]", ""
	e.claude(true)
	e.write(".claude/settings.json", `{"enabledPlugins":{"vloop@vloop":false}}`)
	e.wantRow("opted out", "plugin", resNA, claudeNotInUse)
	os.Remove(filepath.Join(e.repo, ".claude", "settings.json"))
	os.Remove(filepath.Join(e.stub, "claude"))
	e.wantRow("no claude", "plugin", resNA, claudeNotInUse)
}

func TestPreflightListsNoPluginOfAnAgentNotInUse(t *testing.T) {
	e := newDoctorEnv(t)
	for _, c := range []struct {
		config string
		unused func() []string
	}{
		{doctorCheckConfig, e.copilotCwds},
		{allOnCopilotConfig, e.claudeCwds},
	} {
		e.copilotList("["+copilotEntry("0.1.0")+"]", "")
		e.write(".vloop/config.toml", c.config)
		os.Remove(filepath.Join(e.stub, "claude.cwd"))
		if rows := runDoctor(e.build, e.repo, new(string)); hasRow(rows, "vloop") || hasRow(rows, "copilot plugin") {
			t.Errorf("preflight rows: %v", rows)
		}
		if got := c.unused(); len(got) != 0 {
			t.Errorf("preflight listed the plugins of an agent not in use: %v\n%s", got, c.config)
		}
	}
}
