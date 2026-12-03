# Plan — B20261203-2210-b48-i179-plugin-follows-binary

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/5 done** · iteration 0

**Brief:** `docs/briefs/B20261203-2210-b48-i179-plugin-follows-binary.loop-brief.md` · **Updated:** 2026-12-03T22:43:27Z

## Progress

- [ ] **T1** — Pin the Claude vloop marketplace to the tag of the vloop self-update leaves running
- [ ] **T2** — Pin the Copilot vloop marketplace the same way, with its new marketplace update
- [ ] **T3** — Drop the --version plugin warning and report each agent's ref in --json and the schema
- [ ] **T4** — Rewrite the guides: self-update pins each agent's marketplace, so the plugins follow the binary
- [ ] **T5** — Close: every gate at once and the worked example line by line

## Tasks

### T1 — Pin the Claude vloop marketplace to the tag of the vloop self-update leaves running

`pending` · depends on: none

vloop self-update updates the Claude plugin from wherever the user's vloop marketplace points, so a marketplace pinned by hand to v0.14.0 left the plugin at 0.14.0 under a v0.15.0-rc.6 binary. This task makes self-update read Claude's user settings, move the vloop entry's ref to the tag (the target S1 installed, else the running module version) and re-add the marketplace at that tag before the per-installation updates, restoring the file exactly when the add fails. It also isolates every self-update test from the real user settings, which T2 and T3 build on.

**Acceptance**

- For an agent whose vloop plugin B44's discovery found, self-update reads the Claude user settings file: $CLAUDE_CONFIG_DIR/settings.json when CLAUDE_CONFIG_DIR is set, else ~/.claude/settings.json. An agent without the plugin is untouched: no settings read, no call after plugin list.
- A missing file or no extraKnownMarketplaces.vloop entry is `undeclared`; an entry without ref is `unpinned`; otherwise the old pin is the entry's ref.
- A file that is not valid JSON or cannot be read prints `! plugin claude: cannot read <file>: <reason> — not pinned, plugin not updated` (&lt;file&gt; with the home directory as ~), result `failed`, message `<reason>`, and nothing else runs for claude; the file is unchanged.
- A source that is not {source: github, repo: mvelosop/vloop} (a directory, a URL, a fork) prints `! plugin claude: the vloop marketplace is not github mvelosop/vloop — not pinned`, writes nothing, then runs exactly B44's steps: claude plugin marketplace update vloop, then the updates.
- Already at the tag: no settings write, no pin line, claude plugin marketplace update vloop, then the updates, as B44.
- Otherwise, when an entry exists its ref is set to the tag; when there is none nothing is written. Then `claude plugin marketplace add mvelosop/vloop@<tag>` runs; on success `plugin claude: marketplace pinned to <tag> (was <old>)` is printed before that agent's updated lines, and each installation is updated as B44. The pin happens once, however many installations there are.
- The add fails when undeclared: nothing restored; `! plugin claude: cannot pin the marketplace to <tag>: <line> — left undeclared`, then B44's steps (marketplace update, the updates); &lt;line&gt; is the add's last line of output.
- The add fails when an entry existed: the file is written back byte for byte as read, `claude plugin marketplace add mvelosop/vloop@<old>` runs (`claude plugin marketplace add mvelosop/vloop` for unpinned), no plugin update runs, and the line is `! plugin claude: cannot pin the marketplace to <tag>: <line> — left at <old>, plugin not updated`; if the restoring add fails with &lt;line2&gt; the line ends `… — left at <old>, plugin not updated; and restoring <old> failed: <line2>; run claude plugin marketplace add mvelosop/vloop@<old> by hand` (without @&lt;old&gt; for unpinned). Result `failed`, message `<line>`.
- When ref exists only its value changes, in place: every other byte of the file is kept. When the entry has no ref, the member "ref": "&lt;tag&gt;" is added last in the source object and every other key and value keeps its order. The file is written whole, to a temporary file in the same directory then renamed, never left half-written.
- Violations the review must rule against: any write to the settings other than the vloop entry's ref; an entry created or removed by vloop writing the file (when undeclared only the agent's add creates it); marketplace remove called in any form; a plugin updated after its pin failed with an entry present; a settings file left changed after a failed pin; any changed message other than the new P1 lines.
- A plugin failure never changes the exit code (B44); --check still runs no agent command.
- The shared self-update harness in internal/cli/selfupdate_test.go sets HOME, USERPROFILE and CLAUDE_CONFIG_DIR to the test's temporary directory for every self-update test, B44's included, and cmd/vloop/b44_selfupdate_e2e_test.go also sets CLAUDE_CONFIG_DIR into its temporary home (its cleanEnv clears HOME and USERPROFILE but not CLAUDE_CONFIG_DIR); no test reads or writes the real user settings, reaches the network or runs the real claude.
- Committed Go tests in internal/cli/selfupdate_test.go cover each case above (pinned, already at the tag, unpinned, undeclared, the failed add with and without an entry, the failed restore, the unreadable file, the foreign source), asserting the printed lines, the logged claude calls and the settings bytes; B44's Go fake claude is extended to log its calls, to handle marketplace add as the brief's table measures, and to fail a named call on request. A task that ships this behaviour and leaves no such test for the go check to run fails review.
- Earlier tests change only where they pin behaviour this contract changes, and only to the new behaviour: with no settings file the Claude case is undeclared, so `plugin marketplace add mvelosop/vloop@<tag>` replaces `plugin marketplace update vloop` in the Claude call logs, including B44's marketplace-failure test in internal/cli/selfupdate_test.go and the claude log and fake in cmd/vloop/b44_selfupdate_e2e_test.go. No check is weakened.
- The go check (go run ./tools/check) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Pin the Copilot vloop marketplace the same way, with its new marketplace update

`pending` · depends on: T1

The Copilot plugin is updated from an unpinned marketplace that follows main, and B44 never refreshes that marketplace before the update. This task applies P1's five steps to Copilot: its settings file under the home directory, `#` instead of `@` in the add, and a `copilot plugin marketplace update vloop` after any write, so that the Copilot plugin also follows the binary. It reuses the settings read and write T1 built rather than duplicating them.

**Acceptance**

- self-update reads Copilot's user settings at ~/.copilot/settings.json from the home directory (COPILOT_HOME does not move it), with the same entry shape and the same undeclared / unpinned / old-ref reading as Claude, only for an agent whose vloop plugin B44's discovery found.
- Unreadable or not JSON: `! plugin copilot: cannot read <file>: <reason> — not pinned, plugin not updated`, result failed, message &lt;reason&gt;, nothing run after plugin list, the file unchanged.
- Foreign source: `! plugin copilot: the vloop marketplace is not github mvelosop/vloop — not pinned`, then exactly B44's step, `copilot plugin update vloop@vloop`, with no marketplace update.
- Already at the tag: no write, no pin line, `copilot plugin marketplace update vloop`, then `copilot plugin update vloop@vloop`.
- An entry with another ref or none: its ref set to the tag (bytes kept as in T1; ref added last when absent), then `copilot plugin marketplace update vloop`, then `plugin copilot: marketplace pinned to <tag> (was <old>)`, then `copilot plugin update vloop@vloop`.
- Undeclared: nothing written, `copilot plugin marketplace add mvelosop/vloop#<tag>` (never @&lt;tag&gt;), then the pinned line and the update. If that add fails: `! plugin copilot: cannot pin the marketplace to <tag>: <line> — left undeclared`, then B44's `copilot plugin update vloop@vloop`.
- The marketplace update fails with an entry present: the file written back byte for byte, `copilot plugin marketplace update vloop` run to restore, no plugin update, `! plugin copilot: cannot pin the marketplace to <tag>: <line> — left at <old>, plugin not updated`; if the restoring update fails with &lt;line2&gt; the line ends `… plugin not updated; and restoring <old> failed: <line2>; run copilot plugin marketplace update vloop by hand`. Result failed, message &lt;line&gt;.
- The same violations as T1 apply to Copilot's file: only the vloop entry's ref is ever written, no entry created or removed by writing the file, no marketplace remove (with or without --force), no plugin update after a failed pin with an entry present, no file left changed after a failed pin. The settings read and write are shared with Claude's, not a second copy.
- Committed Go tests in internal/cli/selfupdate_test.go cover the Copilot cases (pinned, unpinned, already at the tag, undeclared and its failed add, the failed marketplace update and failed restore, foreign source, unreadable file), asserting lines, logged copilot calls and settings bytes; a task that ships this and leaves no such test for the go check fails review.
- Earlier tests change only where they pin the Copilot call log, to include the new marketplace update where the contract adds it; no check is weakened.
- The go check (go run ./tools/check) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Drop the --version plugin warning and report each agent's ref in --json and the schema

`pending` · depends on: T1, T2

With the plugins pinned to the binary's tag, the `! with --version, the plugins still update to their latest release…` warning is false, and a script reading --json cannot tell where each marketplace now points. This task removes the warning, adds an always-present `ref` to every plugin entry of self-update/v1 (the ref of the agent's vloop entry after the run), and declares it in the schema as an optional string, so the schema stays v1 (C-3).

**Acceptance**

- The line `! with --version, the plugins still update to their latest release, which may differ from vloop <target>` is no longer printed in any mode.
- With --version, each agent is pinned to the target exactly as without it (the tag is the target S1 installed, else the running module version).
- Every --json plugin entry carries "ref", always present: the tag after a successful pin or when already at it, the old tag after a restore, and "" when the entry has no ref after the run, there is no entry, its source is foreign, the file could not be read, the plugin is not installed, or its plugin list failed. Claude entries keep their scope; Copilot entries still have none.
- schemas/self-update.v1.json declares ref under plugins items as an optional string (not in required), and the schema stays self-update/v1; every --json document self-update prints validates against it.
- --check is unchanged: it installs nothing, pins nothing, runs no agent command, and its --json has an empty plugins array.
- Committed Go tests in internal/cli/selfupdate_test.go assert the absent warning, ref in --json for the success, restore and empty cases, and validate the documents against the schema; a task that ships this and leaves no such test for the go check fails review.
- The earlier test that pinned the --version warning changes only to assert its absence; no check is weakened.
- The go check (go run ./tools/check) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Rewrite the guides: self-update pins each agent's marketplace, so the plugins follow the binary

`pending` · depends on: T3

The release-candidate guidance says the plugin comes from a marketplace that follows main, which after T1–T3 is only true for someone who updates plugins by hand. This task rewrites those passages in docs/guide/concepts.md and README.md so users know vloop self-update pins each agent's marketplace to the installed version's tag, and regenerates docs/guide/commands.md if any help text changed.

**Acceptance**

- docs/guide/concepts.md, "Trying a release candidate": the "The plugin" bullet says vloop self-update pins each agent's vloop marketplace to the installed version's tag, so the plugins follow the binary, candidates included, and that someone who updates plugins by hand without self-update follows the marketplace's current state, which on main may be a candidate. The sentence that the plugin comes from the marketplace, which follows the main branch, is gone.
- The "The next candidate" bullet keeps its text exactly.
- docs/guide/concepts.md, the paragraph beginning "Before upgrading repositories, run `vloop self-update`": gains one sentence that it pins each agent's vloop marketplace in that agent's user settings.
- README.md, "Trying a release candidate" and the "To update later" sentence: each says the same in one sentence (self-update pins each agent's vloop marketplace to the installed version, so the plugins follow the binary).
- docs/guide/commands.md equals what go run ./cmd/gendocs generates.
- No other passage of either document changes; the wording reads as the rest of the guide does. If this task fails review twice on wording rather than on its gate, it is blocked and the operator finishes it by hand.
- The go check (go run ./tools/check) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

### T5 — Close: every gate at once and the worked example line by line

`pending` · depends on: T4

The earlier tasks each prove one part of the contract; this one proves they hold together, by running every earlier gate and then the brief's whole worked example with the fakes, including the run after the run and the --version move back to a candidate. It fixes whatever small gap that exposes and adds nothing new.

**Acceptance**

- Every line of the brief's worked example holds with both agents present: the first run, the same again, --version v0.15.0-rc.6 from v0.15.0, the operator's case, the failed add, undeclared and its failed add, the file that is not JSON, the directory source, and --json.
- The T1–T4 gates pass together.
- internal/cli/selfupdate_test.go has a committed test running the worked example's first case and its repeat with both fake agents, asserting the printed lines, both call logs and both settings files; if T1–T3 already left one, nothing is added.
- Any fix this task makes stays within the brief's contract and changes no message the brief does not name.
- The go check (go run ./tools/check) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/gate.ps1
```

</details>

