package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mvelosop/vloop/internal/schema"
)

const fakeSelfUpdateGo = `package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	args := os.Args[1:]
	log := os.Getenv("FAKE_GO_LOG")
	dir, _ := os.Getwd()
	_ = os.WriteFile(log, []byte(strings.Join(args, " ")+"\n"+dir+"\n"), 0o666)
	if len(args) > 3 && args[0] == "list" && args[3] == "-versions" {
		if fail := os.Getenv("FAKE_GO_VERSIONS_FAIL"); fail != "" {
			fmt.Fprintln(os.Stderr, fail)
			fmt.Fprintln(os.Stderr, "second line")
			os.Exit(1)
		}
		quoted := []string{}
		for _, v := range strings.Split(os.Getenv("FAKE_GO_VERSIONS"), ",") {
			if v != "" {
				quoted = append(quoted, fmt.Sprintf("%q", v))
			}
		}
		fmt.Printf("{\"Path\":\"github.com/mvelosop/vloop\",\"Versions\":[%s]}\n", strings.Join(quoted, ","))
		return
	}
	if len(args) > 1 && args[0] == "list" && args[1] == "-m" {
		if os.Getenv("FAKE_GO_LIST_FAIL") != "" {
			fmt.Fprintln(os.Stderr, "first error")
			os.Exit(1)
		}
		fmt.Printf("{\"Path\":\"github.com/mvelosop/vloop\",\"Version\":%q}\n", os.Getenv("FAKE_GO_LATEST"))
		return
	}
	if len(args) > 1 && args[0] == "env" {
		if os.Getenv("FAKE_GO_ENV_FAIL") != "" {
			fmt.Fprintln(os.Stderr, "env detail")
			fmt.Fprintln(os.Stderr, os.Getenv("FAKE_GO_ENV_FAIL"))
			os.Exit(1)
		}
		if args[1] == "GOBIN" {
			fmt.Println(os.Getenv("FAKE_GOBIN"))
			return
		}
		if args[1] == "GOPATH" {
			fmt.Println(os.Getenv("FAKE_GOPATH"))
			return
		}
	}
	if len(args) > 1 && args[0] == "install" {
		_ = os.WriteFile(log, []byte(strings.Join(args, " ")+"\n"+dir+"\n"), 0o666)
		name := "vloop"
		if runtime.GOOS == "windows" || os.Getenv("FAKE_GO_INSTALL_WINDOWS") != "" {
			name += ".exe"
		}
		installDir := os.Getenv("FAKE_GOBIN")
		if installDir == "" {
			installDir = filepath.Join(os.Getenv("FAKE_GOPATH"), "bin")
		}
		exe := filepath.Join(installDir, name)
		if os.Getenv("FAKE_GO_INSTALL_PARTIAL") != "" {
			_ = os.WriteFile(exe, []byte("partial"), 0o755)
		}
		if os.Getenv("FAKE_GO_INSTALL_FAIL") != "" {
			fmt.Fprintln(os.Stderr, "install detail")
			fmt.Fprintln(os.Stderr, os.Getenv("FAKE_GO_INSTALL_FAIL"))
			os.Exit(1)
		}
		if err := os.WriteFile(exe, []byte("installed"), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(9)
}
`

const fakeSelfUpdateAgent = `package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	agent := strings.TrimSuffix(filepath.Base(os.Args[0]), filepath.Ext(os.Args[0]))
	args := os.Args[1:]
	if log := os.Getenv("FAKE_AGENT_LOG"); log != "" {
		f, _ := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
		if f != nil {
			dir, _ := os.Getwd()
			fmt.Fprintln(f, agent+"|"+filepath.ToSlash(dir)+"|"+strings.Join(args, " "))
			_ = f.Close()
		}
	}
	key := strings.ToUpper(agent)
	if len(args) >= 3 && args[0] == "plugin" && args[1] == "list" && args[2] == "--json" {
		if fail := os.Getenv("FAKE_" + key + "_LIST_FAIL"); fail != "" {
			fmt.Fprintln(os.Stderr, fail)
			os.Exit(1)
		}
		fmt.Println(os.Getenv("FAKE_" + key + "_LIST"))
		return
	}
	if len(args) == 4 && args[0] == "plugin" && args[1] == "marketplace" && args[2] == "add" {
		if fail := os.Getenv("FAKE_" + key + "_ADD_FAIL"); fail != "" {
			fmt.Fprintln(os.Stderr, "add detail")
			fmt.Fprintln(os.Stderr, fail)
			os.Exit(1)
		}
		_, ref, _ := strings.Cut(args[3], "@")
		if _, r, ok := strings.Cut(args[3], "#"); ok {
			ref = r
		}
		defer func() {
			// Like claude: a successful add registers the marketplace at the ref.
			if reg := os.Getenv("FAKE_" + key + "_REGISTRATION"); reg != "" && os.Getenv("FAKE_"+key+"_NO_REGISTER") == "" {
				source := "{\"source\":\"github\",\"repo\":\"mvelosop/vloop\""
				if ref != "" {
					source += ",\"ref\":\"" + ref + "\""
				}
				_ = os.MkdirAll(filepath.Dir(reg), 0o755)
				_ = os.WriteFile(reg, []byte("{\"vloop\":{\"source\":"+source+"}}}"), 0o644)
			}
		}()
		for _, bad := range strings.Split(os.Getenv("FAKE_"+key+"_BAD_REFS"), ",") {
			if ref != "" && strings.TrimSpace(bad) == ref {
				fmt.Fprintln(os.Stderr, "add detail")
				fmt.Fprintln(os.Stderr, "Remote branch "+ref+" not found")
				os.Exit(1)
			}
		}
		return
	}
	if len(args) >= 3 && args[0] == "plugin" && args[1] == "marketplace" && args[2] == "update" {
		if file := os.Getenv("FAKE_" + key + "_SETTINGS"); file != "" {
			// Like the agent: refresh from the ref the settings file names.
			raw, _ := os.ReadFile(file)
			for _, bad := range strings.Split(os.Getenv("FAKE_"+key+"_BAD_REFS"), ",") {
				if bad = strings.TrimSpace(bad); bad != "" && strings.Contains(string(raw), "\"ref\": \""+bad+"\"") {
					fmt.Fprintln(os.Stderr, "update detail")
					fmt.Fprintln(os.Stderr, "Remote branch "+bad+" not found")
					os.Exit(1)
				}
			}
		}
		if fail := os.Getenv("FAKE_" + key + "_MARKETPLACE_FAIL"); fail != "" {
			fmt.Fprintln(os.Stderr, "marketplace detail")
			fmt.Fprintln(os.Stderr, fail)
			os.Exit(1)
		}
		return
	}
	if len(args) >= 2 && args[0] == "plugin" && args[1] == "update" {
		if fail := os.Getenv("FAKE_" + key + "_UPDATE_FAIL"); fail != "" {
			fmt.Fprintln(os.Stderr, "update detail")
			fmt.Fprintln(os.Stderr, fail)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "unexpected fake "+agent+" arguments:", strings.Join(args, " "))
	os.Exit(1)
}
`

func TestSelfUpdateCheckAndJSON(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)

	for _, tc := range []struct {
		name   string
		args   []string
		output string
	}{
		{"latest newer", []string{"self-update", "--check"}, "current  v0.14.0\nlatest   v0.15.0 — vloop self-update installs it\n"},
		{"explicit equal", []string{"self-update", "--check", "--version", "v0.14.0"}, "current  v0.14.0\ntarget   v0.14.0 — already running\n"},
		{"explicit older", []string{"self-update", "--check", "--version", "v0.13.0"}, "current  v0.14.0\ntarget   v0.13.0 — vloop self-update --version v0.13.0 installs it\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := h.run(tc.args...)
			if code != 0 || out != tc.output || errOut != "" {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
			}
		})
	}

	code, out, errOut := h.run("--json", "self-update", "--check")
	if code != 0 || errOut != "" {
		t.Fatalf("json: code=%d stderr=%q stdout=%q", code, errOut, out)
	}
	var doc selfUpdateDocument
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Schema != "self-update/v1" || doc.Current != "v0.14.0" || doc.Target != "v0.15.0" || !doc.Newer || doc.Installed || doc.Dir != "" || len(doc.Plugins) != 0 {
		t.Fatalf("unexpected document: %+v", doc)
	}
	violations, err := schema.Validate("self-update/v1", []byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("schema violations: %+v", violations)
	}
}

func TestSelfUpdateRefusals(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)

	code, out, errOut := h.run("self-update", "--version", "0.15")
	assertSelfUpdateResult(t, code, out, errOut, 2, "", "vloop: --version 0.15 is not a version like v0.15.0\n")
	code, out, errOut = h.run("--json", "self-update", "--version", "0.15")
	assertSelfUpdateResult(t, code, out, errOut, 2, "", "vloop: --version 0.15 is not a version like v0.15.0\n")

	h.build.Module = ""
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: this vloop was built from a checkout, not installed from a release — build it again from the checkout, or go install github.com/mvelosop/vloop/cmd/vloop@latest\n")
	// Go stamps a build from a checkout with a pseudo-version, +dirty when the
	// tree was modified: still a checkout build, not a release.
	for _, m := range []string{"v0.15.0-rc.4.0.20261126155805-37d1d135e2c6", "v0.15.0-rc.4.0.20261126155805-37d1d135e2c6+dirty", "v0.14.0+dirty"} {
		h.build.Module = m
		code, out, errOut = h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: this vloop was built from a checkout, not installed from a release — build it again from the checkout, or go install github.com/mvelosop/vloop/cmd/vloop@latest\n")
	}
	h.build.Module = "v0.14.0"

	t.Setenv("FAKE_GO_LIST_FAIL", "1")
	code, out, errOut = h.run("self-update", "--check")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot find the latest release: first error\n")
	t.Setenv("FAKE_GO_LIST_FAIL", "")

	t.Setenv("FAKE_GO_LIST_FAIL", "must not be called")
	code, out, errOut = h.run("self-update", "--check", "--version", "v0.14.0")
	assertSelfUpdateResult(t, code, out, errOut, 0, "current  v0.14.0\ntarget   v0.14.0 — already running\n", "")
	t.Setenv("FAKE_GO_LIST_FAIL", "")

	t.Setenv("PATH", t.TempDir())
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: self-update needs go on PATH — install the release by hand: go install github.com/mvelosop/vloop/cmd/vloop@latest\n")
}

func TestSelfUpdateJSONNonCheckBranches(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)

	h.build.Module = "v0.15.0-rc.4"
	t.Setenv("FAKE_GO_VERSIONS", "v0.14.0")
	code, out, errOut := h.run("--json", "self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"{\"schema\":\"self-update/v1\",\"current\":\"v0.15.0-rc.4\",\"target\":\"v0.14.0\",\"channel\":\"rc\",\"newer\":false,\"installed\":false,\"dir\":\"\",\"plugins\":[]}\n",
		"",
	)
	assertSelfUpdateDocumentValid(t, out)

	h.build.Module = "v0.14.0"
	t.Setenv("FAKE_GO_LATEST", "v0.15.0")
	code, out, errOut = h.run("--json", "self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		fmt.Sprintf("{\"schema\":\"self-update/v1\",\"current\":\"v0.14.0\",\"target\":\"v0.15.0\",\"channel\":\"stable\",\"newer\":true,\"installed\":true,\"dir\":%q,\"plugins\":[]}\n",
			displaySelfUpdatePath(h.gobin)),
		"",
	)
	assertSelfUpdateDocumentValid(t, out)
}

func TestSelfUpdateInstallLocationChecksOnlyWhenNeeded(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)

	t.Setenv("FAKE_GO_ENV_FAIL", "must not be called")
	code, out, errOut := h.run("self-update", "--check")
	if code != 0 || out != "current  v0.14.0\nlatest   v0.15.0 — vloop self-update installs it\n" || errOut != "" {
		t.Fatalf("check called go env: code=%d stdout=%q stderr=%q", code, out, errOut)
	}

	h.build.Module = "v0.15.0-rc.4"
	t.Setenv("FAKE_GO_VERSIONS", "v0.14.0")
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, "vloop v0.15.0-rc.4 is up to date (newest on the rc channel: v0.14.0)\n", "")

	h.build.Module = "v0.14.0"
	t.Setenv("FAKE_GO_LATEST", "v0.15.0")
	t.Setenv("FAKE_GO_ENV_FAIL", "")
	other := filepath.Join(h.temp, "other", "vloop")
	if runtime.GOOS == "windows" {
		other += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(other), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("running"), 0o755); err != nil {
		t.Fatal(err)
	}
	selfUpdateExecutable = func() (string, error) { return other, nil }
	code, out, errOut = h.run("self-update")
	wantErr := fmt.Sprintf(
		"vloop: this vloop runs from %s, but go install writes to %s — update it the way you installed it, or put %s first on PATH\n",
		displaySelfUpdatePath(other), displaySelfUpdatePath(h.gobin), displaySelfUpdatePath(h.gobin),
	)
	assertSelfUpdateResult(t, code, out, errOut, 1, "", wantErr)

	selfUpdateExecutable = func() (string, error) { return filepath.Join(h.gobin, filepath.Base(h.executable)), nil }
	t.Setenv("FAKE_GO_ENV_FAIL", "go env broke")
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot find where go install writes: go env broke\n")
	t.Setenv("FAKE_GO_ENV_FAIL", "")
	t.Setenv("FAKE_GOBIN", "")
	t.Setenv("FAKE_GOPATH", "")
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot find where go install writes: GOBIN and GOPATH are empty\n")

	gopath := filepath.Join(h.temp, "gopath")
	expected := filepath.Join(gopath, "bin")
	selfUpdateExecutable = func() (string, error) { return filepath.Join(expected, filepath.Base(h.executable)), nil }
	t.Setenv("FAKE_GOPATH", gopath)
	if err := os.MkdirAll(expected, 0o755); err != nil {
		t.Fatal(err)
	}
	installExe := filepath.Join(expected, filepath.Base(h.executable))
	if err := os.WriteFile(installExe, []byte("running"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"installing vloop v0.15.0 (from v0.14.0)…\n"+
			"installed vloop v0.15.0 at "+displaySelfUpdatePath(expected)+"\n"+
			"next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository\n",
		"",
	)
}

func TestSelfUpdateInstalls(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)

	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"installing vloop v0.15.0 (from v0.14.0)…\n"+
			"installed vloop v0.15.0 at "+displaySelfUpdatePath(h.gobin)+"\n"+
			"next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository\n",
		"",
	)
	log, err := os.ReadFile(h.log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Split(string(log), "\n")[0]; got != "install github.com/mvelosop/vloop/cmd/vloop@v0.15.0" {
		t.Fatalf("go invocation: %q", got)
	}
	installed, err := os.ReadFile(h.executable)
	if err != nil {
		t.Fatal(err)
	}
	if string(installed) != "installed" {
		t.Fatalf("installed executable: %q", installed)
	}

	code, out, errOut = h.run("--json", "self-update", "--version", "v0.13.0")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		fmt.Sprintf("{\"schema\":\"self-update/v1\",\"current\":\"v0.14.0\",\"target\":\"v0.13.0\",\"channel\":\"\",\"newer\":false,\"installed\":true,\"dir\":%q,\"plugins\":[]}\n",
			displaySelfUpdatePath(h.gobin)),
		"",
	)
	assertSelfUpdateDocumentValid(t, out)
}

func TestSelfUpdateInstallFailure(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	t.Setenv("FAKE_GO_INSTALL_FAIL", "no matching versions")

	code, out, errOut := h.run("self-update")
	wantOut := "installing vloop v0.15.0 (from v0.14.0)…\n"
	assertSelfUpdateResult(t, code, out, errOut, 1, wantOut, "vloop: go install failed: no matching versions\n")
	raw, err := os.ReadFile(h.executable)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "running" {
		t.Fatalf("running executable changed: %q", raw)
	}
}

func TestSelfUpdateWindowsMoveAsideFailures(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	oldGOOS := selfUpdateGOOS
	oldRemove := selfUpdateRemove
	oldRename := selfUpdateRename
	selfUpdateGOOS = "windows"
	t.Cleanup(func() {
		selfUpdateGOOS = oldGOOS
		selfUpdateRemove = oldRemove
		selfUpdateRename = oldRename
	})
	useWindowsSelfUpdateExecutable(t, h)
	exe := h.executable
	old := exe + ".old"

	if err := os.Mkdir(old, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "locked"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := h.run("self-update")
	if code != 1 || !strings.HasPrefix(errOut, "vloop: cannot remove "+displaySelfUpdatePath(old)+" (") ||
		!strings.HasSuffix(errOut, ") — delete it and run vloop self-update again\n") {
		t.Fatalf("old removal: code=%d stderr=%q", code, errOut)
	}
	if log, err := os.ReadFile(h.log); err == nil && strings.Contains(string(log), "install ") {
		t.Fatal("install ran after stale old removal failure")
	}
	if err := os.RemoveAll(old); err != nil {
		t.Fatal(err)
	}

	selfUpdateRename = func(oldPath, newPath string) error {
		if oldPath == exe {
			return errors.New("move denied")
		}
		return oldRename(oldPath, newPath)
	}
	code, _, errOut = h.run("self-update")
	if want := fmt.Sprintf("vloop: cannot move %s aside (move denied) — nothing was installed\n", displaySelfUpdatePath(exe)); errOut != want || code != 1 {
		t.Fatalf("move aside: code=%d stderr=%q", code, errOut)
	}
	if log, err := os.ReadFile(h.log); err == nil && strings.Contains(string(log), "install ") {
		t.Fatal("install ran after move-aside failure")
	}
}

func TestSelfUpdateWindowsRestoresAfterInstallFailure(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	oldGOOS := selfUpdateGOOS
	oldRename := selfUpdateRename
	selfUpdateGOOS = "windows"
	t.Cleanup(func() {
		selfUpdateGOOS = oldGOOS
		selfUpdateRename = oldRename
	})
	useWindowsSelfUpdateExecutable(t, h)
	t.Setenv("FAKE_GO_INSTALL_WINDOWS", "1")
	t.Setenv("FAKE_GO_INSTALL_FAIL", "no matching versions")
	t.Setenv("FAKE_GO_INSTALL_PARTIAL", "1")

	original := h.executable
	old := original + ".old"
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 1,
		"installing vloop v0.15.0 (from v0.14.0)…\n",
		"vloop: go install failed: no matching versions\n",
	)
	raw, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "running" {
		t.Fatalf("running executable was not restored: %q", raw)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("old executable still exists after restore: %v", err)
	}

	t.Setenv("FAKE_GO_INSTALL_PARTIAL", "")
	t.Setenv("FAKE_GO_INSTALL_WINDOWS", "1")
	t.Setenv("FAKE_GO_INSTALL_FAIL", "no matching versions")
	original = h.executable
	old = original + ".old"
	selfUpdateRename = func(oldPath, newPath string) error {
		if oldPath == old {
			return errors.New("restore denied")
		}
		return oldRename(oldPath, newPath)
	}
	code, out, errOut = h.run("self-update")
	want := fmt.Sprintf(
		"vloop: go install failed: no matching versions; and %s could not be moved back to %s (restore denied) — rename it back by hand\n",
		displaySelfUpdatePath(old), displaySelfUpdatePath(original),
	)
	assertSelfUpdateResult(t, code, out, errOut, 1,
		"installing vloop v0.15.0 (from v0.14.0)…\n",
		want,
	)
}

func TestSelfUpdateRunsLatestLookupOutsideModule(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	code, _, errOut := h.run("self-update", "--check")
	if code != 0 {
		t.Fatal(errOut)
	}
	args, err := os.ReadFile(h.log)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(args)), "\n")
	if len(lines) != 2 || lines[0] != "list -m -json github.com/mvelosop/vloop@latest" {
		t.Fatalf("go invocation: %q", args)
	}
	if _, err := os.Stat(filepath.Join(lines[1], "go.mod")); !os.IsNotExist(err) {
		t.Fatalf("latest lookup ran inside module: %q", lines[1])
	}
}

func TestSelfUpdatePluginsReuseDoctorDiscovery(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	h.addAgents(t, "claude", "copilot")
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_GO_LATEST", "v0.14.0")
	t.Setenv("FAKE_CLAUDE_LIST", fmt.Sprintf(
		`[{"id":"other@x","version":"1","scope":"user"},{"id":"vloop@vloop","version":"0.14.0","scope":""},{"id":"vloop@vloop","version":"0.14.0","scope":"project","projectPath":%q},{"id":"vloop@vloop","version":"","scope":"user"},{"id":"vloop@vloop","version":"0.14.0","scope":"local","projectPath":%q}]`,
		filepath.ToSlash(root), filepath.ToSlash(filepath.Join(t.TempDir(), "other")),
	))
	t.Setenv("FAKE_COPILOT_LIST", `[{"name":"other"},{"name":"vloop"}]`)

	code, out, errOut := h.run("self-update")
	want := "vloop v0.14.0 is up to date (latest release v0.14.0)\n" +
		"plugin claude: marketplace pinned to v0.14.0 (was undeclared)\n" +
		"plugin claude (user): updated\n" +
		"plugin claude (project): updated\n" +
		"plugin copilot: marketplace pinned to v0.14.0 (was undeclared)\n" +
		"plugin copilot: updated\n" +
		"next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository\n"
	assertSelfUpdateResult(t, code, out, errOut, 0, want, "")

	raw, err := os.ReadFile(h.agentLog)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	prefix := filepath.ToSlash(root)
	wantCommands := []string{
		"claude|" + prefix + "|plugin list --json",
		"claude|" + prefix + "|plugin marketplace add mvelosop/vloop@v0.14.0",
		"claude|" + prefix + "|plugin update vloop@vloop --scope user",
		"claude|" + prefix + "|plugin update vloop@vloop --scope project",
		"copilot|" + prefix + "|plugin list --json",
		"copilot|" + prefix + "|plugin marketplace add mvelosop/vloop#v0.14.0",
		"copilot|" + prefix + "|plugin update vloop@vloop",
	}
	if strings.Join(lines, "\n") != strings.Join(wantCommands, "\n") {
		t.Fatalf("agent order or working directory:\n%s", strings.Join(lines, "\n"))
	}
}

func TestSelfUpdatePluginFailuresAreStructuredAndNonFatal(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	h.addAgents(t, "claude", "copilot")
	t.Setenv("FAKE_GO_LATEST", "v0.14.0")
	t.Setenv("FAKE_CLAUDE_LIST", `[{"id":"vloop@vloop","version":"0.14.0","scope":"user"}]`)
	t.Setenv("FAKE_CLAUDE_UPDATE_FAIL", "network down")
	t.Setenv("FAKE_COPILOT_LIST", `not-json`)

	code, out, errOut := h.run("--json", "self-update")
	assertSelfUpdateResult(t, code, "", errOut, 0, "", "")
	var doc selfUpdateDocument
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	assertSelfUpdateDocumentValid(t, out)
	wantPlugins := []selfUpdatePlugin{
		{Agent: "claude", Scope: "user", Result: "failed", Message: "network down"},
		{Agent: "copilot", Result: "failed", Message: "invalid character 'o' in literal null (expecting 'u')"},
	}
	if len(doc.Plugins) != len(wantPlugins) {
		t.Fatalf("plugins: %+v", doc.Plugins)
	}
	for i := range wantPlugins {
		if doc.Plugins[i].Agent != wantPlugins[i].Agent || doc.Plugins[i].Scope != wantPlugins[i].Scope ||
			doc.Plugins[i].Result != wantPlugins[i].Result || doc.Plugins[i].Message != wantPlugins[i].Message {
			t.Fatalf("plugin %d: %+v; want %+v", i, doc.Plugins[i], wantPlugins[i])
		}
	}
}

func TestSelfUpdatePluginMarketplaceFailureAndCheckIsolation(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	h.addAgents(t, "claude")
	t.Setenv("FAKE_GO_LATEST", "v0.14.0")
	t.Setenv("FAKE_CLAUDE_LIST", `[{"id":"vloop@vloop","version":"0.14.0","scope":"local","projectPath":"different"}]`)

	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"vloop v0.14.0 is up to date (latest release v0.14.0)\nplugin claude: not installed\n", "")
	if err := os.Remove(h.agentLog); err != nil {
		t.Fatal(err)
	}

	t.Setenv("FAKE_CLAUDE_LIST", `[{"id":"vloop@vloop","version":"0.14.0","scope":"user"}]`)
	// Already at the tag, so B44's marketplace update still runs (and fails).
	h.writeClaudeSettings(t, selfUpdateClaudePinned("v0.14.0"))
	h.writeClaudeRegistration(t, "v0.14.0")
	t.Setenv("FAKE_CLAUDE_MARKETPLACE_FAIL", "market unavailable")
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"vloop v0.14.0 is up to date (latest release v0.14.0)\n"+
			"! plugin claude: claude plugin marketplace update vloop failed: market unavailable — run it by hand\n",
		"",
	)
	raw, err := os.ReadFile(h.agentLog)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "plugin update vloop@vloop") {
		t.Fatalf("plugin update ran after marketplace failure:\n%s", raw)
	}
	before := len(raw)

	code, _, errOut = h.run("self-update", "--check")
	if code != 0 || errOut != "" {
		t.Fatalf("check: code=%d stderr=%q", code, errOut)
	}
	after, err := os.ReadFile(h.agentLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != before {
		t.Fatal("--check inspected an agent plugin")
	}
}

func selfUpdateLeaving(v string) string {
	return "vloop " + v + " is a release: vloop self-update follows releases from now on, and vloop self-update --channel rc moves to the next candidate\n"
}

const (
	selfUpdateCandidates   = "v0.13.0,v0.14.0,v0.15.0-rc.2,v0.15.0-rc.10,v0.15.0-rc.9"
	selfUpdateWithRelease  = "v0.13.0,v0.14.0,v0.15.0-rc.2,v0.15.0-rc.10,v0.15.0,v0.15.0-rc.9"
	selfUpdateRCLookup     = "list -m -json -versions github.com/mvelosop/vloop"
	selfUpdateStableLookup = "list -m -json github.com/mvelosop/vloop@latest"
)

// channelCase is a harness on the brief's worked example: @latest answers
// v0.14.0 and -versions the given list.
func channelCase(t *testing.T, running, versions string) *selfUpdateHarness {
	t.Helper()
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	h.build = Build{Version: strings.TrimPrefix(running, "v"), Module: running}
	t.Setenv("FAKE_GO_LATEST", "v0.14.0")
	t.Setenv("FAKE_GO_VERSIONS", versions)
	return h
}

func TestSelfUpdateChannelCheck(t *testing.T) {
	for _, tc := range []struct {
		running, channel, versions, second, lookup string
	}{
		{"v0.14.0", "", selfUpdateCandidates, "latest   v0.14.0 — up to date", selfUpdateStableLookup},
		{"v0.13.0", "", selfUpdateCandidates, "latest   v0.14.0 — vloop self-update installs it", selfUpdateStableLookup},
		{"v0.13.0", "stable", selfUpdateCandidates, "latest   v0.14.0 — vloop self-update --channel stable installs it", selfUpdateStableLookup},
		{"v0.14.0", "stable", selfUpdateCandidates, "latest   v0.14.0 — up to date", selfUpdateStableLookup},
		{"v0.14.0", "rc", selfUpdateCandidates, "latest   v0.15.0-rc.10 (rc channel) — vloop self-update --channel rc installs it", selfUpdateRCLookup},
		{"v0.15.0-rc.9", "", selfUpdateCandidates, "latest   v0.15.0-rc.10 (rc channel) — vloop self-update installs it", selfUpdateRCLookup},
		{"v0.15.0-beta.1", "", selfUpdateCandidates, "latest   v0.15.0-rc.10 (rc channel) — vloop self-update installs it", selfUpdateRCLookup},
		{"v0.15.0-rc.10", "rc", selfUpdateCandidates, "latest   v0.15.0-rc.10 (rc channel) — up to date", selfUpdateRCLookup},
		{"v0.15.0-rc.11", "", selfUpdateCandidates, "latest   v0.15.0-rc.10 (rc channel) — up to date", selfUpdateRCLookup},
		{"v0.15.0-rc.10", "", selfUpdateWithRelease, "latest   v0.15.0 (rc channel) — vloop self-update installs it", selfUpdateRCLookup},
		{"v0.15.0-rc.10", "stable", selfUpdateCandidates, "latest   v0.14.0 — vloop self-update --channel stable installs it", selfUpdateStableLookup},
		{"v0.15.0-rc.9", "", "v0.14.0,v0.15.0-rc.10,v0.15.0-rc.10.0.20261204094055-abcdef123456,v0.15.1-0.20261204094055-abcdef123456,v2.0.0+incompatible", "latest   v0.15.0-rc.10 (rc channel) — vloop self-update installs it", selfUpdateRCLookup},
	} {
		t.Run(tc.running+" "+tc.channel, func(t *testing.T) {
			h := channelCase(t, tc.running, tc.versions)
			args := []string{"self-update", "--check"}
			if tc.channel != "" {
				args = append(args, "--channel", tc.channel)
			}
			code, out, errOut := h.run(args...)
			assertSelfUpdateResult(t, code, out, errOut, 0, "current  "+tc.running+"\n"+tc.second+"\n", "")
			raw, err := os.ReadFile(h.log)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
			if len(lines) != 2 || lines[0] != tc.lookup {
				t.Fatalf("go invocation: %q", raw)
			}
			if _, err := os.Stat(filepath.Join(lines[1], "go.mod")); !os.IsNotExist(err) {
				t.Fatalf("lookup ran inside a module: %q", lines[1])
			}
		})
	}
}

func TestSelfUpdateChannelInstalls(t *testing.T) {
	for _, tc := range []struct {
		name, running, channel, latest, versions string
		target                                   string // "" when nothing is installed
		upToDate                                 string
		leaving                                  string
	}{
		{name: "release plain", running: "v0.14.0", versions: selfUpdateCandidates, upToDate: "vloop v0.14.0 is up to date (latest release v0.14.0)\n"},
		{name: "release joins rc", running: "v0.14.0", channel: "rc", versions: selfUpdateCandidates, target: "v0.15.0-rc.10"},
		{name: "candidate plain", running: "v0.15.0-rc.9", versions: selfUpdateCandidates, target: "v0.15.0-rc.10"},
		{name: "candidate rc", running: "v0.15.0-rc.9", channel: "rc", versions: selfUpdateCandidates, target: "v0.15.0-rc.10"},
		{name: "newest candidate", running: "v0.15.0-rc.10", versions: selfUpdateCandidates, upToDate: "vloop v0.15.0-rc.10 is up to date (newest on the rc channel: v0.15.0-rc.10)\n"},
		{name: "candidate ahead of the list", running: "v0.15.0-rc.11", versions: selfUpdateCandidates, upToDate: "vloop v0.15.0-rc.11 is up to date (newest on the rc channel: v0.15.0-rc.10)\n"},
		{name: "the release ends the cycle", running: "v0.15.0-rc.10", versions: selfUpdateWithRelease, target: "v0.15.0", leaving: "v0.15.0"},
		{name: "release on rc, nothing newer", running: "v0.15.0", channel: "rc", versions: selfUpdateWithRelease, upToDate: "vloop v0.15.0 is up to date (newest on the rc channel: v0.15.0)\n", leaving: "v0.15.0"},
		{name: "going back", running: "v0.15.0-rc.10", channel: "stable", versions: selfUpdateCandidates, target: "v0.14.0"},
		{name: "candidate to a newer release", running: "v0.15.0-rc.10", channel: "stable", latest: "v0.15.0", versions: selfUpdateWithRelease, target: "v0.15.0"},
		{name: "release never goes back", running: "v0.15.0", channel: "stable", versions: selfUpdateCandidates, upToDate: "vloop v0.15.0 is up to date (latest release v0.14.0)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := channelCase(t, tc.running, tc.versions)
			if tc.latest != "" {
				t.Setenv("FAKE_GO_LATEST", tc.latest)
			}
			args := []string{"self-update"}
			if tc.channel != "" {
				args = append(args, "--channel", tc.channel)
			}
			want := tc.upToDate
			if tc.target != "" {
				want = "installing vloop " + tc.target + " (from " + tc.running + ")…\n" +
					"installed vloop " + tc.target + " at " + displaySelfUpdatePath(h.gobin) + "\n"
			}
			if tc.leaving != "" {
				want += selfUpdateLeaving(tc.leaving)
			}
			if tc.target != "" {
				want += selfUpdateClaudeNext
			}
			code, out, errOut := h.run(args...)
			assertSelfUpdateResult(t, code, out, errOut, 0, want, "")
			if tc.target != "" {
				raw, err := os.ReadFile(h.log)
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.Split(string(raw), "\n")[0]; got != "install github.com/mvelosop/vloop/cmd/vloop@"+tc.target {
					t.Fatalf("go invocation: %q", got)
				}
			}
		})
	}
}

func TestSelfUpdateChannelLeavingLineBeforePlugins(t *testing.T) {
	h := claudePinCase(t, selfUpdateClaudePinned("v0.15.0-rc.9"))
	h.build = Build{Version: "0.15.0-rc.9", Module: "v0.15.0-rc.9"}
	t.Setenv("FAKE_GO_VERSIONS", selfUpdateWithRelease)
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"installing vloop v0.15.0 (from v0.15.0-rc.9)…\n"+
			"installed vloop v0.15.0 at "+displaySelfUpdatePath(h.gobin)+"\n"+
			selfUpdateLeaving("v0.15.0")+
			"plugin claude: marketplace pinned to v0.15.0 (was v0.15.0-rc.9)\n"+
			"plugin claude (user): updated\n"+selfUpdateClaudeNext, "")
}

func TestSelfUpdateChannelUsageErrors(t *testing.T) {
	h := channelCase(t, "v0.14.0", selfUpdateCandidates)
	t.Setenv("FAKE_GO_LIST_FAIL", "looked up too early")
	t.Setenv("FAKE_GO_VERSIONS_FAIL", "looked up too early")
	for _, tc := range []struct {
		args []string
		err  string
	}{
		{[]string{"--channel", "beta"}, "vloop: --channel beta is not stable or rc\n"},
		{[]string{"--channel="}, "vloop: --channel  is not stable or rc\n"},
		{[]string{"--channel", "RC"}, "vloop: --channel RC is not stable or rc\n"},
		{[]string{"--channel", "rc", "--version", "v0.14.0"}, "vloop: --channel and --version cannot be used together\n"},
		{[]string{"--channel", "stable", "--version", "v0.14.0", "--check"}, "vloop: --channel and --version cannot be used together\n"},
	} {
		code, out, errOut := h.run(append([]string{"self-update"}, tc.args...)...)
		assertSelfUpdateResult(t, code, out, errOut, 2, "", tc.err)
	}
	if _, err := os.Stat(h.log); !os.IsNotExist(err) {
		t.Fatalf("go ran before the usage error: %v", err)
	}
	// B44's refusals come first.
	h.build.Module = ""
	code, out, errOut := h.run("self-update", "--channel", "beta")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: this vloop was built from a checkout, not installed from a release — build it again from the checkout, or go install github.com/mvelosop/vloop/cmd/vloop@latest\n")
	t.Setenv("PATH", t.TempDir())
	code, out, errOut = h.run("self-update", "--channel", "beta")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: self-update needs go on PATH — install the release by hand: go install github.com/mvelosop/vloop/cmd/vloop@latest\n")
}

func TestSelfUpdateChannelLookupFailures(t *testing.T) {
	h := channelCase(t, "v0.15.0-rc.9", selfUpdateCandidates)
	t.Setenv("FAKE_GO_VERSIONS_FAIL", "proxy down")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot find the newest version: proxy down\n")
	t.Setenv("FAKE_GO_VERSIONS_FAIL", "")
	for _, versions := range []string{"", "v0.15.1-0.20261204094055-abcdef123456"} {
		t.Setenv("FAKE_GO_VERSIONS", versions)
		code, out, errOut = h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot find the newest version: go list returned no versions\n")
	}
	// go's @latest falls back to a candidate when there is no release; the
	// stable channel does not take it.
	t.Setenv("FAKE_GO_LATEST", "v0.15.0-rc.10")
	code, out, errOut = h.run("self-update", "--channel", "stable")
	assertSelfUpdateResult(t, code, out, errOut, 1, "", "vloop: cannot find the latest release: go list -m -json returned v0.15.0-rc.10, which is not a release\n")
}

func TestSelfUpdateChannelJSON(t *testing.T) {
	const noPlugins = `"installed":false,"dir":"","plugins":[]}` + "\n"
	for _, tc := range []struct {
		name, running string
		args          []string
		want          string
	}{
		{"stable", "v0.14.0", []string{"--check"}, `{"schema":"self-update/v1","current":"v0.14.0","target":"v0.14.0","channel":"stable","newer":false,` + noPlugins},
		{"rc", "v0.14.0", []string{"--channel", "rc", "--check"}, `{"schema":"self-update/v1","current":"v0.14.0","target":"v0.15.0-rc.10","channel":"rc","newer":true,` + noPlugins},
		{"version", "v0.15.0-rc.9", []string{"--check", "--version", "v0.15.0-rc.10"}, `{"schema":"self-update/v1","current":"v0.15.0-rc.9","target":"v0.15.0-rc.10","channel":"","newer":true,` + noPlugins},
		{"going back", "v0.15.0-rc.9", []string{"--channel", "stable"}, `{"schema":"self-update/v1","current":"v0.15.0-rc.9","target":"v0.14.0","channel":"stable","newer":false,"installed":true,"dir":"<DIR>","plugins":[]}` + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := channelCase(t, tc.running, selfUpdateCandidates)
			code, out, errOut := h.run(append([]string{"--json", "self-update"}, tc.args...)...)
			assertSelfUpdateResult(t, code, out, errOut, 0, strings.Replace(tc.want, "<DIR>", displaySelfUpdatePath(h.gobin), 1), "")
			assertSelfUpdateDocumentValid(t, out)
		})
	}
	t.Run("leaving rc stays one document", func(t *testing.T) {
		h := channelCase(t, "v0.15.0-rc.10", selfUpdateWithRelease)
		code, out, errOut := h.run("--json", "self-update")
		assertSelfUpdateResult(t, code, out, errOut, 0, fmt.Sprintf(`{"schema":"self-update/v1","current":"v0.15.0-rc.10","target":"v0.15.0","channel":"rc","newer":true,"installed":true,"dir":%q,"plugins":[]}`+"\n", displaySelfUpdatePath(h.gobin)), "")
		assertSelfUpdateDocumentValid(t, out)
	})
	t.Run("schema", func(t *testing.T) {
		const doc = `{"schema":"self-update/v1","current":"v0.14.0","target":"v0.14.0",%s"newer":false,"installed":false,"dir":"","plugins":[]}`
		for field, valid := range map[string]bool{"": true, `"channel":"",`: true, `"channel":"beta",`: false, `"channel":1,`: false} {
			violations, err := schema.Validate("self-update/v1", []byte(fmt.Sprintf(doc, field)))
			if err != nil {
				t.Fatal(err)
			}
			if (len(violations) == 0) != valid {
				t.Errorf("channel %q: violations %+v", field, violations)
			}
		}
	})
}

// One machine goes from a release to a candidate, through the release that ends
// the cycle, and back. Each run's channel comes only from the vloop that runs it.
func TestSelfUpdateChannelWholeCycle(t *testing.T) {
	const (
		released  = selfUpdateCandidates + ",v0.15.0"
		nextCycle = released + ",v0.16.0-rc.1"
	)
	h := channelCase(t, "v0.14.0", selfUpdateCandidates)
	installed := func(from, to string) string {
		return "installing vloop " + to + " (from " + from + ")…\n" +
			"installed vloop " + to + " at " + displaySelfUpdatePath(h.gobin) + "\n"
	}
	running := "v0.14.0"
	for i, step := range []struct {
		latest, versions string
		args             []string
		target, want     string // target is "" when nothing is installed
	}{
		{"v0.14.0", "v0.14.0,v0.15.0-rc.9", []string{"--channel", "rc"},
			"v0.15.0-rc.9", installed("v0.14.0", "v0.15.0-rc.9")},
		{"v0.14.0", selfUpdateCandidates, nil,
			"v0.15.0-rc.10", installed("v0.15.0-rc.9", "v0.15.0-rc.10")},
		{"v0.15.0", released, nil,
			"v0.15.0", installed("v0.15.0-rc.10", "v0.15.0") + selfUpdateLeaving("v0.15.0")},
		{"v0.15.0", nextCycle, nil,
			"", "vloop v0.15.0 is up to date (latest release v0.15.0)\n"},
		{"v0.15.0", nextCycle, []string{"--channel", "rc"},
			"v0.16.0-rc.1", installed("v0.15.0", "v0.16.0-rc.1")},
		{"v0.15.0", nextCycle, []string{"--channel", "stable"},
			"v0.15.0", installed("v0.16.0-rc.1", "v0.15.0")},
		{"v0.15.0", nextCycle, nil,
			"", "vloop v0.15.0 is up to date (latest release v0.15.0)\n"},
	} {
		t.Setenv("FAKE_GO_LATEST", step.latest)
		t.Setenv("FAKE_GO_VERSIONS", step.versions)
		h.build = Build{Version: strings.TrimPrefix(running, "v"), Module: running}
		want := step.want
		if step.target != "" {
			want += selfUpdateClaudeNext
		}
		code, out, errOut := h.run(append([]string{"self-update"}, step.args...)...)
		if code != 0 || out != want || errOut != "" {
			t.Fatalf("step %d: code=%d stdout=%q stderr=%q; want 0 %q", i+1, code, out, errOut, want)
		}
		if step.target != "" {
			running = step.target
		}
	}
	if err := filepath.WalkDir(h.home, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			t.Errorf("the channel is stored nowhere, but the home holds %s", path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

type selfUpdateHarness struct {
	temp, gobin, log, executable string
	agentLog, realGo, home       string
	build                        Build
	oldExecutable                func() (string, error)
}

func newSelfUpdateHarness(t *testing.T) *selfUpdateHarness {
	t.Helper()
	temp := t.TempDir()
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(temp, "fakego.go")
	if err := os.WriteFile(src, []byte(fakeSelfUpdateGo), 0o666); err != nil {
		t.Fatal(err)
	}
	fakeDir := filepath.Join(temp, "fake")
	gobin := filepath.Join(temp, "gobin")
	if err := os.MkdirAll(fakeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(gobin, 0o755); err != nil {
		t.Fatal(err)
	}
	goName := "go"
	if runtime.GOOS == "windows" {
		goName += ".exe"
	}
	fakeGo := filepath.Join(fakeDir, goName)
	build := exec.Command(realGo, "build", "-o", fakeGo, src)
	if raw, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fake go: %v: %s", err, raw)
	}
	exeName := "vloop"
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}
	executable := filepath.Join(gobin, exeName)
	if err := os.WriteFile(executable, []byte("running"), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(temp, "go.log")
	home := filepath.Join(temp, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("PATH", fakeDir)
	t.Setenv("FAKE_GOBIN", gobin)
	t.Setenv("FAKE_GOPATH", "")
	t.Setenv("FAKE_GO_LATEST", "v0.15.0")
	t.Setenv("FAKE_GO_VERSIONS", "v0.14.0,v0.15.0")
	t.Setenv("FAKE_GO_VERSIONS_FAIL", "")
	t.Setenv("FAKE_GO_LIST_FAIL", "")
	t.Setenv("FAKE_GO_ENV_FAIL", "")
	t.Setenv("FAKE_GO_INSTALL_FAIL", "")
	t.Setenv("FAKE_GO_INSTALL_PARTIAL", "")
	t.Setenv("FAKE_GO_INSTALL_WINDOWS", "")
	t.Setenv("FAKE_GO_LOG", log)
	agentLog := filepath.Join(temp, "agent.log")
	t.Setenv("FAKE_AGENT_LOG", agentLog)
	oldExecutable := selfUpdateExecutable
	selfUpdateExecutable = func() (string, error) { return executable, nil }
	return &selfUpdateHarness{
		temp: temp, gobin: gobin, log: log, executable: executable,
		agentLog: agentLog, realGo: realGo, home: home,
		build:         Build{Version: "0.14.0", Module: "v0.14.0"},
		oldExecutable: oldExecutable,
	}
}

func (h *selfUpdateHarness) addAgents(t *testing.T, agents ...string) {
	t.Helper()
	src := filepath.Join(h.temp, "fakeagent.go")
	if err := os.WriteFile(src, []byte(fakeSelfUpdateAgent), 0o666); err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(h.temp, "fake", "agent")
	if runtime.GOOS == "windows" {
		fake += ".exe"
	}
	build := exec.Command(h.realGo, "build", "-o", fake, src)
	if raw, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fake agent: %v: %s", err, raw)
	}
	for _, agent := range agents {
		if agent == "claude" {
			t.Setenv("FAKE_CLAUDE_REGISTRATION", h.claudeRegistrationFile())
			t.Setenv("FAKE_CLAUDE_NO_REGISTER", "")
		}
		name := agent
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		dst := filepath.Join(h.temp, "fake", name)
		raw, err := os.ReadFile(fake)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, raw, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func useWindowsSelfUpdateExecutable(t *testing.T, h *selfUpdateHarness) {
	t.Helper()
	t.Setenv("FAKE_GO_INSTALL_WINDOWS", "1")
	if runtime.GOOS == "windows" {
		return
	}
	exe := h.executable + ".exe"
	if err := os.Rename(h.executable, exe); err != nil {
		t.Fatal(err)
	}
	h.executable = exe
	selfUpdateExecutable = func() (string, error) { return exe, nil }
}

func (h *selfUpdateHarness) restoreExecutable() {
	selfUpdateExecutable = h.oldExecutable
}

func (h *selfUpdateHarness) run(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := Execute(h.build, args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func assertSelfUpdateDocumentValid(t *testing.T, out string) {
	t.Helper()
	violations, err := schema.Validate("self-update/v1", []byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("schema violations: %+v", violations)
	}
}

func assertSelfUpdateResult(t *testing.T, code int, out, errOut string, wantCode int, wantOut, wantErr string) {
	t.Helper()
	if code != wantCode || out != wantOut || errOut != wantErr {
		t.Fatalf("code=%d stdout=%q stderr=%q; want %d %q %q", code, out, errOut, wantCode, wantOut, wantErr)
	}
}

const selfUpdateClaudeNext = "next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository\n"

func selfUpdateClaudePinned(ref string) string {
	return `{
  "theme": "dark",
  "extraKnownMarketplaces": {
    "other": {
      "source": {"source": "github", "repo": "someone/other", "ref": "v0.1.0"}
    },
    "vloop": {
      "source": {"source": "github", "repo": "mvelosop/vloop", "ref": "` + ref + `"}
    }
  },
  "enabledPlugins": {"vloop@vloop": true}
}
`
}

const selfUpdateClaudeUnpinned = `{
  "extraKnownMarketplaces": {
    "vloop": {"source": {"source": "github", "repo": "mvelosop/vloop"}}
  }
}
`

func (h *selfUpdateHarness) claudeSettingsFile() string {
	return filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json")
}

func (h *selfUpdateHarness) claudeRegistrationFile() string {
	return filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "plugins", "known_marketplaces.json")
}

// writeClaudeRegistration leaves Claude's registration at ref (none: stable).
func (h *selfUpdateHarness) writeClaudeRegistration(t *testing.T, ref string) {
	t.Helper()
	path := h.claudeRegistrationFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	text := `{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"` + ref + `"}}}`
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (h *selfUpdateHarness) writeClaudeSettings(t *testing.T, text string) {
	t.Helper()
	path := h.claudeSettingsFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (h *selfUpdateHarness) claudeSettings(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(h.claudeSettingsFile())
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// agentCalls returns the logged agent calls, as "agent args".
func (h *selfUpdateHarness) agentCalls(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(h.agentLog)
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		parts := strings.SplitN(line, "|", 3)
		calls = append(calls, parts[0]+" "+parts[2])
	}
	return calls
}

func assertSelfUpdateCalls(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("agent calls:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// claudePinCase runs self-update with only claude on PATH and one user-scope
// vloop installation, the running vloop being v0.14.0 and up to date.
func claudePinCase(t *testing.T, settings string) *selfUpdateHarness {
	t.Helper()
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	h.addAgents(t, "claude")
	t.Setenv("FAKE_GO_LATEST", "v0.14.0")
	t.Setenv("FAKE_CLAUDE_LIST", `[{"id":"vloop@vloop","version":"0.13.0","scope":"user"}]`)
	for _, k := range []string{"ADD_FAIL", "BAD_REFS", "MARKETPLACE_FAIL", "UPDATE_FAIL"} {
		t.Setenv("FAKE_CLAUDE_"+k, "")
	}
	if settings != "" {
		h.writeClaudeSettings(t, settings)
	}
	if strings.Contains(settings, `"ref": "v0.14.0"`) {
		h.writeClaudeRegistration(t, "v0.14.0") // P1.3: the registration is in step
	}
	return h
}

const selfUpdateUpToDate = "vloop v0.14.0 is up to date (latest release v0.14.0)\n"

func TestSelfUpdateClaudePinsTheMarketplaceInPlace(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	h := claudePinCase(t, before)
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin claude: marketplace pinned to v0.14.0 (was v0.13.0)\nplugin claude (user): updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
		"claude plugin marketplace add mvelosop/vloop@v0.14.0", "claude plugin update vloop@vloop --scope user")
	if got, want := h.claudeSettings(t), selfUpdateClaudePinned("v0.14.0"); got != want {
		t.Fatalf("settings:\n%s\nwant:\n%s", got, want)
	}
}

func TestSelfUpdateClaudeAlreadyAtTheTag(t *testing.T) {
	before := selfUpdateClaudePinned("v0.14.0")
	h := claudePinCase(t, before)
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+"plugin claude (user): updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
		"claude plugin marketplace update vloop", "claude plugin update vloop@vloop --scope user")
	if h.claudeSettings(t) != before {
		t.Fatal("settings changed")
	}
}

func TestSelfUpdateClaudeUnpinnedGainsARefLast(t *testing.T) {
	h := claudePinCase(t, selfUpdateClaudeUnpinned)
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin claude: marketplace pinned to v0.14.0 (was unpinned)\nplugin claude (user): updated\n"+selfUpdateClaudeNext, "")
	want := `{
  "extraKnownMarketplaces": {
    "vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.14.0"}}
  }
}
`
	if got := h.claudeSettings(t); got != want {
		t.Fatalf("settings:\n%s\nwant:\n%s", got, want)
	}
}

func TestSelfUpdateClaudeUndeclaredWritesNothing(t *testing.T) {
	h := claudePinCase(t, "")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin claude: marketplace pinned to v0.14.0 (was undeclared)\nplugin claude (user): updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
		"claude plugin marketplace add mvelosop/vloop@v0.14.0", "claude plugin update vloop@vloop --scope user")
	if _, err := os.Stat(h.claudeSettingsFile()); !os.IsNotExist(err) {
		t.Fatalf("a settings file was written: %v", err)
	}
}

func TestSelfUpdateClaudeUndeclaredFailedAddFallsBack(t *testing.T) {
	h := claudePinCase(t, "")
	t.Setenv("FAKE_CLAUDE_ADD_FAIL", "network down")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin claude: cannot pin the marketplace to v0.14.0: network down — left undeclared\nplugin claude (user): updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
		"claude plugin marketplace add mvelosop/vloop@v0.14.0", "claude plugin marketplace update vloop",
		"claude plugin update vloop@vloop --scope user")
	if _, err := os.Stat(h.claudeSettingsFile()); !os.IsNotExist(err) {
		t.Fatalf("a settings file was written: %v", err)
	}
}

func TestSelfUpdateClaudeFailedAddRestores(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	h := claudePinCase(t, before)
	t.Setenv("FAKE_CLAUDE_BAD_REFS", "v0.14.0")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin claude: cannot pin the marketplace to v0.14.0: Remote branch v0.14.0 not found — left at v0.13.0, plugin not updated\n", "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
		"claude plugin marketplace add mvelosop/vloop@v0.14.0", "claude plugin marketplace add mvelosop/vloop@v0.13.0")
	if h.claudeSettings(t) != before {
		t.Fatal("settings not restored byte for byte")
	}
}

func TestSelfUpdateClaudeFailedRestore(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	h := claudePinCase(t, before)
	t.Setenv("FAKE_CLAUDE_BAD_REFS", "v0.14.0,v0.13.0")
	code, out, errOut := h.run("--json", "self-update")
	assertSelfUpdateResult(t, code, "", errOut, 0, "", "")
	var doc selfUpdateDocument
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Plugins) != 1 || doc.Plugins[0].Result != "failed" || doc.Plugins[0].Message != "Remote branch v0.14.0 not found" {
		t.Fatalf("plugins: %+v", doc.Plugins)
	}
	if h.claudeSettings(t) != before {
		t.Fatal("settings not restored byte for byte")
	}

}

func TestSelfUpdateClaudeFailedRestoreLine(t *testing.T) {
	h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
	t.Setenv("FAKE_CLAUDE_BAD_REFS", "v0.14.0,v0.13.0")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin claude: cannot pin the marketplace to v0.14.0: Remote branch v0.14.0 not found — left at v0.13.0, plugin not updated; "+
		"and restoring v0.13.0 failed: Remote branch v0.13.0 not found; run claude plugin marketplace add mvelosop/vloop@v0.13.0 by hand\n", "")
}

func TestSelfUpdateClaudeUnpinnedFailedAddRestoresWithoutTag(t *testing.T) {
	h := claudePinCase(t, selfUpdateClaudeUnpinned)
	t.Setenv("FAKE_CLAUDE_ADD_FAIL", "network down")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin claude: cannot pin the marketplace to v0.14.0: network down — left at unpinned, plugin not updated; "+
		"and restoring unpinned failed: network down; run claude plugin marketplace add mvelosop/vloop by hand\n", "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
		"claude plugin marketplace add mvelosop/vloop@v0.14.0", "claude plugin marketplace add mvelosop/vloop")
	if h.claudeSettings(t) != selfUpdateClaudeUnpinned {
		t.Fatal("settings not restored byte for byte")
	}
}

func TestSelfUpdateClaudeUnreadableSettings(t *testing.T) {
	h := claudePinCase(t, "{ not json")
	code, out, errOut := h.run("self-update")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 2 || lines[0] != strings.TrimSuffix(selfUpdateUpToDate, "\n") ||
		!strings.HasPrefix(lines[1], "! plugin claude: cannot read ~/.claude/settings.json: ") ||
		!strings.HasSuffix(lines[1], " — not pinned, plugin not updated") {
		t.Fatalf("output: %q", out)
	}
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json")
	if h.claudeSettings(t) != "{ not json" {
		t.Fatal("settings changed")
	}
}

func TestSelfUpdateClaudeForeignSourceIsLeftAlone(t *testing.T) {
	for _, settings := range []string{
		`{"extraKnownMarketplaces": {"vloop": {"source": {"source": "directory", "path": "/somewhere/vloop"}}}}`,
		`{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "someone/vloop", "ref": "v0.13.0"}}}}`,
	} {
		t.Run(settings[:60], func(t *testing.T) { selfUpdateForeign(t, settings) })
	}
}

func selfUpdateForeign(t *testing.T, settings string) {
	{
		h := claudePinCase(t, settings)
		code, out, errOut := h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
			"! plugin claude: the vloop marketplace is not github mvelosop/vloop — not pinned\nplugin claude (user): updated\n"+selfUpdateClaudeNext, "")
		assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
			"claude plugin marketplace update vloop", "claude plugin update vloop@vloop --scope user")
		if h.claudeSettings(t) != settings {
			t.Fatal("settings changed")
		}
	}
}

func TestSelfUpdateClaudePinsOnceForTwoInstallations(t *testing.T) {
	h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_CLAUDE_LIST", fmt.Sprintf(
		`[{"id":"vloop@vloop","version":"0.13.0","scope":"user"},{"id":"vloop@vloop","version":"0.13.0","scope":"project","projectPath":%q}]`,
		filepath.ToSlash(root)))
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin claude: marketplace pinned to v0.14.0 (was v0.13.0)\nplugin claude (user): updated\nplugin claude (project): updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
		"claude plugin marketplace add mvelosop/vloop@v0.14.0",
		"claude plugin update vloop@vloop --scope user", "claude plugin update vloop@vloop --scope project")
}

func TestSelfUpdateClaudeWithoutPluginTouchesNoSettings(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	h := claudePinCase(t, before)
	t.Setenv("FAKE_CLAUDE_LIST", "[]")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+"plugin claude: not installed\n", "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json")
	if h.claudeSettings(t) != before {
		t.Fatal("settings changed")
	}
}

func TestSelfUpdateClaudeUsesClaudeConfigDir(t *testing.T) {
	h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
	elsewhere := filepath.Join(h.home, "cc-config")
	if err := os.MkdirAll(elsewhere, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(elsewhere, "settings.json"), []byte(selfUpdateClaudePinned("v0.12.0")), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", elsewhere)
	t.Setenv("FAKE_CLAUDE_REGISTRATION", h.claudeRegistrationFile())
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin claude: marketplace pinned to v0.14.0 (was v0.12.0)\nplugin claude (user): updated\n"+selfUpdateClaudeNext, "")
	raw, err := os.ReadFile(filepath.Join(elsewhere, "settings.json"))
	if err != nil || string(raw) != selfUpdateClaudePinned("v0.14.0") {
		t.Fatalf("pinned file: %v\n%s", err, raw)
	}
	other, err := os.ReadFile(filepath.Join(h.home, ".claude", "settings.json"))
	if err != nil || string(other) != selfUpdateClaudePinned("v0.13.0") {
		t.Fatalf("~/.claude touched: %v\n%s", err, other)
	}
}

func (h *selfUpdateHarness) copilotSettingsFile() string {
	return filepath.Join(h.home, ".copilot", "settings.json")
}

func (h *selfUpdateHarness) copilotSettings(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(h.copilotSettingsFile())
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// copilotPinCase runs self-update with only copilot on PATH and the vloop
// plugin installed, the running vloop being v0.14.0 and up to date.
func copilotPinCase(t *testing.T, settings string) *selfUpdateHarness {
	t.Helper()
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	h.addAgents(t, "copilot")
	t.Setenv("FAKE_GO_LATEST", "v0.14.0")
	t.Setenv("FAKE_COPILOT_LIST", `[{"name":"vloop","version":"0.13.0"}]`)
	for _, k := range []string{"ADD_FAIL", "BAD_REFS", "MARKETPLACE_FAIL", "UPDATE_FAIL"} {
		t.Setenv("FAKE_COPILOT_"+k, "")
	}
	t.Setenv("FAKE_COPILOT_SETTINGS", h.copilotSettingsFile())
	if settings != "" {
		if err := os.MkdirAll(filepath.Dir(h.copilotSettingsFile()), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(h.copilotSettingsFile(), []byte(settings), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

func TestSelfUpdateCopilotPinsTheMarketplaceInPlace(t *testing.T) {
	h := copilotPinCase(t, selfUpdateClaudePinned("v0.13.0"))
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin copilot: marketplace pinned to v0.14.0 (was v0.13.0)\nplugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json",
		"copilot plugin marketplace update vloop", "copilot plugin update vloop@vloop")
	if got, want := h.copilotSettings(t), selfUpdateClaudePinned("v0.14.0"); got != want {
		t.Fatalf("settings:\n%s\nwant:\n%s", got, want)
	}
}

func TestSelfUpdateCopilotUnpinnedGainsARefLast(t *testing.T) {
	h := copilotPinCase(t, selfUpdateClaudeUnpinned)
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin copilot: marketplace pinned to v0.14.0 (was unpinned)\nplugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json",
		"copilot plugin marketplace update vloop", "copilot plugin update vloop@vloop")
	want := `{
  "extraKnownMarketplaces": {
    "vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.14.0"}}
  }
}
`
	if got := h.copilotSettings(t); got != want {
		t.Fatalf("settings:\n%s\nwant:\n%s", got, want)
	}
}

func TestSelfUpdateCopilotAlreadyAtTheTag(t *testing.T) {
	before := selfUpdateClaudePinned("v0.14.0")
	h := copilotPinCase(t, before)
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+"plugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json",
		"copilot plugin marketplace update vloop", "copilot plugin update vloop@vloop")
	if h.copilotSettings(t) != before {
		t.Fatal("settings changed")
	}
}

func TestSelfUpdateCopilotUndeclaredUsesAHashAndWritesNothing(t *testing.T) {
	h := copilotPinCase(t, "")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"plugin copilot: marketplace pinned to v0.14.0 (was undeclared)\nplugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json",
		"copilot plugin marketplace add mvelosop/vloop#v0.14.0", "copilot plugin update vloop@vloop")
	if _, err := os.Stat(h.copilotSettingsFile()); !os.IsNotExist(err) {
		t.Fatalf("a settings file was written: %v", err)
	}
}

func TestSelfUpdateCopilotUndeclaredFailedAddFallsBack(t *testing.T) {
	h := copilotPinCase(t, "")
	t.Setenv("FAKE_COPILOT_ADD_FAIL", "network down")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin copilot: cannot pin the marketplace to v0.14.0: network down — left undeclared\nplugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json",
		"copilot plugin marketplace add mvelosop/vloop#v0.14.0", "copilot plugin update vloop@vloop")
	if _, err := os.Stat(h.copilotSettingsFile()); !os.IsNotExist(err) {
		t.Fatalf("a settings file was written: %v", err)
	}
}

func TestSelfUpdateCopilotFailedMarketplaceUpdateRestores(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	h := copilotPinCase(t, before)
	t.Setenv("FAKE_COPILOT_BAD_REFS", "v0.14.0")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin copilot: cannot pin the marketplace to v0.14.0: Remote branch v0.14.0 not found — left at v0.13.0, plugin not updated\n", "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json",
		"copilot plugin marketplace update vloop", "copilot plugin marketplace update vloop")
	if h.copilotSettings(t) != before {
		t.Fatal("settings not restored byte for byte")
	}
}

func TestSelfUpdateCopilotFailedRestore(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	h := copilotPinCase(t, before)
	t.Setenv("FAKE_COPILOT_BAD_REFS", "v0.14.0,v0.13.0")
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin copilot: cannot pin the marketplace to v0.14.0: Remote branch v0.14.0 not found — left at v0.13.0, plugin not updated; "+
		"and restoring v0.13.0 failed: Remote branch v0.13.0 not found; run copilot plugin marketplace update vloop by hand\n", "")
	if h.copilotSettings(t) != before {
		t.Fatal("settings not restored byte for byte")
	}
}

func TestSelfUpdateCopilotUnpinnedFailedUpdateLeavesItUnpinned(t *testing.T) {
	h := copilotPinCase(t, selfUpdateClaudeUnpinned)
	t.Setenv("FAKE_COPILOT_BAD_REFS", "v0.14.0")
	code, out, errOut := h.run("--json", "self-update")
	assertSelfUpdateResult(t, code, "", errOut, 0, "", "")
	var doc selfUpdateDocument
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Plugins) != 1 || doc.Plugins[0].Result != "failed" || doc.Plugins[0].Message != "Remote branch v0.14.0 not found" {
		t.Fatalf("plugins: %+v", doc.Plugins)
	}
	if h.copilotSettings(t) != selfUpdateClaudeUnpinned {
		t.Fatal("settings not restored byte for byte")
	}
}

func TestSelfUpdateCopilotForeignSourceIsLeftAlone(t *testing.T) {
	settings := `{"extraKnownMarketplaces": {"vloop": {"source": {"source": "directory", "path": "/somewhere/vloop"}}}}`
	h := copilotPinCase(t, settings)
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
		"! plugin copilot: the vloop marketplace is not github mvelosop/vloop — not pinned\nplugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json", "copilot plugin update vloop@vloop")
	if h.copilotSettings(t) != settings {
		t.Fatal("settings changed")
	}
}

func TestSelfUpdateCopilotUnreadableSettings(t *testing.T) {
	h := copilotPinCase(t, "{ not json")
	code, out, errOut := h.run("self-update")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 2 || lines[0] != strings.TrimSuffix(selfUpdateUpToDate, "\n") ||
		!strings.HasPrefix(lines[1], "! plugin copilot: cannot read ~/.copilot/settings.json: ") ||
		!strings.HasSuffix(lines[1], " — not pinned, plugin not updated") {
		t.Fatalf("output: %q", out)
	}
	assertSelfUpdateCalls(t, h.agentCalls(t), "copilot plugin list --json")
	if h.copilotSettings(t) != "{ not json" {
		t.Fatal("settings changed")
	}
}

func selfUpdateRefs(t *testing.T, out string) []string {
	t.Helper()
	assertSelfUpdateDocumentValid(t, out)
	var raw struct {
		Plugins []map[string]any `json:"plugins"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	refs := []string{}
	for _, p := range raw.Plugins {
		ref, ok := p["ref"].(string)
		if !ok {
			t.Fatalf("plugin entry without a string ref: %v", p)
		}
		refs = append(refs, ref)
	}
	return refs
}

func TestSelfUpdateVersionPrintsNoPluginWarning(t *testing.T) {
	h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
	code, out, errOut := h.run("self-update", "--version", "v0.14.0")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d stderr %q", code, errOut)
	}
	if strings.Contains(out, "still update to their latest release") || strings.Contains(out, "! with --version") {
		t.Fatalf("the --version warning is printed:\n%s", out)
	}
	if !strings.Contains(out, "plugin claude: marketplace pinned to v0.14.0 (was v0.13.0)") {
		t.Fatalf("not pinned to the target:\n%s", out)
	}
}

func TestSelfUpdateJSONPluginRef(t *testing.T) {
	t.Run("claude pinned", func(t *testing.T) {
		h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "v0.14.0" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("claude already at the tag", func(t *testing.T) {
		h := claudePinCase(t, selfUpdateClaudePinned("v0.14.0"))
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "v0.14.0" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("claude restored", func(t *testing.T) {
		h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
		t.Setenv("FAKE_CLAUDE_BAD_REFS", "v0.14.0")
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "v0.13.0" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("claude foreign", func(t *testing.T) {
		h := claudePinCase(t, `{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "someone/else", "ref": "v1"}}}}`)
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("claude unreadable settings", func(t *testing.T) {
		h := claudePinCase(t, "{ not json")
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("claude not installed", func(t *testing.T) {
		h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
		t.Setenv("FAKE_CLAUDE_LIST", `[]`)
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("copilot pinned", func(t *testing.T) {
		h := copilotPinCase(t, selfUpdateClaudePinned("v0.13.0"))
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "v0.14.0" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("copilot restored", func(t *testing.T) {
		h := copilotPinCase(t, selfUpdateClaudePinned("v0.13.0"))
		t.Setenv("FAKE_COPILOT_MARKETPLACE_FAIL", "network down")
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "v0.13.0" {
			t.Fatalf("refs %v", refs)
		}
	})
	t.Run("claude failed list", func(t *testing.T) {
		h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
		t.Setenv("FAKE_CLAUDE_LIST", `not-json`)
		_, out, _ := h.run("--json", "self-update")
		if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != "" {
			t.Fatalf("refs %v", refs)
		}
	})
	// A write that fails leaves the old pin in the file; a restoring write that
	// fails leaves the new one.
	for _, c := range []struct {
		name   string
		failOn int
		want   string
	}{
		{"failed write", 1, "v0.13.0"},
		{"failed restoring write", 2, "v0.14.0"},
	} {
		for _, agent := range []string{"claude", "copilot"} {
			t.Run(agent+" "+c.name, func(t *testing.T) {
				var h *selfUpdateHarness
				if agent == "claude" {
					h = claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
					t.Setenv("FAKE_CLAUDE_BAD_REFS", "v0.14.0")
				} else {
					h = copilotPinCase(t, selfUpdateClaudePinned("v0.13.0"))
					t.Setenv("FAKE_COPILOT_MARKETPLACE_FAIL", "network down")
				}
				writes := 0
				original := selfUpdateWriteSettings
				t.Cleanup(func() { selfUpdateWriteSettings = original })
				selfUpdateWriteSettings = func(path string, data []byte) error {
					writes++
					if writes == c.failOn {
						return errors.New("disk full")
					}
					return original(path, data)
				}
				_, out, _ := h.run("--json", "self-update")
				if refs := selfUpdateRefs(t, out); len(refs) != 1 || refs[0] != c.want {
					t.Fatalf("refs %v, want %s", refs, c.want)
				}
			})
		}
	}
	t.Run("check has no plugins", func(t *testing.T) {
		h := claudePinCase(t, selfUpdateClaudePinned("v0.13.0"))
		_, out, _ := h.run("--json", "self-update", "--check")
		if refs := selfUpdateRefs(t, out); len(refs) != 0 {
			t.Fatalf("refs %v", refs)
		}
	})
}

// The brief's worked example (B48): the first run and the same again, with both
// agents present.
func TestSelfUpdateWorkedExampleFirstRunAndRepeat(t *testing.T) {
	h := newSelfUpdateHarness(t)
	t.Cleanup(h.restoreExecutable)
	h.addAgents(t, "claude", "copilot")
	t.Setenv("FAKE_CLAUDE_LIST", `[{"id":"vloop@vloop","version":"0.14.0","scope":"user"}]`)
	t.Setenv("FAKE_COPILOT_LIST", `[{"name":"vloop","version":"0.14.0"}]`)
	for _, agent := range []string{"CLAUDE", "COPILOT"} {
		for _, k := range []string{"LIST_FAIL", "ADD_FAIL", "BAD_REFS", "MARKETPLACE_FAIL", "UPDATE_FAIL", "SETTINGS"} {
			t.Setenv("FAKE_"+agent+"_"+k, "")
		}
	}
	const (
		claudeBefore  = `{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.14.0"}}}}`
		copilotBefore = `{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop"}}}}`
		after         = `{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.15.0"}}}}`
	)
	h.writeClaudeSettings(t, claudeBefore)
	if err := os.MkdirAll(filepath.Dir(h.copilotSettingsFile()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.copilotSettingsFile(), []byte(copilotBefore), 0o644); err != nil {
		t.Fatal(err)
	}
	assertSettings := func() {
		t.Helper()
		if got := h.claudeSettings(t); got != after {
			t.Fatalf("claude settings:\n%s", got)
		}
		if got := h.copilotSettings(t); got != after {
			t.Fatalf("copilot settings:\n%s", got)
		}
	}

	h.build = Build{Version: "0.15.0-rc.6", Module: "v0.15.0-rc.6"}
	code, out, errOut := h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"installing vloop v0.15.0 (from v0.15.0-rc.6)…\n"+
			"installed vloop v0.15.0 at "+displaySelfUpdatePath(h.gobin)+"\n"+
			selfUpdateLeaving("v0.15.0")+
			"plugin claude: marketplace pinned to v0.15.0 (was v0.14.0)\n"+
			"plugin claude (user): updated\n"+
			"plugin copilot: marketplace pinned to v0.15.0 (was unpinned)\n"+
			"plugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t),
		"claude plugin list --json",
		"claude plugin marketplace add mvelosop/vloop@v0.15.0",
		"claude plugin update vloop@vloop --scope user",
		"copilot plugin list --json",
		"copilot plugin marketplace update vloop",
		"copilot plugin update vloop@vloop")
	assertSettings()

	// The same again, from the binary the first run installed.
	h.build = Build{Version: "0.15.0", Module: "v0.15.0"}
	if err := os.Remove(h.agentLog); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = h.run("self-update")
	assertSelfUpdateResult(t, code, out, errOut, 0,
		"vloop v0.15.0 is up to date (latest release v0.15.0)\n"+
			"plugin claude (user): updated\n"+
			"plugin copilot: updated\n"+selfUpdateClaudeNext, "")
	assertSelfUpdateCalls(t, h.agentCalls(t),
		"claude plugin list --json",
		"claude plugin marketplace update vloop",
		"claude plugin update vloop@vloop --scope user",
		"copilot plugin list --json",
		"copilot plugin marketplace update vloop",
		"copilot plugin update vloop@vloop")
	assertSettings()
}

// A settings file kept elsewhere and linked (dotfiles) stays a link, and the
// file it points at carries the pin, or its old bytes after a failed pin.
func TestSelfUpdateKeepsASymlinkedSettingsFile(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	for _, agent := range []string{"claude", "copilot"} {
		for _, fails := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s fails=%v", agent, fails), func(t *testing.T) {
				var h *selfUpdateHarness
				var link string
				if agent == "claude" {
					h = claudePinCase(t, before)
					link = h.claudeSettingsFile()
				} else {
					h = copilotPinCase(t, before)
					link = h.copilotSettingsFile()
				}
				target := filepath.Join(t.TempDir(), "dotfiles-settings.json")
				if err := os.Rename(link, target); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, link); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
				want := selfUpdateClaudePinned("v0.14.0")
				if fails {
					t.Setenv("FAKE_CLAUDE_BAD_REFS", "v0.14.0")
					t.Setenv("FAKE_COPILOT_BAD_REFS", "v0.14.0")
					want = before
				}
				code, out, errOut := h.run("self-update")
				if code != 0 || errOut != "" {
					t.Fatalf("code=%d stderr=%q", code, errOut)
				}
				if strings.Contains(out, "cannot pin") != fails {
					t.Fatalf("output: %q", out)
				}
				info, err := os.Lstat(link)
				if err != nil {
					t.Fatal(err)
				}
				if info.Mode()&os.ModeSymlink == 0 {
					t.Fatal("the link was replaced by a regular file")
				}
				got, err := os.ReadFile(target)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != want {
					t.Fatalf("linked file:\n%s\nwant:\n%s", got, want)
				}
			})
		}
	}
}

// A settings file that can be read but not written is reported as such, with
// no path from the operating system's error (C-2).
func TestSelfUpdateUnwritableSettings(t *testing.T) {
	before := selfUpdateClaudePinned("v0.13.0")
	for _, agent := range []string{"claude", "copilot"} {
		t.Run(agent, func(t *testing.T) {
			var h *selfUpdateHarness
			if agent == "claude" {
				h = claudePinCase(t, before)
			} else {
				h = copilotPinCase(t, before)
			}
			original := selfUpdateWriteSettings
			t.Cleanup(func() { selfUpdateWriteSettings = original })
			selfUpdateWriteSettings = func(path string, _ []byte) error {
				return &os.PathError{Op: "open", Path: path + ".tmp", Err: errors.New("permission denied")}
			}
			code, out, errOut := h.run("self-update")
			assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
				"! plugin "+agent+": cannot write ~/."+agent+"/settings.json: permission denied — not pinned, plugin not updated\n", "")
			assertSelfUpdateCalls(t, h.agentCalls(t), agent+" plugin list --json")
		})
	}
}

func TestSelfUpdateClaudeRegistrationM2(t *testing.T) {
	const tag = "v0.14.0"
	pinned := selfUpdateClaudePinned(tag)
	still := "! plugin claude: the marketplace is still registered at stable, not " + tag +
		" — Claude ignores it, plugin not updated; run claude plugin marketplace remove vloop, then claude plugin marketplace add mvelosop/vloop@" + tag + "\n"
	add := "claude plugin marketplace add mvelosop/vloop@" + tag

	t.Run("re-registered", func(t *testing.T) {
		h := claudePinCase(t, pinned)
		h.writeClaudeRegistration(t, "stable")
		code, out, errOut := h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
			"plugin claude: marketplace registered again at "+tag+" (was stable)\nplugin claude (user): updated\n"+selfUpdateClaudeNext, "")
		assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json", add, "claude plugin update vloop@vloop --scope user")
	})
	t.Run("add exits 0 without registering, P1.3", func(t *testing.T) {
		h := claudePinCase(t, pinned)
		h.writeClaudeRegistration(t, "stable")
		t.Setenv("FAKE_CLAUDE_NO_REGISTER", "1")
		code, out, errOut := h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+still, "")
		assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json", add)
	})
	t.Run("add exits 0 without registering, P1.4", func(t *testing.T) {
		h := claudePinCase(t, selfUpdateClaudePinned("stable"))
		h.writeClaudeRegistration(t, "stable")
		t.Setenv("FAKE_CLAUDE_NO_REGISTER", "1")
		code, out, errOut := h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+
			"plugin claude: marketplace pinned to "+tag+" (was stable)\n"+still, "")
		assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json", add)
	})
	t.Run("add fails, text and json", func(t *testing.T) {
		h := claudePinCase(t, pinned)
		h.writeClaudeRegistration(t, "stable")
		t.Setenv("FAKE_CLAUDE_ADD_FAIL", "network down")
		msg := "cannot register the marketplace at " + tag + ": network down — Claude ignores it, plugin not updated; run claude plugin marketplace add mvelosop/vloop@" + tag
		code, out, errOut := h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+"! plugin claude: "+msg+"\n", "")
		assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json", add)
		code, out, errOut = h.run("self-update", "--json")
		if code != 0 || errOut != "" || !strings.Contains(out, `"result":"failed"`) || !strings.Contains(out, `"ref":"`+tag+`"`) || !strings.Contains(out, msg) {
			t.Fatalf("json: code=%d out=%s err=%s", code, out, errOut)
		}
	})
	t.Run("still registered, json", func(t *testing.T) {
		h := claudePinCase(t, pinned)
		h.writeClaudeRegistration(t, "stable")
		t.Setenv("FAKE_CLAUDE_NO_REGISTER", "1")
		code, out, errOut := h.run("self-update", "--json")
		if code != 0 || errOut != "" || !strings.Contains(out, `"result":"failed"`) || !strings.Contains(out, "the marketplace is still registered at stable, not "+tag) {
			t.Fatalf("json: code=%d out=%s err=%s", code, out, errOut)
		}
	})
	t.Run("in step", func(t *testing.T) {
		h := claudePinCase(t, pinned)
		code, out, errOut := h.run("self-update")
		assertSelfUpdateResult(t, code, out, errOut, 0, selfUpdateUpToDate+"plugin claude (user): updated\n"+selfUpdateClaudeNext, "")
		assertSelfUpdateCalls(t, h.agentCalls(t), "claude plugin list --json",
			"claude plugin marketplace update vloop", "claude plugin update vloop@vloop --scope user")
	})
	t.Run("registration unreadable", func(t *testing.T) {
		h := claudePinCase(t, pinned)
		path := h.claudeRegistrationFile()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := h.run("self-update", "--json")
		if code != 0 || errOut != "" || strings.Contains(out, `"failed"`) {
			t.Fatalf("json: code=%d out=%s err=%s", code, out, errOut)
		}
		code, out, errOut = h.run("self-update")
		if code != 0 || errOut != "" || !strings.Contains(out, "! plugin claude: cannot read ") ||
			!strings.Contains(out, "known_marketplaces.json: ") || !strings.Contains(out, " — the registration is not checked\nplugin claude (user): updated\n") ||
			strings.Contains(out, h.home) {
			t.Fatalf("text: code=%d out=%s err=%s", code, out, errOut)
		}
	})
}
