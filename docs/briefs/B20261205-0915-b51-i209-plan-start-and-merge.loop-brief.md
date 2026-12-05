---
name: B20261205-0915-b51-i209-plan-start-and-merge.loop-brief
description: Make vloop run commit an empty plan for the new brief before anything else, let the operator push while a run goes on, and write down how the current plan survives a merge and when the draft pull request opens
kind: brief
status: consumed
created: 2026-12-05
seeds: Issue #209 (a merge strategy for the current plan; an empty plan while planning; a draft pull request from the start), with the operator's decisions in its two comments
depends-on: [B20261204-2208-b50-i203-doctor-versions.loop-brief]
---
# Brief — vloop B51: the plan starts empty, survives a merge, and the draft PR opens at once

- **Starting point:** extends `main` as it stands when the run starts, with
  this brief's ready commit on the run branch. The planner pins `HEAD` at
  planning as the **base** every gate compares against — never `HEAD~n`; for
  this run that is the ready commit, and from V1 on it is the start commit,
  which touches only `.vloop/state/`.
- **Produced by:** the operator's requests on 2026-12-05 (issue #209 and its two
  comments: the three parts, when the initial state is written, that it is
  committed, that a halt while planning is recorded, and the draft pull request);
  the guard question answered by the operator; the details by the author, listed
  under "Decided here".
- **Roadmap:** the row for B51 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-05, macOS (darwin/arm64), go1.27.1, PowerShell 7.6.6.
  `vloop doctor` (0.15.0-rc.9): 0 problems, 0 warnings. `go run ./tools/check`
  passes on `main`. The merge commands of V5 and what `git push -u` changes were
  run in a throwaway repository; see "What was measured". No new or changed
  `[[check]]`, and no new path outside `docs/briefs/`, so nothing to guard or to
  `git check-ignore`.
- **Review:** `vloop brief review` (Claude, opus), one round, 2026-12-05: `ASK`,
  8 findings, all fixed by the author, none needing the operator: halts in
  acceptance keep their plan (V2); the guard also spares the checks, when the
  playbook pushes (V4); the exit 9 lines no longer promise a status; a started
  plan gets the brief check again (R-4); `docs/domain/execution/run.md` cited and
  updated (V7); every example block named after its end-to-end test; "no plan"
  defined as no tasks; the two bases stated. No structural change, so no
  re-review.
- **Run environment:** any of the team's platforms (macOS, Windows), gates in
  pwsh. The driver's end-to-end tests use stub agents that are shell scripts, so
  they skip on Windows, as today: run this brief on macOS. No session uses the
  network, the real agents or GitHub.

## Executive summary

During planning the previous brief's finished plan is still what one sees:
`vloop run` removes it only after the base checks and the work branch, in the
working tree, and commits nothing until the plan is accepted, so `vloop status`,
`vloop doctor` and the remote show a complete plan of another brief for the
first minutes of a run (13.7 minutes of planning in B48). Nothing tells the
operator how to resolve a conflict in `.vloop/state/` when the default branch
moved. And a draft pull request cannot be opened while a run goes on: a push
changes a remote-tracking ref and two keys of `.git/config`, and the guard halts
the run with exit 9.

**The goal:** from its first second a run shows that it is planning, also on the
remote; the operator can push the work branch and open its draft pull request
while the run plans, so the tracker shows the ticket in progress; and every
repository that uses vloop knows how the current plan survives a merge.

- **V1 — a run starts with an empty plan, committed.** Before the base checks
  the driver makes the work branch, replaces the previous plan with an empty one
  for the new brief, `planning`, and commits it.
- **V2 — a halt while planning is recorded.** A controlled halt before the plan
  is accepted leaves the empty plan `halted`, committed; `vloop run` plans it
  again from the start.
- **V3 — `status` and `doctor` show it.** Exact texts for an empty plan, planning
  or halted.
- **V4 — the guard lets the operator push.** Remote-tracking refs and the
  upstream keys of a branch no longer halt a run.
- **V5 — the merge rule, written by vloop.** A paragraph in vloop's section of
  `CLAUDE.md`, and the commands in `/vloop:operate`.
- **V6 — the draft pull request in the playbook.** Pushed and opened as a draft
  as soon as the run has started; marked ready at close.
- **V7 — the documents.** The domain's plan lifecycle and S-2, the guide's exit
  9 rows.

What does not change: the plan's schema, the exit codes, the plan commit
`[vloop] plan <run id>` and everything after it, the acceptance of a plan, and
what a gate or a session may do.

## What it is

`vloop run` commits an empty plan of the new brief before it does anything else
and records in it a halt while planning, so the state on disk, in `status`, in
`doctor` and on the remote is the loop's. The guard stops treating a push as a
moved ref, so the playbook can open the draft pull request at once. And the rule
that the work branch's plan survives a merge, which an earlier project learned
the hard way, is written where every repository that uses vloop gets it.

## Why this shape, and what was rejected

Decided with the operator on 2026-12-05. **Do not re-litigate these** — the
planner inherits them.

- **The empty plan is written before the base checks, and committed.** The state
  must say what the loop is doing at every moment, the base checks included, and
  the remote must show it too.
  *Rejected:* writing it after the base checks (what is removed today, at that
  point): the previous plan stays visible while the checks run. *Rejected:* not
  committing it: the remote and a second clone would still show the previous
  plan.
- **The work branch is made first.** The empty plan is committed, and nothing is
  committed on the default branch (R-2), so the branch exists before the base
  checks. A failing base check therefore leaves the branch with its empty plan,
  `halted`.
  *Rejected:* keeping "nothing is created when the base fails": it contradicts a
  committed state from the start, and the halted branch says why the run did not
  start.
- **A controlled halt while planning is recorded and committed; exit 9 is not.**
  An exit 9 means something moved that the operator must restore first, and
  today it commits nothing; that stays.
- **The guard ignores what a push changes** (asked to the operator, chosen over
  the options below): refs under refs/remotes/ and the keys
  `branch.<name>.remote` and `branch.<name>.merge`. Sessions cannot reach the
  network, so they cannot push; none of these runs code. An editor's automatic
  fetch stops halting runs too.
  *Rejected:* a `vloop run --start-only` flag that commits the empty plan and
  stops, for the operator to push before running again: one more flag and one
  more step. *Rejected:* pushing before the run: when the brief is already on the
  default branch, the work branch has no commit and GitHub refuses the pull
  request.
- **The driver never pushes.** Pushing and opening a pull request are
  outward-facing: the playbook does them, with the operator's go-ahead, which the
  go-ahead to run the brief covers.
- **The merge rule keeps the work branch's plan, whole.** On the work branch the
  plan is live state; on the default branch it is what the last merged brief
  left, which the next run replaces. The run's records reach the default branch
  anyway, in folders named for their brief or run.
  *Rejected:* "take the default branch's plan", the rule an earlier project
  followed: it silently dropped the task record of 11 of its 115 merged plans.
  *Rejected:* resolving only the conflicted files: another brief's gate folder
  that exists only on the default branch arrives without a conflict and mixes
  with the branch's (measured).
- **Merge, not rebase**, when the default branch is brought into a work branch:
  one resolution instead of one per replayed commit, and the squash collapses it.

### What was measured (2026-12-05)

In a throwaway repository, a work branch with its plan (`state.json`, `plan.md`,
gates `T1`–`T4`) and a default branch that merged another brief's plan (gates
`T1`–`T5`) and its run folder:

- `git merge --no-commit` conflicts on `state.json`, `plan.md` and `T1`–`T4`,
  and adds `T5` without a conflict.
- `git restore --source=HEAD` over the three paths fails when the work branch has
  no `plan.md` or no `gates/` (a run still planning): "pathspec did not match",
  and on a delete/modify conflict "path is unmerged".
- The four commands of V5 leave the branch's `state.json`, `plan.md` and gates
  `T1`–`T4`, no `T5`, the other brief's run folder and code merged in. With the
  branch still planning (no `plan.md`, no `gates/`) they leave the branch's
  `state.json` and nothing of the other plan.
- `git push -u origin <branch>` adds `branch.<branch>.merge` and
  `branch.<branch>.remote` to `.git/config` and the refs
  `refs/remotes/origin/<branch>` and `refs/remotes/origin/HEAD`; nothing else.
  `git fetch` changes only refs under refs/remotes/.

## Binding references

- `docs/domain/domain-model.md` — P-1 and P-2, one plan per repository and only the driver sets its status; S-2, the guard V4 narrows; R-2 and R-4, the work branch and what a run plans; C-4, vloop's messages stay English; P-8, what a gate judges
- `docs/domain/execution/plan.md` — the plan's lifecycle and acceptance, which V1, V2 and V7 change
- `docs/domain/execution/run.md` — the run's commits, its run folder, the guard and resuming a plan still planning, which V1, V2 and V4 change and V7 updates
- `internal/driver/plan.go` — `Plan`, `preflight`, `openRun`, `workBranch`, `resetPlan`, `acceptPlan`, `loadPlan`, `commitPlan`, `needsAcceptance`: the planning path V1 and V2 change
- `internal/driver/gitguard.go` — the `.git/config` guard V4 changes
- `internal/runs/commits.go` — `OwnedCommits`: metrics find a run by the subject `[vloop] plan <run id>`, which no new commit may take
- `internal/cli/status.go` — the status line V3 changes
- `internal/cli/doctor.go` — the `plan` row V3 changes
- `internal/install/section.go` — vloop's section of `CLAUDE.md`, which V5 extends
- `plugin/skills/operate/SKILL.md` — the playbook V5 and V6 change
- `docs/guide/concepts.md` — the exit-code table and the exit 9 paragraph V7 changes

## Behaviour contract

An **empty plan** is a plan with no tasks. `<run id>` is the brief's run id, its
file name without `.loop-brief`; `<brief>` is the brief's path, as the plan
records it. Every text is exact.

### V1 — a run starts with an empty plan, committed

When `vloop run` plans a brief afresh (with or without `--plan-only`; not when it
resumes an accepted plan or resumes acceptance), once every refusal that changes
nothing has been made (the preflight, unchanged), and before the base checks:

1. On the default branch, the driver makes the work branch `<run id>` and
   switches to it, as today (the same refusal when it exists, the same
   `created and switched to branch <run id>` line). On another branch it stays
   there, as today.
2. It removes the previous plan, its rendering and its gate folders
   (`.vloop/state/state.json`, `.vloop/state/plan.md`, `.vloop/state/gates/`),
   and prints `the plan <old run id> was for <old brief> — you asked for <brief>:
   resetting and planning fresh` when there was one, as today.
3. It writes the empty plan: a valid `state/v2` document with `run_id`, `brief`
   and `branch` of the new run, `status` `planning`, `iteration` 0, `created` and
   `updated` now, `shell`, `checks` and `gate_scratch` from the configuration as
   an accepted plan would have them, `gate_review` `{rounds: 0, verdict: ""}`, and
   `tasks` `[]`. `base` is the commit the run starts from, before step 4.
4. It commits exactly those changes, with the subject `[vloop] start <run id>`.
   No file outside `.vloop/state/` is in the commit.

Then the base checks run, and planning goes on as today. The plan session writes
the plan over the empty one and pins its `base` as today; the commit `[vloop]
plan <run id>` follows acceptance, as today.

### V2 — a halt while planning is recorded

A plan **is started** when it is empty and its `status` is `planning` or
`halted`. `vloop run` on a started plan, naming its brief or on its branch with
no brief named, **plans it again from round 1**: the brief check a fresh plan
gets (R-4: a `ready` brief that passes the check, its dependencies consumed),
then the base checks, the plan session and acceptance, with no `--replan` and no
new start commit. It is never resumed as an accepted plan or as an acceptance.

A plan with no tasks is no plan. A plan session that removes the plan or leaves
one with no tasks, whatever else it changed, produced no plan: the halt is
today's `planning produced no .vloop/state/state.json` (exit 1).

A **controlled halt** while planning is any halt after the start commit and
before the plan is accepted, other than exit 9. Each one sets `status` `halted`
and `updated` now, and commits the plan with the run folder, under the subject
`[vloop] halted <run id>`. Its exit code and message do not change. What the
plan holds depends on where the run halted:

- **No plan loaded yet, or the plan was discarded** — a check failing on the
  base (exit 1), a plan session that fails or produces no plan (exit 1 or 7), a
  plan that is not fit after its rounds (exit 1), a check-gap halt (exit 2): the
  empty plan of V1. Today these leave nothing; the discarded plan stays
  discarded. `vloop run` plans it again, as above.
- **A plan loaded and stamped, in acceptance** — a base gate that errors, a gate
  review session that fails or times out, a backstop (exit 1, 6 or 7, as today):
  the plan with its tasks, as today, now `halted` instead of `planning`. `vloop
  run` resumes its acceptance as today (`needsAcceptance` already holds for a
  plan with tasks, no passed gate review and iteration 0): no plan session runs
  again.

Unchanged: a plan the gate review failed twice is saved `blocked`, with its
tasks, and committed as today. Exit 9 while planning commits nothing, as today:
`HEAD` stays the last commit and the working tree is what the halt left. A run
killed while planning commits nothing: the committed plan is the empty
`planning` one, and the working tree holds whatever the run had written — the
stamped plan once acceptance began, whose acceptance `vloop run` resumes, as
today.

### V3 — `status` and `doctor` show it

For an empty plan, `vloop status` prints one line, and no task lines:

```
<run id> — planning · no tasks yet
<run id> — halted · no tasks yet · vloop run plans it again
```

The running line (`running: plan for …`) follows the first line while a run holds
the lock, as today. `vloop status --json` keeps its shape (`total` 0, `tasks`
`[]`). Any other plan prints as today.

`vloop doctor`'s `plan` row, for an empty plan:

```
✓ plan planning <brief> — no tasks yet
! plan halted while planning <brief> — vloop run plans it again
```

The second is a warning. The `branch` row does not change. An empty plan is a
valid plan for `vloop task validate`.

### V4 — the guard lets the operator push

The guard of S-2 ignores, during every session, gate and check (the base checks
included, which run right after the start commit):

- every ref under refs/remotes/ (created, moved or deleted);
- the `.git/config` keys `branch.<name>.remote` and `branch.<name>.merge`, for
  any branch name.

Everything else it watches still halts with exit 9 and the same messages: a
local branch, a tag, `HEAD`, any other `.git/config` key (`branch.<name>.rebase`,
`remote.<name>.url`, `core.hooksPath` …), and the git hooks. The keys
`run.git-config-ignore` and the built-in editor keys ignore stay ignored.

### V5 — the merge rule, written by vloop

vloop's section of `CLAUDE.md` gains this paragraph, after the paragraph that
starts `In an interactive session you are the operator's hands` and before the
`Written by vloop` line, separated by blank lines:

```
When the default branch has moved, the current plan — .vloop/state/state.json, .vloop/state/plan.md and .vloop/state/gates/ — is one unit, and the work branch's survives whole: never mixed with the default branch's, never replaced by it. Bring the default branch into the work branch with a merge, not a rebase, and keep those three from the work branch; /vloop:operate has the commands. The squash then carries the branch's plan to the default branch. The run records beside them (the run, journal, metrics and brief-review folders, .vloop/interventions/ and .vloop/defects/) are named for their brief, run or date and do not conflict.
```

`/vloop:operate` gains, in section 5, a step before the squash-merge:

```
When the default branch has moved, or the pull request conflicts, bring it in
first — a merge, never a rebase — and keep the work branch's current plan whole:

    git merge --no-ff --no-commit <default branch>
    git rm -rqf --ignore-unmatch -- .vloop/state/state.json .vloop/state/plan.md .vloop/state/gates
    git checkout HEAD -- .vloop/state
    git commit --no-edit

Resolve any other conflict before the commit. Then check the outcome, not the
flags: the first line of `vloop status` names the work branch's run id.
```

`--no-ff` keeps `HEAD` at the branch's tip when the branch has no commit of its
own; `--no-commit` keeps it there when nothing conflicts.

### V6 — the draft pull request in the playbook

`/vloop:operate` changes in three places:

- **The opening rule** keeps "merging, pushing, opening pull requests … wait for
  the operator's explicit go-ahead, every time", and adds that the go-ahead to
  run a brief also covers pushing its work branch and opening its draft pull
  request at the start of the run, and nothing else.
- **Section 1** gains a step after `vloop run`: as soon as `vloop status` shows
  `<run id> — planning`, push the work branch (`git push -u origin <run id>`) and
  open the pull request as a draft (`gh pr create --draft --head <run id>`), titled
  with the brief's title, its body linking the brief's ticket from `seeds:` —
  `Closes #<n>` for a GitHub issue, the issue key for Linear — so the tracker
  moves the ticket to In progress (in GitHub Projects, the "Pull request linked to
  issue" workflow enabled in the project). It says that pushing during the run is
  safe because the guard ignores what a push changes, and that with no remote or
  no `gh` the step is skipped and the operator told.
- **Section 5's merge step**: with the operator's go-ahead, push the work branch,
  mark the pull request ready (`gh pr ready <run id>`; open it if there is none),
  and squash-merge as today, with the trailer.

### V7 — the documents

- `docs/domain/domain-model.md`: S-2 says that refs under refs/remotes/ and the
  keys `branch.<name>.remote` and `branch.<name>.merge` are not watched; R-2's
  note says that `vloop run` makes the work branch before the base checks.
- `docs/domain/execution/plan.md`: the lifecycle starts at `planning` with the
  start commit, an empty plan; `planning → halted` for a controlled halt while
  planning, and `halted → planning` when `vloop run` plans a started plan again;
  the text says what V1 and V2 say.
- `docs/domain/execution/run.md`: the commits table gains `[vloop] start <run
  id>` and `[vloop] halted <run id>`; the run folder of a halt while planning is
  committed with the halt; the guard text matches S-2; a started plan is planned
  again, and a halted or planning plan with tasks resumes acceptance.
- `docs/guide/concepts.md`: the exit-code table's row 9 and the paragraph near
  line 46 name the refs and keys the guard ignores; the plan section says that a
  run starts with an empty plan committed.
- `docs/guide/commands.md` is regenerated only if a help text changes.

### Decided here, because the cited documents leave it underdetermined

- **The start and halt commits are named `[vloop] start <run id>` and `[vloop]
  halted <run id>`**: metrics find a run by `[vloop] plan <run id>`, and task
  commits match `[vloop] <id>: <outcome>`; neither subject matches either.
- **A halt in acceptance keeps its plan and is recorded too**, `halted` and
  committed, rather than discarding a plan session's work (up to 13.7 minutes in
  B48): the operator asked for controlled halts to show in the state, and a
  halted plan with tasks, no passed gate review and iteration 0 already resumes
  acceptance.
- **`plan.md` is not written for an empty plan.** It is the rendering of a plan's
  tasks; while there are none, its absence says the same as the status line.
- **The paragraph goes in English**, like the rest of vloop's section (C-4).
- **Any branch's upstream keys are ignored, not only the run's**: the operator
  may push another branch while a run goes on, and the keys run nothing.
- **`git checkout HEAD -- .vloop/state` restores the whole folder**, not three
  paths: it never fails on a path the branch lacks (measured), and the other
  files there are the branch's own run records, unchanged by the merge.
- **The playbook's step 2 stays** (make the branch, commit the brief there): it is
  still how the ready commit gets onto the branch; the driver's branch is for a
  run started on the default branch.

### Violations the review must rule on

- A commit on the default branch, by the driver, in any path.
- A new commit whose subject is `[vloop] plan <run id>`, or a change to how
  metrics or `vloop intervention show` find a run.
- A started plan resumed as an acceptance (no plan session) or refused for want
  of `--replan`.
- Exit 9 while planning committing anything.
- The guard ignoring any ref outside refs/remotes/, or any `.git/config` key
  but the two named.
- The driver pushing, fetching or calling `gh`.
- vloop's section of this repository's `CLAUDE.md` edited by hand: `vloop
  upgrade` writes it.

## Worked example

The driver's end-to-end harness: a repository in a temporary directory with a
default branch `main` holding the accepted, complete plan of brief `A` (two
tasks, gates `T1` and `T2`), the ready brief
docs/briefs/B20990101-0000-b.loop-brief.md (run id `B20990101-0000-b`), one
check, and stub agents. A bare repository in another temporary directory is its
`origin`. The verify session cannot run `vloop run` or `vloop init`: each block
is an end-to-end test with stub agents, which the plan writes in
cmd/vloop/b51_e2e_test.go, named in brackets beside it.

```
[TestB51StartCommit]
vloop run docs/briefs/B20990101-0000-b.loop-brief.md      (on main; the stub plan session first records what it sees)
  -> created and switched to branch B20990101-0000-b
  -> the plan A was for docs/briefs/A.loop-brief.md — you asked for docs/briefs/B20990101-0000-b.loop-brief.md: resetting and planning fresh
  stub sees:  git log -1 --format=%s           -> [vloop] start B20990101-0000-b
              vloop status                     -> B20990101-0000-b — planning · no tasks yet
              .vloop/state/plan.md, .vloop/state/gates/   -> absent
              state.json: brief docs/briefs/B20990101-0000-b.loop-brief.md, status planning, tasks [], base = HEAD^ (the commit the run started from)
              git show --stat HEAD             -> only paths under .vloop/state/
  -> the plan is accepted and committed as [vloop] plan B20990101-0000-b                    exit 0
  -> main has not moved

[TestB51PushDuringRun]
the same, with the check pushing (git push -u origin B20990101-0000-b) while it runs on the base,
and the stub plan session running git fetch origin
  -> not halted; the plan is committed                                                       exit 0
  -> refs/remotes/origin/B20990101-0000-b exists; branch.B20990101-0000-b.remote is origin

[TestB51GuardStillHalts]
the same, with the stub plan session changing core.hooksPath
  -> halts as today ("plan changed .git/config (core.hookspath) — nothing was committed …")   exit 9
  -> git log -1 --format=%s: [vloop] start B20990101-0000-b
the same, with the stub plan session moving a local branch (git branch other HEAD)
  -> halts as today (REFS MOVED plan …)                                                    exit 9
  -> git log -1 --format=%s: [vloop] start B20990101-0000-b
the same, with the stub plan session setting branch.B20990101-0000-b.rebase true
  -> halts as today                                                                         exit 9

[TestB51BaseCheckHalt]
the same, with the check failing on the base
  -> created and switched to branch B20990101-0000-b
  -> check <name> fails on the base — fix it before planning: …                            exit 1
  -> git log -1 --format=%s on the branch: [vloop] halted B20990101-0000-b
  -> vloop status: B20990101-0000-b — halted · no tasks yet · vloop run plans it again
  -> vloop doctor: ! plan halted while planning docs/briefs/B20990101-0000-b.loop-brief.md — vloop run plans it again
  set the brief to status: draft, commit, vloop run (on the branch, no brief named)
  -> refused as a fresh plan of a draft brief is refused today                              exit 1
  set it ready again, fix the check, commit, vloop run (on the branch, no brief named)
  -> the plan session runs (no --replan, no acceptance resumed), the plan is committed       exit 0

[TestB51NoPlanHalt]
the same, with the stub plan session leaving the empty plan untouched
  -> planning produced no .vloop/state/state.json                                         exit 1
  -> [vloop] halted B20990101-0000-b; vloop status: B20990101-0000-b — halted · no tasks yet · vloop run plans it again

[TestB51AcceptanceHalt]
the same, with the stub gate-review session exiting non-zero
  -> halts as today                                                                         exit 1
  -> [vloop] halted B20990101-0000-b; vloop status: B20990101-0000-b — halted · 0/2 done · 0 blocked · iteration 0
  vloop run (on the branch, no brief named), with a passing stub gate review
  -> acceptance resumes: no plan session runs; the plan is committed as [vloop] plan B20990101-0000-b   exit 0

[TestB51StatusDoctor]
vloop status, vloop doctor on a started plan in planning
  -> B20990101-0000-b — planning · no tasks yet
  -> ✓ plan planning docs/briefs/B20990101-0000-b.loop-brief.md — no tasks yet

[TestB51Section]
vloop init in a temporary repository; then vloop upgrade in one whose section is an older version's
  -> CLAUDE.md holds V5's paragraph, once, between the interactive paragraph and "Written by vloop"
```

V5's commands are not a session's to run on a real branch; they were measured in
the preflight. A test may run them on a fixture like the one under "What was
measured", reading them from the playbook.

## Acceptance, at close (the operator's)

1. **The draft pull request:** run this brief's successor with the new binary,
   push and open the draft pull request while it plans: the run does not halt,
   and the issue moves to In progress in the project (after enabling "Pull
   request linked to issue" in its workflows). Note whether `gh pr create` wrote
   any `.git/config` key; one that is not ignored is a finding.
2. **`vloop upgrade` in this repository** with the new release writes V5's
   paragraph into `CLAUDE.md`.

## Out of scope

- The driver pushing, opening or updating pull requests, or reading the tracker.
- Configuring GitHub Projects or Linear; the playbook only names the workflow.
- Detecting a mixed plan (state, rendering and gates of different briefs) in
  `doctor` or the preflight.
- A merge driver or `.gitattributes` rule that resolves `.vloop/state/` by itself.
- Rebasing work branches, or any rule for other conflicting files (the roadmap,
  `README-interventions.md`).
- Translating vloop's section of `CLAUDE.md`.
- Changing the base checks, acceptance, or the plan schema.

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and passes
  after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows).
- **Gates follow the diff surface, and judge from outside the work (P-8).** Each
  gate drives vloop through the planner's own harness in its gate folder (stub
  agents, temporary repositories with a bare `origin`). It never runs the suite,
  the check or a test a task writes; those run in the check.
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour: a halt while
  planning that committed nothing (now `[vloop] halted <run id>`), a failing base
  check that created no branch, the commits a run makes before `[vloop] plan`, a
  plan session that sees no `state.json`, a status of a plan with no tasks, the
  guard halting on a remote-tracking ref or an upstream key, and the exact
  `CLAUDE.md` section.
- No test uses the network or GitHub: `origin` is a bare repository in a
  temporary directory. No test starts the real agents.
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs. Repo-relative paths everywhere.

## Shape

5 to 6 tasks, in this order:

1. **V1 and V2**, the start commit, the halt record and planning a started plan
   again. Gated on the worked example's start, base-check, no-plan, acceptance
   and exit-9 blocks, with stubs.
2. **V3**, `status` and `doctor`. Gated on the four texts and the unchanged
   `--json` shape.
3. **V4**, the guard. Gated on the push and fetch lines, and on the local branch
   and `core.hooksPath` still halting.
4. **V5**, vloop's section. Gated on the paragraph, exact and once, in a new
   `CLAUDE.md` and in one `vloop upgrade` rewrites.
5. **V5's playbook step, V6 and V7**, the playbook and the documents. Gated on
   the commands and named sentences being in the named sections. If it fails
   review twice on wording rather than on its gate, it is blocked and the
   operator finishes it by hand.
6. **Close:** every earlier gate at once, and the worked example line by line
   with the stubs, as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-05. Recompute with: vloop metrics B20261205-0915-b51-i209-plan-start-and-merge.loop-brief

```
B20261205-0915-b51-i209-plan-start-and-merge  consumed · not merged
 tasks     6 planned (brief said 5–6) · 6 done · 0 blocked · first-pass 4/6
 size      delivered  code 241 · test 529 · docs 218 · test:code 2.20
           churn      code 241 · test 533 · docs 230 · rework 1.00
 time      agent 61.9 min (work 56.1 · review 5.8) · plan 15.0 min · gate review 11.3 min · verify 3.1 min · gates 3.5 · wall 139.2 min
 rate      3.9 code lines/min · 12.4 incl. tests
 cost      $13.28 · plan 4.60 · work 4.15 · review 2.29 · gate review 1.37 · verify 0.87 · $55.10/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 2 · operator 3 · escaped 0 · removal efficiency 100%
 interventions  3 · recommended 0 · other-option 0 · adjusted 0 · different 0 · no-options 3
 instructions  plan 4,999 · gate review 2,416 · work 2,483 · review 2,504 · verify 2,157 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     feature  2    193    282    0      0       1.46       13.40   26m44s  $2.59  claude-sonnet-5-5
T2  -     feature  1    27     81     0      0       3.00       24.28   5m16s   $0.66  claude-sonnet-5-5
T3  -     feature  1    20     96     0      0       4.80       31.89   8m45s   $0.64  claude-sonnet-5-5
T4  -     feature  1    1      35     0      0       35.00      352.93  4m33s   $0.35  claude-sonnet-5-5
T5  -     docs     2    0      0      230    0       -          -       8m11s   $1.61  claude-sonnet-5-5
T6  -     test     1    0      39     0      0       -          -       8m23s   $0.60  claude-sonnet-5-5
```

- B20261205-0915-b51-i209-plan-start-and-merge/i1-review-1 — bug, work, found by review: A started plan of a brief that has a journal (planned with --replan, then halted or left planning) is refused by a plain `vloop run`: preflight in internal/driver/plan.go passes p.Replan=false to brief.Plannable, so 'already run' counts; the contract says it is planned again with no --replan. No test covers it.
- B20261205-0915-b51-i209-plan-start-and-merge/i6-gate — regression, work, found by gate: check failed
- I20261205-121936-the-brief-did-not-name-vloop-operate-s-w — verification-finding, brief, found by operator: the brief did not name /vloop:operate's word ceiling (1,800, the playbook already at 1,799 on main); the text V5 and V6 add took it to 2,039, the check failed after T5's first attempt, and T5 fit it by condensing the playbook, which the operator checked line by line and found nothing lost
- I20261205-121937-v2-kept-the-not-fit-halt-messages-unchan — verification-finding, brief, found by operator: V2 kept the not-fit halt messages unchanged though they say nothing was committed, and the brief left out three texts V1, V2 and V4 make stale (vloop run's help, the run.git-config-ignore row of docs/guide/configuration.md, the guard text of docs/domain/execution/session.md); the verify session found all four, the operator fixed them on the branch with a test pinning the message
- I20261205-121938-the-worked-example-assumed-a-gate-review — verification-finding, brief, found by operator: the worked example assumed a gate review that exits non-zero halts acceptance; it is a FAIL verdict, so TestB51AcceptanceHalt halts by a gate review timeout (exit 7) instead
<!-- vloop:run-record:end -->
