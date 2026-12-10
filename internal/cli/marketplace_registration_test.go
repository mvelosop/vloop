package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeIn(t *testing.T, dir, rel, content string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadMarketplaceSourceShownNamedMatch(t *testing.T) {
	dir := t.TempDir()
	reg := writeIn(t, dir, "reg.json", `{"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "stable"}}}`)
	got, err := readMarketplaceSource(reg, "")
	if err != nil || !got.exists {
		t.Fatalf("registration: %+v %v", got, err)
	}
	if got.shown("not registered") != "stable" || got.named() != "mvelosop/vloop@stable" {
		t.Errorf("shown %q named %q", got.shown("x"), got.named())
	}
	unpinned := marketplaceSource{exists: true, source: "github", repo: "mvelosop/vloop"}
	if unpinned.shown("x") != "unpinned" || unpinned.named() != "mvelosop/vloop" {
		t.Errorf("unpinned: %q %q", unpinned.shown("x"), unpinned.named())
	}
	other := marketplaceSource{exists: true, source: "git", url: "https://example.com/v.git"}
	if other.shown("x") != "not github mvelosop/vloop" || other.named() != "git https://example.com/v.git" {
		t.Errorf("other: %q %q", other.shown("x"), other.named())
	}
	if p := (marketplaceSource{exists: true, source: "directory", path: "/p"}); p.named() != "directory /p" {
		t.Errorf("path: %q", p.named())
	}
	if (marketplaceSource{}).shown("undeclared") != "undeclared" {
		t.Error("missing source")
	}
	if !got.matches(marketplaceSource{exists: true, source: "github", repo: "mvelosop/vloop", ref: "stable"}) || got.matches(unpinned) {
		t.Error("match")
	}

	pin := writeIn(t, dir, "settings.json", `{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v1"}}}}`)
	if p, err := readMarketplaceSource(pin, "extraKnownMarketplaces"); err != nil || p.ref != "v1" {
		t.Errorf("pin: %+v %v", p, err)
	}
	none := writeIn(t, dir, "none.json", `{"model": "x"}`)
	if p, err := readMarketplaceSource(none, "extraKnownMarketplaces"); err != nil || p.exists {
		t.Errorf("no entry: %+v %v", p, err)
	}
	if p, err := readMarketplaceSource(filepath.Join(dir, "missing.json"), ""); err != nil || p.exists {
		t.Errorf("missing file: %+v %v", p, err)
	}
	bad := writeIn(t, dir, "bad.json", "{")
	if _, err := readMarketplaceSource(bad, ""); err == nil {
		t.Error("unparsable file read without error")
	}
}

func marketplaceRow(t *testing.T, e *doctorEnv) doctorCheck {
	t.Helper()
	c, _ := e.check("marketplace")
	return c
}

func (e *doctorEnv) pinAndRegister(pin, reg string) {
	cfg := filepath.Join(e.home, ".claude")
	if pin != "" {
		writeIn(e.t, cfg, "settings.json", `{"extraKnownMarketplaces": {"vloop": {"source": `+pin+`}}}`)
	}
	if reg != "" {
		writeIn(e.t, cfg, "plugins/known_marketplaces.json", `{"vloop": {"source": `+reg+`}}`)
	}
}

func gh(ref string) string {
	if ref == "" {
		return `{"source": "github", "repo": "mvelosop/vloop"}`
	}
	return `{"source": "github", "repo": "mvelosop/vloop", "ref": "` + ref + `"}`
}

func TestDoctorMarketplaceRow(t *testing.T) {
	const fix = " — run claude plugin marketplace add "
	for _, c := range []struct {
		name, pin, reg, result, msg string
	}{
		{"match", gh("v1"), gh("v1"), resPass, "user v1 · project stable · registered v1"},
		{"no pin", "", gh("stable"), resPass, "user undeclared · project stable · registered stable"},
		{"no registration", gh("v1"), "", resPass, "user v1 · project stable · registered not registered"},
		{"differ", gh("v1"), gh("stable"), resProblem, "Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v1, it is registered as mvelosop/vloop@stable" + fix + "mvelosop/vloop@v1"},
		{"unpinned pin", gh(""), gh("stable"), resProblem, "Claude ignores the vloop marketplace: the user settings say mvelosop/vloop, it is registered as mvelosop/vloop@stable" + fix + "mvelosop/vloop"},
		{"not github pin", `{"source": "git", "url": "https://example.com/v.git"}`, gh("stable"), resProblem,
			"Claude ignores the vloop marketplace: the user settings say git https://example.com/v.git, it is registered as mvelosop/vloop@stable — make them agree: claude plugin marketplace remove vloop, then add it from the source the user settings name"},
	} {
		e := newDoctorEnv(t)
		e.pinAndRegister(c.pin, c.reg)
		e.wantRow(c.name, "marketplace", c.result, c.msg)
		rows := e.rows()
		for i, r := range rows {
			if r.Name == "marketplace" && rows[i-1].Name != "plugin" {
				t.Errorf("%s: the row follows %q, not plugin", c.name, rows[i-1].Name)
			}
		}
	}

	e := newDoctorEnv(t)
	e.pinAndRegister(gh("v1"), "")
	writeIn(t, filepath.Join(e.home, ".claude"), "plugins/known_marketplaces.json", "{")
	got := marketplaceRow(t, e)
	if got.Result != resWarning || !strings.HasPrefix(got.Message, "cannot read ~/.claude/plugins/known_marketplaces.json: ") {
		t.Errorf("unparsable registration: %+v", got)
	}

	e = newDoctorEnv(t)
	e.claude(false)
	if hasRow(e.rows(), "marketplace") {
		t.Error("marketplace row without claude on PATH")
	}
}

func TestDoctorMarketplaceRowProjectDeclaration(t *testing.T) {
	const problem = "Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v1, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v1"
	declare := func(ref string) string {
		return `{"extraKnownMarketplaces": {"vloop": {"source": ` + gh(ref) + `}}}`
	}
	for _, c := range []struct {
		name, project, local, reg, result, msg string
	}{
		{"three levels", declare("stable"), "", gh("v1"), resPass, "user v1 · project stable · registered v1"},
		{"no entry", `{}`, "", gh("v1"), resPass, "user v1 · project undeclared · registered v1"},
		{"local not read", `{}`, declare("v9"), gh("v1"), resPass, "user v1 · project undeclared · registered v1"},
		{"unreadable", "{", "", gh("v1"), resWarning, "cannot read .claude/settings.json: unexpected end of JSON input"},
		{"unreadable under problem", "{", "", gh("stable"), resProblem, problem},
		{"differs from both", declare("v9"), "", gh("stable"), resProblem, problem},
	} {
		e := newDoctorEnv(t)
		e.pinAndRegister(gh("v1"), c.reg)
		if c.project != "" {
			e.settings("project", c.project)
		}
		if c.local != "" {
			e.settings("local", c.local)
		}
		e.wantRow(c.name, "marketplace", c.result, c.msg)
	}

	missing := newDoctorEnv(t)
	missing.pinAndRegister(gh("v1"), gh("v1"))
	if err := os.Remove(filepath.Join(missing.repo, ".claude", "settings.json")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	missing.wantRow("missing file", "marketplace", resPass, "user v1 · project undeclared · registered v1")

	e := newDoctorEnv(t)
	e.pinAndRegister(gh("v1"), "{")
	e.settings("project", "{")
	if got := marketplaceRow(t, e); got.Result != resWarning || !strings.HasPrefix(got.Message, "cannot read ~/.claude/plugins/known_marketplaces.json: ") {
		t.Errorf("unreadable registration and declaration: %+v", got)
	}
}

// rowAfterCopilotPlugin is the row that follows the copilot plugin row.
func rowAfterCopilotPlugin(t *testing.T, e *doctorEnv) doctorCheck {
	t.Helper()
	rows := e.rows()
	for i, r := range rows {
		if r.Name == "copilot plugin" && i+1 < len(rows) {
			return rows[i+1]
		}
	}
	t.Fatalf("no row after a copilot plugin row: %v", rows)
	return doctorCheck{}
}

func TestDoctorCopilotMarketplaceRow(t *testing.T) {
	const bad = "unexpected end of JSON input"
	gh := func(ref string) string {
		return `{"extraKnownMarketplaces":{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"` + ref + `"}}}}`
	}
	for _, c := range []struct {
		name, pin, project, result, msg string
	}{
		{"both", gh("v1"), gh("stable"), resPass, "user v1 · project stable"},
		{"no entry", `{}`, gh("stable"), resPass, "user undeclared · project stable"},
		{"no files", "", "", resPass, "user undeclared · project undeclared"},
		{"bad pin", "{", gh("stable"), resWarning, "cannot read ~/.copilot/settings.json: " + bad},
		{"bad declaration", gh("v1"), "{", resWarning, "cannot read .claude/settings.json: " + bad},
		{"both bad", "{", "{", resWarning, "cannot read ~/.copilot/settings.json: " + bad},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newDoctorEnv(t)
			e.copilotList("["+copilotEntry("0.1.0")+"]", "")
			if c.pin != "" {
				writeIn(t, filepath.Join(e.home, ".copilot"), "settings.json", c.pin)
			}
			os.Remove(filepath.Join(e.repo, ".claude", "settings.json"))
			if c.project != "" {
				e.write(".claude/settings.json", c.project)
			}
			want := doctorCheck{"copilot marketplace", c.result, c.msg}
			if got := rowAfterCopilotPlugin(t, e); got != want {
				t.Errorf("in use: %+v, want %+v", got, want)
			}
			// installed but no session in use runs on it
			e.write(".vloop/config.toml", doctorCheckConfig)
			if got := rowAfterCopilotPlugin(t, e); got != want {
				t.Errorf("not in use: %+v, want %+v", got, want)
			}
		})
	}
}

func TestDoctorCopilotMarketplaceRowNA(t *testing.T) {
	e := newDoctorEnv(t)
	e.copilotList("[]", "")
	os.Remove(filepath.Join(e.stub, "copilot"))
	want := doctorCheck{"copilot marketplace", resNA, ""}
	if got := rowAfterCopilotPlugin(t, e); got != want {
		t.Errorf("copilot cannot be run: %+v", got)
	}
	e.write(".vloop/config.toml", doctorCheckConfig)
	if rows := e.rows(); hasRow(rows, "copilot marketplace") {
		t.Errorf("a copilot marketplace row without a copilot plugin row: %v", rows)
	}
}
