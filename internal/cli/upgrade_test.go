package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func upgradeFixture(t *testing.T, from string) string {
	t.Helper()
	d := initRepo(t, map[string]string{"go.mod": "module a\n", ".gitignore": "x/\n"})
	if _, _, code := runPluginCLI(t, Build{Version: from, Commit: "c" + from}, d, "init"); code != 0 {
		t.Fatalf("init exit %d", code)
	}
	return d
}

func TestUpgradeNotInitialized(t *testing.T) {
	d := initRepo(t, map[string]string{"go.mod": "module a\n"})
	out, errs, code := runPluginCLI(t, Build{Version: "0.1.1"}, d, "upgrade")
	if code != 1 || out != "" || errs != "vloop: not initialized — run vloop init\n" {
		t.Errorf("code %d out %q err %q", code, out, errs)
	}
}

func TestUpgradeSameWritesNothing(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	before := readFile(t, d, ".vloop/install.json")
	out, _, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "x"}, d, "upgrade")
	if code != 0 || out != "already at 0.1.0\n" || readFile(t, d, ".vloop/install.json") != before {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestUpgradeRefusesDowngradeNumerically(t *testing.T) {
	d := upgradeFixture(t, "0.1.10")
	before := readFile(t, d, "CLAUDE.md")
	for _, args := range [][]string{{"upgrade"}, {"upgrade", "--yes"}} {
		out, errs, code := runPluginCLI(t, Build{Version: "0.1.9"}, d, args...)
		want := "vloop: this repository was set up by vloop 0.1.10, newer than this binary (0.1.9) — upgrade the binary, not the repository\n"
		if code != 1 || out != "" || errs != want {
			t.Errorf("%v: code %d out %q err %q", args, code, out, errs)
		}
	}
	if readFile(t, d, "CLAUDE.md") != before {
		t.Error("CLAUDE.md changed")
	}
}

func TestUpgradeApplies(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	out, errs, code := runPluginCLI(t, Build{Version: "0.1.1", Commit: "c011"}, d, "upgrade")
	if code != 0 || errs != "" || out != "updated .vloop/README.md\nupdated CLAUDE.md\nupdated .vloop/install.json\n" {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	st := readFile(t, d, ".vloop/install.json")
	if !strings.Contains(st, `"version":"0.1.1"`) || !strings.Contains(st, `"commit":"c011"`) || strings.Contains(st, `"upgraded":null`) {
		t.Errorf("stamp = %s", st)
	}
	if cm := readFile(t, d, "CLAUDE.md"); !strings.Contains(cm, "vloop 0.1.1") || strings.Contains(cm, "vloop 0.1.0") {
		t.Errorf("CLAUDE.md = %q", cm)
	}
}

func TestUpgradeBreakingNeedsYes(t *testing.T) {
	d := upgradeFixture(t, "0.1.1")
	b := Build{Version: "0.2.0", Commit: "c020"}
	before := readFile(t, d, "CLAUDE.md")
	out, errs, code := runPluginCLI(t, b, d, "upgrade")
	want := "vloop: 0.1.1 → 0.2.0 may break this repository's setup — review the changes above, then run vloop upgrade --yes\n"
	if code != 1 || out != "would update .vloop/README.md\nwould update CLAUDE.md\n" || errs != want {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	if readFile(t, d, "CLAUDE.md") != before || strings.Contains(readFile(t, d, ".vloop/install.json"), "0.2.0") {
		t.Error("a refused upgrade wrote")
	}
	if _, _, code := runPluginCLI(t, b, d, "upgrade", "--yes"); code != 0 {
		t.Errorf("--yes exit %d", code)
	}
	if !strings.Contains(readFile(t, d, ".vloop/install.json"), `"version":"0.2.0"`) {
		t.Error("stamp not rewritten")
	}
}

func TestUpgradePreReleaseNeedsYes(t *testing.T) {
	d := upgradeFixture(t, "0.0.0-dev")
	_, errs, code := runPluginCLI(t, Build{Version: "0.1.0"}, d, "upgrade")
	if code != 1 || !strings.Contains(errs, "may break this repository's setup") {
		t.Errorf("code %d err %q", code, errs)
	}
	if _, _, code := runPluginCLI(t, Build{Version: "0.1.0"}, d, "upgrade", "--yes"); code != 0 {
		t.Errorf("--yes exit %d", code)
	}
}

func TestUpgradeMarkerOnlyAndGitignore(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	cm := "TOP\n\n" + readFile(t, d, "CLAUDE.md") + "\nbelow  \nno newline"
	os.WriteFile(filepath.Join(d, "CLAUDE.md"), []byte(cm), 0o644)
	os.WriteFile(filepath.Join(d, ".gitignore"), []byte("x/"), 0o644)
	cfg := readFile(t, d, ".vloop/config.toml")
	out, _, code := runPluginCLI(t, Build{Version: "0.1.1"}, d, "upgrade")
	if code != 0 || !strings.Contains(out, "updated .gitignore\n") {
		t.Fatalf("code %d out %q", code, out)
	}
	got := readFile(t, d, "CLAUDE.md")
	if !strings.HasPrefix(got, "TOP\n\n<!-- vloop:begin -->\n") || !strings.HasSuffix(got, "<!-- vloop:end -->\n\nbelow  \nno newline") || !strings.Contains(got, "vloop 0.1.1") {
		t.Errorf("CLAUDE.md = %q", got)
	}
	if readFile(t, d, ".gitignore") != "x/\n.vloop/config.local.toml\n.vloop/tmp/\n" || readFile(t, d, ".vloop/config.toml") != cfg {
		t.Error("gitignore or config wrong")
	}
}

func TestUpgradeDryRun(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	before := readFile(t, d, ".vloop/install.json")
	out, _, code := runPluginCLI(t, Build{Version: "0.1.1"}, d, "upgrade", "--dry-run")
	if code != 0 || out != "would update .vloop/README.md\nwould update CLAUDE.md\n" || readFile(t, d, ".vloop/install.json") != before {
		t.Errorf("code %d out %q", code, out)
	}
	if strings.Contains(readFile(t, d, "CLAUDE.md"), "0.1.1") {
		t.Error("dry-run wrote")
	}
}

func TestUpgradeReconcilesOwnedReadme(t *testing.T) {
	for _, lang := range []string{"en", "es"} {
		t.Run(lang, func(t *testing.T) {
			d := initRepo(t, map[string]string{"go.mod": "module a\n"})
			build := Build{Version: "0.1.0", Commit: "c010"}
			if _, _, code := runPluginCLI(t, build, d, "init", "--language", lang); code != 0 {
				t.Fatalf("init exit %d", code)
			}
			path := filepath.Join(d, ".vloop", "README.md")
			want := vloopReadme(lang, build.Version)
			if got := readFile(t, d, ".vloop/README.md"); got != want {
				t.Fatalf("init and renderer differ:\n%s", got)
			}

			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			out, errs, code := runPluginCLI(t, build, d, "upgrade")
			if code != 0 || errs != "" || out != "updated .vloop/README.md\nalready at 0.1.0\n" {
				t.Fatalf("missing: code %d out %q err %q", code, out, errs)
			}
			if got := readFile(t, d, ".vloop/README.md"); got != want {
				t.Errorf("restored README differs from init:\n%s", got)
			}

			out, _, code = runPluginCLI(t, build, d, "upgrade")
			if code != 0 || out != "already at 0.1.0\n" {
				t.Errorf("current: code %d out %q", code, out)
			}

			edited := want + "local edit\n"
			if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
				t.Fatal(err)
			}
			out, _, code = runPluginCLI(t, build, d, "upgrade", "--dry-run")
			if code != 0 || out != "would update .vloop/README.md\nalready at 0.1.0\n" {
				t.Errorf("dry run: code %d out %q", code, out)
			}
			if got := readFile(t, d, ".vloop/README.md"); got != edited {
				t.Errorf("dry run changed README:\n%s", got)
			}

			out, _, code = runPluginCLI(t, build, d, "upgrade")
			if code != 0 || out != "updated .vloop/README.md\nalready at 0.1.0\n" {
				t.Errorf("edited: code %d out %q", code, out)
			}
			if got := readFile(t, d, ".vloop/README.md"); got != want {
				t.Errorf("edited README not restored:\n%s", got)
			}
		})
	}
}

func TestUpgradeBreakingReconcilesOwnedReadme(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	readmePath := filepath.Join(d, ".vloop", "README.md")
	edited := readFile(t, d, ".vloop/README.md") + "local edit\n"
	if err := os.WriteFile(readmePath, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	build := Build{Version: "0.2.0", Commit: "c020"}
	out, _, code := runPluginCLI(t, build, d, "upgrade")
	if code != 1 || !strings.HasPrefix(out, "would update .vloop/README.md\n") {
		t.Fatalf("refused: code %d out %q", code, out)
	}
	if got := readFile(t, d, ".vloop/README.md"); got != edited {
		t.Errorf("refused upgrade changed README:\n%s", got)
	}

	out, _, code = runPluginCLI(t, build, d, "upgrade", "--yes")
	if code != 0 || !strings.HasPrefix(out, "updated .vloop/README.md\n") {
		t.Fatalf("approved: code %d out %q", code, out)
	}
	if got := readFile(t, d, ".vloop/README.md"); got != vloopReadme("en", build.Version) {
		t.Errorf("approved upgrade README differs from renderer:\n%s", got)
	}
}

func TestUpgradeRefusesSymlink(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	out := t.TempDir()
	os.WriteFile(filepath.Join(out, "CLAUDE.md"), []byte("outside\n"), 0o644)
	os.Remove(filepath.Join(d, "CLAUDE.md"))
	if err := os.Symlink(filepath.Join(out, "CLAUDE.md"), filepath.Join(d, "CLAUDE.md")); err != nil {
		t.Skip(err)
	}
	if _, _, code := runPluginCLI(t, Build{Version: "0.1.1"}, d, "upgrade"); code != 1 {
		t.Errorf("code %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "CLAUDE.md")); string(b) != "outside\n" {
		t.Error("wrote through a symlink")
	}
}

func TestUpgradeAddsStarterChecks(t *testing.T) {
	d := upgradeFixture(t, "1.0.0")
	// A 1.x repository has no check.
	if err := os.WriteFile(filepath.Join(d, ".vloop/config.toml"), []byte("language = \"en\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := Build{Version: "2.0.0", Commit: "c200"}
	_, errs, code := runPluginCLI(t, b, d, "upgrade")
	if code != 1 || !strings.Contains(errs, "vloop upgrade --yes") {
		t.Fatalf("without --yes: code %d err %q", code, errs)
	}
	if strings.Contains(readFile(t, d, ".vloop/config.toml"), "[[check]]") {
		t.Fatal("a refused upgrade added a check")
	}
	out, _, code := runPluginCLI(t, b, d, "upgrade", "--yes")
	if code != 0 || !strings.Contains(out, "go test ./... && go vet ./...") || !strings.Contains(out, "starting point") {
		t.Fatalf("code %d:\n%s", code, out)
	}
	list, _, _ := runPluginCLI(t, b, d, "config", "list")
	if !strings.Contains(list, "check.go=go test ./... && go vet ./... (paths: **)\n") {
		t.Errorf("config list:\n%s", list)
	}
}

func TestUpgradeLeavesConfiguredChecks(t *testing.T) {
	d := upgradeFixture(t, "1.0.0")
	cfg := "language = \"en\"\n\n[[check]]\nname = \"mine\"\npaths = [\"**\"]\nrun = \"make test\"\n"
	if err := os.WriteFile(filepath.Join(d, ".vloop/config.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, code := runPluginCLI(t, Build{Version: "2.0.0", Commit: "c200"}, d, "upgrade", "--yes")
	if code != 0 || strings.Contains(out, "check") {
		t.Fatalf("code %d:\n%s", code, out)
	}
	if got := readFile(t, d, ".vloop/config.toml"); got != cfg {
		t.Errorf("config changed:\n%s", got)
	}
}

func TestUpgradeLeavesV1InterventionAlone(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	rec := "---\nid: I20260101-0900-old\nbrief: \"\"\nphase: run\nkind: halt\nautomatable: yes\nby: operator\noccurred: 2026-01-01\nrecorded: 2026-01-01T09:00:00Z\n---\nold\n"
	p := filepath.Join(d, ".vloop", "interventions", "I20260101-0900-old.md")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(rec), 0o644)
	if _, _, code := runPluginCLI(t, Build{Version: "0.2.0", Commit: "y"}, d, "upgrade", "--yes"); code != 0 {
		t.Fatalf("upgrade exit %d", code)
	}
	if b, _ := os.ReadFile(p); string(b) != rec {
		t.Errorf("upgrade rewrote a v1 record:\n%s", b)
	}
}

func TestStampModule(t *testing.T) {
	d := initRepo(t, map[string]string{"go.mod": "module a\n"})
	if _, _, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "unknown", Module: "v0.1.0"}, d, "init"); code != 0 {
		t.Fatalf("init exit %d", code)
	}
	if got := readFile(t, d, ".vloop/install.json"); !strings.Contains(got, `"commit":"unknown","module":"v0.1.0","initialized"`) {
		t.Errorf("init stamp = %q", got)
	}
	if _, _, code := runPluginCLI(t, Build{Version: "0.1.1", Commit: "unknown", Module: "v0.1.1"}, d, "upgrade"); code != 0 {
		t.Fatalf("upgrade exit %d", code)
	}
	if got := readFile(t, d, ".vloop/install.json"); !strings.Contains(got, `"commit":"unknown","module":"v0.1.1","initialized"`) {
		t.Errorf("upgrade stamp = %q", got)
	}
	if _, _, code := runPluginCLI(t, Build{Version: "0.1.2", Commit: "abc"}, d, "upgrade"); code != 0 {
		t.Fatalf("upgrade exit %d", code)
	}
	if got := readFile(t, d, ".vloop/install.json"); strings.Contains(got, "module") {
		t.Errorf("stamp kept a module: %q", got)
	}
	d2 := upgradeFixture(t, "0.1.0")
	if got := readFile(t, d2, ".vloop/install.json"); strings.Contains(got, "module") {
		t.Errorf("init without module wrote one: %q", got)
	}
}

// settingsUpgradeFixture is a repository set up by 0.0.9 whose settings file is in.
func settingsUpgradeFixture(t *testing.T, in string) string {
	t.Helper()
	d := upgradeFixture(t, "0.0.9")
	os.RemoveAll(filepath.Join(d, ".claude"))
	if in != "" {
		os.MkdirAll(filepath.Join(d, ".claude"), 0o755)
		os.WriteFile(filepath.Join(d, settingsRef), []byte(in), 0o644)
	}
	return d
}

func TestUpgradeSettingsCreatesTheFile(t *testing.T) {
	d := settingsUpgradeFixture(t, "")
	out, errs, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "c"}, d, "upgrade", "--yes")
	if code != 0 || errs != "" || !strings.Contains(out, "updated .claude/settings.json\n") {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	if got := readFile(t, d, settingsRef); got != settingsFresh {
		t.Errorf("settings = %q", got)
	}
}

func TestUpgradeSettingsMergesAndEscapesNothing(t *testing.T) {
	d := settingsUpgradeFixture(t, `{"permissions":{"allow":["Bash(a && b)"]}}`)
	out, _, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "c"}, d, "upgrade", "--yes")
	if code != 0 || !strings.Contains(out, "updated .claude/settings.json\n") {
		t.Fatalf("code %d out %q", code, out)
	}
	got := readFile(t, d, settingsRef)
	if !strings.Contains(got, "Bash(a && b)") || strings.Index(got, "extraKnownMarketplaces") > strings.Index(got, "enabledPlugins") ||
		strings.Index(got, "permissions") > strings.Index(got, "extraKnownMarketplaces") {
		t.Errorf("settings = %s", got)
	}
}

func TestUpgradeSettingsKeepsAFileWithBothEntriesSilently(t *testing.T) {
	d := settingsUpgradeFixture(t, settingsFresh)
	out, _, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "c"}, d, "upgrade", "--yes")
	if code != 0 || strings.Contains(out, ".claude/settings.json") || readFile(t, d, settingsRef) != settingsFresh {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestUpgradeSettingsDryRunAndBreakingPathOnlySayWouldUpdate(t *testing.T) {
	for _, args := range [][]string{{"upgrade", "--dry-run"}, {"upgrade"}} {
		d := settingsUpgradeFixture(t, "")
		out, _, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "c"}, d, args...)
		wantCode := map[bool]int{true: 0, false: 1}[len(args) > 1]
		if code != wantCode || !strings.Contains(out, "would update .claude/settings.json\n") {
			t.Errorf("%v: code %d out %q", args, code, out)
		}
		if _, err := os.Stat(filepath.Join(d, settingsRef)); err == nil {
			t.Errorf("%v: settings written", args)
		}
	}
}

func TestUpgradeSettingsRefusesWhatIsNotAnObjectBeforeAnyWrite(t *testing.T) {
	const notObj = "vloop: .claude/settings.json is not a JSON object — fix it, then re-run\n"
	cases := []struct{ in, want string }{
		{"[1]", notObj},
		{`{"enabledPlugins":null}`, "vloop: .claude/settings.json's enabledPlugins is not a JSON object — fix it, then re-run\n"},
		{`{"extraKnownMarketplaces":[]}`, "vloop: .claude/settings.json's extraKnownMarketplaces is not a JSON object — fix it, then re-run\n"},
	}
	for _, c := range cases {
		for _, args := range [][]string{{"upgrade", "--yes"}, {"upgrade", "--dry-run"}, {"upgrade"}} {
			d := settingsUpgradeFixture(t, c.in)
			stamp := readFile(t, d, ".vloop/install.json")
			cm := readFile(t, d, "CLAUDE.md")
			out, errs, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "c"}, d, args...)
			if code != 1 || errs != c.want || strings.Contains(out, "would update") {
				t.Errorf("%s %v: code %d out %q err %q", c.in, args, code, out, errs)
			}
			if readFile(t, d, ".vloop/install.json") != stamp || readFile(t, d, "CLAUDE.md") != cm || readFile(t, d, settingsRef) != c.in {
				t.Errorf("%s %v: files were written", c.in, args)
			}
		}
	}
}

func TestUpgradeSettingsRefusesSymlink(t *testing.T) {
	d := settingsUpgradeFixture(t, "")
	target := filepath.Join(t.TempDir(), "t.json")
	os.WriteFile(target, []byte("{}"), 0o644)
	os.MkdirAll(filepath.Join(d, ".claude"), 0o755)
	if err := os.Symlink(target, filepath.Join(d, settingsRef)); err != nil {
		t.Skip(err)
	}
	_, errs, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "c"}, d, "upgrade", "--yes")
	if code != 1 || !strings.Contains(errs, "symlink") {
		t.Errorf("code %d err %q", code, errs)
	}
	if b, _ := os.ReadFile(target); string(b) != "{}" {
		t.Error("wrote through the symlink")
	}
}

func TestUpgradeSettingsDeclarationRef(t *testing.T) {
	for _, c := range declarationCases {
		for _, flag := range []string{"--dry-run", "--yes"} {
			d := settingsUpgradeFixture(t, c.in)
			out, errs, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "c"}, d, "upgrade", flag)
			line, want := "", c.in
			if c.want != "" {
				line = "would update .claude/settings.json\n"
				if flag == "--yes" {
					line, want = "updated .claude/settings.json\n", c.want
				}
			}
			reported := strings.Contains(out, ".claude/settings.json")
			if code != 0 || reported != (line != "") || !strings.Contains(out, line) {
				t.Errorf("%s %s: code %d out %q err %q", c.name, flag, code, out, errs)
			}
			if got := readFile(t, d, settingsRef); got != want {
				t.Errorf("%s %s: settings = %q", c.name, flag, got)
			}
		}
	}
}

func TestUpgradeSameVersionLeavesTheDeclarationWithoutRef(t *testing.T) {
	d := upgradeFixture(t, "0.1.0")
	in := declarationCases[0].in
	if err := os.WriteFile(filepath.Join(d, settingsRef), []byte(in), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, code := runPluginCLI(t, Build{Version: "0.1.0", Commit: "x"}, d, "upgrade")
	if code != 0 || out != "already at 0.1.0\n" || readFile(t, d, settingsRef) != in {
		t.Errorf("code %d out %q settings %q", code, out, readFile(t, d, settingsRef))
	}
}
