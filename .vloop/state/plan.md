# Plan — B20261211-1901-b57-restore-marketplace-registration

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/4 done** · iteration 0

**Brief:** `docs/briefs/B20261211-1901-b57-restore-marketplace-registration.loop-brief.md` · **Updated:** 2026-12-11T20:20:45Z

## Progress

- [ ] **T1** — Restore Claude's vloop marketplace registration after every Claude session the driver starts
- [ ] **T2** — Make TestWorkedExampleB6RealData ignore refs under refs/remotes/
- [ ] **T3** — Say in the docs that the driver restores Claude's vloop registration after each session
- [ ] **T4** — Close: the worked example's brief review lines and every earlier gate at once

## Tasks

### T1 — Restore Claude's vloop marketplace registration after every Claude session the driver starts

`pending` · depends on: none

A `claude -p --setting-sources project` session rewrites Claude's user-level registration of the vloop marketplace to `stable` (anthropics/claude-code#116220), so every vloop run and brief review leaves the operator's interactive Claude ignoring the marketplace. This task makes Runner.Run read the registration before each Claude session and, when the session moved it, re-register it at the ref it had before through Claude's own `claude plugin marketplace add`, logging what it did. It also moves the registration reader out of internal/cli so doctor, self-update and the driver share one reader, and isolates every existing test from the real ~/.claude/.

**Acceptance**

- For every session Runner.Run starts whose agent is Claude, whatever the phase and however it ends, the driver reads the vloop entry of the registration file before the session: $CLAUDE_CONFIG_DIR/plugins/known_marketplaces.json when CLAUDE_CONFIG_DIR is set and not empty in the session's environment, else &lt;home&gt;/.claude/plugins/known_marketplaces.json (HOME, or USERPROFILE on Windows), from Runner.Env else the process's environment — never the process's own variables read directly. No CLAUDE_CONFIG_DIR, HOME or USERPROFILE means no file.
- Only a before-entry with source github, repo mvelosop/vloop and a non-empty ref is restorable; anything else (no file, no entry, another source, no ref, unreadable or malformed) means nothing runs after the session and no line is written.
- After the session, an entry equal to before (as matches compares) writes nothing and runs nothing. Otherwise the driver runs `claude plugin marketplace add mvelosop/vloop@<before ref>` with the session's claude binary, environment and working folder and a 60 s limit (the command and what it started are stopped then), then reads the entry once more.
- The lines are verbatim: `marketplace: restored Claude's vloop registration to mvelosop/vloop@<before ref> after the <phase> session moved it to <after>` and `warning: marketplace: cannot restore Claude's vloop registration to mvelosop/vloop@<before ref>: <reason> — run claude plugin marketplace add mvelosop/vloop@<before ref>`; &lt;after&gt; is the entry as named spells it, `not registered` or `unreadable`; &lt;reason&gt; is the last non-empty line of the command's stdout and stderr together (or its error when it printed nothing), `timed out after 60s`, or `still registered as <entry>`; &lt;phase&gt; is the session record's phase name.
- In vloop run the lines go to run.log through Runner.Logf; in vloop brief review to standard error; never to standard output. A restore, failed or not, changes no session result, run ending, exit code, task or commit. A Copilot session is not touched.
- One reader: doctor, vloop self-update and the driver read the registration through the same code in a package both internal/cli and internal/driver import; there is no second registration reader in internal/driver, and doctor's and self-update's output is unchanged. vloop never writes known_marketplaces.json itself.
- Every test package that starts a stub Claude session (at least internal/driver, internal/cli and cmd/vloop) points HOME, USERPROFILE and CLAUDE_CONFIG_DIR at a temporary directory before its first session (TestMain or each fixture); no test reads or writes the real ~/.claude/ or ~/.claude.json or can run the real claude. Fixtures resolve their temporary directory (/var -&gt; /private/var) before writing paths into files.
- Committed tests the go check runs cover the behaviour: the restored and failed lines, no line when nothing moved or nothing is restorable, the timeout reason, and end-to-end tests with stub agents for the worked example's vloop run lines (one restored line per Claude session in run.log, each naming its phase, none on stdout) and the Copilot line (agent copilot for every kind: no marketplace line in run.log, the stub claude's add never called). A task that leaves this behaviour without tests fails review. No existing test is weakened.
- The gate (.vloop/state/gates/T1, scenario restore) passes: vloop brief review with a stub claude restores and prints the worked example's lines, writes no line when nothing moved or there is no file, and exits the same with a failed restore as with a successful one. The go check passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Make TestWorkedExampleB6RealData ignore refs under refs/remotes/

`pending` · depends on: none

TestWorkedExampleB6RealData compares every ref of this repository before and after its run, remote-tracking ones included, so a push, a fetch or an editor's auto-fetch while the suite runs fails it. A run that leaked out of its clone would write HEAD, a local branch, a tag, a hook or a file, never a remote-tracking ref, so the refs closure leaves refs/remotes/ out and says why.

**Acceptance**

- The refs closure in TestWorkedExampleB6RealData compares HEAD, every ref except those under refs/remotes/, and each hook's content; nothing else it compared is dropped (refs/heads, refs/tags and any other non-remote ref, e.g. refs/notes or refs/stash, still count).
- The comment above the refs closure says why remote-tracking refs are left out: they move only with the operator's own pushes and fetches (an editor's auto-fetch included), and a run that leaked out of its clone would write HEAD, a local branch, a tag, a hook or a file instead.
- Only this test changes; the test still runs in the go check (it is not skipped or weakened otherwise), and the go check passes.
- The gate (.vloop/state/gates/T2, scenario b6src, which reads the test's source) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Say in the docs that the driver restores Claude's vloop registration after each session

`pending` · depends on: T1

The texts that describe what the driver does after a session, and how the marketplace registration moves, must match T1's behaviour. The brief pins two sentences verbatim; every other text that describes the same thing is brought in line so no document contradicts the new behaviour.

**Acceptance**

- docs/domain/execution/session.md has, right after the sentence ending 'is reverted after the session, with a warning.', the sentence: 'After a Claude session, the driver also puts Claude's vloop marketplace registration back at the ref it had before the session, when the session moved it (anthropics/claude-code#116220), and logs that it did.' (line wrapping free).
- docs/guide/concepts.md has, right after 'By hand, `claude plugin marketplace add mvelosop/vloop@<tag>` fixes it.', the sentence: 'A Claude session that vloop starts can move the registration to the repository's declaration (anthropics/claude-code#116220); vloop puts it back after each session and says so in the run log, or on standard error in a brief review.'
- Every other text in docs/, README.md, internal/ and plugin/ that describes what the driver does after a session or how the registration moves (found by grepping for known_marketplaces, registration and --setting-sources) agrees with the restore; design notes and consumed briefs are history and are not changed.
- The gate (.vloop/state/gates/T3, scenario docs, whitespace collapsed) passes, and the go check passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Close: the worked example's brief review lines and every earlier gate at once

`pending` · depends on: T1, T2, T3

Each earlier task was judged alone; this task confirms the finished contract holds together: the worked example's vloop brief review lines one by one, the B6 test's refs closure and the texts, in one gate. Its work is to check, and to fix only what the combined run reveals (a stale comment, generated help out of date), not to add behaviour.

**Acceptance**

- Every vloop brief review line of the brief's worked example holds: the restored line on stderr and the registration back at v0.15.0-rc.11; no marketplace line and no add when nothing moved or there is no file; the failed line with boom and the same exit code as a successful restore.
- Any change this task makes is a fix the combined check revealed and comes with its test; no behaviour beyond the brief's is added; docs/guide/commands.md matches the generated help if any help text changed. The go check passes.
- The gate (.vloop/state/gates/T4, scenarios restore, b6src and docs) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

