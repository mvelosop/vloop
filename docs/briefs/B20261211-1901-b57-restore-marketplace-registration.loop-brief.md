---
name: B20261211-1901-b57-restore-marketplace-registration.loop-brief
description: Make the driver put Claude's vloop marketplace registration back after every Claude session it starts, when the session moved it, and stop the B6 real-data test from failing on a push or a fetch
kind: brief
status: consumed
created: 2026-12-11
seeds: Review board RB20261211-0204-I193-I216-I219+1, change points 5.1 (from 2.1 and 4.1) and 5.3 (from 4.2); anthropics/claude-code#116220; B53's push that failed TestWorkedExampleB6RealData
depends-on: [B20261210-2150-b56-i220-trust-from-ancestors.loop-brief]
---
# Brief — vloop B57: Claude's marketplace registration survives a run

- **Starting point:** extends `main` as it stands when the run starts (the
  rc.11 upgrade's merge, `166b0822`, or later), with this brief's ready commit
  on the run branch. The planner pins that SHA as the **base** every gate
  compares against — never `HEAD~n`.
- **Produced by:** the review board RB20261211-0204 (2026-12-11): the operator
  agreed change points 5.1 (option 1 of point 4.1: restore after each
  session) and 5.3 (point 4.2: the test ignores refs/remotes/). The details
  are the author's, listed under "Decided here".
- **Roadmap:** the row for B57 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-11, macOS (darwin/arm64): go1.27.1, pwsh 7.6.7, Claude Code 2.1.345; `go run ./tools/check` passes on `166b0822`; `vloop doctor` built from it: 0 problems, 1 warning (`self-hosting`, an unstamped `go run` build); a sample file in a new `internal/` package is not ignored. Measured: `claude plugin marketplace add mvelosop/vloop@<ref>` takes 0.5 s when the registration is already there and 3.9 s when it moved (a throwaway `CLAUDE_CONFIG_DIR`); the bug itself was reproduced for #116220 on 2026-12-10. The Windows side of the gates is unproven here.
- **Review:** 2026-12-11, `vloop brief review` (opus): FIX, 5 findings, all fixed (who covers the `vloop run` and Copilot lines, and task 1 writes their tests; existing tests isolated from the real `~/.claude/`; the reader moves out of `internal/cli` and the path comes from the session's environment, none set meaning no file; a 60 s limit on the restore command; `<reason>` from standard output and error together, the stub's `boom` on standard error); 0 operator questions. No re-review: no structural change. The review session itself moved the operator's registration to `stable`, restored by hand.
- **Run environment:** macOS or Windows, gates in pwsh. No session or test
  reads or writes the real `~/.claude/`, starts a real agent or uses the
  network: every test and gate sets `HOME`, `USERPROFILE` and
  `CLAUDE_CONFIG_DIR` into its own temporary directory and puts a stub
  `claude` first on `PATH`.

## Executive summary

A `claude -p --setting-sources project` session that runs longer than about
4 s rewrites Claude's user-level registration of the vloop marketplace
(`~/.claude/plugins/known_marketplaces.json`) to the repository's declared ref,
`stable`, over the operator's pin (anthropics/claude-code#116220, reproduced on
Claude Code 2.1.345). Every session vloop starts uses those flags and runs
longer than that (the shortest of the 36 sessions in B54–B56's run folders ran 16.7 s), so every
run and every brief review leaves the operator's interactive Claude ignoring
the vloop marketplace until they re-register it by hand. Separately,
`TestWorkedExampleB6RealData` compares every ref of this repository, remote-tracking
ones included, so a push or a fetch while the suite runs fails it.

**The goal:** a vloop run or brief review leaves Claude's vloop marketplace
registration as it found it, and the B6 real-data test fails only on what a
leaked run could change.

- **R1 — restore after each Claude session**: the driver reads the
  registration before each Claude session it starts and, when the session
  moved it, registers the marketplace again at the ref it had before, and
  says so.
- **R2 — the B6 real-data test ignores refs/remotes/.**
- **G1 — the texts** that describe sessions and the registration say so.

Unchanged: the session's arguments (`--setting-sources project` stays), doctor,
`vloop self-update`, Copilot sessions, and every exit code and ending.

## What it is

One step around the session the driver already runs in one place
(`Runner.Run` in `internal/driver/session.go`, which the plan, gate-review,
work, review, second-review, verify and brief-review sessions all go
through), reading the registration with the reader doctor and self-update use,
moved out of `internal/cli` so the driver can use it; and a filter in one
test.

## Why this shape, and what was rejected

- **Restore, not avoid.** Rejected: dropping `--setting-sources project`,
  which gives up the session repeatability it was added for; doing nothing and
  relying on doctor's problem row, which leaves every run breaking the
  operator's `/vloop:*` until a hand fix (point 4.1).
- **After every session, not once at the end of the run.** A run lasts hours
  (B56: 11 sessions); the operator uses Claude meanwhile, and a brief review is
  a single session anyway. A restore costs about 4 s when the registration
  moved (measured 3.9 s on this machine) and nothing when it did not.
- **Back to what it was before the session, not to the user settings' pin.**
  The driver undoes what the session did and imposes nothing; reconciling the
  registration with the pin stays `vloop self-update`'s job (B53).
- **Through Claude's own command** (`claude plugin marketplace add
  mvelosop/vloop@<ref>`), as `vloop self-update` does: vloop never writes
  known_marketplaces.json itself, and keeps no state outside the repository.
- **A failed restore warns, never halts:** the run's work is the brief, and
  doctor still reports an ignored marketplace.
- **R2 filters refs/remotes/ out** rather than asking the operator not to
  push or fetch during the suite: VS Code's auto-fetch moves those refs at any
  time. A leaked run writes `HEAD`, a local branch, a tag, a hook or a file
  here, never a remote-tracking ref; the test already leaves `.git/config` out
  for the same kind of reason (point 4.2). The driver's own guard already does
  not watch refs/remotes/ (S-2 in `docs/domain/execution/session.md`).

## Binding references

- `docs/domain/domain-model.md` — S-1 (sessions share nothing but files: the registration file is one a session changes outside the repository); S-2 (the refs the driver watches, refs/remotes/ excluded); C-4, messages stay English; P-8, what a gate judges and what it never runs
- `docs/domain/execution/session.md` — "What a session never does", the paragraph starting "The driver checks anyway", which G1 extends
- `internal/driver/session.go` — `Runner.Run`, `Runner.Logf`, `Runner.Env`, `Args`
- `internal/driver/agent.go` — `claudeAdapter`: the binary and environment a Claude session runs with
- `internal/driver/briefreview.go` — `BriefReview.Run`: its `Runner` has no run log; its warnings go to standard error
- `internal/cli/marketplace_registration.go` — `marketplaceSource`, `readMarketplaceSource`, `claudeRegistrationPath`, `named`, `matches`: the reader R1 reuses
- `internal/cli/selfupdate.go` — `updateSelfUpdateClaudeRegistered`: how self-update re-registers and reads back, the pattern R1 follows; `lastSelfUpdateLine`, the reason a failed command gives
- `internal/cli/selfupdate_pin.go` — `claudeSettingsPath` (reads the process's own environment, which R1 cannot use as is) and `pinFailureMessage`
- `cmd/vloop/b6_e2e_test.go` — `TestWorkedExampleB6RealData`, the `refs` closure R2 changes
- `docs/guide/concepts.md` — the "Three things name the marketplace" bullet, which G1 extends

## Behaviour contract

### R1 — restore after each Claude session

For every session `Runner.Run` starts whose agent is Claude, whatever the
phase and however the session ends (exit 0, a failure, a timeout):

1. **Before** the session starts, the driver reads the vloop entry of Claude's
   registration file. The file is the one Claude uses under the session's
   environment: `$CLAUDE_CONFIG_DIR/plugins/known_marketplaces.json` when
   `CLAUDE_CONFIG_DIR` is set and not empty there, else
   `<home>/.claude/plugins/known_marketplaces.json`, `<home>` being the home
   folder of that environment (`HOME`, or `USERPROFILE` on Windows). The
   environment is the one the session gets (`Runner.Env`, else the process's),
   not the process's own variables read directly. An environment with none of
   `CLAUDE_CONFIG_DIR`, `HOME` and `USERPROFILE` set means no file: not
   restorable.
2. **Restorable** means: that read succeeded and the entry's source is github
   `mvelosop/vloop` with a non-empty `ref`. Anything else (no file, no entry,
   another source, no ref, an unreadable or malformed file) means the driver
   does nothing after the session and writes no line.
3. **After** the session, when the "before" was restorable, the driver reads
   the entry again. Equal to before (as `matches` compares) → nothing, no
   line. Different, missing or unreadable → it runs, with the same `claude`
   binary, environment and working folder the session had,
   `claude plugin marketplace add mvelosop/vloop@<before ref>`, with a time
   limit of 60 s (the command and anything it started are stopped then), and
   reads the entry once more:
   - equal to before → the **restored** line;
   - the command failed or timed out, or the entry still differs → the
     **failed** line.
4. Nothing of this changes the session's result, the run's ending, its exit
   code, a task or a commit. A Copilot session is not touched.

The lines, verbatim (C-4), `<after>` being the entry as `named` spells it after
the session (`mvelosop/vloop@stable`), or `not registered` when the entry is
missing, or `unreadable` when it could not be read:

- restored: `marketplace: restored Claude's vloop registration to mvelosop/vloop@<before ref> after the <phase> session moved it to <after>`
- failed: `warning: marketplace: cannot restore Claude's vloop registration to mvelosop/vloop@<before ref>: <reason> — run claude plugin marketplace add mvelosop/vloop@<before ref>`

`<phase>` is the session's phase as the session records name it (`plan`,
`gate-review`, `work`, `review`, `second-review`, `verify`, `review-brief`).
`<reason>` is, for a failed command, the last non-empty line of its standard
output and standard error together (as `vloop self-update` reports a failed
`claude` command), or its error when it printed nothing; `timed out after 60s`
for a timeout; and `still registered as <entry>` (`<entry>` as `<after>` is
spelled) when the command succeeded but the read-back differs.

**Where the lines go:** in `vloop run`, the run log (`run.log`, through
`Runner.Logf`); in `vloop brief review`, standard error, where its other
warnings go. Neither goes to standard output.

**One reader.** Doctor, `vloop self-update` and the driver read the
registration through the same code, not a copy. Since `internal/cli` imports
`internal/driver`, the reader (the source type, reading the vloop entry,
comparing two entries, spelling one as `named` does, and the read error's
reason) moves to a package both import, and the registration path is computed
from a given environment; doctor and self-update keep their output unchanged,
passing the process's own environment.

### R2 — the B6 real-data test

`TestWorkedExampleB6RealData` compares `HEAD`, every ref except those under
refs/remotes/, and the hooks, before and after its run. The comment above
the `refs` closure says why remote-tracking refs are left out: they move only
with the operator's own pushes and fetches (an editor's auto-fetch included),
and a run that leaked out of its clone would write `HEAD`, a local branch, a
tag, a hook or a file instead.

### G1 — the texts

- `docs/domain/execution/session.md`, the paragraph starting "The driver checks
  anyway": after the sentence ending "is reverted after the session, with a
  warning.", this sentence, verbatim (line wrapping is free):
  "After a Claude session, the driver also puts Claude's vloop marketplace
  registration back at the ref it had before the session, when the session
  moved it (anthropics/claude-code#116220), and logs that it did."
- `docs/guide/concepts.md`, the "Three things name the marketplace" bullet:
  right after the sentence "By hand, `claude plugin marketplace add
  mvelosop/vloop@<tag>` fixes it.", this sentence, verbatim:
  "A Claude session that vloop starts can move the registration to the
  repository's declaration (anthropics/claude-code#116220); vloop puts it back
  after each session and says so in the run log, or on standard error in a
  brief review."
- A gate comparing these texts compares them with runs of whitespace
  collapsed, since the files wrap lines.
- Every other text that describes what the driver does after a session, or
  how the registration moves, found by grepping `docs/`, `README.md`,
  `internal/` and `plugin/` for `known_marketplaces`, `registration` and
  `--setting-sources`, is brought in line (design notes and consumed briefs
  are history and stay as they are).

### Decided here, because the cited documents leave it underdetermined

- **Every session, the brief review included**, since all of them go through
  `Runner.Run`.
- **Before-state, not the pin** (see "Why this shape").
- **Only a github `mvelosop/vloop` source with a ref is restored**: it is the
  only shape vloop pins, and `marketplace add <repo>@<ref>` can only rebuild
  that shape.
- **No line when nothing moved**, so a run on a fixed Claude logs nothing.
- **Doctor is unchanged**: it already reports an ignored marketplace, and with
  R1 a run no longer causes one.
- **No restore for Copilot**: #116220 is Claude's, and Copilot keeps no
  registration apart from its user settings (B54).

### Violations the review must rule on

- A test or gate that reads or writes the real `~/.claude/` or `~/.claude.json`
  (each sets `HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR` to a temporary
  directory).
- vloop writing known_marketplaces.json itself instead of running Claude's
  command.
- A second registration reader in `internal/driver`.
- A restore that changes a session's result, the run's ending or exit code.
- A gate that runs the suite, a check, or a test a task writes (P-8).

## Worked example

Every line runs with a temporary `HOME`/`USERPROFILE`/`CLAUDE_CONFIG_DIR` and a
stub `claude` first on `PATH`. The stub, as a session (`-p`), rewrites the
vloop entry's `ref` to `stable` when the fixture says the session moves it, and
prints a session record; as `plugin marketplace add mvelosop/vloop@<ref>` it
writes that ref, or, when the fixture says it fails, prints `boom` on standard
error and exits 1 without writing.

```
registration mvelosop/vloop@v0.15.0-rc.11; the session moves it to stable
vloop brief review <brief>
  stderr -> marketplace: restored Claude's vloop registration to mvelosop/vloop@v0.15.0-rc.11 after the review-brief session moved it to mvelosop/vloop@stable
  registration after -> mvelosop/vloop@v0.15.0-rc.11
vloop run <brief>  (one task)
  run.log -> one restored line per Claude session the run started, each naming its phase
  stdout  -> no restored line

registration mvelosop/vloop@v0.15.0-rc.11; the session does not move it
vloop brief review <brief>
  stderr -> no "marketplace:" line; the stub's add was never called

no registration file
vloop brief review <brief>
  stderr -> no "marketplace:" line; the stub's add was never called

registration mvelosop/vloop@v0.15.0-rc.11; the session moves it; the stub's add fails with "boom"
vloop brief review <brief>
  stderr -> warning: marketplace: cannot restore Claude's vloop registration to mvelosop/vloop@v0.15.0-rc.11: boom — run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.11
  exit code -> the same as with the restore succeeding

agent copilot for every kind; the registration is at v0.15.0-rc.11
vloop run <brief>
  run.log -> no "marketplace:" line; the stub claude's add was never called
```

The brief review's exit code depends on what the stub session leaves; a gate
compares the exit codes with and without the failure, not a fixed value.
**Who covers which lines:** the `vloop brief review` lines are gated, from each
gate's own harness and stub `claude` (tasks 1 and 4). The `vloop run` and
Copilot lines are covered by end-to-end tests task 1 writes, with stub agents
(they run in the check), and judged by the review and verify; no gate drives
`vloop run`. The verify session cannot run `vloop run` or `vloop brief review`
with a real agent.

## Acceptance, at close (the operator's)

On this machine, with the registration at the operator's pin: build vloop from
the run branch and run `vloop brief review` on a brief with the real Claude.
Afterwards `~/.claude/plugins/known_marketplaces.json` still names the pin,
standard error shows the restored line, and `vloop doctor`'s `marketplace` row
passes.

## Out of scope

- Fixing or working around #116220 in any other way (changing the session's
  flags, writing the registration file, a doctor change).
- Reconciling the registration with the user settings' pin (`vloop
  self-update`'s job).
- Copilot's marketplace.
- Merging the repository's local skills into the plugin's (change point 5.2,
  a brief of its own).

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows).
- **No test or gate reads or writes the real `~/.claude/`**: `HOME`,
  `USERPROFILE` and `CLAUDE_CONFIG_DIR` point into the test's temporary
  directory, and a stub `claude` comes first on `PATH`.
- **Existing tests are isolated too.** Once R1 lands, every test that starts a
  stub Claude session reads a registration file around it. Each test package
  that does (at least `internal/driver`, `internal/cli` and `cmd/vloop`)
  points `HOME`, `USERPROFILE` and `CLAUDE_CONFIG_DIR` at a temporary
  directory before its first session, in `TestMain` or in each fixture, so no
  test reads the real `~/.claude/` or can run the real `claude plugin
  marketplace add`. This is part of task 1.
- **Fixtures resolve their temporary directory first** (`/var` →
  `/private/var` on macOS) before they write paths into files.
- **Gates judge from outside the work (P-8).** A gate never runs the suite,
  a check, or a test a task writes: it builds the binary and drives it from
  its own harness in its gate folder, with its own stub `claude`, against
  fixtures it builds itself. R2's gate reads the test's source; the test
  itself runs in the check.
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour.
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs. Repo-relative paths everywhere.

## Shape

3 to 4 tasks, in this order:

1. **R1**, the restore and its lines, with the shared reader, the test
   isolation below, and end-to-end tests for the worked example's `vloop run`
   and Copilot lines. Gated on the worked example's `vloop brief review`
   lines, from the gate's own harness and stub `claude`.
2. **R2**, the test's filter and its comment. Gated on the source: the `refs`
   closure leaves out refs/remotes/ and still compares `HEAD`, the other refs
   and the hooks.
3. **G1, the texts.** Gated on the verbatim sentences above, present in their
   files with whitespace collapsed. If it fails review twice on wording rather
   than on its gate, it is blocked and the operator finishes it by hand.
4. **Close:** every earlier gate at once, and the worked example's `vloop
   brief review` lines one by one, as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-12. Recompute with: vloop metrics B20261211-1901-b57-restore-marketplace-registration.loop-brief

```
B20261211-1901-b57-restore-marketplace-registration  consumed · not merged
 tasks     4 planned (brief said 3–4) · 4 done · 0 blocked · first-pass 4/4
 size      delivered  code 289 · test 507 · docs 3 · test:code 1.75
           churn      code 289 · test 507 · docs 3 · rework 1.00
 time      agent 38.4 min (work 37.5 · review 1.0) · plan 4.6 min · gate review 0.7 min · verify 0.4 min · gates 0.2 · wall 70.3 min
 rate      7.5 code lines/min · 20.7 incl. tests
 cost      $4.03 · plan 1.71 · work 1.44 · review 0.45 · gate review 0.27 · verify 0.16 · $13.94/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 0 · operator 0 · escaped 0 · removal efficiency n/a
 interventions  1 · recommended 0 · other-option 0 · adjusted 0 · different 0 · no-options 1
 instructions  plan 5,119 · gate review 2,698 · work 2,805 · review 2,734 · verify 2,291 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     feature  1    289    496    0      0       1.72       4.37    15m03s  $1.26  claude-sonnet-5-5
T2  -     test     1    0      11     0      0       -          -       0m37s   $0.21  claude-sonnet-5-5
T3  -     docs     1    0      0      3      0       -          -       11m22s  $0.23  claude-sonnet-5-5
T4  -     chore    1    0      0      0      0       -          -       11m25s  $0.19  claude-sonnet-5-5
```

<!-- vloop:run-record:end -->
