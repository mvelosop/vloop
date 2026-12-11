---
name: B20261210-2150-b56-i220-trust-from-ancestors.loop-brief
description: Make vloop's trust check follow Claude Code's rule — a folder is trusted when it or any folder above it has hasTrustDialogAccepted true — in doctor, the run's preflight and the brief review's preflight, with doctor naming the folder that granted it
kind: brief
status: draft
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
- **Review:** pending.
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
  false` revoke it; #220's rule is "it or any of its ancestors", and an entry
  with `false` is what Claude records for a folder it has only listed.
- **The home folder counts like any other**: Claude never records trust for
  it (its answer holds for one session), so an entry for it is not expected,
  and vloop does not second-guess one that is there.

## Binding references

- `docs/domain/domain-model.md` — C-1, the user's Claude settings are the one file vloop reads outside the repository; C-2, paths shown with `~`; C-4, messages stay English; P-8, what a gate judges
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
it. A key names a folder above when, compared as `trustKeyMatch` compares
(`/` for `\`, case-insensitive on macOS and Windows), it equals the candidate
cut at one of its separators: `~/src` names a folder above `~/src/repo-wt`;
`~/sr` and `~/src/repo` do not.

A missing or unreadable `~/.claude.json` is untrusted, as today.

### T2 — doctor's `trust` row

- Trusted by an entry for the root itself: `✓ trust`, no text, as today.
- Trusted only through a folder above: `✓ trust inherited from <folder>`,
  `<folder>` being the nearest trusted folder above, shown with `~` for the
  home folder (C-2).
- Untrusted: today's warning, unchanged. The row is a pass or a warning,
  never a problem, so it never changes doctor's exit code (1 only with a
  problem). A run or brief review the trust preflight refuses exits 1, as
  today; one it passes goes on to its next check.

The run's and the brief review's preflights print nothing new: they pass
where they refused before.

### G1 — the guides

- `docs/guide/concepts.md`, the doctor paragraph that lists the workspace
  trust row: trust given to a folder above counts, as Claude counts it, and
  the row names that folder.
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

### Violations the review must rule on

- A test that reads or writes the real `~/.claude.json` (tests set `HOME` and
  `USERPROFILE` to a temporary directory).
- A prefix match that is not cut at a separator (`~/sr` granting `~/src`).
- A second copy of the rule for one of the three callers.
- A gate that runs the suite or the check (P-8).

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
                                preflight failed — 1 problem(s), nothing has run      exit 1

projects {"~": {"hasTrustDialogAccepted": true}, "~/src": {"hasTrustDialogAccepted": true}}; repository at ~/src/repo-wt
vloop doctor                 -> ✓ trust inherited from ~/src

on macOS, projects {"~/SRC": {"hasTrustDialogAccepted": true}}
vloop doctor                 -> ✓ trust inherited from ~/SRC
```

The keys are absolute paths in the fixture; `~` above stands for the test's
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
- **Gates follow the diff surface.** Each gate runs the tests it needs
  (`go test ./internal/cli -run …`, `go test ./cmd/vloop -run …`), never the
  whole suite or the check (P-8).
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
3. **G1, the guides.** Gated on the text present. If it fails review twice on
   wording rather than on its gate, it is blocked and the operator finishes it
   by hand.
4. **Close:** every earlier gate at once, and the worked example line by line,
   as a gate.
