package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pub(dir string, args ...string) (int, string, string) {
	var o, e bytes.Buffer
	code := run(append([]string{"publish"}, args...), dir, &o, &e)
	return code, o.String(), e.String()
}

func TestPublish(t *testing.T) {
	dir, origin := prepared(t)
	stubs := os.Getenv("STUBS")
	gh := "#!/bin/sh\necho \"$*\" >>\"" + filepath.Join(stubs, "gh.log") + "\"\n" +
		"case \"$1 $2\" in \"release view\") exit 1;; esac\necho https://github.example/releases/tag/$3\n"
	if err := os.WriteFile(filepath.Join(stubs, "gh"), []byte(gh), 0o755); err != nil {
		t.Fatal(err)
	}
	goStub(t, stubs)
	for _, v := range []string{"v0.12.0", "v0.12.1-rc.1"} {
		if err := os.WriteFile(filepath.Join(stubs, "proxy-"+v), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g := func(d string, a ...string) string {
		t.Helper()
		out, err := git(d, a...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	push := func(msg string) string {
		t.Helper()
		g(dir, "add", "-A")
		g(dir, "commit", "-q", "-m", msg)
		g(dir, "push", "-q", "origin", "main")
		return g(dir, "rev-parse", "HEAD")
	}
	pj := func(v string) string { return "{\n  \"name\": \"vloop\",\n  \"version\": \"" + v + "\"\n}\n" }
	ghlog := func() string { b, _ := os.ReadFile(filepath.Join(stubs, "gh.log")); return string(b) }

	write("plugin/.claude-plugin/plugin.json", pj("0.11.0"))
	push("Add plugin")

	// Before the merge, and with a decoy whose plugin.json lacks the version:
	// refused, nothing written.
	want := "release: no release commit for v0.12.0 on origin/main — merge the release PR first\n"
	if code, _, errs := pub(dir, "v0.12.0"); code != 1 || errs != want {
		t.Fatalf("before merge: exit %d stderr %q", code, errs)
	}
	write("docs/prep.md", "x\n")
	push("Release v0.12.0 prep (#8)")
	if code, _, errs := pub(dir, "v0.12.0"); code != 1 || errs != want {
		t.Fatalf("decoy: exit %d stderr %q", code, errs)
	}
	if tags := g(origin, "tag", "--list", "v0.12.0"); tags != "" || ghlog() != "" {
		t.Fatalf("a refusal wrote: tag %q gh %q", tags, ghlog())
	}

	// The merge, with a brief, then a later commit: the tag goes on the merge.
	write("docs/briefs/B1-alpha.md", "# Brief — the alpha\n")
	write("plugin/.claude-plugin/plugin.json", pj("0.12.0"))
	g(dir, "add", "-A")
	g(dir, "commit", "-q", "-m", "Release v0.12.0 (#9)", "-m", "Vloop-Brief: B1-alpha")
	g(dir, "push", "-q", "origin", "main")
	rc := g(dir, "rev-parse", "HEAD")
	write("cmd/later.go", "package main\n")
	push("Later fix (#10)")
	main0 := g(origin, "rev-parse", "refs/heads/main")

	code, out, errs := pub(dir, "v0.12.0")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
	if !strings.HasSuffix(out, "published v0.12.0: https://github.example/releases/tag/v0.12.0\n"+
		"install: go install github.com/mvelosop/vloop/cmd/vloop@v0.12.0\n"+
		"then: vloop self-update, and vloop upgrade in each repository\n") {
		t.Errorf("stdout %q", out)
	}
	if g(origin, "rev-parse", "refs/tags/v0.12.0^{commit}") != rc {
		t.Errorf("tag is not on the release commit")
	}
	if msg := g(origin, "for-each-ref", "--format=%(contents)", "refs/tags/v0.12.0"); msg != "v0.12.0: the alpha" {
		t.Errorf("tag message %q", msg)
	}
	if g(origin, "rev-parse", "refs/heads/main") != main0 {
		t.Errorf("publish moved origin's main")
	}
	if log := ghlog(); !strings.Contains(log, "release create v0.12.0 --verify-tag --title v0.12.0 --notes ") || strings.Contains(log, "--prerelease") {
		t.Errorf("gh args %q", log)
	}

	// A pre-release whose tag exists elsewhere is refused and left as it was;
	// without the tag, it is created on the release commit with --prerelease.
	write("plugin/.claude-plugin/plugin.json", pj("0.12.1-rc.1"))
	g(dir, "add", "-A")
	g(dir, "commit", "-q", "-m", "Release v0.12.1-rc.1 (#11)")
	g(dir, "push", "-q", "origin", "main")
	rc2 := g(dir, "rev-parse", "HEAD")
	g(dir, "tag", "-a", "v0.12.1-rc.1", "-m", "elsewhere", main0)
	g(dir, "push", "-q", "origin", "v0.12.1-rc.1")
	code, _, errs = pub(dir, "v0.12.1-rc.1")
	if code != 1 || !strings.HasPrefix(errs, "release: tag v0.12.1-rc.1 points at "+main0+", not the release commit "+rc2) {
		t.Fatalf("tag elsewhere: exit %d stderr %q", code, errs)
	}
	if g(origin, "rev-parse", "refs/tags/v0.12.1-rc.1^{commit}") != main0 {
		t.Errorf("the refusal moved the tag")
	}
	g(dir, "push", "-q", "origin", ":refs/tags/v0.12.1-rc.1")
	g(dir, "tag", "-d", "v0.12.1-rc.1")
	if code, _, errs := pub(dir, "v0.12.1-rc.1"); code != 0 {
		t.Fatalf("pre-release: exit %d stderr %q", code, errs)
	}
	if g(origin, "rev-parse", "refs/tags/v0.12.1-rc.1^{commit}") != rc2 {
		t.Errorf("pre-release tag is not on the release commit")
	}
	if msg := g(origin, "for-each-ref", "--format=%(contents)", "refs/tags/v0.12.1-rc.1"); msg != "v0.12.1-rc.1" {
		t.Errorf("tag message %q", msg)
	}
	if !strings.Contains(ghlog(), "release create v0.12.1-rc.1 --verify-tag --title v0.12.1-rc.1 --notes ") ||
		!strings.Contains(ghlog(), " --prerelease") {
		t.Errorf("gh args %q", ghlog())
	}
}

// goStub puts a go on PATH (stubs is already first) that logs its argv, serves
// <module>@<v> once stubs/proxy-<v> exists, and installs a vloop reporting <v>
// (or the two lines of stubs/report) into $GOBIN.
func goStub(t *testing.T, stubs string) {
	t.Helper()
	script := `#!/bin/sh
d="` + stubs + `"
echo "$*" >>"$d/go.log"
mv=${*##* }
v=${mv##*@}
[ -f "$d/proxy-$v" ] || { echo "unknown revision $v" >&2; exit 1; }
[ "$1" = list ] && exit 0
echo "GOBIN=$GOBIN" >>"$d/go.log"
rv=${v#v}; rm=$v
if [ -f "$d/report" ]; then rv=$(sed -n 1p "$d/report"); rm=$(sed -n 2p "$d/report"); fi
mkdir -p "$GOBIN"
printf '#!/bin/sh\necho '"'"'{"version":"%s","module":"%s"}'"'"'\n' "$rv" "$rm" >"$GOBIN/vloop"
chmod +x "$GOBIN/vloop"
`
	if err := os.WriteFile(filepath.Join(stubs, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestPublishProxyAndRerun(t *testing.T) {
	proxyInterval = 10 * time.Millisecond
	dir, origin := prepared(t)
	stubs := os.Getenv("STUBS")
	goStub(t, stubs)
	gh := "#!/bin/sh\necho \"$*\" >>\"" + filepath.Join(stubs, "gh.log") + "\"\n" +
		"case \"$1 $2\" in \"release view\") [ -f \"" + filepath.Join(stubs, "released") + "\" ] && echo https://github.example/r && exit 0; exit 1;; " +
		"\"release create\") touch \"" + filepath.Join(stubs, "released") + "\";; esac\necho https://github.example/r\n"
	if err := os.WriteFile(filepath.Join(stubs, "gh"), []byte(gh), 0o755); err != nil {
		t.Fatal(err)
	}
	g := func(a ...string) string {
		t.Helper()
		out, err := git(dir, a...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	pj := "{\n  \"name\": \"vloop\",\n  \"version\": \"0.12.0\"\n}\n"
	p := filepath.Join(dir, "plugin/.claude-plugin/plugin.json")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(pj), 0o644)
	g("add", "-A")
	g("commit", "-q", "-m", "Release v0.12.0 (#1)")
	g("push", "-q", "origin", "main")
	file := func(n string) string { b, _ := os.ReadFile(filepath.Join(stubs, n)); return string(b) }

	// --dry-run writes no tag and no release, prints its steps.
	code, out, errs := pub(dir, "v0.12.0", "--dry-run")
	if code != 0 || errs != "" || !strings.Contains(out, "tag: would tag") || strings.Contains(file("go.log"), "install") {
		t.Fatalf("dry run: exit %d out %q err %q", code, out, errs)
	}
	if g("ls-remote", "--tags", "origin", "v0.12.0") != "" || strings.Contains(file("gh.log"), "release create") {
		t.Fatalf("dry run wrote")
	}

	// The proxy does not serve the version: refused, tag and release kept.
	code, _, errs = pub(dir, "v0.12.0", "--wait", "50ms")
	if code != 1 || errs != "release: the module proxy does not serve v0.12.0 after 50ms\n" {
		t.Fatalf("proxy: exit %d stderr %q", code, errs)
	}
	if !strings.Contains(file("go.log"), "list -m github.com/mvelosop/vloop@v0.12.0") || strings.Contains(file("go.log"), "install") {
		t.Fatalf("go.log %q", file("go.log"))
	}
	if g("ls-remote", "--tags", "origin", "v0.12.0") == "" {
		t.Fatalf("tag not pushed before the install check")
	}

	// Served, but the binary reports another version.
	os.WriteFile(filepath.Join(stubs, "proxy-v0.12.0"), nil, 0o644)
	os.WriteFile(filepath.Join(stubs, "report"), []byte("0.11.0\nv0.11.0\n"), 0o644)
	code, out, errs = pub(dir, "v0.12.0")
	if code != 1 || !strings.Contains(errs, "release: go install github.com/mvelosop/vloop/cmd/vloop@v0.12.0 reports version 0.11.0, module v0.11.0") {
		t.Fatalf("mismatch: exit %d stderr %q", code, errs)
	}
	if !strings.Contains(out, "tag: already done") || !strings.Contains(out, "release: already done") {
		t.Errorf("re-run stdout %q", out)
	}
	gobin := ""
	for _, l := range strings.Split(file("go.log"), "\n") {
		if strings.HasPrefix(l, "GOBIN=") {
			gobin = strings.TrimPrefix(l, "GOBIN=")
		}
	}
	if gobin == "" || strings.HasPrefix(gobin, dir) {
		t.Errorf("GOBIN %q is empty or inside the repository", gobin)
	}

	// Fixed, then fully done: only the install check runs again.
	os.Remove(filepath.Join(stubs, "report"))
	for i := 0; i < 2; i++ {
		code, out, errs = pub(dir, "v0.12.0")
		if code != 0 || errs != "" || !strings.Contains(out, "published v0.12.0: https://github.example/r\n") ||
			!strings.Contains(out, "tag: already done") || !strings.Contains(out, "release: already done") {
			t.Fatalf("run %d: exit %d out %q err %q", i, code, out, errs)
		}
	}
	if n := strings.Count(file("gh.log"), "release create"); n != 1 {
		t.Errorf("release created %d times", n)
	}
	_ = origin
}

// stableFixture is a prepared repository with gh and go stubs that serve every
// version asked of it through release.
type stableFixture struct {
	t                  *testing.T
	dir, origin, stubs string
}

func newStableFixture(t *testing.T) *stableFixture {
	t.Helper()
	proxyInterval = 10 * time.Millisecond
	dir, origin := prepared(t)
	f := &stableFixture{t: t, dir: dir, origin: origin, stubs: os.Getenv("STUBS")}
	goStub(t, f.stubs)
	gh := "#!/bin/sh\ncase \"$1 $2\" in \"release view\") exit 1;; esac\necho https://github.example/releases/tag/$3\n"
	if err := os.WriteFile(filepath.Join(f.stubs, "gh"), []byte(gh), 0o755); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *stableFixture) git(d string, a ...string) string {
	f.t.Helper()
	out, err := git(d, a...)
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

// release pushes a release commit for v to main and has the proxy serve v.
func (f *stableFixture) release(v string) string {
	f.t.Helper()
	p := filepath.Join(f.dir, pluginJSON)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	pj := "{\n  \"name\": \"vloop\",\n  \"version\": \"" + strings.TrimPrefix(v, "v") + "\"\n}\n"
	if err := os.WriteFile(p, []byte(pj), 0o644); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.stubs, "proxy-"+v), nil, 0o644); err != nil {
		f.t.Fatal(err)
	}
	f.git(f.dir, "add", "-A")
	f.git(f.dir, "commit", "-q", "-m", "Release "+v)
	f.git(f.dir, "push", "-q", "origin", "main")
	return f.git(f.dir, "rev-parse", "HEAD")
}

// stable is where stable is on origin, "" when there is none.
func (f *stableFixture) stable() string {
	f.t.Helper()
	return f.git(f.origin, "for-each-ref", "--format=%(objectname)", "refs/heads/stable")
}

func (f *stableFixture) published(v, line, at string) {
	f.t.Helper()
	code, out, errs := pub(f.dir, v)
	want := "\n" + line + "\n" +
		"published " + v + ": https://github.example/releases/tag/" + v + "\n" +
		"install: go install github.com/mvelosop/vloop/cmd/vloop@" + v + "\n" +
		"then: vloop self-update, and vloop upgrade in each repository\n"
	if code != 0 || errs != "" || !strings.HasSuffix(out, want) || strings.Count(out, "stable:") != 1 {
		f.t.Fatalf("publish %s: exit %d stdout %q stderr %q; want %q", v, code, out, errs, line)
	}
	if got := f.stable(); got != at {
		f.t.Fatalf("publish %s: stable at %q, want %q", v, got, at)
	}
}

// failed publishes v, expects one release: line holding want and no published
// line, and stable still at at.
func (f *stableFixture) failed(v, want, at string) {
	f.t.Helper()
	code, out, errs := pub(f.dir, v)
	if code != 1 || !strings.HasPrefix(errs, "release: ") || strings.Count(errs, "\n") != 1 ||
		!strings.Contains(errs, want) || strings.Contains(out, "published ") || strings.Contains(out, "stable:") {
		f.t.Fatalf("publish %s: exit %d stdout %q stderr %q; want %q", v, code, out, errs, want)
	}
	if got := f.stable(); got != at {
		f.t.Fatalf("publish %s: stable at %q, want %q", v, got, at)
	}
}

func (f *stableFixture) dryRun(v, line string) {
	f.t.Helper()
	before := state(f.t, f.dir, f.origin)
	code, out, errs := pub(f.dir, v, "--dry-run")
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	n := len(lines)
	if code != 0 || errs != "" || n < 3 || !strings.HasPrefix(lines[n-3], "install: would go install ") ||
		lines[n-2] != line || lines[n-1] != "dry run: nothing written" {
		f.t.Fatalf("dry run %s: exit %d stdout %q stderr %q", v, code, out, errs)
	}
	if after := state(f.t, f.dir, f.origin); after != before {
		f.t.Errorf("dry run %s wrote:\n%s\n---\n%s", v, before, after)
	}
}

func TestPublishStable(t *testing.T) {
	f := newStableFixture(t)

	f.release("v0.2.0-rc.1")
	f.dryRun("v0.2.0-rc.1", "stable: not moved, v0.2.0-rc.1 is a candidate")
	f.published("v0.2.0-rc.1", "stable: not moved, v0.2.0-rc.1 is a candidate", "")

	r2 := f.release("v0.2.0")
	f.release("v0.2.1-rc.1") // main is past the release commit
	f.dryRun("v0.2.0", "stable: would move to v0.2.0")

	// A release that does not install never reaches stable.
	report := filepath.Join(f.stubs, "report")
	if err := os.WriteFile(report, []byte("9.9.9\nv9.9.9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.failed("v0.2.0", "reports version 9.9.9", "")
	if err := os.Remove(report); err != nil {
		t.Fatal(err)
	}
	f.published("v0.2.0", "stable: created at v0.2.0", r2)
	f.published("v0.2.0", "stable: already done", r2)

	// The push fails; publishing again finishes the step.
	r3 := f.release("v0.3.0")
	f.git(f.origin, "config", "receive.hideRefs", "refs/heads/stable")
	f.failed("v0.3.0", "release: git push: ", r2)
	f.git(f.origin, "config", "--unset", "receive.hideRefs")
	f.published("v0.3.0", "stable: moved to v0.3.0", r3)
	f.published("v0.2.0", "stable: kept, it is already past v0.2.0", r3)

	// A commit outside main that only origin has.
	other := filepath.Join(t.TempDir(), "other")
	f.git(f.dir, "clone", "-q", f.origin, other)
	f.git(other, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "Aside")
	aside := f.git(other, "rev-parse", "HEAD")
	f.git(other, "push", "-q", "origin", "HEAD:refs/heads/stable")
	if _, err := git(f.dir, "cat-file", "-e", aside); err == nil {
		t.Fatal("the fixture: the commit is already local")
	}
	f.release("v0.4.0")
	f.failed("v0.4.0", "release: stable is not an ancestor of v0.4.0 — move it by hand, then publish again\n", aside)

	// A candidate does not look at it.
	f.release("v0.5.0-rc.1")
	f.published("v0.5.0-rc.1", "stable: not moved, v0.5.0-rc.1 is a candidate", aside)
}

// Neither a candidate nor a dry run reads stable: both succeed when every git
// command that names it fails.
func TestPublishStableNotRead(t *testing.T) {
	f := newStableFixture(t)
	f.release("v0.2.0")
	f.release("v0.3.0-rc.1")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	stub := "#!/bin/sh\ncase \"$*\" in *refs/heads/stable*) echo planted >&2; exit 128;; esac\nexec \"" + real + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(f.stubs, "git"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	f.dryRun("v0.2.0", "stable: would move to v0.2.0")
	f.dryRun("v0.3.0-rc.1", "stable: not moved, v0.3.0-rc.1 is a candidate")
	code, out, errs := pub(f.dir, "v0.3.0-rc.1")
	if code != 0 || errs != "" || !strings.Contains(out, "\nstable: not moved, v0.3.0-rc.1 is a candidate\npublished ") {
		t.Errorf("candidate: exit %d stdout %q stderr %q", code, out, errs)
	}
}

// A git failure while reading stable or testing ancestry is reported: it is
// neither an absent branch nor `not an ancestor`.
func TestPublishStableGitFailure(t *testing.T) {
	f := newStableFixture(t)
	r2 := f.release("v0.2.0")
	f.published("v0.2.0", "stable: created at v0.2.0", r2)
	f.release("v0.3.0")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for sub, args := range map[string]string{
		"ls-remote":  "ls-remote origin refs/heads/stable",
		"fetch":      "fetch --quiet --no-tags origin refs/heads/stable",
		"merge-base": "merge-base --is-ancestor",
	} {
		stub := "#!/bin/sh\ncase \"$*\" in *\"" + args + "\"*) echo planted >&2; exit 128;; esac\nexec \"" + real + "\" \"$@\"\n"
		p := filepath.Join(f.stubs, "git")
		if err := os.WriteFile(p, []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
		code, out, errs := pub(f.dir, "v0.3.0")
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
		if code != 1 || errs != "release: git "+sub+": planted\n" || strings.Contains(out, "published ") {
			t.Errorf("%s fails: exit %d stdout %q stderr %q", sub, code, out, errs)
		}
		if got := f.stable(); got != r2 {
			t.Errorf("%s fails: stable at %q, want %q", sub, got, r2)
		}
	}
}
