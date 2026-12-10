# Plan — B20261210-2129-b54-i216-marketplace-levels

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/5 done** · iteration 0

**Brief:** `docs/briefs/B20261210-2129-b54-i216-marketplace-levels.loop-brief.md` · **Updated:** 2026-12-10T21:48:35Z

## Progress

- [ ] **T1** — Show the user pin, the project declaration and the registration in doctor's marketplace row (M3)
- [ ] **T2** — Report a Claude plugin that Claude does not load in doctor's plugin row (P2)
- [ ] **T3** — Add doctor's copilot marketplace row: Copilot's user pin and the project declaration (C2)
- [ ] **T4** — Explain every marketplace level, and which one Claude checks, in the guides (G2)
- [ ] **T5** — Close: the worked example as a committed end-to-end test, and every gate at once

## Tasks

### T1 — Show the user pin, the project declaration and the registration in doctor's marketplace row (M3)

`pending` · depends on: none

B53's marketplace row shows only two of the three levels that name the vloop marketplace, so the operator cannot see what the repository's own .claude/settings.json declares. This task adds the project declaration to the row and renames 'pinned' to 'user', without changing what is a problem: the registration against the user settings. T2 and T3 build on the same reader and texts.

**Acceptance**

- With claude on PATH the bare vloop doctor's marketplace row passes as exactly `user <pin shown> · project <declaration shown> · registered <registration shown>`, the declaration being extraKnownMarketplaces.vloop.source of the repository root's .claude/settings.json, shown as B53's M1 shows a source; a missing file or entry shows `undeclared`.
- The problem is unchanged and judged on the user pin and the registration only: a declaration that differs from either (or matches neither) is never a warning or a problem, and the problem text stays B53's.
- A .claude/settings.json that cannot be read or parsed gives the warning `cannot read .claude/settings.json: <reason>` worded by pinFileReason (`unexpected end of JSON input` for a file holding `{`), shown only when the user settings and the registration read cleanly and raise no problem; an unreadable declaration never hides the problem nor the other files' warnings.
- Only the root .claude/settings.json is read (not .claude/settings.local.json); the row writes no file, starts no agent and runs no command it did not run before; doctor --json carries the same text as the row's message.
- vloop self-update, its --list lines (`claude marketplace: pinned …`) and self-update-list/v1 do not change.
- Committed tests the go check runs cover the three-level pass, the undeclared and unreadable declaration, and the problem with a differing declaration (e.g. in internal/cli/marketplace_registration_test.go); a task that changes the row and leaves no such test fails review. The doctor tests that pin the old text are brought to the new text and nothing else: internal/cli/doctor_test.go, internal/cli/marketplace_registration_test.go, cmd/vloop/b5_e2e_test.go and cmd/vloop/b53_e2e_test.go (whose doctor tests skip only on Windows) are the ones to search; no other expectation is loosened or deleted.
- Tests set HOME, USERPROFILE and CLAUDE_CONFIG_DIR inside their temporary directory and never read the real ~/.claude, ~/.copilot or a real agent.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Report a Claude plugin that Claude does not load in doctor's plugin row (P2)

`pending` · depends on: T1

When Claude ignores the vloop marketplace, `claude plugin list --json` still reports the plugin enabled and only its errors say Claude does not load it, so doctor's plugin row passes while /vloop:operate is gone. This task makes the bare doctor's plugin row a problem when the entry in effect carries errors, naming the ignored marketplace when that is the cause, decided from the entry itself and not from the marketplace row.

**Acceptance**

- In the bare vloop doctor, when the plugin entry in effect has a non-empty errors array the plugin row is a problem, before any version comparison: `<entry shown> · Claude does not load it: its marketplace is ignored — see the marketplace row` when any errorDetails member has type marketplace-not-found, otherwise `<entry shown> · Claude does not load it: <the first errors member>`; &lt;entry shown&gt; is today's pass text (e.g. `0.15.0-rc.10 (project)`).
- An entry without errors, or with an empty array, is judged exactly as today.
- P2 is decided from the plugin list entry, not from the marketplace row's result or the registration files.
- The run's preflight plugin row (vloop run, vloop brief review) and the n/a plugin row printed when no session in use runs on claude do not change; doctor runs no claude command it does not run today.
- With registration stable and the ignored-marketplace entry, doctor prints both the plugin and the marketplace problems and its summary starts `doctor: 2 problem(s)`; exit 1.
- Committed tests the go check runs cover both problem texts, the empty errors array and the unchanged preflight/n/a rows; a task that adds P2 and leaves no such test fails review. The doctor tests that pin the old text are brought to the new text and nothing else: internal/cli/doctor_test.go, internal/cli/marketplace_registration_test.go, cmd/vloop/b5_e2e_test.go and cmd/vloop/b53_e2e_test.go (whose doctor tests skip only on Windows) are the ones to search; no other expectation is loosened or deleted.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Add doctor's copilot marketplace row: Copilot's user pin and the project declaration (C2)

`pending` · depends on: T1

Copilot names the vloop marketplace at two levels, its user settings and the repository's declaration, and keeps no separate registration, so nothing can fall out of step; the operator still needs to see both. This task adds a `copilot marketplace` row right after the `copilot plugin` row, never a problem, reusing T1's reading of the declaration.

**Acceptance**

- A `copilot marketplace` row follows the `copilot plugin` row immediately whenever doctor prints that row, and is not printed otherwise.
- It is n/a (`- copilot marketplace`, no text) when the copilot plugin row is n/a without a version, as when copilot cannot be run.
- Otherwise, including when the copilot plugin row is n/a with a version (copilot installed, no session in use runs on it), it passes as exactly `user <Copilot pin shown> · project <declaration shown>`, the Copilot pin being extraKnownMarketplaces.vloop.source in copilotSettingsPath's file; a missing file or entry shows `undeclared`.
- A file that cannot be read or parsed gives the warning `cannot read <file>: <reason>`, &lt;file&gt; being `~/.copilot/settings.json` or `.claude/settings.json`, &lt;reason&gt; as in M3; Copilot's settings are read first and named when both fail.
- The row is never a problem; a difference between the two levels is neither a warning nor a problem. It writes no file, starts no session and runs no copilot command doctor does not run today; it does not check folder trust.
- Committed tests the go check runs cover the pass, the undeclared, the n/a, both warnings and the position; a task that adds the row and leaves no such test fails review. The doctor tests that pin the old text are brought to the new text and nothing else: internal/cli/doctor_test.go, internal/cli/marketplace_registration_test.go, cmd/vloop/b5_e2e_test.go and cmd/vloop/b53_e2e_test.go (whose doctor tests skip only on Windows) are the ones to search; no other expectation is loosened or deleted.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Explain every marketplace level, and which one Claude checks, in the guides (G2)

`pending` · depends on: T1, T2, T3

The operator needs to know what each level that names the vloop marketplace is and which one Claude actually checks, or the new rows read as noise. This task rewrites the 'Three things name the marketplace' bullet of docs/guide/concepts.md for T1-T3, and makes sure docs/guide/commands.md is what the binary generates. If it fails review twice on wording rather than on its gate, it is blocked and the operator finishes it by hand.

**Acceptance**

- The 'Three things name the marketplace' bullet of docs/guide/concepts.md says that doctor's `marketplace` row shows the user settings pin, the repository's declaration and Claude's registration; that Claude checks its registration against the user (or managed) settings only; that the repository's declaration says what the team installs and does not override the user's pin in that check; describes the plugin row's `Claude does not load it` problem; and describes the `copilot marketplace` row with its two levels and no registration.
- The bullet keeps what is still true from B53: the message /plugin shows (`Marketplace "vloop" is added but ignored`), that self-update repairs it, the by-hand `claude plugin marketplace add mvelosop/vloop@<tag>` and `vloop self-update --list`.
- docs/guide/commands.md is what the binary generates (regenerated only if a help text changed).
- Nothing outside the guides and commands.md changes; what the guide says matches what T1-T3 built (row names and texts).

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

### T5 — Close: the worked example as a committed end-to-end test, and every gate at once

`pending` · depends on: T1, T2, T3, T4

The gates are scaffolding archived with the plan; what outlives the run is the committed tests the check runs. This task leaves the brief's worked example (M3, P2, C2) as cmd/vloop/b54_e2e_test.go, driving the built binary with fakes for claude and copilot in temporary homes, and its gate runs every earlier gate's scenarios at once.

**Acceptance**

- cmd/vloop/b54_e2e_test.go reproduces the worked example's M3, P2 and C2 blocks line by line against the built binary (whole row lines, the two-problem count and exit codes), with fake claude and copilot that log their calls, and asserts that doctor writes no file and calls nothing but --version and plugin list --json.
- The test sets HOME, USERPROFILE and CLAUDE_CONFIG_DIR inside its temporary directory, unsets VLOOP_* variables, and never reaches the network, a real agent or the real user settings; where its fakes are shell scripts it skips on Windows as the doctor tests do.
- No production code changes in this task unless the end-to-end test exposes a contract defect, which is then fixed to the contract and named in the proposal.
- Every earlier gate's scenarios pass together.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/gate.ps1
```

</details>

