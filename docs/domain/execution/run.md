---
name: run
description: Binds the Run and Iteration entities — the run folder, the iteration record and its outcomes, the driver's commits and their subjects, the work branch, budgets, and the exit codes a run ends with
---
# Run and Iteration

A **run** is one invocation of the driver on a plan; a brief may take several.
An **iteration** is one pass over one task. *Part of
[execution](execution-context.md).*

## The run folder

`.vloop/state/runs/<run id>/<YYYYMMDD-HHMMSS>/` (the shell loop's is
`.loop/state/runs/<branch>/<folder>/`):

```
sessions/NNN-<phase>.json   one session record each (session/v3)
iterations.jsonl            one iteration record per line (iteration/v1)
reports/NNN-verdict.json    the verdict of iteration NNN (verdict/v1)
gates/T<n>.log              the last gate output per task
gates/base-T<n>.log         the task's gate on the base, at acceptance
checks/<name>.log           the last output of each check; final-<name>.log for the final pass
reports/gate-review-<round>.json  the gate review's verdict
reports/verify.json         the verify session's report (verify/v2), when the run completed and run.verify is on
run.log                     the driver's own log (the shell loop's is loop.log)
```

The run folder of a run that halted during acceptance (exit 9) is kept, not
deleted: the plan commit that follows the resumed acceptance includes it, with
the folder of the run that resumed, so the brief owns both and its metrics count
both plan sessions. A controlled halt while planning commits its run folder with
the halted plan, as `[vloop] halted <run id>` (see
[plan](plan.md#halts-while-planning)).

The driver buffers `run.log` and writes it only just before each commit, and
the metrics snapshot into the next commit, so no tracked file is dirty while a
session or a gate runs. Before each commit it checks that HEAD is where it was
(a session or gate that moved refs, a key of `.git/config` outside `run.git-config-ignore` and the built-in editor keys, or the git hooks halts the run, exit 9; refs under refs/remotes/ and the keys `branch.<name>.remote` and `branch.<name>.merge`, for any branch name, are not watched, so a push or a fetch does not halt it; so does a Copilot session that ran a call its fence denies, FENCE BYPASSED, or whose fence hook's binary changed, HOOK CHANGED). A gate that disputes itself
(`gate_dispute` in a proposal) is ruled by the gate review session: upheld
(an attempt is charged), replaced by the loop under the checks of the task
document (`by: loop`), or sent to the operator, which makes the task
`awaiting-operator` and charges no attempt. A work session may also end with an
`operator_request`, which the review concurs with (the task awaits the operator)
or rejects (an attempt is charged).

Before planning, the preflight requires a `ready` brief that passes the check,
with its dependencies consumed, and a clean tree (R-4), at least one check, and
the gate scratch folders git-ignored. The driver then starts the run: the work
branch, and an empty plan committed as `[vloop] start <run id>` (see
[plan](plan.md#the-start-of-a-run)). Every check must then pass on the base before
the plan session. A run folder left uncommitted for the same run id does not make
the tree dirty; the plan commit records it. Every gate and session
runs under a timeout — `run.gate-timeout` and `run.session-timeout`, in minutes
— and leaves no process behind; a timed-out gate fails like any failed gate and is not re-run.

A brief owns every run folder whose log says it planned from the brief or
resumed its run id; a folder that did neither is ignored.

## The iteration record — `iteration/v2`

`run_id`, `iteration`, `task`, `attempt`, `outcome`, `checks` (`[{name, exit, duration_ms, log}]`, the checks that ran), `gate` (`{exit,
duration_ms, flaky}`, or null when no gate ran; `flaky` is true when the gate failed and then passed on its one immediate re-run, which charges no attempt and yields an `env` defect), `started`, `ended`.

| Outcome | Meaning | Task becomes |
| --- | --- | --- |
| `done` | gates passed, review PASS | done |
| `gate_failed` | a gate failed; no review | pending, attempts+1 |
| `rejected` | review FAIL | pending, attempts+1 |
| `blocked` | the work session could not finish | pending, attempts+1 |
| `check_failed` | a gate passed and a check whose paths match the changes failed; no review | pending, attempts+1 |
| `session_error` | a session failed to run | — the run halts |

After a done iteration whose gates all passed, the driver runs the checks whose
paths match what the iteration changed (untracked files included), stops at the
first failure and never re-runs one. When the last task is done every check runs
once more in a **final pass**: a check that fails there ends the run blocked,
exit 2. A resume with every task done repeats the final pass.

After the final pass of a complete run, and before the run commit, one **verify
session** (phase `verify`, `/vloop:verify`, no argument) runs when `run.verify`
is `true`. It checks the worked example, the contract and the surfaces against a
fresh build, and the driver keeps its report as `reports/verify.json`. It is
advisory: a finding, a missing report, a failed session or a reached cost
ceiling is a warning, the run still ends `complete`, exit 0, and a resume with
every task done repeats the final pass, then the verify session.

The driver **clears** `.vloop/tmp/` — every entry but `.running`, the run's
lock — at run start, before every work session, before the final pass and
before the verify session (S1), so no session's scratch reaches a check. It is
not cleared between the plan session's rounds or between a work session and its
review: those hand-offs survive. A resume of a started plan (no tasks,
`planning` or `halted`) plans it again; a resume of a `planning` or `halted` plan
with tasks, no passed gate review and iteration 0 resumes acceptance (see
[plan](plan.md#acceptance)). v1 records stay readable.

The shell loop writes `gate_fail` and `review_fail` for the middle two; vloop
reads both spellings.

## Commits

One per iteration, made by the driver, covering code, plan, journal and
telemetry (R-1). Subjects:

| Subject | When |
| --- | --- |
| `[vloop] start <run id>` | when a fresh plan starts, before the base checks: the empty plan |
| `[vloop] plan <run id>` | after planning |
| `[vloop] halted <run id>` | at a controlled halt while planning |
| `[vloop] <task>: <outcome>` | after each iteration |
| `[vloop] run <run id>/<folder>: <status>` | at the end of a run |
| `[vloop] close <run id>` | at close, with `Vloop-Brief: <name>` (M-6) |

The shell loop's are the same with `[loop]`. A brief owns its latest plan
commit, the last run commit after it, and the task commits between.

## The work branch

Every run happens on a branch named for the run id, never the default branch
(R-2). The branch is kept after the squash-merge: its per-iteration commits are
the evidence of how the brief was built.

## Budgets and endings

Per run: iterations (default 30), cost (default $40), attempts per task (3),
no-progress streak (2), iterations per closed task (3.0, after 6). A run ends
with one exit code (R-3):

| Exit | Ending | Resumable as is |
| --- | --- | --- |
| 0 | complete | — |
| 1 | preflight or failure | after fixing the cause |
| 2 | usage, or blocked, including a plan the gate review failed twice and a final pass that failed | no — a human decides |
| 3 | stalled | yes, once understood |
| 4 | max iterations | yes |
| 5 | not converging | no |
| 6 | cost ceiling | yes, with a higher ceiling |
| 7 | session error | no |
| 8 | repeat blocked, nothing changed | no |
| 9 | refs or repository configuration moved, or a Copilot session got past its fence; the halt commits nothing | no — restore the refs first; during acceptance, resumable once restored, by resuming acceptance (no second plan session) |
| 10 | needs the operator: no task is ready and one is `awaiting-operator` | yes, after `vloop task resume` |

## Gaps

- The shell loop writes its own layout, which vloop reads (B3); `vloop run` writes the one above.
- The shell loop records no gate duration and no wall clock beyond commit times.
