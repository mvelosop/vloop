// The B56 gate oracle (standard library only). It drives a vloop binary built
// from this checkout against fixtures it builds itself, in temporary
// directories: a home folder (HOME and USERPROFILE point at it) whose
// .claude.json holds the "projects" a case names, a git repository at
// ~/src/repo-wt initialised with vloop init, and a stub claude first on PATH
// whose every call exits 1 -- so no agent ever starts, and vloop run and
// vloop brief review always stop at their preflight.
//
// Usage: oracle <vloop binary> <repository root> <scenario>...
//
// Scenarios, from docs/briefs/B20261210-2150-b56-i220-trust-from-ancestors.loop-brief.md:
//
//   - doctor: the worked example's vloop doctor lines and the rule's edges,
//     each compared as a whole trimmed line.
//   - preflight: vloop brief review and vloop run pass the trust preflight
//     with an inherited trust (no "✗ trust" line) and refuse with ~/sr.
//   - docs: G1's verbatim texts in docs/guide/concepts.md and README.md,
//     compared with runs of whitespace collapsed.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var (
	vloopBin string
	repoRoot string
	failures []string
	current  string
)

func fail(format string, a ...any) {
	failures = append(failures, current+": "+fmt.Sprintf(format, a...))
}

var scenarios = map[string]func(){
	"doctor":    scenarioDoctor,
	"preflight": scenarioPreflight,
	"docs":      scenarioDocs,
}

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: oracle <vloop binary> <repository root> <scenario>...")
		os.Exit(1)
	}
	vloopBin, repoRoot = os.Args[1], os.Args[2]
	for _, name := range os.Args[3:] {
		run, ok := scenarios[name]
		if !ok {
			fmt.Fprintln(os.Stderr, "unknown scenario", name)
			os.Exit(1)
		}
		current = name
		run()
	}
	if len(failures) > 0 {
		for _, f := range failures {
			fmt.Fprintln(os.Stderr, "FAIL", f)
		}
		fmt.Fprintf(os.Stderr, "%d failure(s)\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("ok:", strings.Join(os.Args[3:], ", "))
}

// fixture is one home with one repository under it.
type fixture struct {
	base, home, repo, stub string
	env                    []string
}

const briefRel = "docs/briefs/B20990101-0000-gate.loop-brief.md"

// newFixture builds the home and the repository. The temporary directory is
// resolved first (macOS reaches it through /var -> /private/var), so the
// root, its resolved path, the keys and the home all agree.
func newFixture() (*fixture, error) {
	base, err := os.MkdirTemp("", "b56-gate-")
	if err != nil {
		return nil, err
	}
	if base, err = filepath.EvalSymlinks(base); err != nil {
		return nil, err
	}
	f := &fixture{base: base, home: filepath.Join(base, "home"), stub: filepath.Join(base, "bin")}
	f.repo = filepath.Join(f.home, "src", "repo-wt")
	for _, d := range []string{f.repo, f.stub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	if runtime.GOOS == "windows" {
		err = os.WriteFile(filepath.Join(f.stub, "claude.cmd"), []byte("@exit /b 1\r\n"), 0o755)
	} else {
		err = os.WriteFile(filepath.Join(f.stub, "claude"), []byte("#!/bin/sh\nexit 1\n"), 0o755)
	}
	if err != nil {
		return nil, err
	}
	for _, kv := range os.Environ() {
		k := strings.ToUpper(strings.SplitN(kv, "=", 2)[0])
		switch {
		case k == "HOME", k == "USERPROFILE", k == "PATH", k == "XDG_CONFIG_HOME",
			strings.HasPrefix(k, "VLOOP_"), strings.HasPrefix(k, "GIT_"):
			continue
		}
		f.env = append(f.env, kv)
	}
	f.env = append(f.env, "HOME="+f.home, "USERPROFILE="+f.home,
		"PATH="+f.stub+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_NOSYSTEM=1")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "gate"},
		{"config", "user.email", "gate@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		if out, err := f.git(args...); err != nil {
			return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	if code, out := f.vloop("init"); code != 0 {
		return nil, fmt.Errorf("vloop init exited %d: %s", code, out)
	}
	brief := strings.Join([]string{
		"---", "name: B20990101-0000-gate.loop-brief", "description: A gate fixture", "kind: brief",
		"status: ready", "created: 2099-01-01", "seeds: the B56 gate", "depends-on: []", "---",
		"# Brief", "", "## What it is", "", "A fixture.", "",
	}, "\n") + "\n"
	p := filepath.Join(f.repo, filepath.FromSlash(briefRel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(p, []byte(brief), 0o644); err != nil {
		return nil, err
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "fixture"}} {
		if out, err := f.git(args...); err != nil {
			return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	return f, nil
}

func (f *fixture) close() { os.RemoveAll(f.base) }

func (f *fixture) git(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", f.repo}, args...)...)
	cmd.Env = f.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// vloop runs the binary in the repository and returns its exit code and its
// stdout and stderr together.
func (f *fixture) vloop(args ...string) (int, string) {
	cmd := exec.Command(vloopBin, args...)
	cmd.Dir = f.repo
	cmd.Env = f.env
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = -1
			buf.WriteString("\n(could not run: " + err.Error() + ")")
		}
	}
	return code, buf.String()
}

// trust writes ~/.claude.json with the given projects; a nil map removes it.
func (f *fixture) trust(projects map[string]bool) error {
	p := filepath.Join(f.home, ".claude.json")
	if projects == nil {
		err := os.Remove(p)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	doc := map[string]any{}
	for k, v := range projects {
		doc[k] = map[string]any{"hasTrustDialogAccepted": v}
	}
	raw, err := json.Marshal(map[string]any{"projects": doc})
	if err != nil {
		return err
	}
	return os.WriteFile(p, raw, 0o644)
}

func lines(out string) []string {
	var r []string
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(l); t != "" {
			r = append(r, t)
		}
	}
	return r
}

var trustRow = regexp.MustCompile(`^(✓|!|✗|-) trust( |$)`)

const untrusted = "this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog"

type doctorCase struct {
	name     string
	projects func(f *fixture) map[string]bool
	want     string // the whole trust row, trimmed
	prefix   bool   // want is a prefix only (the root's spelling is not pinned)
	only     []string
}

func scenarioDoctor() {
	j := filepath.Join
	cases := []doctorCase{
		{name: "~/src trusted, repository at ~/src/repo-wt",
			projects: func(f *fixture) map[string]bool { return map[string]bool{j(f.home, "src"): true} },
			want:     "✓ trust inherited from ~/src"},
		{name: "the repository itself trusted",
			projects: func(f *fixture) map[string]bool { return map[string]bool{f.repo: true} },
			want:     "✓ trust"},
		{name: "~/src true, the repository itself false",
			projects: func(f *fixture) map[string]bool {
				return map[string]bool{j(f.home, "src"): true, f.repo: false}
			},
			want: "✓ trust inherited from ~/src"},
		{name: "~/sr trusted (a prefix not cut at a separator)",
			projects: func(f *fixture) map[string]bool { return map[string]bool{j(f.home, "sr"): true} },
			want:     "! trust " + untrusted},
		{name: "~ and ~/src trusted: the nearest is named",
			projects: func(f *fixture) map[string]bool {
				return map[string]bool{f.home: true, j(f.home, "src"): true}
			},
			want: "✓ trust inherited from ~/src"},
		{name: "~/SRC trusted (case-insensitive host)", only: []string{"darwin", "windows"},
			projects: func(f *fixture) map[string]bool { return map[string]bool{j(f.home, "SRC"): true} },
			want:     "✓ trust inherited from ~/SRC"},
		{name: "~/src/ with a trailing separator",
			projects: func(f *fixture) map[string]bool {
				return map[string]bool{j(f.home, "src") + string(filepath.Separator): true}
			},
			want: "✓ trust inherited from ~/src"},
		{name: "~/src/repo, a sibling prefix of ~/src/repo-wt",
			projects: func(f *fixture) map[string]bool { return map[string]bool{j(f.home, "src", "repo"): true} },
			want:     "! trust " + untrusted},
		{name: "the home folder trusted",
			projects: func(f *fixture) map[string]bool { return map[string]bool{f.home: true} },
			want:     "✓ trust inherited from ~"},
		{name: "the repository and ~/src both trusted: the root's own entry",
			projects: func(f *fixture) map[string]bool {
				return map[string]bool{f.repo: true, j(f.home, "src"): true}
			},
			want: "✓ trust"},
		{name: "the filesystem root trusted",
			projects: func(f *fixture) map[string]bool {
				return map[string]bool{filepath.VolumeName(f.home) + string(filepath.Separator): true}
			},
			want: "✓ trust inherited from ", prefix: true},
		{name: "~/src false only",
			projects: func(f *fixture) map[string]bool { return map[string]bool{j(f.home, "src"): false} },
			want:     "! trust " + untrusted},
		{name: "no ~/.claude.json",
			projects: func(f *fixture) map[string]bool { return nil },
			want:     "! trust " + untrusted},
	}
	f, err := newFixture()
	if err != nil {
		fail("building the fixture: %v", err)
		return
	}
	defer f.close()
	for _, c := range cases {
		if len(c.only) > 0 && !contains(c.only, runtime.GOOS) {
			continue
		}
		if err := f.trust(c.projects(f)); err != nil {
			fail("%s: writing ~/.claude.json: %v", c.name, err)
			continue
		}
		code, out := f.vloop("doctor")
		var rows []string
		for _, l := range lines(out) {
			if trustRow.MatchString(l) {
				rows = append(rows, l)
			}
		}
		if len(rows) != 1 {
			fail("%s: want one trust row, got %d (exit %d):\n%s", c.name, len(rows), code, out)
			continue
		}
		ok := rows[0] == c.want
		if c.prefix {
			ok = strings.HasPrefix(rows[0], c.want)
		}
		if !ok {
			fail("%s: trust row is %q, want %q", c.name, rows[0], c.want)
		}
	}
}

var preflightFailed = regexp.MustCompile(`^vloop: preflight failed — \d+ problem\(s\), nothing has run$`)

func scenarioPreflight() {
	f, err := newFixture()
	if err != nil {
		fail("building the fixture: %v", err)
		return
	}
	defer f.close()
	src := filepath.Join(f.home, "src")
	type pcase struct {
		name     string
		projects map[string]bool
		refused  bool
	}
	cases := []pcase{
		{"the repository itself trusted (fixture control)", map[string]bool{f.repo: true}, false},
		{"~/src trusted, repository at ~/src/repo-wt", map[string]bool{src: true}, false},
		{"~/src true, the repository itself false", map[string]bool{src: true, f.repo: false}, false},
		{"~/sr trusted", map[string]bool{filepath.Join(f.home, "sr"): true}, true},
	}
	for _, command := range [][]string{{"brief", "review", briefRel}, {"run", briefRel}} {
		label := "vloop " + strings.Join(command[:len(command)-1], " ")
		for _, c := range cases {
			if err := f.trust(c.projects); err != nil {
				fail("%s, %s: writing ~/.claude.json: %v", label, c.name, err)
				continue
			}
			code, out := f.vloop(command...)
			ls := lines(out)
			var trustLines []string
			stopped := false
			for _, l := range ls {
				if strings.HasPrefix(l, "✗ trust") {
					trustLines = append(trustLines, l)
				}
				if preflightFailed.MatchString(l) {
					stopped = true
				}
			}
			// The stub claude always fails, so the preflight always refuses:
			// the refusal line proves the trust check was reached.
			if code != 1 || !stopped {
				fail("%s, %s: want the preflight's refusal (the stub claude fails) and exit 1, got exit %d:\n%s", label, c.name, code, out)
				continue
			}
			if c.refused {
				if len(trustLines) != 1 || trustLines[0] != "✗ trust "+untrusted {
					fail("%s, %s: want the line %q, got %q:\n%s", label, c.name, "✗ trust "+untrusted, trustLines, out)
				}
			} else if len(trustLines) != 0 {
				fail("%s, %s: the trust preflight refused: %q", label, c.name, trustLines)
			}
		}
	}
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

func scenarioDocs() {
	read := func(rel string) string {
		raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			fail("reading %s: %v", rel, err)
			return ""
		}
		return collapse(string(raw))
	}
	concepts := read("docs/guide/concepts.md")
	sentence := "Workspace trust counts as Claude Code counts it: a folder is trusted when it or any folder above it is trusted in `~/.claude.json`, and the trust row then names the nearest trusted folder above (`✓ trust inherited from ~/src`)."
	if !strings.Contains(concepts, "and `self-hosting`. "+sentence) {
		if strings.Contains(concepts, sentence) {
			fail("docs/guide/concepts.md has the sentence, but not right after the one ending \"and `self-hosting`.\"")
		} else {
			fail("docs/guide/concepts.md lacks the sentence %q", sentence)
		}
	}
	readme := read("README.md")
	if want := "open the repository, or a folder above it, once with `claude` and accept the trust prompt"; !strings.Contains(readme, want) {
		fail("README.md lacks %q", want)
	}
	if old := "open the repository once with `claude` and accept the trust prompt"; strings.Contains(readme, old) {
		fail("README.md still has %q", old)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
