---
name: B20261210-2129-b54-i216-marketplace-levels.loop-brief
description: Make doctor show every level that names the vloop marketplace — the user settings pin, the repository's declaration and Claude's registration, and for Copilot its user pin and the repository's declaration — and report the Claude plugin that Claude does not load
kind: brief
status: consumed
created: 2026-12-10
seeds: Issue #216 (self-update leaves the vloop marketplace ignored, and doctor does not see it), the part B53 left open
depends-on: [B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief]
---
# Brief — vloop B54: doctor shows the marketplace at every level

- **Starting point:** extends `main` as it stands when the run starts (today
  `f5dcd854`, B53's merge), with this brief's ready commit on the run branch.
  The planner pins that SHA as the **base** every gate compares against —
  never `HEAD~n`.
- **Produced by:** the operator's review of B53 on 2026-12-09, which reopened
  #216's doctor row: "the user-level configuration is applied unless it's
  overridden at the project level, so doctor should display both versions";
  on 2026-12-10 the operator chose to show the levels without a warning when
  they differ. The details are the author's, listed under "Decided here"; the
  operator was away when they were taken.
- **Roadmap:** the row for B54 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-10, macOS (darwin/arm64), go1.27.1, PowerShell
  7.6.7, Claude Code 2.1.341, GitHub Copilot CLI 1.0.114. `go run
  ./tools/check` passes on B53's tree (`f5dcd854`'s content). `vloop doctor`:
  0 problems, 0 warnings; the binary built from `main` shows `✓ marketplace
  pinned v0.15.0-rc.10 · registered v0.15.0-rc.10`. No new path and no new or
  changed `[[check]]`.
- **Review:** `vloop brief review` (Claude, opus), 2026-12-10: `FIX`, 6
  findings, all fixed (P2 kept out of the run's preflight; the measured
  `✘ disabled` placed outside the repository; which of M3's results wins; the
  missing roadmap row; the `n/a` variants of both plugin rows; literal warning
  reasons and file names). No questions for the operator; no structural
  change, so no re-review.
- **Run environment:** macOS, gates in pwsh. The doctor tests' stub agents are
  shell scripts, so those tests skip on Windows, as today: run this brief on
  macOS. No session uses the network, the real agents, GitHub or the real user
  settings.

## Executive summary

B53 gave `vloop doctor` a `marketplace` row that compares Claude's registered
vloop marketplace with the user settings pin. It shows two of the three levels
that name the marketplace: the repository's own declaration in
`.claude/settings.json` (B49's `stable`) is not shown, so the operator cannot
see which level says what. And when Claude ignores the marketplace, the
`plugin` row still passes: `claude plugin list --json` keeps reporting the
plugin `"enabled": true`, and only its `errors` say Claude does not load it.

**The goal:** `vloop doctor` shows every level that names the vloop
marketplace, for Claude and for Copilot, and says when Claude does not load the
plugin.

- **M3 — the `marketplace` row shows the three levels**: `user <pin> · project
  <declaration> · registered <registration>`. What is a problem does not
  change: a registration that differs from the user settings.
- **P2 — the `plugin` row reports a plugin Claude does not load**: a problem
  when the plugin's entry carries errors, naming the ignored marketplace when
  that is the cause.
- **C2 — a `copilot marketplace` row**: Copilot's user settings pin and the
  repository's declaration, never a problem.
- **G2 — the guides** say what each level is and which one Claude checks.

Unchanged: what `vloop self-update` writes and repairs, `vloop self-update
--list`, and when a row is a problem other than P2.

## What it is

A doctor change: three rows' texts and one new row, all in the bare `vloop
doctor`. The run's preflight (`vloop run`, `vloop brief review`), which also
reads the `plugin` row, does not change: its sessions load the plugin inside
the binary with `--plugin-dir`, so a plugin Claude does not load is no reason
to refuse a run. It reads three settings files and Claude's registration, as B53 does,
and runs only the `plugin list --json` commands doctor runs today.

## Why this shape, and what was rejected

- **No warning when the repository's declaration differs from the user pin**
  (the operator's choice, 2026-12-10). Rejected: a warning that the levels
  overwrite each other. On 2026-12-07 Claude's registration moved to the
  repository's `stable` four seconds after a run's plan session started, but
  three attempts on 2026-12-09 did not reproduce it (see "What was
  measured"); a warning would claim more than is known. Rejected too: a
  problem, since nothing is broken while the registration matches the user
  settings.
- **The problem stays the registration against the user settings.** Claude's
  own error names the user or managed settings, never the project's (see
  "What was measured").
- **P2 reads the plugin list's `errors`**, not the marketplace row's result:
  the entry is what Claude itself reports about the plugin, and it covers any
  load failure, not only this one.
- **C2 is never a problem**: Copilot keeps no registration apart from its user
  settings, so there is nothing to fall out of step.

### What was measured (2026-12-09 and 2026-12-10)

On Claude Code 2.1.339 (2026-12-09) and 2.1.341 (2026-12-10), with the
published v0.15.0-rc.10:

| Case | Result |
| --- | --- |
| this machine, registration at `stable`, user settings at `v0.15.0-rc.10`, repository declaring `stable` | `claude plugin marketplace list --json` omits `vloop` both inside the repository and outside any repository; `claude plugin list`, run outside the repository, shows the repository's project-scoped `vloop@vloop` as `✘ disabled` (a project-scoped plugin is not enabled outside its project; the entry was not read from inside the repository while the registration was out of step) |
| after `claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10`, a session in the repository: plain `claude -p`, with `--setting-sources project`, and with every flag `vloop run` passes | the registration stays at `v0.15.0-rc.10` each time; the marketplace is listed inside and outside the repository |
| throwaway `CLAUDE_CONFIG_DIR`, plugin installed at project scope, registration edited to `stable`, user settings at `v0.15.0-rc.10`, `claude plugin list --json` run inside the project | `claude plugin list --json` keeps `"enabled": true` and adds `"errors": ["Marketplace vloop is added but ignored. Its source doesn't match its extraKnownMarketplaces entry in user or managed settings. Re-add the marketplace from the source that entry lists, or change the entry."]` and `"errorDetails": [{"type": "marketplace-not-found", "marketplace": "vloop", "registrationHidden": "declaration"}]`; `claude plugin list` shows `Status: ✘ failed to load` |
| Copilot CLI 1.0.114, this machine | `~/.copilot/settings.json` holds `extraKnownMarketplaces.vloop.source` with `ref` `v0.15.0-rc.10`; no separate registration file |

## Binding references

- `docs/domain/domain-model.md` — C-1, config read from the repository only (the agents' settings are read as B48 and B53 read them); C-2, paths shown with `~`; C-4, vloop's messages stay English; P-8, what a gate judges
- `docs/briefs/B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief.md` — M1: how a source is shown, named and matched, and the `marketplace` row this brief extends
- `internal/cli/marketplace_registration.go` — `doctorMarketplace`, `readMarketplaceSource`, `marketplaceSource.shown`: the reader and row M3 change
- `internal/cli/selfupdate_pin.go` — `copilotSettingsPath`: the Copilot user settings C2 reads
- `internal/cli/doctor.go` — `runDoctor` (the row order and the `n/a` convention), `doctorPlugin`, `claudePluginEntry`, `doctorCopilotPlugin`
- `docs/guide/concepts.md` — the "Three things name the marketplace" bullet of "Trying a release candidate", which G2 changes

## Behaviour contract

Every text below is exact. A source is **shown**, **named** and **matched** as
B53's M1 says. **The project declaration** is the `extraKnownMarketplaces.vloop.source`
of the repository root's `.claude/settings.json`; with no entry it is shown as
`undeclared`. Doctor's `--json` carries a row's text as its `message`, as today.

### M3 — the `marketplace` row shows three levels

Where and when B53 put it (bare doctor, `claude` on `PATH`, right after the
`plugin` row). Only its texts change:

- **Pass**: `user <pin shown> · project <declaration shown> · registered <registration shown>`.
- **Problem**: as B53's M1, unchanged, judged on the pin and the registration
  only; the project declaration does not take part.
- **Warning** when `.claude/settings.json` cannot be read or parsed:
  `cannot read .claude/settings.json: <reason>`, `<reason>` worded as B53's
  two files' warnings are (`pinFileReason`; for a file holding `{` it is
  `unexpected end of JSON input`). A missing file is `undeclared`.
- **Order**: the user settings and the registration are judged first, as B53
  does (their read warnings, then the problem); the declaration's warning
  shows only when neither did. An unreadable declaration never hides a
  problem.

### P2 — the `plugin` row reports a plugin Claude does not load

When the entry doctor's `plugin` row reads today (the plugin in effect for the
repository) has a non-empty `errors` array, the row is a **problem**, before
any version comparison:

- when any `errorDetails` member has `"type": "marketplace-not-found"`:
  `<entry shown> · Claude does not load it: its marketplace is ignored — see the marketplace row`;
- otherwise: `<entry shown> · Claude does not load it: <the first errors member>`.

`<entry shown>` is the row's pass text today (`0.15.0-rc.10 (project)`). An
entry without `errors`, or with an empty array, is judged as today. P2 is in
the bare `vloop doctor` only; the preflight's `plugin` row and the `n/a` row
doctor prints when no session in use runs on Claude (the version and
`no session in use runs on claude`) do not change.

### C2 — the `copilot marketplace` row

Right after the `copilot plugin` row, whenever doctor prints that row:

- **n/a** (`-`) with no text when the `copilot plugin` row is n/a without a
  version, as it is when `copilot` cannot be run;
- **Pass** otherwise, including when the `copilot plugin` row is n/a with a
  version (Copilot installed, no session in use runs on it): `user <Copilot pin
  shown> · project <declaration shown>`, the Copilot pin being
  `extraKnownMarketplaces.vloop.source` in Copilot's user settings
  (`copilotSettingsPath`);
- **Warning** when a file cannot be read or parsed: `cannot read <file>:
  <reason>`, `<file>` shown with `~` (C-2) for Copilot's user settings
  (`~/.copilot/settings.json`) and as `.claude/settings.json` for the
  declaration, `<reason>` as in M3. Copilot's user settings are read first;
  when both fail, the row names Copilot's.

### G2 — the guides

- `docs/guide/concepts.md`, the "Three things name the marketplace" bullet:
  doctor shows the user settings pin, the repository's declaration and
  Claude's registration; Claude checks its registration against the user (or
  managed) settings only; the repository's declaration says what the team
  installs and does not override the user's pin in that check; the `plugin`
  row's `Claude does not load it` problem; and Copilot's row, with its two
  levels and no registration.
- `docs/guide/commands.md` regenerated from the binary if any help text
  changes.

### Decided here, because the cited documents leave it underdetermined

- **Only the root `.claude/settings.json` is read** for the declaration, not
  .claude/settings.local.json: `vloop init` writes the declaration there, and
  a personal override is the operator's own.
- **C2 does not check whether Copilot trusts the folder**, which decides
  whether Copilot reads the declaration; it shows the declaration as written.
- **P2 is a problem (exit 1)**: `/vloop:operate` is gone from interactive
  sessions until it is fixed, which is what the `plugin` row exists to report.
- **P2 names the marketplace row instead of repeating its fix**, so the fix
  lives in one row.
- **The word `pinned` in the row becomes `user`**, to say which level it is;
  `vloop self-update --list` keeps its lines (`self-update-list/v1` does not
  change).
- **No watcher for the unreproduced registration move.** It belongs to the
  operator's notes until it reproduces.

### Violations the review must rule on

- M3 or C2 turning a difference between the levels into a warning or a
  problem.
- P2 deciding from the marketplace row's result instead of the plugin entry.
- Any row that writes a file, starts an agent session or reaches the network.
- A change to `vloop self-update`, `--list` or `self-update-list/v1`.
- A test that reads or writes the real `~/.claude`, `~/.copilot` or a real
  agent, or a gate that runs the suite or the check (P-8).

## Worked example

### M3

```
claude on PATH; user settings v0.15.0-rc.10; .claude/settings.json declares stable; registration v0.15.0-rc.10
vloop doctor
  -> ✓ marketplace user v0.15.0-rc.10 · project stable · registered v0.15.0-rc.10

same, registration stable
  -> ✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10
                                                                     exit 1

user settings stable; no declaration in .claude/settings.json; registration stable
  -> ✓ marketplace user stable · project undeclared · registered stable

.claude/settings.json holding "{", pin and registration both v0.15.0-rc.10
  -> ! marketplace cannot read .claude/settings.json: unexpected end of JSON input

.claude/settings.json holding "{", pin v0.15.0-rc.10, registration stable
  -> ✗ marketplace Claude ignores the vloop marketplace: the user settings say mvelosop/vloop@v0.15.0-rc.10, it is registered as mvelosop/vloop@stable — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10
```

### P2

```
plugin list entry {"id":"vloop@vloop","version":"0.15.0-rc.10","scope":"project","enabled":true,
  "errors":["Marketplace vloop is added but ignored. …"],
  "errorDetails":[{"type":"marketplace-not-found","marketplace":"vloop"}]}
  -> ✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: its marketplace is ignored — see the marketplace row

entry with "errors":["Plugin manifest is invalid"] and no errorDetails
  -> ✗ plugin 0.15.0-rc.10 (project) · Claude does not load it: Plugin manifest is invalid

entry with "errors":[] and the binary's version
  -> ✓ plugin 0.15.0-rc.10 (project)
```

The first case, with registration `stable`, prints both the `plugin` and the
`marketplace` problems: `doctor: 2 problem(s)`.

### C2

```
copilot plugin row shown; Copilot user settings v0.15.0-rc.10; .claude/settings.json declares stable
  -> ✓ copilot marketplace user v0.15.0-rc.10 · project stable
     (right after the copilot plugin row)

no extraKnownMarketplaces in Copilot's user settings
  -> ✓ copilot marketplace user undeclared · project stable

copilot installed, no session in use runs on it (- copilot plugin 0.15.0-rc.10 · no session in use runs on copilot)
  -> ✓ copilot marketplace user v0.15.0-rc.10 · project stable

Copilot user settings holding "{"
  -> ! copilot marketplace cannot read ~/.copilot/settings.json: unexpected end of JSON input

copilot cannot be run (copilot plugin row "-" with no version)
  -> - copilot marketplace
```

## Out of scope

- Reproducing, watching or explaining the registration move of 2026-12-07.
- Changing `vloop self-update`'s repair, its `--list` lines or
  `self-update-list/v1`.
- Reading .claude/settings.local.json or Claude's managed settings.
- Checking Copilot's folder trust, or Copilot's own plugin load errors.
- The `marketplace` rows in the run's preflight.
- Filing the Claude Code issue (the operator's, once the move reproduces).

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows). The
  doctor tests' existing stub scripts skip on Windows, as today.
- **No test touches the network, the real agents or the real user settings**:
  `HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR` point into the test's
  temporary directory.
- **Gates follow the diff surface.** Each gate runs the tests it needs
  (`go test ./internal/cli -run …`, `go test ./cmd/vloop -run …`), never the
  whole suite or the check (P-8).
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour: doctor
  outputs whose `marketplace` row text changes, that gain the `copilot
  marketplace` row, or whose stub plugin entry carries `errors`.
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs. Repo-relative paths everywhere.

## Shape

4 to 5 tasks, in this order:

1. **M3**, the three levels in the `marketplace` row, with the doctor outputs
   that show it brought to the new text. Gated on the worked example's M3
   lines.
2. **P2**, the `plugin` row's load failure. Gated on the worked example's P2
   lines, including the two-problem count.
3. **C2**, the `copilot marketplace` row. Gated on the worked example's C2
   lines and its position.
4. **G2, the guides**, and `docs/guide/commands.md` regenerated if stale.
   Gated on the texts present. If it fails review twice on wording rather than
   on its gate, it is blocked and the operator finishes it by hand.
5. **Close:** every earlier gate at once, and the worked example line by line
   with the stubs, as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-10. Recompute with: vloop metrics B20261210-2129-b54-i216-marketplace-levels.loop-brief

```
B20261210-2129-b54-i216-marketplace-levels  consumed · not merged
 tasks     5 planned (brief said 4–5) · 5 done · 0 blocked · first-pass 5/5
 size      delivered  code 62 · test 393 · docs 19 · test:code 6.34
           churn      code 62 · test 393 · docs 19 · rework 1.00
 time      agent 33.3 min (work 31.3 · review 2.0) · plan 6.5 min · gate review 1.8 min · verify 1.4 min · gates 0.9 · wall 77.8 min
 rate      1.9 code lines/min · 13.7 incl. tests
 cost      $5.54 · plan 2.23 · work 1.59 · review 0.96 · gate review 0.39 · verify 0.37 · $89.29/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 0 · operator 2 · escaped 0 · removal efficiency 100%
 interventions  4 · recommended 2 · other-option 0 · adjusted 0 · different 0 · no-options 2
 instructions  plan 5,097 · gate review 2,698 · work 2,805 · review 2,734 · verify 2,291 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     feature  1    15     45     0      0       3.00       37.92   12m23s  $0.57  claude-sonnet-5-5
T2  -     feature  1    24     44     0      0       1.83       18.96   6m00s   $0.45  claude-sonnet-5-5
T3  -     feature  1    23     62     0      0       2.70       24.47   11m14s  $0.56  claude-sonnet-5-5
T4  -     docs     1    0      0      19     0       -          -       0m48s   $0.35  claude-sonnet-5-5
T5  -     test     1    0      242    0      0       -          -       2m53s   $0.61  claude-sonnet-5-5
```

- I20261210-230051-fixed-verify-s-finding-myself-the-doctor — verification-finding, work, found by assistant: Fixed verify's finding myself: the doctor row list in concepts.md missed the copilot marketplace row and called an ignored marketplace a warning
- I20261210-230440-claude-s-vloop-marketplace-registration — verification-finding, env, found by operator: Claude's vloop marketplace registration moved to stable again (lastUpdated 21:31:01Z, 4s after the brief review session started); restored to the user pin; evidence for the pending Claude Code issue
<!-- vloop:run-record:end -->
