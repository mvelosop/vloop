package driver

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/mvelosop/vloop/internal/marketplace"
	"github.com/mvelosop/vloop/internal/state"
)

// restoreTimeout is how long the restoring `claude plugin marketplace add` may
// run before it and what it started are stopped.
var restoreTimeout = 60 * time.Second

// registrationGuard keeps what Claude's registration of the vloop marketplace
// was before a Claude session, so that a session that moved it (a headless
// session rewrites it to stable, anthropics/claude-code#116220) can be undone.
type registrationGuard struct {
	file   string
	before marketplace.Source
}

// guardRegistration reads the registration before a session, from the
// environment the session gets. The result is nil when there is nothing to
// restore: no file, no entry, another source, no ref, or an unreadable file.
func (r *Runner) guardRegistration() *registrationGuard {
	file, ok := marketplace.RegistrationPath(r.env())
	if !ok {
		return nil
	}
	before, err := marketplace.Read(file, "")
	if err != nil || !before.Exists || !before.IsVloopGithub() || before.Ref == "" {
		return nil
	}
	return &registrationGuard{file: file, before: before}
}

func registrationShown(s marketplace.Source, err error) string {
	switch {
	case err != nil:
		return "unreadable"
	case !s.Exists:
		return "not registered"
	}
	return s.Named()
}

// restore puts the registration back after the session of phase when the
// session moved it, with the session's claude command (binary, environment,
// working folder), and says what it did through say.
func (g *registrationGuard) restore(session *exec.Cmd, phase string, say func(string)) {
	after, err := marketplace.Read(g.file, "")
	if err == nil && after.Exists && after.Matches(g.before) {
		return
	}
	moved := registrationShown(after, err)
	target := marketplace.Repo + "@" + g.before.Ref

	cmd := exec.Command(session.Args[0], "plugin", "marketplace", "add", target)
	cmd.Dir, cmd.Env = session.Dir, session.Env
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	timedOut, runErr := state.RunGroup(cmd, restoreTimeout)

	reason := ""
	switch {
	case timedOut:
		reason = fmt.Sprintf("timed out after %ds", int(restoreTimeout/time.Second))
	case runErr != nil:
		if reason = lastLine(out.String()); reason == "" {
			reason = runErr.Error()
		}
	default:
		again, err := marketplace.Read(g.file, "")
		if err == nil && again.Exists && again.Matches(g.before) {
			say(fmt.Sprintf("marketplace: restored Claude's vloop registration to %s after the %s session moved it to %s", target, phase, moved))
			return
		}
		reason = "still registered as " + registrationShown(again, err)
	}
	say(fmt.Sprintf("warning: marketplace: cannot restore Claude's vloop registration to %s: %s — run claude plugin marketplace add %s", target, reason, target))
}

// lastLine is the last non-empty line of s.
func lastLine(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if lines[i] != "" {
			return lines[i]
		}
	}
	return ""
}

// say writes one line of the registration guard: to Notice when set (a brief
// review has no run log), else to the run log.
func (r *Runner) say(line string) {
	if r.Notice != nil {
		fmt.Fprintln(r.Notice, r.Mask(line))
		return
	}
	r.Logf("%s", line)
}
