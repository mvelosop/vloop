# Plan — B20261205-0915-b51-i209-plan-start-and-merge

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/6 done** · iteration 1

**Brief:** `docs/briefs/B20261205-0915-b51-i209-plan-start-and-merge.loop-brief.md` · **Updated:** 2026-12-05T10:45:58Z

## Progress

- [ ] **T1** — Start every fresh plan with a committed empty plan, and record a halt while planning · 1 attempt(s)
- [ ] **T2** — Show an empty plan in vloop status and vloop doctor
- [ ] **T3** — Let the guard ignore what a push or a fetch changes
- [ ] **T4** — Write the merge rule into vloop's section of CLAUDE.md
- [ ] **T5** — Put the merge commands, the draft pull request and the new lifecycle in the playbook and the documents
- [ ] **T6** — Close: prove the whole worked example and every earlier gate together

## Tasks

### T1 — Start every fresh plan with a committed empty plan, and record a halt while planning

`pending` · 1 attempt(s) · depends on: none

Today the previous brief's finished plan stays visible, in the tree and on the remote, for the first minutes of a run, and a halt while planning leaves nothing committed. This task makes `vloop run` make the work branch, replace the previous plan with an empty `planning` plan of the new brief and commit it as `[vloop] start <run id>` before the base checks (V1), and record every controlled halt before acceptance as a committed `halted` plan that `vloop run` plans again from round 1 (V2). It is the foundation the guard change (T3) and the close (T6) build on; the status and doctor texts for the empty plan are T2's, not this task's.

**Acceptance**

- When `vloop run` plans a brief afresh (with or without --plan-only; not when it resumes an accepted plan or an acceptance), after every refusal that changes nothing (the preflight, unchanged) and before the base checks, it: makes and switches to the work branch `<run id>` on the default branch, with today's refusal when it exists and today's `created and switched to branch <run id>` line (on another branch it stays there); removes `.vloop/state/state.json`, `.vloop/state/plan.md` and `.vloop/state/gates/`, printing today's `the plan <old run id> was for <old brief> — you asked for <brief>: resetting and planning fresh` when there was one; writes the empty plan; and commits exactly those changes as `[vloop] start <run id>`, with no file outside `.vloop/state/` in the commit.
- The empty plan is a valid state/v2 document: `run_id`, `brief` and `branch` of the new run, `status` `planning`, `iteration` 0, `created` and `updated` now, `shell`, `checks` and `gate_scratch` from the configuration as an accepted plan would have them, `gate_review` {rounds: 0, verdict: ""}, `tasks` [], and `base` the commit the run started from (the start commit's parent). No `plan.md` is written for it.
- A started plan (no tasks, `status` `planning` or `halted`) is, on `vloop run` naming its brief or on its branch with no brief named, planned again from round 1: the brief check a fresh plan gets (R-4: a draft brief is refused as a fresh plan of a draft brief is today), the base checks, the plan session and acceptance — with no --replan, no new start commit, and never resumed as an accepted plan or as an acceptance.
- A plan session that removes the plan or leaves one with no tasks produced no plan: the halt is today's `planning produced no .vloop/state/state.json` (exit 1).
- Every controlled halt after the start commit and before acceptance, other than exit 9, sets `status` `halted` and `updated` now and commits the plan with the run folder as `[vloop] halted <run id>`, its exit code and message unchanged. With no plan loaded or a plan discarded (a base check failing, a plan session failing or producing no plan, a plan not fit after its rounds, a check-gap halt) the committed plan is the empty one; with a plan loaded and stamped in acceptance (a base gate that errors, a gate review session that fails or times out) it is that plan with its tasks, `halted`, and `vloop run` resumes its acceptance with no plan session.
- Unchanged: a plan the gate review failed twice is saved `blocked` and committed as today; exit 9 while planning commits nothing (HEAD stays the start commit); a run killed while planning commits nothing; the plan commit `[vloop] plan <run id>` and everything after it.
- Violations the review must rule on: a commit on the default branch by the driver, in any path; a new commit whose subject is `[vloop] plan <run id>`, or a change to how metrics or `vloop intervention show` find a run; a started plan resumed as an acceptance or refused for want of --replan; exit 9 while planning committing anything; the driver pushing, fetching or calling gh.
- Committed tests the `go` check runs: `cmd/vloop/b51_e2e_test.go` holds TestB51StartCommit, TestB51BaseCheckHalt, TestB51NoPlanHalt and TestB51AcceptanceHalt, with stub agents and a bare `origin` in a temporary directory, asserting their worked-example blocks' lines that this task owns (commit subjects, the plan's fields, exit codes, the branch). The worked example's acceptance halt (a gate review exiting non-zero) is not a halt today — a non-zero exit is a FAIL verdict sent back to the planner — so TestB51AcceptanceHalt halts in acceptance in a way that halts today, such as a gate review that times out (exit 7). A task that ships this behaviour and leaves no such test is a violation.
- Earlier tests change only where they pin behaviour this contract changes, and only to the new behaviour: a halt while planning that committed nothing, a failing base check that created no branch, the commits a run makes before `[vloop] plan`, a plan session that sees no state.json. No test or check is weakened or skipped to pass.

**From the last attempt:** A started plan of a brief that has a journal (planned with --replan, then halted or left planning) is refused by a plain `vloop run`: preflight in internal/driver/plan.go passes p.Replan=false to brief.Plannable, so 'already run' counts; the contract says it is planned again with no --replan. No test covers it.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Show an empty plan in vloop status and vloop doctor

`pending` · depends on: none

Once a run starts with an empty plan (T1), `vloop status` and `vloop doctor` would show it as `0/0 done`, which says nothing useful. This task gives an empty plan (a plan with no tasks) its own exact texts, planning or halted, in status and in doctor's plan row (V3), and keeps the --json shape. It does not depend on T1's code: an empty plan written by hand is enough to exercise it.

**Acceptance**

- For a plan with no tasks, `vloop status` prints exactly one line and no task lines: `<run id> — planning · no tasks yet` when it is planning, `<run id> — halted · no tasks yet · vloop run plans it again` when it is halted. While a run holds the lock, the running line (`running: plan for …`) follows that first line, as today.
- `vloop status --json` keeps its shape for an empty plan: `total` 0, `done` 0, `tasks` [] (an empty array, not null), `run_id` and `status` the plan's.
- `vloop doctor`'s `plan` row for an empty plan is `✓ plan planning <brief> — no tasks yet` (a pass) when planning, and `! plan halted while planning <brief> — vloop run plans it again` (a warning) when halted, in the text form and in --json alike. The `branch` row does not change.
- An empty plan is a valid plan for `vloop task validate` (exit 0). Any other plan prints in status and doctor exactly as today.
- Committed tests the `go` check runs: `cmd/vloop/b51_e2e_test.go` holds TestB51StatusDoctor (vloop status and vloop doctor on a started plan in planning), and the four texts and the --json shape are covered by committed tests (there or in internal/cli). A task that ships these texts and leaves no such test is a violation.
- Earlier tests change only where they pin the status of a plan with no tasks, and only to the new text.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Let the guard ignore what a push or a fetch changes

`pending` · depends on: T1

With the start commit in place (T1), the operator can push the work branch and open a draft pull request while the run plans — but a push moves a remote-tracking ref and writes `branch.<name>.remote` and `branch.<name>.merge`, and the guard halts the run with exit 9. This task narrows the guard of S-2 so refs under refs/remotes/ and those two keys, for any branch, no longer halt a run, in every session, gate and check, the base checks included (V4). Everything else the guard watches still halts, with today's messages.

**Acceptance**

- During every session, gate and check (the base checks included, which run right after the start commit), the guard ignores every ref under refs/remotes/ (created, moved or deleted) and the `.git/config` keys `branch.<name>.remote` and `branch.<name>.merge`, for any branch name. A REFS MOVED listing names no ref under refs/remotes/.
- Everything else it watches still halts with exit 9 and the same messages: a local branch, a tag, HEAD, any other `.git/config` key (`branch.<name>.rebase`, `remote.<name>.url`, `core.hooksPath` …) and the git hooks. `run.git-config-ignore` and the built-in editor keys stay ignored.
- Violations the review must rule on: the guard ignoring any ref outside refs/remotes/, or any `.git/config` key but the two named; the driver pushing, fetching or calling gh.
- Committed tests the `go` check runs: `cmd/vloop/b51_e2e_test.go` holds TestB51PushDuringRun (a check pushing with `git push -u origin <run id>` on the base and a plan session running `git fetch origin`: not halted, the plan committed, refs/remotes/origin/&lt;run id&gt; exists, branch.&lt;run id&gt;.remote is origin) and TestB51GuardStillHalts (core.hooksPath, a local branch and branch.&lt;run id&gt;.rebase each halting with exit 9, the last commit `[vloop] start <run id>`). A task that ships this and leaves no such test is a violation.
- Earlier tests change only where they pin the guard halting on a remote-tracking ref or an upstream key, and only to the new behaviour.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Write the merge rule into vloop's section of CLAUDE.md

`pending` · depends on: none

Nothing tells a repository that uses vloop how the current plan survives a merge of the default branch; an earlier project resolved it the wrong way and lost task records. This task adds V5's paragraph to vloop's section of CLAUDE.md, which `vloop init` writes and `vloop upgrade` rewrites, so every repository gets the rule. The playbook's commands it points to are T5's.

**Acceptance**

- vloop's section of CLAUDE.md holds this paragraph exactly, once, after the paragraph that starts `In an interactive session you are the operator's hands` and before the `Written by vloop` line, separated from each by one blank line: `When the default branch has moved, the current plan — .vloop/state/state.json, .vloop/state/plan.md and .vloop/state/gates/ — is one unit, and the work branch's survives whole: never mixed with the default branch's, never replaced by it. Bring the default branch into the work branch with a merge, not a rebase, and keep those three from the work branch; /vloop:operate has the commands. The squash then carries the branch's plan to the default branch. The run records beside them (the run, journal, metrics and brief-review folders, .vloop/interventions/ and .vloop/defects/) are named for their brief, run or date and do not conflict.`
- `vloop init` writes it, and `vloop upgrade` writes it into a repository whose section is an older version's, keeping the text outside the markers unchanged.
- Violation the review must rule on: vloop's section of this repository's own CLAUDE.md edited by hand (`vloop upgrade` writes it, at release); the diff does not touch CLAUDE.md.
- Committed tests the `go` check runs: `cmd/vloop/b51_e2e_test.go` holds TestB51Section (vloop init in a temporary repository, then vloop upgrade in one whose section is an older version's: CLAUDE.md holds the paragraph, once, between the interactive paragraph and `Written by vloop`). Tests that pin the exact section (such as internal/cli/init_test.go and cmd/vloop/b5_e2e_test.go, if they do) change only to the new text.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

### T5 — Put the merge commands, the draft pull request and the new lifecycle in the playbook and the documents

`pending` · depends on: T1, T2, T3, T4

The behaviour of T1 to T4 must be what the operator's playbook and the domain documents say. This task adds V5's merge step and V6's draft pull request to `/vloop:operate`, and updates the domain model, the plan and run documents and the guide's concepts for the start commit, the halt while planning and the narrowed guard (V7). It is documentation only; if it fails review twice on wording rather than on its gate, it is blocked and the operator finishes it by hand.

**Acceptance**

- The playbook's opening rule keeps that merging, pushing, opening pull requests … wait for the operator's explicit go-ahead, every time, and adds that the go-ahead to run a brief also covers pushing its work branch and opening its draft pull request at the start of the run, and nothing else.
- Section 1 gains a step after `vloop run`: as soon as `vloop status` shows `<run id> — planning`, push the work branch (`git push -u origin <run id>`) and open the pull request as a draft (`gh pr create --draft --head <run id>`), titled with the brief's title, its body linking the brief's ticket from `seeds:` — `Closes #<n>` for a GitHub issue, the issue key for Linear — so the tracker moves the ticket to In progress (in GitHub Projects, the "Pull request linked to issue" workflow enabled in the project). It says pushing during the run is safe because the guard ignores what a push changes, and that with no remote or no gh the step is skipped and the operator told.
- Section 5 gains, before the squash-merge, V5's step verbatim: the sentence `When the default branch has moved, or the pull request conflicts, bring it in first — a merge, never a rebase — and keep the work branch's current plan whole:`, the four commands `git merge --no-ff --no-commit <default branch>`, `git rm -rqf --ignore-unmatch -- .vloop/state/state.json .vloop/state/plan.md .vloop/state/gates`, `git checkout HEAD -- .vloop/state`, `git commit --no-edit`, one per line in that order, then `Resolve any other conflict before the commit. Then check the outcome, not the flags: the first line of `vloop status` names the work branch's run id.` Its merge step, with the operator's go-ahead, pushes the work branch, marks the pull request ready (`gh pr ready <run id>`; opens it if there is none), and squash-merges as today, with the trailer. Step 2 of section 1 (make the branch, commit the brief there) stays.
- docs/domain/domain-model.md: S-2 says refs under refs/remotes/ and the keys `branch.<name>.remote` and `branch.<name>.merge` are not watched; R-2's note says `vloop run` makes the work branch before the base checks.
- docs/domain/execution/plan.md: the lifecycle starts at `planning` with the start commit, an empty plan; it has `planning → halted` for a controlled halt while planning and `halted → planning` when `vloop run` plans a started plan again; the text says what V1 and V2 say. docs/domain/execution/run.md: the commits table gains `[vloop] start <run id>` and `[vloop] halted <run id>`; the run folder of a halt while planning is committed with the halt; the guard text matches S-2 (refs/remotes/, `branch.<name>.remote`, `branch.<name>.merge`); a started plan is planned again, and a halted or planning plan with tasks resumes acceptance.
- docs/guide/concepts.md: the exit-code table's row 9 and the exit 9 paragraph near line 46 name the refs and keys the guard ignores; the plan section says a run starts with an empty plan committed. docs/guide/commands.md is regenerated only if a help text changed.
- Every statement matches what T1–T4 built; no document promises a status, an exit code or a commit the code does not make. Nothing outside these documents and the playbook changes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/gate.ps1
```

</details>

### T6 — Close: prove the whole worked example and every earlier gate together

`pending` · depends on: T1, T2, T3, T4, T5

Each earlier task was judged on its own part; this task proves they hold together on the brief's worked example, block by block, with stub agents. It reconciles cmd/vloop/b51_e2e_test.go with the worked example line by line, filling any assertion an earlier task left out, and fixes what a block shows broken. Its gate runs every scenario at once, the status and doctor texts during a real run included.

**Acceptance**

- `cmd/vloop/b51_e2e_test.go` holds TestB51StartCommit, TestB51PushDuringRun, TestB51GuardStillHalts, TestB51BaseCheckHalt, TestB51NoPlanHalt, TestB51AcceptanceHalt, TestB51StatusDoctor and TestB51Section, each asserting every line of its worked-example block (TestB51AcceptanceHalt with a halt that halts, as T1 states), and the `go` check runs them and passes.
- During a run, the plan session sees `vloop status` print `<run id> — planning · no tasks yet` followed by the running line, and doctor's plan row `✓ plan planning <brief> — no tasks yet`; after a halt while planning, status prints `<run id> — halted · no tasks yet · vloop run plans it again` and doctor `! plan halted while planning <brief> — vloop run plans it again`.
- Every earlier task's acceptance still holds; any fix this task makes stays within the brief's contract and changes no earlier test except to the new behaviour.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T6/gate.ps1
```

</details>

