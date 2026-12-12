package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// B57 R1, end to end with stub agents: vloop run puts Claude's vloop
// registration back after every Claude session that moves it, and leaves a
// Copilot session alone.

const b57Before = "mvelosop/vloop@v0.15.0-rc.11"

// b57Registration writes the registration the stub sessions will move.
func (r *runRepo) b57Registration(ref string) string {
	r.t.Helper()
	file := filepath.Join(r.home, ".claude", "plugins", "known_marketplaces.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		r.t.Fatal(err)
	}
	body := `{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"` + ref + `"}}}` + "\n"
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
	return file
}

const b57Move = `printf '{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"stable"}}}\n' > "$CLAUDE_CONFIG_DIR/plugins/known_marketplaces.json"
`

func TestB57RunRestoresAfterEveryClaudeSession(t *testing.T) {
	t.Parallel()
	r := newRunRepo(t)
	file := r.b57Registration("v0.15.0-rc.11")
	r.scripted(twoTasks(t), defaultScript+b57Move)
	res := r.vloop("run", runBrief)
	wantExit(t, res, 0)

	log, err := os.ReadFile(filepath.Join(r.runFolder(), "run.log"))
	if err != nil {
		t.Fatal(err)
	}
	var phases []string
	for _, l := range strings.Split(string(log), "\n") {
		if i := strings.Index(l, "marketplace: restored Claude's vloop registration to "+b57Before+" after the "); i >= 0 {
			rest := l[i+len("marketplace: restored Claude's vloop registration to "+b57Before+" after the "):]
			phase, tail, _ := strings.Cut(rest, " session moved it to ")
			if tail != "mvelosop/vloop@stable" {
				t.Errorf("line %q names %q as the moved entry", l, tail)
			}
			phases = append(phases, phase)
		} else if strings.Contains(l, "marketplace:") {
			t.Errorf("unexpected marketplace line %q", l)
		}
	}
	want := "plan,gate-review,work,review,work,review,verify"
	if got := strings.Join(phases, ","); got != want {
		t.Errorf("restored after sessions %q, want %q", got, want)
	}
	if n := r.sessions(); n != len(phases) {
		t.Errorf("%d sessions but %d restored lines", n, len(phases))
	}
	if strings.Contains(res.out, "marketplace:") {
		t.Errorf("a marketplace line went to standard output:\n%s", res.out)
	}
	if b, _ := os.ReadFile(file); !strings.Contains(string(b), `"ref":"v0.15.0-rc.11"`) {
		t.Errorf("registration after the run: %s", b)
	}
}

func TestB57RunLeavesCopilotSessionsAlone(t *testing.T) {
	t.Parallel()
	r := newRunRepo(t)
	file := r.b57Registration("v0.15.0-rc.11")
	var cfg strings.Builder
	for _, p := range []string{"plan", "work", "review", "second-review", "gate-review", "verify", "review-brief"} {
		cfg.WriteString("agent." + p + " = \"copilot\"\nmodel." + p + " = \"gpt-6.1-terra\"\n")
	}
	cfg.WriteString("run.verify = \"false\"\n\n" + runCheckConfig)
	r.write(".vloop/config.toml", cfg.String())
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "copilot config")
	r.copilotScript(b57Move)
	res := r.exec(binPath, r.env("GH_TOKEN=test-token"), "run", runBrief)

	if b, _ := os.ReadFile(filepath.Join(r.stub, "copilot.log")); !strings.Contains(string(b), "arg /vloop:plan") {
		t.Fatalf("no copilot plan session ran:\n%s%s", res.out, res.err)
	}
	if strings.Contains(r.outputs(res), "marketplace:") {
		t.Errorf("a marketplace line for a Copilot session:\n%s", r.outputs(res))
	}
	if _, err := os.Stat(filepath.Join(r.stub, "marketplace-add.log")); err == nil {
		t.Error("the stub claude's marketplace add was called")
	}
	// The Copilot session moved the registration and nothing put it back.
	if b, _ := os.ReadFile(file); !strings.Contains(string(b), `"ref":"stable"`) {
		t.Errorf("registration after the run: %s", b)
	}
}
