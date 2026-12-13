package install

import (
	"bytes"
	"strings"
)

// Markers bracket vloop's section of CLAUDE.md; upgrade replaces what is
// between them.
const (
	Begin = "<!-- vloop:begin -->"
	End   = "<!-- vloop:end -->"
)

// IgnoreLine is the .gitignore line vloop's scratch space needs.
const IgnoreLine = ".vloop/tmp/"

// Section is vloop's CLAUDE.md section for version, markers included, ending
// with a newline.
func Section(version string) string {
	return Begin + `
## vloop

Sessions started by the vloop loop (plan, gate review, work, review, second review, verify) follow these rules:

1. Use repo-relative paths only, in files, logs and commit messages.
2. A work session does one task and stops; it does not start the next one.
3. Sessions never commit, set a task status or move git refs; the driver does.
4. A task is done only when its gate passes and the review passes it.
5. Halting cleanly with an account of what blocked you is a success; faking progress is the only failure.

In an interactive session you are the operator's hands: follow the operator's playbook (/vloop:operate), not these session rules. To write a brief, follow /vloop:create-brief; to review one, run /vloop:review-brief in a separate session. If /vloop:operate is not available, the vloop plugin is not loaded: say so, give the user the ways to load it (in Claude Code, claude plugin install vloop@vloop --scope project, after claude plugin marketplace add mvelosop/vloop@stable if Claude does not know the marketplace, or claude --plugin-dir "$(vloop plugin path)"; in Copilot CLI, trust this folder, since .claude/settings.json declares the plugin, or copilot plugin install vloop@vloop after copilot plugin marketplace add mvelosop/vloop#stable, or copilot --plugin-dir "$(vloop plugin path)"), and meanwhile work from vloop --help.

When the default branch has moved, the current plan — .vloop/state/state.json, .vloop/state/plan.md and .vloop/state/gates/ — is one unit, and the work branch's survives whole: never mixed with the default branch's, never replaced by it. Bring the default branch into the work branch with a merge, not a rebase, and keep those three from the work branch; /vloop:operate has the commands. The squash then carries the branch's plan to the default branch. The run records beside them (the run, journal, metrics and brief-review folders, .vloop/interventions/ and .vloop/defects/) are named for their brief, run or date and do not conflict.

Written by vloop ` + version + `. ` + "`vloop upgrade`" + ` rewrites this section, from its vloop:begin comment to its vloop:end comment, so edits here are lost; put your own rules outside it.
` + End + "\n"
}

// MergeClaudeMD returns CLAUDE.md with vloop's section: the text between the
// markers replaced when both are present, the section appended after the
// existing text when they are not, the section alone when there is no file.
// Everything outside the markers is kept byte for byte.
func MergeClaudeMD(existing []byte, exists bool, version string) []byte {
	sec := Section(version)
	if !exists {
		return []byte(sec)
	}
	s := string(existing)
	if b := strings.Index(s, Begin); b >= 0 {
		if e := strings.Index(s[b:], End); e >= 0 {
			e += b
			return []byte(s[:b] + strings.TrimSuffix(sec, "\n") + s[e+len(End):])
		}
	}
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	if s != "" {
		s += "\n"
	}
	return []byte(s + sec)
}

// LocalIgnoreLine is the .gitignore line the per-machine config file needs.
const LocalIgnoreLine = ".vloop/config.local.toml"

// MergeGitignore returns .gitignore holding IgnoreLine and LocalIgnoreLine
// once each, on lines of their own, changing nothing else.
func MergeGitignore(existing []byte) (out []byte, changed bool) {
	out = bytes.Clone(existing)
	for _, want := range []string{LocalIgnoreLine, IgnoreLine} {
		found := false
		for _, l := range strings.Split(string(out), "\n") {
			if strings.TrimSpace(l) == want {
				found = true
				break
			}
		}
		if found {
			continue
		}
		if len(out) > 0 && out[len(out)-1] != '\n' {
			out = append(out, '\n')
		}
		out = append(out, want+"\n"...)
		changed = true
	}
	if !changed {
		return existing, false
	}
	return out, true
}
