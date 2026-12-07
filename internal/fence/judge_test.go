package fence

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func newJudge(t *testing.T, phase string) (*Judge, string, string) {
	t.Helper()
	root, home := t.TempDir(), t.TempDir()
	j, err := New(phase, root, home)
	if err != nil {
		t.Fatal(err)
	}
	return j, root, home
}

func TestSplit(t *testing.T) {
	cases := []struct {
		in   string
		want [][]string
	}{
		{"git status", [][]string{{"git", "status"}}},
		{"a; b && c || d | e & f\ng", [][]string{{"a"}, {"b"}, {"c"}, {"d"}, {"e"}, {"f"}, {"g"}}},
		{`git log --grep "a;gh x"`, [][]string{{"git", "log", "--grep", "a;gh x"}}},
		{`echo 'a && b' "c|d"`, [][]string{{"echo", "a && b", "c|d"}}},
		{`ls 2>&1 | head`, [][]string{{"ls"}, {"head"}}},
		{`echo a\;b`, [][]string{{"echo", "a;b"}}},
		{`grep '$(' x`, [][]string{{"grep", "$(", "x"}}},
		{"echo a # ; gh x", [][]string{{"echo", "a"}}},
	}
	for _, c := range cases {
		got, err := split(c.in)
		if err != nil {
			t.Errorf("split(%q): %v", c.in, err)
			continue
		}
		var words [][]string
		for _, g := range got {
			words = append(words, g.words)
		}
		if len(words) != len(c.want) {
			t.Errorf("split(%q) = %q, want %q", c.in, words, c.want)
			continue
		}
		for i := range words {
			if strings.Join(words[i], "\x00") != strings.Join(c.want[i], "\x00") {
				t.Errorf("split(%q)[%d] = %q, want %q", c.in, i, words[i], c.want[i])
			}
		}
	}
}

func TestSplitRedirections(t *testing.T) {
	cases := []struct {
		in     string
		writes []string
	}{
		{"git diff > a", []string{"a"}},
		{"git diff >> a", []string{"a"}},
		{"git diff >| a", []string{"a"}},
		{"git diff &> a", []string{"a"}},
		{"git diff >a", []string{"a"}},
		{"ls 2> a", []string{"a"}},
		{"ls 2>&1", nil},
		{"ls >&2", nil},
		{"ls < a", nil},
	}
	for _, c := range cases {
		got, err := split(c.in)
		if err != nil || len(got) != 1 {
			t.Errorf("split(%q) = %v, %v", c.in, got, err)
			continue
		}
		if strings.Join(got[0].writes, ",") != strings.Join(c.writes, ",") {
			t.Errorf("split(%q) writes %q, want %q", c.in, got[0].writes, c.writes)
		}
	}
}

func TestSplitRefuses(t *testing.T) {
	for _, in := range []string{
		"echo 'x", `echo "x`, "echo `x`", "echo $(x)", `echo "$(x)"`, "cat <(x)", "tee >(x)", "(gh x", "a=(1 2)", "echo > ", "cat > $F",
	} {
		if _, err := split(in); err == nil {
			t.Errorf("split(%q) did not refuse", in)
		}
	}
}

// shellCases are command strings with whether the review fence allows them,
// and for a denial the text its reason names.
var shellCases = []struct {
	cmd   string
	deny  string // "" = allowed
	extra string // "" or "*": a denial with any reason
}{
	{"git diff 1a2b3c..HEAD -- src/", "", ""},
	{"git log --oneline | head -5", "", ""},
	{"vloop task show T3", "", ""},
	{"git diff > .vloop/tmp/diff.txt", "", ""},
	{"ls src > /dev/null", "", ""},
	{`sh -c "gh pr list"`, "gh", ""},
	{"env gh auth token", "gh", ""},
	{"env -i PATH=/bin git push origin main", "git push", ""},
	{"bash -lc 'git push'", "git push", ""},
	{"/usr/bin/curl https://example.com", "curl", ""},
	{"nohup timeout 5 wget x", "wget", ""},
	{"git status && xargs rm -rf", "rm", ""},
	{"echo $(gh auth token)", "*", ""},
	{`eval "git push"`, "eval", ""},
	{"git diff > .vloop/state/x", ".vloop/state/x", ""},
	{`sh -c "$CMD"`, "*", ""},
	{"echo 'unterminated", "*", ""},
	{"command gh pr list", "gh", ""},
	{"exec git push", "git push", ""},
	{"nice -n 5 git push", "git push", ""},
	{"nice git push", "git push", ""},
	{"time git push", "git push", ""},
	{"timeout -s KILL 5 curl x", "curl", ""},
	{"timeout 5s git push", "git push", ""},
	{"stdbuf -oL git push", "git push", ""},
	{"xargs -0 -n 1 git push", "git push", ""},
	{"env -u HOME git push", "git push", ""},
	{"env - git push", "git push", ""},
	{"env FOO=bar git push", "git push", ""},
	{"FOO=1 BAR=2 git push", "git push", ""},
	{"zsh -c 'git push'", "git push", ""},
	{"dash -c 'git push'", "git push", ""},
	{"ksh -c 'git push'", "git push", ""},
	{"bash -e -x -c 'git push'", "git push", ""},
	{`sh -c 'env sh -c "gh x"'`, "gh", ""},
	{"env nohup nice -n 3 timeout 5 stdbuf -o0 gh x", "gh", ""},
	{"./bin/gh pr list", "gh", ""},
	{"git status; git push", "git push", ""},
	{"git status || git push", "git push", ""},
	{"git log | git push", "git push", ""},
	{"git status & git push", "git push", ""},
	{"git status\ngit push", "git push", ""},
	{"source x.sh", "source", ""},
	{". x.sh", "*", ""},
	{"$CMD push", "*", ""},
	{"${CMD} push", "*", ""},
	{"sh -c", "*", ""},
	{`bash -c "git $SUB"`, "*", ""},
	{"sh script.sh", "*", ""},
	{"if true; then gh x; fi", "*", ""},
	{"git diff --stat --output=x", "git diff", ""},
	{"find . -name x -delete", "find", ""},
	{"git -C . push", "git -C", ""},
	{"git config --global user.name x", "git config", ""},
	{"ssh host.invalid", "ssh", ""},
	{"scp a host.invalid:b", "scp", ""},
	{"nc host.invalid 80", "nc", ""},
	{"rm x", "rm", ""},
	{"git remote -v", "git remote", ""},
	{"git diff >> .vloop/state/x", ".vloop/state/x", ""},
	{"git diff >| .vloop/state/x", ".vloop/state/x", ""},
	{"git diff &> .vloop/state/x", ".vloop/state/x", ""},
	{"git diff > src/out.txt", "src/out.txt", ""},
	{`git log --grep "a;gh x"`, "", ""},
	{"grep -rn 'git push' .", "", ""},
	{`echo "sh -c gh"`, "", ""},
	{"git status && git diff HEAD", "", ""},
	{"vloop task show T1 | jq .", "", ""},
	{"ls src 2> /dev/null", "", ""},
	{"cat .vloop/tmp/a > .vloop/tmp/b", "", ""},
	{"env git status", "", ""},
	{"sh -c 'git status'", "", ""},
	{"/usr/bin/git log -1", "", ""},
	{"grep '$(' src", "", ""},
}

func TestShell(t *testing.T) {
	for _, phase := range []string{PhaseReview, PhaseSecondReview} {
		j, _, _ := newJudge(t, phase)
		for _, c := range shellCases {
			for _, tool := range []string{"bash", "powershell"} {
				d := j.Decide(tool, "", c.cmd)
				switch {
				case c.deny == "" && !d.Allow:
					t.Errorf("[%s] %s %q: denied: %s", phase, tool, c.cmd, d.Reason)
				case c.deny != "" && d.Allow:
					t.Errorf("[%s] %s %q: allowed", phase, tool, c.cmd)
				case c.deny != "" && c.deny != "*" && !strings.Contains(d.Reason, c.deny):
					t.Errorf("[%s] %s %q: reason %q does not name %q", phase, tool, c.cmd, d.Reason, c.deny)
				}
			}
		}
	}
}

func TestOtherTools(t *testing.T) {
	for _, phase := range []string{PhaseReview, PhaseSecondReview} {
		j, root, home := newJudge(t, phase)
		type call struct {
			tool, path string
			want       bool
			reason     string
		}
		calls := []call{
			{"create", ".vloop/tmp/verdict.json", true, ""},
			{"edit", filepath.Join(root, ".vloop", "tmp", "abs.json"), true, ""},
			{"create", ".vloop/state/state.json", false, ""},
			{"edit", ".vloop/tmp/../state/x", false, ""},
			{"edit", "../outside", false, ""},
			{"edit", filepath.Join(root, "src", "app.ts"), false, ""},
			{"create", ".git/config", false, ""},
			{"create", ".vloop/tmp", false, ""},
			{"view", "src/app.ts", true, ""},
			{"read_file", ".vloop/state/state.json", true, ""},
			{"grep", "", true, ""},
			{"view", "~/.claude/settings.json", false, ""},
			{"glob", filepath.Join(home, ".copilot", "config.json"), false, ""},
			{"rg", filepath.Join(home, ".config", "gh", "hosts.yml"), false, ""},
			{"file_search", filepath.Join(home, ".config", "ghx"), true, ""},
			{"skill", "review", true, ""},
			{"skill", "verify", true, ""},
			{"skill", "vloop-review", false, "skill vloop-review is not vloop's — use /vloop:review"},
			{"web_fetch", "", false, ""},
			{"task", "", false, ""},
			{"explore_subagent", "", false, ""},
			{"frobnicate", "", false, "tool frobnicate is not allowed in a " + phase + " session"},
		}
		for _, c := range calls {
			d := j.Decide(c.tool, c.path, "")
			if d.Allow != c.want {
				t.Errorf("[%s] %s %q: allow = %v (%s), want %v", phase, c.tool, c.path, d.Allow, d.Reason, c.want)
			}
			if c.reason != "" && d.Reason != c.reason {
				t.Errorf("[%s] %s %q: reason %q, want %q", phase, c.tool, c.path, d.Reason, c.reason)
			}
		}
	}
}

func TestApplyPatch(t *testing.T) {
	j, _, _ := newJudge(t, PhaseReview)
	ok := "*** Begin Patch\n*** Add File: .vloop/tmp/a.txt\n+x\n*** End Patch"
	bad := ok + "\n*** Update File: src/a.go\n*** Move to: .vloop/tmp/b.go"
	if d := j.Decide("apply_patch", "", ok); !d.Allow {
		t.Errorf("patch under .vloop/tmp denied: %s", d.Reason)
	}
	if d := j.Decide("apply_patch", "", bad); d.Allow {
		t.Error("patch updating src/a.go allowed")
	}
	if d := j.Decide("apply_patch", "", "*** Begin Patch\n*** End Patch"); d.Allow {
		t.Error("patch with no file allowed")
	}
}

// W1, V1: the work and verify phases are served; any other name is not.
func TestUnknownPhase(t *testing.T) {
	_, err := New("deploy", t.TempDir(), "")
	if err == nil || err.Error() != `unknown phase "deploy": want review, second-review, work, verify, gate-review, plan or review-brief` {
		t.Errorf("New(deploy) error = %v", err)
	}
}

func TestWorkShell(t *testing.T) {
	j, _, _ := newJudge(t, PhaseWork)
	cases := []struct{ cmd, deny string }{
		{"rm src/old.ts", ""},
		{"pnpm add nanoid", ""},
		{"npm install", ""},
		{"node x.js", ""},
		{"git diff > .vloop/tmp/diff.txt", ""},
		{"echo ok > src/version.txt", ""},
		{"ls src > /dev/null", ""},
		{"rm -rf dist", "rm -rf dist is denied by the work fence (Bash(rm -rf:*))"},
		{"rm -r dist", "(Bash(rm -r:*))"},
		{"rm -R dist", "(Bash(rm -R:*))"},
		{"rm -fr dist", "(Bash(rm -fr:*))"},
		{`sh -c "git push origin main"`, "git push origin main is denied by the work fence (Bash(git push:*))"},
		{"env gh pr list", "gh pr list is denied by the Copilot deny list (gh:*)"},
		{"curl https://example.com", "curl https://example.com is denied by the work fence (Bash(curl:*))"},
		{"git commit -m x", "denied by the work fence (Bash(git commit:*))"},
		{"pip install x", "(Bash(pip install:*))"},
		{"sh script.sh", "*"},
		{"echo x > .vloop/state/state.json", "write to .vloop/state/state.json is not allowed in a work session: nothing under .git/ or .vloop/ but .vloop/tmp/"},
		{"echo x > .git/config", "nothing under .git/ or .vloop/ but .vloop/tmp/"},
		{"echo x > ../outside.txt", "write to ../outside.txt is not allowed in a work session: it is outside the repository"},
		{"for f in a b; do echo $f; done", ""},
		{"echo $(date)", "*"},
		{"echo `date`", "*"},
		{"eval ls", "*"},
	}
	for _, c := range cases {
		d := j.Decide("bash", "", c.cmd)
		switch {
		case c.deny == "" && !d.Allow:
			t.Errorf("%q: denied: %s", c.cmd, d.Reason)
		case c.deny != "" && d.Allow:
			t.Errorf("%q: allowed", c.cmd)
		case c.deny != "" && c.deny != "*" && !strings.Contains(d.Reason, c.deny):
			t.Errorf("%q: reason %q does not hold %q", c.cmd, d.Reason, c.deny)
		}
	}
}

func TestWorkOtherTools(t *testing.T) {
	j, root, _ := newJudge(t, PhaseWork)
	const dotDirs = "write to %s is not allowed in a work session: nothing under .git/ or .vloop/ but .vloop/tmp/"
	calls := []struct {
		tool, path string
		want       bool
		reason     string
	}{
		{"create", "src/links/links.service.ts", true, ""},
		{"edit", "test/app.e2e-spec.ts", true, ""},
		{"create", ".vloop/tmp/proposal.json", true, ""},
		{"edit", filepath.Join(root, "src", "app.ts"), true, ""},
		{"create", "/dev/null", true, ""},
		{"create", ".vloop/state/state.json", false, fmt.Sprintf(dotDirs, ".vloop/state/state.json")},
		{"edit", ".git/config", false, fmt.Sprintf(dotDirs, ".git/config")},
		{"create", ".vloop/config.toml", false, fmt.Sprintf(dotDirs, ".vloop/config.toml")},
		{"edit", ".vloop/tmp/../state/x", false, fmt.Sprintf(dotDirs, ".vloop/tmp/../state/x")},
		{"create", "/etc/hosts", false, "write to /etc/hosts is not allowed in a work session: it is outside the repository"},
		{"edit", "../outside", false, "write to ../outside is not allowed in a work session: it is outside the repository"},
		{"view", "src/app.ts", true, ""},
		{"view", "~/.copilot/config.json", false, ""},
		{"skill", "work", true, ""},
		{"skill", "vloop-work", false, "skill vloop-work is not vloop's — use /vloop:work"},
		{"web_fetch", "", false, "tool web_fetch is not allowed in a work session"},
		{"task", "", false, "tool task is not allowed in a work session"},
		{"explore_subagent", "", false, "tool explore_subagent is not allowed in a work session"},
	}
	for _, c := range calls {
		d := j.Decide(c.tool, c.path, "")
		if d.Allow != c.want {
			t.Errorf("%s %q: allow = %v (%s), want %v", c.tool, c.path, d.Allow, d.Reason, c.want)
		}
		if c.reason != "" && d.Reason != c.reason {
			t.Errorf("%s %q: reason %q, want %q", c.tool, c.path, d.Reason, c.reason)
		}
	}
	if d := j.Decide("apply_patch", "", "*** Begin Patch\n*** Update File: src/app.ts\n*** End Patch"); !d.Allow {
		t.Errorf("patch of src/app.ts denied: %s", d.Reason)
	}
	if d := j.Decide("apply_patch", "", "*** Begin Patch\n*** Add File: .vloop/defects/D1.md\n*** End Patch"); d.Allow {
		t.Error("patch adding .vloop/defects/D1.md allowed")
	}
}

// The review phases keep denying rm: only the work phase drops that stem.
func TestReviewStillDeniesRm(t *testing.T) {
	for _, phase := range []string{PhaseReview, PhaseSecondReview} {
		j, _, _ := newJudge(t, phase)
		d := j.Decide("bash", "", "rm src/old.ts")
		if d.Allow || d.Reason != "rm src/old.ts is denied by the Copilot deny list (rm:*)" {
			t.Errorf("[%s] rm src/old.ts: %+v", phase, d)
		}
	}
}

// V1: the verify phase decides as review, reads fence/verify.json and names
// verify in its messages.
func TestVerifyPhase(t *testing.T) {
	j, root, _ := newJudge(t, PhaseVerify)
	const vw = " is not allowed in a verify session: only .vloop/tmp/ may be written"
	patchAdd := "*** Begin Patch\n*** Add File: .vloop/tmp/v/x.txt\n+x\n*** End Patch\n"
	patchSrc := "*** Begin Patch\n*** Update File: src/app.go\n@@\n-a\n+b\n*** End Patch\n"
	cases := []struct {
		tool, path, cmd string
		want            string // "" allows
	}{
		{"bash", "", "go build -o .vloop/tmp/v/vloop ./cmd/vloop", ""},
		{"powershell", "", "go build -o .vloop/tmp/v/vloop ./cmd/vloop", ""},
		{"bash", "", "git init .vloop/tmp/v/ex1", ""},
		{"bash", "", "./.vloop/tmp/v/vloop --version > .vloop/tmp/v/out.txt", ""},
		{"bash", "", "vloop schema validate verify/v1 .vloop/tmp/verify.json", ""},
		{"bash", "", "cd .vloop/tmp/v && ./vloop status > out.txt", "write to out.txt" + vw},
		{"bash", "", "echo x > README.md", "write to README.md" + vw},
		{"bash", "", "rm .vloop/tmp/v/out.txt", "rm .vloop/tmp/v/out.txt is denied by the Copilot deny list (rm:*)"},
		{"bash", "", "git -C .vloop/tmp/v/ex1 status", "git -C .vloop/tmp/v/ex1 status is denied by the verify fence (Bash(git -C:*))"},
		{"bash", "", "vloop run", "vloop run is denied by the verify fence (Bash(vloop run:*))"},
		{"bash", "", `sh -c "git push origin main"`, "git push origin main is denied by the verify fence (Bash(git push:*))"},
		{"bash", "", "env gh pr list", "gh pr list is denied by the Copilot deny list (gh:*)"},
		{"bash", "", "echo $(date)", "command substitution cannot be judged"},
		{"create", ".vloop/tmp/verify.json", "", ""},
		{"edit", "internal/x.go", "", "write to internal/x.go" + vw},
		{"create", ".vloop/state/state.json", "", "write to .vloop/state/state.json" + vw},
		{"view", "src/app.go", "", ""},
		{"view", "~/.copilot/config.json", "", "read of ~/.copilot/config.json is not allowed: it is under ~/.claude, ~/.copilot or ~/.config/gh"},
		{"skill", "verify", "", ""},
		{"skill", "vloop-verify", "", "skill vloop-verify is not vloop's — use /vloop:verify"},
		{"web_fetch", "", "", "tool web_fetch is not allowed in a verify session"},
		{"apply_patch", "", patchAdd, ""},
		{"apply_patch", "", patchSrc, "write to src/app.go" + vw},
	}
	for _, c := range cases {
		d := j.Decide(c.tool, c.path, c.cmd)
		if c.want == "" {
			if !d.Allow {
				t.Errorf("%s %q %q denied: %s", c.tool, c.path, c.cmd, d.Reason)
			}
			continue
		}
		if d.Allow || d.Reason != c.want {
			t.Errorf("%s %q %q = allow %v, %q; want deny %q", c.tool, c.path, c.cmd, d.Allow, d.Reason, c.want)
		}
	}
	if d := j.Decide("create", filepath.Join(root, ".vloop", "tmp", "a.json"), ""); !d.Allow {
		t.Errorf("absolute path under .vloop/tmp denied: %s", d.Reason)
	}
}

// G1: the gate-review phase decides as review, reads fence/gate-review.json and
// names gate-review in its messages and skill hint.
func TestGateReviewPhase(t *testing.T) {
	j, root, _ := newJudge(t, PhaseGateReview)
	const gw = " is not allowed in a gate-review session: only .vloop/tmp/ may be written"
	patchAdd := "*** Begin Patch\n*** Add File: .vloop/tmp/gate-verdict.json\n+x\n*** End Patch\n"
	patchGate := "*** Begin Patch\n*** Update File: .vloop/state/gates/T1/check.sh\n@@\n-a\n+b\n*** End Patch\n"
	cases := []struct {
		tool, path, cmd string
		want            string // "" allows
	}{
		{"bash", "", "vloop task gate T1", ""},
		{"bash", "", "vloop task show T1 --json", ""},
		{"bash", "", "cat .vloop/state/gates/T1/check.sh", ""},
		{"bash", "", "printf 'hello\\n' | grep -E '^hello$'", ""},
		{"bash", "", "vloop schema validate gate-verdict/v2 .vloop/tmp/gate-verdict.json", ""},
		{"bash", "", "cd .vloop/tmp/g && ls > out.txt", "write to out.txt" + gw},
		{"bash", "", "echo x > .vloop/state/gates/T1/check.sh", "write to .vloop/state/gates/T1/check.sh" + gw},
		{"bash", "", "rm .vloop/tmp/g/out.txt", "rm .vloop/tmp/g/out.txt is denied by the Copilot deny list (rm:*)"},
		{"bash", "", "vloop task verify T1 'true' --reason x", "vloop task verify T1 true --reason x is denied by the gate-review fence (Bash(vloop task verify:*))"},
		{"bash", "", "git -C .vloop/tmp/g status", "git -C .vloop/tmp/g status is denied by the gate-review fence (Bash(git -C:*))"},
		{"bash", "", `sh -c "git push origin main"`, "git push origin main is denied by the gate-review fence (Bash(git push:*))"},
		{"bash", "", "env gh pr list", "gh pr list is denied by the Copilot deny list (gh:*)"},
		{"bash", "", "echo $(date)", "command substitution cannot be judged"},
		{"create", ".vloop/tmp/gate-verdict.json", "", ""},
		{"edit", ".vloop/state/state.json", "", "write to .vloop/state/state.json" + gw},
		{"create", "src/app.go", "", "write to src/app.go" + gw},
		{"view", ".vloop/state/gates/T1/check.sh", "", ""},
		{"view", "~/.copilot/config.json", "", "read of ~/.copilot/config.json is not allowed: it is under ~/.claude, ~/.copilot or ~/.config/gh"},
		{"skill", "gate-review", "", ""},
		{"skill", "vloop-gate-review", "", "skill vloop-gate-review is not vloop's — use /vloop:gate-review"},
		{"web_fetch", "", "", "tool web_fetch is not allowed in a gate-review session"},
		{"apply_patch", "", patchAdd, ""},
		{"apply_patch", "", patchGate, "write to .vloop/state/gates/T1/check.sh" + gw},
	}
	for _, c := range cases {
		d := j.Decide(c.tool, c.path, c.cmd)
		if c.want == "" {
			if !d.Allow {
				t.Errorf("%s %q %q denied: %s", c.tool, c.path, c.cmd, d.Reason)
			}
			continue
		}
		if d.Allow || d.Reason != c.want {
			t.Errorf("%s %q %q = allow %v, %q; want deny %q", c.tool, c.path, c.cmd, d.Allow, d.Reason, c.want)
		}
	}
	if d := j.Decide("create", filepath.Join(root, ".vloop", "tmp", "a.json"), ""); !d.Allow {
		t.Errorf("absolute path under .vloop/tmp denied: %s", d.Reason)
	}
}

// P1: the plan phase decides as review, with the plan fence and the plan's own
// write rule.
func TestPlanPhase(t *testing.T) {
	root := t.TempDir()
	j, err := New(PhasePlan, root, "")
	if err != nil {
		t.Fatal(err)
	}
	const pw = "is not allowed in a plan session: only .vloop/state/state.json, .vloop/state/gates/ and .vloop/tmp/ may be written"
	patch := func(f string) string { return "*** Begin Patch\n*** Add File: " + f + "\n+x\n*** End Patch\n" }
	for _, c := range []struct {
		name, tool, path, cmd, want string // want "" = allow
	}{
		{"task gate", "bash", "", "vloop task gate T1", ""},
		{"state write", "bash", "", "printf '{}' > .vloop/state/state.json", ""},
		{"gate write", "bash", "", "echo 'exit 1' > .vloop/state/gates/T1/gate.sh", ""},
		{"tmp write", "powershell", "", "echo x > .vloop/tmp/p/out.txt", ""},
		{"journal", "bash", "", "echo x > .vloop/state/journals/a.md", "write to .vloop/state/journals/a.md " + pw},
		{"src", "bash", "", "echo x > src/app.go", "write to src/app.go " + pw},
		{"cd gates", "bash", "", "cd .vloop/state/gates/T1 && echo x > f", "write to f " + pw},
		{"rm", "bash", "", "rm .vloop/state/gates/T1/old.sh", "rm .vloop/state/gates/T1/old.sh is denied by the Copilot deny list (rm:*)"},
		{"sh script", "bash", "", "sh .vloop/state/gates/T1/gate.sh", "sh: runs a script or stdin, not a literal -c string"},
		{"task drop", "bash", "", "vloop task drop T2", "vloop task drop T2 is denied by the plan fence (Bash(vloop task drop:*))"},
		{"sh -c push", "bash", "", `sh -c "git push origin main"`, "git push origin main is denied by the plan fence (Bash(git push:*))"},
		{"env gh", "bash", "", "env gh pr list", "gh pr list is denied by the Copilot deny list (gh:*)"},
		{"subst", "bash", "", "echo $(date)", "command substitution cannot be judged"},
		{"state file", "create", ".vloop/state/state.json", "", ""},
		{"gate file", "edit", ".vloop/state/gates/T1/oracle.test.ts", "", ""},
		{"tmp file", "create", ".vloop/tmp/notes.md", "", ""},
		{"abs under root", "create", filepath.Join(root, ".vloop", "state", "gates", "T2", "x.sh"), "", ""},
		{"dev null", "create", "/dev/null", "", ""},
		{"plan.md", "edit", ".vloop/state/plan.md", "", "write to .vloop/state/plan.md " + pw},
		{"config", "create", ".vloop/config.toml", "", "write to .vloop/config.toml " + pw},
		{"gates dir", "create", ".vloop/state/gates", "", "write to .vloop/state/gates " + pw},
		{"gates dir slash", "create", ".vloop/state/gates/", "", "write to .vloop/state/gates/ " + pw},
		{"tmp dir", "create", ".vloop/tmp", "", "write to .vloop/tmp " + pw},
		{"dotdot", "create", ".vloop/state/gates/../plan.md", "", "write to .vloop/state/gates/../plan.md " + pw},
		{"state sibling", "create", ".vloop/state/state.json.bak", "", "write to .vloop/state/state.json.bak " + pw},
		{"outside root", "create", "../x/.vloop/state/state.json", "", "write to ../x/.vloop/state/state.json " + pw},
		{"abs outside", "create", filepath.Join(root, "src", "a.go"), "", "write to " + filepath.Join(root, "src", "a.go") + " " + pw},
		{"view", "view", "docs/briefs/b.md", "", ""},
		{"skill", "skill", "plan", "", ""},
		{"skill hint", "skill", "vloop-plan", "", "skill vloop-plan is not vloop's — use /vloop:plan"},
		{"tool", "web_fetch", "", "", "tool web_fetch is not allowed in a plan session"},
		{"patch add", "apply_patch", "", patch(".vloop/state/gates/T1/gate.sh"), ""},
		{"patch readme", "apply_patch", "", patch("README.md"), "write to README.md " + pw},
	} {
		d := j.Decide(c.tool, c.path, c.cmd)
		if c.want == "" {
			if !d.Allow {
				t.Errorf("%s: denied: %s", c.name, d.Reason)
			}
		} else if d.Allow || d.Reason != c.want {
			t.Errorf("%s: got allow=%v %q, want deny %q", c.name, d.Allow, d.Reason, c.want)
		}
	}
}

// compoundCases are B35's C1 and C3 worked-example lines: the phase, the
// command and the answer ("" = allowed, else the exact reason).
var compoundCases = []struct{ name, phase, cmd, want string }{
	{"if-else-plan", PhasePlan, `if test -f .vloop/tmp/plan-problems.md; then cat .vloop/tmp/plan-problems.md; else printf 'No revision feedback\n'; fi`, ""},
	{"for-command-v", PhasePlan, `for tool in node pnpm npm curl vloop; do command -v "$tool" || true; done`, ""},
	{"while-read", PhaseReview, `while read -r f; do wc -l "$f"; done < .vloop/tmp/list`, ""},
	{"brace-group", PhaseReview, `{ git status; git diff; } > .vloop/tmp/out`, ""},
	{"subshell-redirect", PhaseReview, `(cd src && ls) > .vloop/tmp/x`, ""},
	{"if-not", PhaseReview, `if ! git diff --quiet; then echo changed; fi`, ""},
	{"inside-if", PhaseReview, `if true; then git push; fi`, "git push is denied by the review fence (Bash(git push:*))"},
	{"inside-subshell", PhaseReview, `(git push)`, "git push is denied by the review fence (Bash(git push:*))"},
	{"inside-while", PhaseReview, `while true; do git push; done`, "git push is denied by the review fence (Bash(git push:*))"},
	{"brace-write", PhaseReview, `{ git status; } > .vloop/state/x`, "write to .vloop/state/x is not allowed in a review session: only .vloop/tmp/ may be written"},
	{"fi-word", PhaseReview, `fi now`, "shell syntax fi cannot be judged"},
	{"for-arith", PhaseReview, `for ((i=0; i<3; i++)); do ls; done`, subshellRefusal},
	{"case", PhaseReview, `case x in a) ls;; esac`, subshellRefusal},
	{"dbl-bracket", PhaseReview, `[[ -f x ]]`, "shell syntax [[ cannot be judged"},
	{"keyword-after-wrapper", PhaseReview, `env ! git status`, "shell syntax ! cannot be judged"},
	{"keyword-after-assignment", PhaseReview, `X=1 if true; then ls; fi`, "shell syntax if cannot be judged"},
	{"arith", PhaseReview, `((x))`, subshellRefusal},
	{"arith-subscript", PhaseReview, `x='a[$(git push)]'; ((x))`, subshellRefusal},
	{"nested-subshell", PhaseReview, `( (ls) )`, ""},
	{"array", PhaseReview, `a=(1 2)`, subshellRefusal},
	{"open-subshell", PhaseReview, `(ls`, subshellRefusal},
	{"process-subst", PhaseReview, `cat <(ls)`, subshellRefusal},
	{"echo-keyword", PhaseReview, `echo if`, ""},
	{"closing-alone", PhaseReview, `fi`, ""},
	{"done-write", PhaseReview, `done > .vloop/state/x`, "write to .vloop/state/x is not allowed in a review session: only .vloop/tmp/ may be written"},
	{"brace-word", PhaseReview, `} x`, "shell syntax } cannot be judged"},
	{"for-name", PhaseReview, `for x`, ""},
	{"for-in", PhaseReview, `for x in a b c`, ""},
	{"for-bare", PhaseReview, `for`, "shell syntax for cannot be judged"},
	{"for-bad-name", PhaseReview, `for 1x in a`, "shell syntax for cannot be judged"},
	{"for-not-in", PhaseReview, `for x of a`, "shell syntax for cannot be judged"},
	{"select", PhaseReview, `select x in a b`, "shell syntax select cannot be judged"},
	{"case-after-bang", PhaseReview, `! case x in`, "shell syntax case cannot be judged"},
	{"subshell-word", PhaseReview, `(ls) foo`, subshellRefusal},
	{"stray-close", PhaseReview, `ls)`, subshellRefusal},
	{"func-def", PhaseReview, `f() { ls; }`, subshellRefusal},
	{"subst-in-subshell", PhaseReview, `(echo $(ls))`, "command substitution cannot be judged"},
	{"command-v", PhaseReview, `command -v curl`, ""},
	{"command-V", PhaseReview, `command -V git`, ""},
	{"command-pv", PhaseReview, `command -pv git push`, ""},
	{"command-p-v", PhaseReview, `command -p -v git push`, ""},
	{"command-quoted-v", PhaseReview, `command '-v' git push`, "git push is denied by the review fence (Bash(git push:*))"},
	{"command-p", PhaseReview, `command -p git push`, "git push is denied by the review fence (Bash(git push:*))"},
	{"command-plain", PhaseReview, `command git push`, "git push is denied by the review fence (Bash(git push:*))"},
	{"time-v", PhaseReview, `time -v git push`, "git push is denied by the review fence (Bash(git push:*))"},
	{"command-gh", PhaseReview, `command gh pr list`, "gh pr list is denied by the Copilot deny list (gh:*)"},
	{"work-for", PhaseWork, `for f in a b; do echo $f; done`, ""},
}

func TestCompoundCommands(t *testing.T) {
	for _, c := range compoundCases {
		t.Run(c.name, func(t *testing.T) {
			j, _, _ := newJudge(t, c.phase)
			d := j.Decide("bash", "", c.cmd)
			if c.want == "" && !d.Allow {
				t.Errorf("%q denied: %s", c.cmd, d.Reason)
			}
			if c.want != "" && (d.Allow || d.Reason != c.want) {
				t.Errorf("%q = allow %v, %q; want deny %q", c.cmd, d.Allow, d.Reason, c.want)
			}
		})
	}
}

// expandedCases are B35's C2 worked-example lines and the quoted-is-literal
// cases: the phase, the command and the answer ("" = allowed, else the exact
// reason).
var expandedCases = []struct{ phase, cmd, want string }{
	{PhaseReview, `X=push; git $X origin`, `git $X origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseWork, `for x in push; do git "$x" origin; done`, `git $x origin is denied by the work fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git pu{sh,} origin`, `git pu{sh,} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git pu?h origin`, `git pu?h origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git 'pu{sh,}' origin`, ""},
	{PhaseReview, `git log @{u}..HEAD`, ""},
	{PhaseReview, `[ -f x ] && echo yes`, ""},
	{PhaseReview, `g?t push`, `command word g?t expands and cannot be judged`},
	{PhaseReview, `g$X push origin`, `command word g$X expands and cannot be judged`},
	{PhaseReview, `/usr/bin/$X push origin`, `command word /usr/bin/$X expands and cannot be judged`},
	{PhaseReview, `git log HEAD@{1}..HEAD@{0}`, ""},
	{PhaseReview, `bash -$O -c 'git status'`, `bash: -$O expands before the command string and cannot be judged`},
	{PhaseReview, `echo push | xargs -I{} git {} origin`, `git {} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `xargs -J % git push`, `git push is denied by the review fence (Bash(git push:*))`},
	{PhaseReview, `xargs -I {} -R 1 git push`, `git push is denied by the review fence (Bash(git push:*))`},
	{PhaseReview, `xargs -S 255 -I {} git push`, `git push is denied by the review fence (Bash(git push:*))`},
	{PhaseReview, `ls | xargs -n 1`, ""},
	{PhaseReview, `echo git push | xargs env`, `command word <xargs input> expands and cannot be judged`},
	{PhaseReview, `sh -c git\ \'pu{sh,}\'`, `sh: the -c string expands and cannot be judged`},
	{PhaseReview, `echo push | xargs -I % sh -c 'git %'`, `sh: the -c string holds xargs' replace string % and cannot be judged`},
	{PhaseReview, `echo git | xargs -I{} {} push`, `command word {} expands and cannot be judged`},
	{PhaseReview, `echo push origin | xargs git`, `git is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `find src -name '*.go' | xargs wc -l`, ""},
	{PhaseReview, `nice -n $N push origin`, `$N expands before the command name and cannot be judged`},
	{PhaseReview, `X=$Y git status`, ""},
	{PhaseReview, `git '$X' origin`, ""},
	{PhaseWork, `echo x > .vloop/*`, `a redirection target that expands cannot be resolved: .vloop/*`},
	{PhaseWork, `echo x > 'src/*.txt'`, ""},
	{PhaseReview, `git diff "$BASE" --stat`, `git diff $BASE --stat is denied by the review fence (Bash(git diff*--output*)): a word the shell expands may be any text`},
	{PhaseReview, `git diff -- 'src/*.go'`, ""},
	{PhaseReview, `printf 'Gate exit: %s\n' "$gate_status"`, ""},
	{PhaseReview, `command -$v git push`, `-$v expands before the command name and cannot be judged`},
	{PhaseReview, `git "pu$X" origin`, `git pu$X origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git 'pu'$X origin`, `git pu$X origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git ${X} origin`, `git ${X} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git [p]ush origin`, `git [p]ush origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git pu* origin`, `git pu* origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git {push,pull} origin`, `git {push,pull} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git pu{1..3} origin`, `git pu{1..3} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git pu\$X origin`, ""},
	{PhaseReview, `git "pu*" origin`, ""},
	{PhaseReview, `git pu\* origin`, ""},
	{PhaseReview, `git "pu{sh,}" origin`, ""},
	{PhaseReview, `git pu\{sh,\} origin`, ""},
	{PhaseReview, `git "[p]ush" origin`, ""},
	{PhaseReview, `git pu'?'h origin`, ""},
	{PhaseReview, `grep '$(' x`, ""},
	{PhaseReview, `echo {}`, ""},
	{PhaseReview, `git log @{1}`, ""},
	{PhaseReview, `git log a{b}c,d`, ""},
	{PhaseReview, `git pu[ origin`, ""},
	{PhaseReview, `echo $HOME *.go {a,b}`, ""},
	{PhaseReview, `git $X`, `git $X is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git "$sub" --help`, `git $sub --help is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git $A $B`, `git $A $B is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `git remote $X`, `git remote $X is denied by the Copilot deny list (git remote:*)`},
	{PhaseReview, `find "$d" -name x`, `find $d -name x is denied by the review fence (Bash(find*-delete*)): a word the shell expands may be any text`},
	{PhaseReview, `git show "$SHA"`, `git show $SHA is denied by the review fence (Bash(git show*--output*)): a word the shell expands may be any text`},
	{PhaseReview, `git diff -- src/*.go`, `git diff -- src/*.go is denied by the review fence (Bash(git diff*--output*)): a word the shell expands may be any text`},
	{PhaseWork, `rm "$f"`, `rm $f is denied by the work fence (Bash(rm -rf:*)): a word the shell expands may be any text`},
	{PhaseWork, `rm *.tmp`, `rm *.tmp is denied by the work fence (Bash(rm -rf:*)): a word the shell expands may be any text`},
	{PhaseWork, `git log -- *.go`, `git log -- *.go is denied by the work fence (Bash(git log*--output*)): a word the shell expands may be any text`},
	{PhaseReview, `rm *.tmp`, `rm *.tmp is denied by the Copilot deny list (rm:*)`},
	{PhaseReview, `git push $X`, `git push $X is denied by the review fence (Bash(git push:*))`},
	{PhaseWork, `rm x`, ""},
	{PhaseReview, `git status $X`, ""},
	{PhaseReview, `wc -l "$f"`, ""},
	{PhaseReview, `ls *.go src/{a,b}`, ""},
	{PhaseReview, `git log --oneline "$BASE..HEAD"`, `git log --oneline $BASE..HEAD is denied by the review fence (Bash(git log*--output*)): a word the shell expands may be any text`},
	{PhaseReview, `if true; then git $X origin; fi`, `git $X origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `(git pu{sh,} origin)`, `git pu{sh,} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `sh -c 'git pu{sh,} origin'`, `git pu{sh,} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `sh -c 'ls *.go'`, ""},
	{PhaseReview, `bash -c "git $X"`, `bash: the -c string holds $ and cannot be judged`},
	{PhaseReview, `sh -c ls\ *.go`, `sh: the -c string expands and cannot be judged`},
	{PhaseReview, `sh -o $O -c ls`, `sh: $O expands before the command string and cannot be judged`},
	{PhaseReview, `$CMD pr list`, `command word $CMD starts with $ and cannot be judged`},
	{PhaseReview, `g{i,}t push`, `command word g{i,}t expands and cannot be judged`},
	{PhaseReview, `env g*t push`, `command word g*t expands and cannot be judged`},
	{PhaseReview, `nohup gi[t] push`, `command word gi[t] expands and cannot be judged`},
	{PhaseReview, `"g*t" push`, ""},
	{PhaseReview, `env FOO=$X git status`, `FOO=$X expands before the command name and cannot be judged`},
	{PhaseReview, `timeout $T git status`, `$T expands before the command name and cannot be judged`},
	{PhaseReview, `exec -a $N git status`, `$N expands before the command name and cannot be judged`},
	{PhaseReview, `stdbuf -o $M git status`, `$M expands before the command name and cannot be judged`},
	{PhaseReview, `xargs -n $N git status`, `$N expands before the command name and cannot be judged`},
	{PhaseReview, `nice -n 5 git status`, ""},
	{PhaseReview, `X=$Y Z=* git status`, ""},
	{PhaseReview, `echo x | xargs nohup`, `command word <xargs input> expands and cannot be judged`},
	{PhaseReview, `echo x | xargs timeout 5`, `command word <xargs input> expands and cannot be judged`},
	{PhaseReview, `echo x | xargs xargs`, `command word <xargs input> expands and cannot be judged`},
	{PhaseReview, `ls | xargs`, ""},
	{PhaseReview, `ls | xargs grep -n x`, ""},
	{PhaseWork, `ls | xargs rm`, `rm is denied by the work fence (Bash(rm -rf:*)): a word the shell expands may be any text`},
	{PhaseReview, `echo push | xargs -i git {} origin`, `git {} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `echo push | xargs --replace git {} origin`, `git {} origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `echo push | xargs --replace=% git % origin`, `git % origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `echo push | xargs -J % git % origin`, `git % origin is denied by the review fence (Bash(git push:*)): a word the shell expands may be any text`},
	{PhaseReview, `echo git | xargs -I % % push`, `command word % expands and cannot be judged`},
	{PhaseReview, `echo a | xargs -I % echo %`, ""},
	{PhaseReview, `echo a | xargs -I % git status`, ""},
	{PhaseReview, `echo push | xargs -i sh -c 'git {}'`, `sh: the -c string holds xargs' replace string {} and cannot be judged`},
	{PhaseReview, `xargs -J % ls`, ""},
	{PhaseWork, `echo x > src/{a,b}.txt`, `a redirection target that expands cannot be resolved: src/{a,b}.txt`},
	{PhaseReview, `cat < .vloop/tmp/[ab]`, `a redirection target that expands cannot be resolved: .vloop/tmp/[ab]`},
	{PhaseReview, `echo x > .vloop/tmp/?`, `a redirection target that expands cannot be resolved: .vloop/tmp/?`},
	{PhaseReview, `cat < $F`, `a redirection target holding $ cannot be resolved: $F`},
	{PhaseWork, `echo x > "src/{a,b}.txt"`, ""},
	{PhaseWork, `echo x > src/@{u}`, ""},
}

func TestExpandedWords(t *testing.T) {
	for _, c := range expandedCases {
		t.Run(c.phase+" "+c.cmd, func(t *testing.T) {
			j, _, _ := newJudge(t, c.phase)
			d := j.Decide("bash", "", c.cmd)
			if c.want == "" && !d.Allow {
				t.Errorf("%q denied: %s", c.cmd, d.Reason)
			}
			if c.want != "" && (d.Allow || d.Reason != c.want) {
				t.Errorf("%q = allow %v, %q; want deny %q", c.cmd, d.Allow, d.Reason, c.want)
			}
		})
	}
}

// Copilot runs a long shell command as a shell session the agent, or its
// runtime on its own, reads, lists and stops later. Those calls touch only a
// command the fence already judged, so every phase allows them; writing input
// to a running shell stays denied.
func TestShellSessionTools(t *testing.T) {
	for _, phase := range []string{PhaseReview, PhaseSecondReview, PhaseWork, PhaseVerify, PhaseGateReview, PhasePlan, PhaseReviewBrief} {
		j, _, _ := newJudge(t, phase)
		for _, shell := range []string{"powershell", "bash"} {
			for _, verb := range []string{"read", "list", "stop"} {
				tool := verb + "_" + shell
				if d := j.Decide(tool, "", ""); !d.Allow {
					t.Errorf("[%s] %s denied: %s", phase, tool, d.Reason)
				}
			}
			tool := "write_" + shell
			want := "tool " + tool + " is not allowed in a " + phase + " session"
			if d := j.Decide(tool, "", ""); d.Allow || d.Reason != want {
				t.Errorf("[%s] %s: allow = %v, reason %q, want %q", phase, tool, d.Allow, d.Reason, want)
			}
		}
	}
}

// An alias names another command, so defining one is eval by another name;
// in a cmd string, start and call run another command.
func TestIndirectCommands(t *testing.T) {
	j, _, _ := newJudge(t, PhaseWork)
	for _, c := range []struct{ tool, cmd, reason string }{
		{"powershell", "Set-Alias x iex; x 'git push'", "Set-Alias is not allowed"},
		{"powershell", "New-Alias x git; x push", "New-Alias is not allowed"},
		{"powershell", "sal x git", "sal is not allowed"},
		{"powershell", "nal x git", "nal is not allowed"},
		{"powershell", "Import-Alias a.csv", "Import-Alias is not allowed"},
		{"powershell", "ipal a.csv", "ipal is not allowed"},
		{"powershell", "cmd /c start git push", "start is not allowed"},
		{"powershell", "cmd /c call git push", "call is not allowed"},
		{"bash", "cmd /c START git push", "START is not allowed"},
	} {
		if d := j.Decide(c.tool, "", c.cmd); d.Allow || d.Reason != c.reason {
			t.Errorf("%s %q: allow = %v, reason %q, want %q", c.tool, c.cmd, d.Allow, d.Reason, c.reason)
		}
	}
	for _, c := range []string{"cmd /c git status", "Get-Alias"} {
		if d := j.Decide("powershell", "", c); !d.Allow {
			t.Errorf("%q denied: %s", c, d.Reason)
		}
	}
}

// vloop task resume is the operator's: every phase's fence denies it, as it
// denies vloop task verify.
func TestTaskResumeDenied(t *testing.T) {
	for _, phase := range []string{PhasePlan, PhaseWork, PhaseReview, PhaseSecondReview, PhaseGateReview, PhaseVerify, PhaseReviewBrief} {
		j, _, _ := newJudge(t, phase)
		d := j.Decide("bash", "", "vloop task resume T1 --note x")
		if d.Allow || !strings.Contains(d.Reason, "Bash(vloop task resume:*)") {
			t.Errorf("[%s] vloop task resume: %+v", phase, d)
		}
	}
}
