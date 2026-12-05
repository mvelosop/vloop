---
name: plan
description: Binds the Plan aggregate — state.json's fields, its lifecycle from planning through running to complete, blocked, stalled or halted, how a run's ending maps onto it, and who may change it
---
# Plan

A brief decomposed into tasks, in `state.json` (`state/v2`; `vloop run` never resumes a `state/v1` plan — an unfinished one is refused, a complete one is replaced by the next brief's plan). *Part of
[execution](execution-context.md).*

A complete `state/v2` plan of another brief does not block the next brief either: `vloop run` naming another brief does not validate it, and `vloop doctor` run on its own reports every complete `state/v2` plan as a pass; a resumed plan, or one not complete, is validated.

## Fields

| Field | Meaning |
| --- | --- |
| `run_id` | the brief's run id |
| `brief` | the brief's path |
| `base` | the commit every gate compares against, pinned at planning |
| `branch` | the branch the plan belongs to (P-1) |
| `shell` | the shell its gates are written for (P-5) |
| `status` | below |
| `iteration` | iterations so far, across runs |
| `created`, `updated` | RFC 3339 UTC |
| `tasks` | the [tasks](task.md), in plan order |
| `checks` | the repository's tests and health checks, copied from the config's `[[check]]` tables: `{name, paths, run}`; at least one (P-3, P-7) |
| `gate_scratch` | the config's `run.gate-scratch` folders, copied into the plan |
| `gate_review` | the gate review's outcome: `{rounds, verdict}`, set once the review has run |

## Lifecycle

```mermaid
stateDiagram-v2
  [*] --> planning : start commit, an empty plan
  planning --> planning : halted in acceptance (exit 9), resume acceptance
  planning --> halted : a controlled halt while planning (any exit but 9)
  halted --> planning : vloop run plans a started plan again, or resumes acceptance
  planning --> running : plan valid, gate review passed
  running --> complete : every task done (exit 0)
  running --> blocked : a task blocked (exit 2)
  running --> stalled : no progress twice (exit 3)
  running --> halted : a budget, a session error, repeat blocked, refs moved (exits 4–9)
  blocked --> running : operator amends, re-runs
  stalled --> running : operator amends, re-runs
  halted --> running : re-run
  complete --> [*]
```

A run that has begun work ends `halted` on every ending that is neither
complete nor blocked nor stalled: max iterations (4) and cost ceiling (6) are
resumable as they are; not converging (5), session error (7), repeat blocked
(8) and refs moved (9) want the operator first. A controlled halt while
planning leaves `halted` too, whatever its exit code (see [Halts while
planning](#halts-while-planning)).

`planning` is the status of a plan that has not passed acceptance, from the
empty plan of the start commit on. The driver stamps the plan on load —
`run_id`, `brief` and `branch` are written with `planning` as soon as the plan
session's plan is loaded, before any gate runs — so a halt during acceptance
leaves a plan that names its run and is resumable.

## The start of a run

An **empty plan** is a plan with no tasks. When `vloop run` plans a brief afresh
(not when it resumes an accepted plan or resumes acceptance), then after every
refusal that changes nothing and before the base checks, the driver:

1. on the default branch, makes the work branch named for the run id and switches
   to it (on another branch it stays there);
2. removes the previous plan, `plan.md` and the gate folders;
3. writes the empty plan: `run_id`, `brief` and `branch` of the new run, `status`
   `planning`, `iteration` 0, `shell`, `checks` and `gate_scratch` from the
   configuration, `gate_review` `{rounds: 0, verdict: ""}`, no tasks, and `base`
   the commit the run starts from;
4. commits those changes, all under `.vloop/state/`, as `[vloop] start <run id>`.

Then the base checks run and planning goes on. The plan session writes the plan
over the empty one and pins its `base`; `[vloop] plan <run id>` follows
acceptance. No `plan.md` is written for an empty plan.

## Halts while planning

A **controlled halt** while planning is any halt after the start commit and
before the plan is accepted, other than exit 9. It sets `status` `halted` and
commits the plan with the run folder as `[vloop] halted <run id>`; its exit code
and message are the halt's own. What the plan holds depends on where the run
halted:

- No plan loaded yet, or the plan discarded (a check failing on the base, a plan
  session that fails or produces no plan, a plan not fit after its rounds, a
  check-gap halt): the empty plan.
- A plan loaded and stamped, in acceptance (a base gate that errors, a gate
  review session that fails or times out, a backstop): the plan with its tasks.
  `vloop run` resumes its acceptance, and no plan session runs again.

A plan **is started** when it is empty and `planning` or `halted`. `vloop run` on
a started plan, naming its brief or on its branch with no brief named, plans it
again from round 1: the brief check a fresh plan gets (R-4), the base checks, the
plan session and acceptance, with no `--replan` and no new start commit.

A plan with no tasks is no plan: a plan session that removes the plan or leaves
one with no tasks produced no plan, and the run halts with `planning produced no
.vloop/state/state.json` (exit 1).

An exit 9 while planning commits nothing: `HEAD` stays at the last commit and the
working tree is what the halt left. A run killed while planning commits nothing
either.

A plan the gate review failed twice is not a halted plan: it is saved `blocked`,
with its tasks, and committed as the plan.

## Acceptance

The plan session writes the plan and the gate folders
`.vloop/state/gates/<id>/` (S-4). Before any work the driver accepts it: the
schema and the shape of the gates, every gate run on the base (one that passes,
or changes the tree, goes back to the planner), then the **gate review**.
Acceptance problems and review findings share two rounds; a plan the gate
review failed twice is saved blocked and the run ends with exit 2. A
`check-gap` finding, in any round, ends the run at once with exit 2: nothing is
sent back and no task is kept (the empty plan is committed `halted`), and the
operator adds the missing check and re-runs (P-8). Every check must pass on the
base before planning, and there must be at least one.

The plan stays `planning` until acceptance passes or a controlled halt makes it
`halted`. If the run halts during acceptance (a gate or the review changed
`.git/config` or a ref, or a Copilot session got past its fence, exit 9),
`vloop run` on the same brief resumes acceptance of that run id: no second plan
session runs, the base gates of the current round run again — a halted gate's
evidence is not trusted — and the gate review follows. The run folder of the
halted acceptance is kept, and the plan commit includes it. Work starts only
once the gate review has passed: no path from `planning` to `running` skips it.

## Rules

- One plan per repo, owned by its branch; a new brief resets it (P-1). Resuming
  on another branch than the one that planned needs the brief named again.
- Only the driver changes `status` (P-2); `vloop task …` amends a plan between
  runs (gates under `.vloop/state/gates/` change only through `task verify`), validating the whole plan before writing and refusing to write an
  invalid one.
- The plan is written as 2-space-indented JSON in schema key order; loading and
  saving an unchanged plan is byte-for-byte stable.
- `status --markdown` renders the plan for humans; nothing parses that back.

## Gaps

- The shell loop writes its run's ending as the plan status verbatim
  (`max_iterations`, `session_error`, `refs_moved`…), not `halted`; `state/v1`'s
  six values are what `vloop run` writes: it stamps `run_id` (the brief's run id: its name without `.loop-brief`), `brief` and `branch`, and sets `status` `planning`, `running`, then `complete`, `blocked`, `stalled` or `halted`.
