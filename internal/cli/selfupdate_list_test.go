package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mvelosop/vloop/internal/schema"
)

const listVersions = "v0.13.0,v0.14.0,v0.15.0-rc.9,v0.15.0-rc.10"

const listWorkedExample = `v0.15.0-rc.10  candidate  channel rc
v0.15.0-rc.9   candidate  running
v0.14.0        release    channel stable
v0.13.0        release
`

func listCase(t *testing.T) *selfUpdateHarness {
	h := channelCase(t, "v0.15.0-rc.9", listVersions)
	h.addAgents(t, "claude", "copilot")
	h.writeClaudeSettings(t, selfUpdateClaudePinned("v0.15.0-rc.9"))
	h.writeClaudeRegistration(t, "stable")
	dir := filepath.Join(h.home, ".copilot")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(selfUpdateClaudePinned("v0.15.0-rc.9")), 0o644); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSelfUpdateListWorkedExample(t *testing.T) {
	h := listCase(t)
	code, out, errOut := h.run("self-update", "--list")
	assertSelfUpdateResult(t, code, out, errOut, 0, listWorkedExample+
		"claude marketplace: pinned v0.15.0-rc.9 · registered stable\ncopilot marketplace: pinned v0.15.0-rc.9\n", "")
	if _, err := os.Stat(h.agentLog); err == nil {
		t.Fatal("an agent was run")
	}
	log, _ := os.ReadFile(h.log)
	if got := strings.TrimSpace(strings.SplitN(string(log), "\n", 2)[0]); got != selfUpdateRCLookup {
		t.Fatalf("go call %q", got)
	}

	code, out, errOut = h.run("--json", "self-update", "--list")
	want := `{"schema":"self-update-list/v1","current":"v0.15.0-rc.9","stable":"v0.14.0","rc":"v0.15.0-rc.10",` +
		`"versions":[{"version":"v0.15.0-rc.10","kind":"candidate"},{"version":"v0.15.0-rc.9","kind":"candidate"},{"version":"v0.14.0","kind":"release"},{"version":"v0.13.0","kind":"release"}],` +
		`"marketplaces":[{"agent":"claude","pinned":"v0.15.0-rc.9","registered":"stable"},{"agent":"copilot","pinned":"v0.15.0-rc.9"}]}` + "\n"
	assertSelfUpdateResult(t, code, out, errOut, 0, want, "")
	violations, err := schema.Validate("self-update-list/v1", []byte(out))
	if err != nil || len(violations) != 0 {
		t.Fatalf("schema: %v %+v", err, violations)
	}
	bad := strings.Replace(out, `"kind":"release"`, `"kind":"stable"`, 1)
	if violations, _ := schema.Validate("self-update-list/v1", []byte(bad)); len(violations) == 0 {
		t.Fatal("schema accepted a bad kind")
	}
}

func TestSelfUpdateListNoSettingsNoCopilot(t *testing.T) {
	h := channelCase(t, "v0.15.0-rc.9", listVersions)
	h.addAgents(t, "claude")
	code, out, errOut := h.run("self-update", "--list")
	assertSelfUpdateResult(t, code, out, errOut, 0, listWorkedExample+"claude marketplace: pinned undeclared · registered not registered\n", "")
	code, out, errOut = h.run("--json", "self-update", "--list")
	if code != 0 || errOut != "" || !strings.Contains(out, `"marketplaces":[{"agent":"claude","pinned":"undeclared","registered":"not registered"}]`) {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestSelfUpdateListNoAgents(t *testing.T) {
	h := channelCase(t, "v0.14.0", listVersions)
	code, out, errOut := h.run("--json", "self-update", "--list")
	if code != 0 || errOut != "" || !strings.Contains(out, `"marketplaces":[]`) || !strings.Contains(out, `"current":"v0.14.0"`) {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	// Checkout builds are not refused: --list installs nothing.
	h.build.Module = "v0.15.0-rc.4.0.20261126155805-37d1d135e2c6"
	code, out, errOut = h.run("self-update", "--list")
	if code != 0 || errOut != "" || strings.Contains(out, "running") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestSelfUpdateListMarketplaceStates(t *testing.T) {
	h := listCase(t)
	h.writeClaudeSettings(t, selfUpdateClaudeUnpinned)
	if err := os.WriteFile(h.claudeRegistrationFile(), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.home, ".copilot", "settings.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := h.run("self-update", "--list")
	if code != 0 || errOut != "" ||
		!strings.Contains(out, "claude marketplace: pinned unpinned · registered unreadable (") ||
		!strings.Contains(out, "\ncopilot marketplace: pinned unreadable (") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestSelfUpdateListRefusalsAndFailures(t *testing.T) {
	h := listCase(t)
	t.Setenv("FAKE_GO_LIST_FAIL", "must not be called")
	for _, extra := range [][]string{{"--check"}, {"--channel", "rc"}, {"--version", "v0.14.0"}} {
		code, out, errOut := h.run(append([]string{"self-update", "--list"}, extra...)...)
		assertSelfUpdateResult(t, code, out, errOut, 2, "", "vloop: --list cannot be used with --check, --channel or --version\n")
	}
	t.Setenv("FAKE_GO_LIST_FAIL", "")

	t.Setenv("FAKE_GO_VERSIONS_FAIL", "proxy unreachable")
	code, out, errOut := h.run("self-update", "--list")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot list the versions: proxy unreachable\n")
	t.Setenv("FAKE_GO_VERSIONS_FAIL", "")

	t.Setenv("FAKE_GO_VERSIONS", "v0.15.0-rc.2.0.20261126155805-37d1d135e2c6")
	code, out, errOut = h.run("self-update", "--list")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot list the versions: go list returned no versions\n")

	t.Setenv("PATH", t.TempDir())
	code, out, errOut = h.run("self-update", "--list")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: self-update needs go on PATH — install the release by hand: go install github.com/mvelosop/vloop/cmd/vloop@latest\n")
	code, out, errOut = h.run("self-update", "--list", "--check")
	assertSelfUpdateResult(t, code, out, errOut, 2, "", "vloop: --list cannot be used with --check, --channel or --version\n")
}
