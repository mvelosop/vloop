---
name: B20261210-2150-b56-i220-trust-from-ancestors.loop-brief
description: Make vloop's trust check follow Claude Code's rule — a folder is trusted when it or any folder above it has hasTrustDialogAccepted true — in doctor, the run's preflight and the brief review's preflight, with doctor naming the folder that granted it
kind: brief
status: consumed
created: 2026-12-10
seeds: Issue #220 (trust preflight ignores trust inherited from a parent folder)
depends-on: [B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief]
---
# Brief — vloop B56: trust inherited from a parent folder counts

- **Starting point:** extends `main` as it stands when the run starts (B55's
  merge), with this brief's ready commit on the run branch. The planner pins
  that SHA as the **base** every gate compares against — never `HEAD~n`.
- **Produced by:** issue #220; on 2026-12-10 the operator chose to match
  Claude's rule, ancestors included. The details are the author's, listed
  under "Decided here"; the operator was away when they were taken.
- **Roadmap:** the row for B56 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-11, macOS (darwin/arm64): go1.27.1, pwsh 7.6.7, Claude Code 2.1.345; `go run ./tools/check` passes on `da49b505` (B55's merge); `vloop doctor` built from that commit: 0 problems, 1 warning (`self-hosting`: an unstamped `go run` build), `✓ trust` from this repository's own entry; `~/.claude.json` has 27 trusted entries and none for a folder above this repository, so the ancestor rule's real-machine check is the operator's acceptance at close. The run creates no new paths outside tests' temporary directories.
- **Review:** 2026-12-11, `vloop brief review` (opus): FIX, 8 findings, all fixed (P-8 quoted whole and the gates judge from a harness; fixtures resolve their temporary directory; the refusal line as printed, count unpinned; the folders above defined with `filepath.Dir`, root included, trailing separators dropped; the folder's spelling pinned; the concepts sentence verbatim and whitespace-collapsed comparison; the domain citations corrected; Claude's rule sourced to #220 only); 0 operator questions (the operator was away). No re-review: no structural change.
- **Run environment:** macOS or Windows, gates in pwsh. No session reads or
  writes the real `~/.claude.json`, starts a real agent or uses the network.

## Executive summary

`vloop doctor`, `vloop run`'s preflight and `vloop brief review`'s preflight
consider a folder trusted only when `~/.claude.json` has an entry for that
exact path with `hasTrustDialogAccepted: true`. Claude Code also honours trust
granted to a folder above it, and then neither shows the dialog nor writes an
entry for the folder. So in a git worktree or clone under a trusted folder,
`claude` starts without a dialog, while vloop refuses with `run claude here
once and accept the trust dialog`, a remedy that cannot work (#220).

**The goal:** vloop counts a folder as trusted when Claude does: when it or
any folder above it is trusted.

- **T1 — the trust rule**: trusted when the repository root, or any folder
  above it, has a `~/.claude.json` `projects` entry with
  `hasTrustDialogAccepted: true`; the same for the root with its symbolic links
  resolved.
- **T2 — doctor names the folder that granted it**: the `trust` row's pass
  text names the folder above when the trust comes from one.
- **G1 — the guides** (concepts.md and the README) say that trust is
  inherited.

Unchanged: the untrusted messages, what a missing trust stops (the run and the
brief review refuse, doctor warns), and how paths are compared.

## What it is

One function, `doctorTrusted`, used by all three callers, gains the ancestor
walk; doctor's row gains a text.

## Why this shape, and what was rejected

- **Ancestors count**, as #220 expects and the operator chose. Rejected:
  keeping the exact-path rule and printing the setting to add, which leaves
  vloop refusing a folder Claude itself trusts.
- **Any trusted entry at or above the root grants trust**, whatever entries
  between say. Rejected: letting a nearer entry with `hasTrustDialogAccepted:
  false` revoke it; #220 states Claude's rule as "it or any of its
  ancestors", with no exception for a nearer `false`.
- **The home folder counts like any other** folder above: an entry for it
  with `true` grants trust like any other.
- **Where Claude's rule comes from:** issue #220, which observed it (a
  worktree under a trusted `~/src` opens without the trust dialog and gets
  no entry). Neither this brief's author nor its preflight could confirm it
  from Claude's documentation or on this machine (no trusted entry sits above
  this repository); the operator's acceptance at close checks it on a real
  worktree, and the brief claims nothing more about Claude than #220 does.

## Binding references

- `docs/domain/domain-model.md` — C-2, the `~` spelling of a path under the home folder (stated there for `self-update`; this brief extends it to the trust row, see "Decided here"); C-4, messages stay English; P-8, what a gate judges and what it never runs
- `internal/cli/doctor.go` — `doctorTrusted` and the `trust` row in `runDoctor`
- `internal/cli/platform.go` — `trustKeyMatch`: separators and case, which the ancestor comparison keeps
- `internal/cli/run.go` — `runPreflight`: an untrusted folder stops a run
- `internal/cli/brief_review.go` — `briefReviewPreflight`: an untrusted folder stops a brief review
- `docs/guide/concepts.md` — the doctor paragraph naming the workspace trust row, which G1 changes
- `README.md` — the "Workspace trust" bullet in the requirements, which G1 changes

## Behaviour contract

### T1 — the rule

The candidates are the repository root as vloop resolves it, and the same
path with symbolic links resolved (as today). A folder is **trusted** when, for
either candidate, `~/.claude.json`'s `projects` has an entry with
`hasTrustDialogAccepted: true` whose key names the candidate or a folder above
it. The folders above a candidate are those `filepath.Dir` gives, applied
again and again until the result stops changing, so the filesystem root (`/`,
or `C:\` on Windows) is the last of them. A key names a folder when, after a
trailing separator is dropped (unless the key is a filesystem root), it equals
that folder as `trustKeyMatch` compares (`/` for `\`, case-insensitive on
macOS and Windows): `~/src` and `~/src/` name a folder above `~/src/repo-wt`;
`~/sr` and `~/src/repo` do not.

A missing or unreadable `~/.claude.json` is untrusted, as today.

### T2 — doctor's `trust` row

- Trusted by an entry for the root itself: `✓ trust`, no text, as today.
- Trusted only through a folder above: `✓ trust inherited from <folder>`,
  `<folder>` being the nearest trusted folder above, spelled as its key is
  spelled in `~/.claude.json` (trailing separator dropped), with `/` for
  `\`, and with the home folder written `~` when the key is the home folder
  or inside it. The `~` spelling reuses the code `self-update` uses for it
  (`displaySelfUpdatePath` in `internal/cli/selfupdate.go`, moved to a shared
  helper if needed), not a copy.
- Untrusted: today's warning, unchanged. The row is a pass or a warning,
  never a problem, so it never changes doctor's exit code (1 only with a
  problem). A run or brief review the trust preflight refuses exits 1, as
  today; one it passes goes on to its next check.

The run's and the brief review's preflights print nothing new: they pass
where they refused before.

### G1 — the guides

- `docs/guide/concepts.md`, the doctor paragraph that lists the workspace
  trust row: right after the sentence ending "and `self-hosting`.", this
  sentence, verbatim (line wrapping is free):
  "Workspace trust counts as Claude Code counts it: a folder is trusted when
  it or any folder above it is trusted in `~/.claude.json`, and the trust row
  then names the nearest trusted folder above (`✓ trust inherited from ~/src`)."
- A gate comparing these texts compares them with runs of whitespace
  collapsed, since the files wrap lines.
- `README.md`, the "Workspace trust" bullet: "open the repository once with
  `claude` and accept the trust prompt" becomes, verbatim, "open the
  repository, or a folder above it, once with `claude` and accept the trust
  prompt".
- `doctorTrusted`'s comment in `internal/cli/doctor.go` describes the
  ancestor rule.
- `docs/guide/commands.md` regenerated if any help text changes.

### Decided here, because the cited documents leave it underdetermined

- **The nearest trusted folder above is the one named**, when several are.
- **The walk stops at the filesystem root**, including it.
- **No change to the untrusted message**: with ancestors counted, "run claude
  here once and accept the trust dialog" works again for the folders it is
  shown for.
- **Managed settings are not read**: vloop never read them for trust.
- **The `~` spelling in the trust row** extends C-2's rule (stated for
  `self-update`) to this row, as other doctor rows already write `~/...`.

### Violations the review must rule on

- A test that reads or writes the real `~/.claude.json` (tests set `HOME` and
  `USERPROFILE` to a temporary directory).
- A prefix match that is not cut at a separator (`~/sr` granting `~/src`).
- A second copy of the rule for one of the three callers.
- A gate that runs the suite, a check, or a test a task writes (P-8).

## Worked example

`~` is the test's temporary home; `~/.claude.json` holds the `projects` shown.

```
projects {"~/src": {"hasTrustDialogAccepted": true}}; repository at ~/src/repo-wt
vloop doctor                 -> ✓ trust inherited from ~/src
vloop brief review <brief>   -> passes the trust preflight (no "✗ trust" line)
vloop run <brief>            -> passes the trust preflight

projects {"~/src/repo-wt": {"hasTrustDialogAccepted": true}}
vloop doctor                 -> ✓ trust

projects {"~/src": {"hasTrustDialogAccepted": true}, "~/src/repo-wt": {"hasTrustDialogAccepted": false}}
vloop doctor                 -> ✓ trust inherited from ~/src

projects {"~/sr": {"hasTrustDialogAccepted": true}}
vloop doctor                 -> ! trust this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog
vloop brief review <brief>   -> ✗ trust this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog
                                vloop: preflight failed — <n> problem(s), nothing has run      exit 1

projects {"~": {"hasTrustDialogAccepted": true}, "~/src": {"hasTrustDialogAccepted": true}}; repository at ~/src/repo-wt
vloop doctor                 -> ✓ trust inherited from ~/src

on macOS, projects {"~/SRC": {"hasTrustDialogAccepted": true}}
vloop doctor                 -> ✓ trust inherited from ~/SRC
```

In the refusal, `<n>` counts every preflight problem (a fixture without
`claude` on `PATH` adds `✗ claude`); a gate checks the `✗ trust` line and the
exit code, not the count. The keys are absolute paths in the fixture; `~` above stands for the test's
home. `vloop run`'s line is covered by an end-to-end test with stub agents;
the verify session cannot run `vloop run` or `vloop brief review`.

## Acceptance, at close (the operator's)

On this machine: `git worktree add` a folder under a trusted parent with no
entry of its own; `vloop doctor` there shows `✓ trust inherited from <parent>`.

## Out of scope

- Writing trust entries, or telling the operator to edit `~/.claude.json`.
- Copilot's folder trust.
- Reading Claude's managed settings.
- Any other preflight check.

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows).
- **No test reads or writes the real `~/.claude.json`**: `HOME` and
  `USERPROFILE` point into the test's temporary directory.
- **Fixtures resolve their temporary directory first.** On macOS it is
  reached through a symbolic link (`/var` → `/private/var`). A test or gate
  passes its temporary directory through `filepath.EvalSymlinks` (or pwsh's
  `Resolve-Path` plus the link target) before it sets `HOME`, writes the
  `projects` keys, and creates the repository, so the root, its resolved path,
  the keys and the home folder all agree.
- **Gates judge from outside the work (P-8).** A gate never runs the suite,
  a check, or a test a task writes: it builds the binary and drives it from
  its own harness in its gate folder, against fixtures it builds itself. The
  tests the tasks write run in the check.
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour.
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs. Repo-relative paths everywhere.

## Shape

3 to 4 tasks, in this order:

1. **T1 and T2**, the rule and doctor's row. Gated on the worked example's
   doctor lines.
2. **The preflights**, end to end with stub agents: `vloop brief review` and
   `vloop run` pass with an inherited trust and refuse with `~/sr`. Gated on
   those lines.
3. **G1, the guides.** Gated on the verbatim texts above, present in their
   files with whitespace collapsed. If it fails review twice on
   wording rather than on its gate, it is blocked and the operator finishes it
   by hand.
4. **Close:** every earlier gate at once, and the worked example line by line,
   as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-11. Recompute with: vloop metrics B20261210-2150-b56-i220-trust-from-ancestors.loop-brief

```
B20261210-2150-b56-i220-trust-from-ancestors  consumed · not merged
 tasks     4 planned (brief said 3–4) · 4 done · 0 blocked · first-pass 4/4
 size      delivered  code 56 · test 220 · docs 7 · test:code 3.93
           churn      code 56 · test 220 · docs 7 · rework 1.00
 time      agent 32.7 min (work 31.0 · review 1.7) · plan 4.5 min · gate review 1.2 min · verify 1.7 min · gates 0.4 · wall 68.1 min
 rate      1.7 code lines/min · 8.4 incl. tests
 cost      $3.63 · plan 1.35 · work 0.98 · review 0.75 · gate review 0.27 · verify 0.28 · $64.85/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 0 · operator 1 · escaped 0 · removal efficiency 100%
 interventions  3 · recommended 2 · other-option 0 · adjusted 0 · different 0 · no-options 1
 instructions  plan 5,119 · gate review 2,698 · work 2,805 · review 2,734 · verify 2,291 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     feature  1    56     101    0      0       1.80       10.20   7m11s   $0.57  claude-sonnet-5-5
T2  -     test     1    0      119    0      0       -          -       6m50s   $0.51  claude-sonnet-5-5
T3  -     docs     1    0      0      7      0       -          -       12m25s  $0.31  claude-sonnet-5-5
T4  -     chore    1    0      0      0      0       -          -       6m18s   $0.33  claude-sonnet-5-5
```

- I20261211-020414-on-macos-a-trust-key-whose-home-part-dif — verification-finding, brief, found by operator: on macOS a trust key whose home part differs only in case grants trust but is shown as an absolute path, not ~/...: the reused self-update display helper compares case-sensitively (internal/cli/selfupdate.go displaySelfUpdatePath); left open
<!-- vloop:run-record:end -->
