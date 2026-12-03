---
name: vloop-horizon
description: What comes after the current roadmap, as Now / Next / Later — configurable merge and branch strategy (now), the documentation layer for the design act (next), a project-level driver over a project-state.json (later). Kept apart from the roadmap so ideas cannot leak into it; nothing in the roadmap depends on it.
kind: design-note
status: idea
created: 2026-09-30
---
# vloop — horizon

The roadmap (`docs/design-notes/vloop-roadmap.md`) is the plan to v1.0: one
brief per slice, built in order. This note holds what comes **after** it, as
**Now / Next / Later**:

- **Now** — the first thing after v1.0; decided enough to brief.
- **Next** — wanted, with open questions.
- **Later** — an idea worth keeping, not yet worth designing.

Nothing here binds a brief; a brief may cite an entry only once the operator has
promoted it into the roadmap.

## Now

*Promoted 2026-10-03:* the gate model, the interventions entry and the quality
pass are the v2.0 release, planned in `docs/design-notes/vloop-v2.0-roadmap.md`
(B9, B10, B11). Their entries there carry the direction recorded here.

### Configurable merge strategy and work-branch retention

*Noted 2026-10-01, by the operator.*

Today a brief's work branch is squash-merged and kept, by convention the
operator (or `/vloop:operate`) follows: the squash keeps the default branch one
commit per brief, and the kept branch is the evidence of how it was built — one
commit per iteration, each by a fresh session. That suits this repository; it
will not suit every team.

- **Merge strategy**: `squash` (today), `merge` (keep the iteration commits on
  the default branch), `rebase`. A config key, with the trailer `Vloop-Brief:`
  carried by whichever commit the strategy produces, so `--blame` and release
  detection keep working.
- **Branch retention**: `keep` (today), `delete` after merge, or `archive` (a
  tag such as `vloop/<run id>` before deleting), so the evidence survives a team
  that prunes branches.
- `brief close` prints the merge command for the configured strategy;
  `/vloop:operate` follows it. vloop still never merges by itself.

Not for v1; ready to brief once v1.0 is tagged.

## Next

### The documentation layer for the design act

*Parked 2026-09-30, by the operator, to keep the focus on v1.*

The domain root (`docs/domain/`) exists and is what the design act walks to cite
precise rules. Still parked: a use-cases root (the operator and the session
kinds as actors, the use cases a project driver would automate, each linked to
the interventions seen in it), an `architecture-decisions/` root (starting with
"the brief carries precise references; planners distribute, never discover"),
and a top-level `docs/README-docs.md`.

### Interventions across project types

Interventions and defects are recorded per repository. Their value is in the
patterns across projects — which kinds of intervention a NestJS service needs
that a Go CLI does not — so the export carries each repository's stacks, and
analysis across a workspace can group by them. What remains open is the
analysis itself: which questions to ask of the data, and what would change in
the loop because of the answers.

## Later

### A project-level driver over `project-state.json`

*Noted 2026-09-30, by the operator. A first step, run by the operate skill over
GitHub issues, is designed in `docs/design-notes/issue-queue.md` (2026-12-03).*

#### The observation

The roadmap has turned into a runbook. Each row names a brief, what it owns and
what it depends on, and the notes around it carry the context needed to seed
the next brief. That is the same shape one level up as `state.json` is to a
brief: a list of units of work with dependencies, a status each, and a driver
that picks the next ready one. At the task level the driver is `vloop run`; at
the project level it is, today, the operator.

#### The idea

A `project-state.json` — the roadmap as data — and a driver over it:

- **Entries are briefs**: name, status (`idea`, `draft`, `ready`, `running`,
  `verifying`, `consumed`, `abandoned`), `depends-on`, and the context that
  seeds the brief (what it owns, the decisions it inherits, the lessons in its
  constraints).
- **The driver schedules**: every brief whose dependencies are consumed is
  ready, and ready briefs can run **concurrently**, each on its own work branch
  in its own worktree, each a `vloop run` with its own budget.
- **The roadmap becomes a view** rendered from `project-state.json`, the way
  `plan.md` is rendered from `state.json` — read by humans, never parsed back.

#### Why it fits what exists

- `depends-on`, `brief list` (dependency order, ready vs blocked) and the
  `abandoned` status already model the graph.
- Runs are isolated per work branch, and metrics and defects are keyed by brief,
  so concurrent runs aggregate without collision; `--workspace` already reads
  across repositories.
- `/vloop:operate` describes the per-brief loop the project driver would repeat.

#### Evidence so far

`docs/design-notes/vloop-interventions-b1-b4.md`: 38 operator interventions
across B1–B4, by kind and by whether a driver could do them. In short: ceremony
and halts are automatable, verification mostly is (by gates on real data and
log checks), direction and decisions cluster in the design act and stay human,
and carrying context forward is the gap. The records since B5 are in
`.vloop/interventions/`.

#### What it has to answer first

- **The human gates between briefs.** A dependency is complete when a brief is
  *consumed and merged* — which today means the operator verified it, recorded
  findings and merged. Concurrency multiplies runs, not operators. Which of those
  steps can be automated, and which must stay a human decision, decides how much
  parallelism is real.
- **Briefs that do not exist yet.** Roadmap rows say "not written". Writing a
  brief is the design act, which is upstream of vloop by decision. Either the
  project driver only schedules briefs a human made `ready`, or it gains a
  design step — a much bigger claim.
- **Conflicts between concurrent briefs.** Two briefs touching the same files
  merge badly. The roadmap's "Owns" column is informal; the driver would need
  ownership it can check (files or areas per brief), or serialise overlapping
  briefs.
- **Budgets and pacing**: a project-wide cost ceiling, how many runs at once,
  and what one halted brief does to its dependents.
- **Rebasing**: a brief planned against a base that moves while a sibling
  merges. Re-plan, rebase, or pin and merge in order?
- **Lessons flowing forward**: today the operator carries a run's lessons into
  the next brief's constraints by hand (BSD tools, refs). A project driver needs
  somewhere to put them that the next brief's design step reads.
