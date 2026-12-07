---
name: B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes.loop-brief
description: Let an independent session rule on a gate dispute inside the run, and let a work session ask the operator for one action, so a run stops for a person only when a second session agrees, on a task state and an exit code of their own
kind: brief
status: consumed
created: 2026-12-06
seeds: Issues #52 (a formal escalation channel; worker and reviewer agree a step needs the operator) and #149 (resolve obvious gate disputes inside the loop instead of halting), with the operator's decisions of 2026-12-06
depends-on: [B20261205-0915-b51-i209-plan-start-and-merge.loop-brief]
---
# Brief — vloop B52: operator requests and gate disputes, ruled inside the run

- **Starting point:** extends `main` as it stands when the run starts, with
  this brief's ready commit on the run branch. The planner pins `HEAD` at
  planning as the **base** every gate compares against, never `HEAD~n`.
- **Produced by:** the operator's decisions on 2026-12-06: one brief for both
  issues; a loop replacement may change a gate's command, its gate folder or
  both; `run.gate-dispute` defaults to `auto`; the review rules on operator
  requests and the gate review on disputes; a new task state and exit code, with
  `vloop task resume`; a replacement is accepted only if it fails on the base
  and passes on the work. The details by the author, listed under "Decided here".
- **Roadmap:** the row for B52 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-06, macOS (darwin/arm64), go1.27.1, PowerShell 7.6.6.
  `vloop doctor` (0.15.0-rc.10): 0 problems, 0 warnings. `go run ./tools/check`
  passes on `main` (`f98d0c7a`). `git check-ignore`: the new test file, the two
  new schemas and the intervention files reach the commit; the session files
  under `.vloop/tmp/` are ignored, as they must be. No new or changed
  `[[check]]`, so no guard to run.
- **Review:** `vloop brief review` (Claude, opus), one round, 2026-12-06:
  `ASK`, 14 findings, all settled by the author: E5's third condition moved
  from the plan's base to the tree before the task's first iteration (the
  base proved nothing for a task that builds on earlier ones), the one change
  the operator should look at; the task's `escalation` object, so `resume`
  parses no notes; a declined dispute records a `decision`, no defect;
  `needs_operator` for every path to the operator, in `iteration/v2` and `v3`;
  the ruling session's input files named; `task reset` stated; S-3 updated; the
  docs that tests pin updated with their task; the worked example completed
  (every E5 failure, escalate, no ruling, decline, a dispute's resume) and its
  iteration number fixed; the config message literal; the real-data check moved
  to the operator's acceptance; the dispute counts re-measured. After the
  review the operator added the diagrams (E8: the changed ones redrawn as SVG,
  their own task), documentation only and not re-reviewed.
- **Run environment:** macOS (the driver's end-to-end tests use stub agents
  that are shell scripts and skip on Windows, as today); gates in pwsh. No
  session uses the network, the real agents or GitHub.

## Executive summary

A run halts for a person whenever a work session disputes its gate, even when
the dispute is obvious. In this repository a dispute halted a run 16 times
since B8, on 15 tasks (the run logs' `GATE DISPUTE` lines), and every dispute
was right when raised. Of the 20 gates the operator replaced
(`gate_history`, `by: operator`, on `main`), the 18 since gate folders exist
(B10) changed only the folder and the 2 in B8 only the command. A work session that needs one action only the
operator can take has no way to say so: it blocks, often twice, and the run ends
with exit 8 and a reason the operator digs out of the notes. Nothing independent
looks at either before the halt.

**The goal:** an obvious gate dispute is settled inside the run by an
independent gate review; a work session can ask the operator for one action,
and the review must agree before the run stops; and when a person is needed,
the task says so with its own state, the run with its own exit code, and the
operator answers with one command.

- **E1 — a task that awaits the operator.** A new task status,
  `awaiting-operator`, and a new run ending, exit 10. Other tasks go on.
- **E2 — `vloop task resume`.** The operator's answer: what they did, or why
  they decline. It records the intervention.
- **E3 — operator requests.** A work session may end with a request instead of
  a result; the review concurs or rejects it.
- **E4 — gate disputes, ruled in the run.** With `run.gate-dispute = auto`, the
  default, the gate review upholds the gate, replaces it, or sends the dispute
  to the operator.
- **E5 — a replacement the driver can check.** Gate shape, no check run, fails
  without the task's work, passes with it; recorded in `gate_history` with `by: loop`.
- **E6 — metrics.** Disputes and requests, and how they were ruled, per brief.
- **E7 — the skills.** Work, review, gate review, verify and the operator's
  playbook.
- **E8 — the documents.** The domain, the guide, the README and `vloop run`'s
  help; the diagrams this brief changes become SVG, in the style of the guide's
  session-types diagram.

What does not change: the plan's acceptance and its gate review, `vloop task
verify`, `task reset` (which, as today, returns any task to `pending`), the
other exit codes and when they happen, the commit per
iteration, and what a session may write.

## What it is

Two ways a run asks for a person become one channel with a check in front of
it. A work session's claim that its gate is wrong, or that it needs the operator,
goes first to a second session that did not do the work; only what that session
agrees with stops the task, in a state of its own that the operator answers with
`vloop task resume`. It is for every repository that uses vloop, starting with
this one.

## Why this shape, and what was rejected

Decided with the operator on 2026-12-06. **Do not re-litigate these**; the
planner inherits them.

- **One brief for both issues.** They share the state, the exit code, the
  resume command and the records.
  *Rejected:* two briefs, which would build the state twice or leave one issue
  on the other's half-built channel.
- **A replacement may change the command, the gate folder, or both**, as
  `vloop task verify` does. Every gate the operator replaced since B10 changed
  only its folder (a script or an oracle); the command, `pwsh
  .vloop/state/gates/<id>/gate.ps1` or `sh …/gate.sh`, stayed as it was.
  *Rejected:* the command only, which would have settled none of the disputes
  since gate folders exist (B10).
- **`run.gate-dispute` defaults to `auto`.** Every one of the 16 disputes was
  right when raised.
  *Rejected:* `halt` by default, which keeps the halts that cost the most
  operator time for the least judgement. The release notes say it changes the
  behaviour of every repository that upgrades.
- **Each claim is judged by the skill that knows its subject.** The gate review
  rules on a dispute: it already judges gates (wrong reason, task reach, P-8).
  The review rules on an operator request: it already reads the diff and the
  acceptance (S-3).
  *Rejected:* one new arbitration skill for both, which would copy the criteria
  of the other two.
- **A state and an exit code of their own.** `awaiting-operator` and exit 10,
  answered with `vloop task resume`. An escalated dispute and a concurred
  request end in the same place.
  *Rejected:* reusing `blocked` and exit 2 with a structured note, which keeps
  the confusion #52 describes.
- **The driver accepts a replacement only on what it can check itself**: the
  gate-shape rules, no check's `run` text, a failure on the tree as it was
  before the task's first iteration, and a pass on the work. The P-8 judgement
  itself is the gate review's.
  *Rejected:* a failure on the plan's base, which the operator first chose:
  for a task that builds on earlier tasks almost any gate fails there (a call
  to a command an earlier task adds), so it proves nothing about this task.
  *Rejected:* trusting the ruling alone, which would let one session loosen a
  gate until anything passes; and a parse of the gate for P-8, which no shell
  parse can do reliably (`internal/driver/gateshape.go` says so of its own rules).
- **A loop replacement records no intervention.** An intervention records what
  a person did; the replacement is in `gate_history` (`by: loop`), in the run's
  output, in the metrics (E6), and verify judges it (E7).
  *Rejected:* an automatic intervention per replacement, which would count the
  loop's own work as the operator's.

## Binding references

- `docs/domain/domain-model.md` — P-2 (only the driver changes status), P-4
  (gate history records who replaced a gate), P-8 (what a gate may run), S-2 and
  S-4 (what sessions may write), S-3 (the review judges independently), R-1 (one
  commit per iteration), R-3 (the exit codes, which gain 10), M-4 (a replaced
  gate's earlier failures become `origin: plan`)
- `docs/domain/execution/task.md` — the task lifecycle and "The gate": the
  dispute paragraph this brief rewrites
- `docs/domain/execution/execution-context.md` — the iteration's sequence
  diagram, which gains the two rulings
- `docs/domain/execution/run.md` — how a run ends, and the dispute line it
  states today
- `docs/domain/execution/session.md` — the proposal's fields, which gain
  `operator_request`
- `internal/driver/iterate.go` — the iteration: where a dispute blocks today
  (the `w.dispute` branches), the stall count, `repeatBlocked`, and the endings
- `internal/driver/acceptance.go` — `baseGates`: how a gate is run on the base
  and what counts as a problem there
- `internal/driver/gateshape.go` — `GateShapeProblems`, the gate-shape rules a
  replacement must pass
- `internal/state/fixtures.go` — `RecordGate`: how a replacement is recorded in
  `gate_history` and the fixtures re-stamped
- `internal/intervention/intervention.go` — `Add` and `NewInput`, which
  `vloop task resume` uses
- `internal/metrics/defects.go` — `Derive`: the M-4 reclassification
- `plugin/skills/work/SKILL.md` — "Blocked" and "Disputing a gate"
- `plugin/skills/review/SKILL.md` — the review's evidence and verdict
- `plugin/skills/gate-review/SKILL.md` — the gate review's three checks and its
  finding kinds
- `plugin/skills/verify/SKILL.md` — what verify reports
- `plugin/skills/operate/SKILL.md` — the halt table and step 2a
- `internal/budget/budget.go` — the skills' word ceilings and how one is raised

## Behaviour contract

### E1 — a task that awaits the operator

- A task's status may be `awaiting-operator`, besides `pending`, `done` and
  `blocked` (the state schema's task status enum). Only the driver sets it
  (P-2); `vloop task resume` clears it, and `vloop task reset` as well, as it
  returns any task to `pending` today, recording nothing.
- While a task awaits the operator it carries an `escalation` object in the
  plan (optional in the state schema), which the driver writes and `resume` and
  `reset` remove:
  `{"source": "request" | "dispute", "summary": "<text>", "trigger": "<text>", "context": "<text>", "kind": "<kind>", "automatable": "<yes|partly|no>", "run": "<run id>", "iteration": <n>}`;
  `kind` and `automatable` only for a request. E3 to E5 say what each field
  holds. The task's notes say the same for people and for the next session.
- A task that awaits the operator is not ready, like a blocked one: the run goes
  on with every other task that is ready, and a task that depends on it waits.
- An iteration that leaves its task `awaiting-operator` charges no attempt and
  is not counted as a stall (today the stall count takes every iteration that
  closed nothing and charged no attempt).
- When no task is ready and at least one awaits the operator, the run ends with
  **exit 10**, plan status `blocked`, and prints for each such task, in plan
  order:

  ```
  T3 awaits the operator — vloop task show T3; act, then vloop task resume T3 --note '<what you did>' or --decline '<why not>'
  ```

  When none awaits the operator, the endings are as today (exit 2 when nothing
  is ready).
- `vloop status` adds ` · 1 awaiting the operator` after the blocked count when
  the count is 1 or more, and prints nothing new otherwise:

  ```
  B20990101-0000-b — blocked · 2/4 done · 0 blocked · 1 awaiting the operator · iteration 6
  ```

  The task line shows the status `awaiting-operator`. `vloop status --json`
  gains `"awaiting_operator": <n>`, always present.
- `vloop run --help` lists `10 needs the operator`.
- `vloop schema list` gains `gate-ruling/v1` and `request-ruling/v1`; the
  tests that pin the list change only to add them.
- Every iteration that leaves its task `awaiting-operator`, by any path of E3
  to E5, has the outcome `needs_operator`, so `repeatBlocked` never sees it as
  a blocked claim.

### E2 — `vloop task resume`

```
vloop task resume <id> --note '<what you did>'
vloop task resume <id> --decline '<why not>'
```

- Exactly one of `--note` and `--decline`, not empty; otherwise a usage error,
  exit 2: `vloop: give exactly one of --note and --decline`.
- A task that does not await the operator: exit 1,
  `vloop: T2 is pending, not awaiting the operator` (its status in place of
  `pending`). An unknown id is refused as the other `vloop task` commands refuse
  it.
- The task becomes `pending`, its attempts unchanged. Its notes become
  `operator: <text>` (or `operator declined: <text>`), a blank line, then the
  notes it had. The next work session reads them as it reads notes today.
- It records one intervention with `Add`, from the task's `escalation`:
  phase `halt`, by `operator`, summary, trigger and context as stored, done the
  note or `declined: <text>`;
  - a request: kind and automatable as stored;
  - a dispute answered with `--note`: kind `verification-finding`, origin
    `plan`, automatable `partly` (the gate was the defect);
  - a dispute answered with `--decline`: kind `decision`, automatable `no`, no
    origin (the gate stands; no defect is counted).

  The stored context is `run <run id>, iteration <n>; ` followed by why it
  reached the operator: `the review concurred: <reason>`,
  `the gate review escalated: <reason>`, `the replacement gate <problem>`,
  `a second dispute on the same task` or `run.gate-dispute = halt`.
- It prints `T3 resumed — pending; recorded <path of the intervention>` and
  commits nothing, like `vloop task verify`. The fences deny it to every session,
  as they deny `vloop task verify`.

### E3 — operator requests

- A work session may end with `outcome: "blocked"` and an `operator_request`
  instead of a `gate_dispute` (never both: the proposal schema refuses a
  proposal with both). Its fields, all strings, all required:
  - `needed` — the action: the exact command or change, and the files;
  - `why` — why the loop cannot do it, citing the rule or constraint;
  - `done` — what the session already did;
  - `check` — how to verify once the operator has acted;
  - `kind` — `repair` or `context-supply`;
  - `automatable` — `yes`, `partly` or `no`.
- The driver runs the gates as for a blocked claim, runs no check, and starts
  the review session on the task as today (`/vloop:review <id>`); no second
  review. Seeing `operator_request` in the proposal, the review writes
  .vloop/tmp/request-ruling.json, a new schema `request-ruling/v1`:
  `{"schema": "request-ruling/v1", "task": "<id>", "ruling": "concur" | "reject", "reason": "<text>"}`.
  It concurs when the request is necessary, minimal and correct, and the work
  could not be done within the rules; otherwise it rejects. A missing or invalid
  ruling is a reject.
- **Concur:** the task becomes `awaiting-operator`, its `escalation` source
  `request`, summary `<id> needed the operator: <needed>`, trigger `<why>`, kind
  and automatable from the request, and notes
  `operator request: <needed>`, then `why: <why>`, `check: <check>`,
  `kind: <kind> · automatable: <automatable>` and
  `the review concurred: <reason>`, one per line. The work is committed with the iteration, as today. The
  driver prints `   OPERATOR REQUEST T3 — the review concurred; T3 awaits the operator`.
- **Reject:** as a review FAIL today: outcome `rejected`, one attempt charged,
  notes `operator request rejected: <reason>`. The driver prints
  `   OPERATOR REQUEST T3 — the review rejected it; back to work`.

### E4 — gate disputes, ruled in the run

- New key `run.gate-dispute`: `auto` (default) or `halt`; config file and
  config.local.toml both, env `VLOOP_RUN_GATE_DISPUTE`; any other value is
  refused as `run.second-review` refuses one.
- **Every dispute that reaches the operator** (`halt`, `escalate`, a second
  dispute, a failed replacement) stores the `escalation` source `dispute`,
  summary `<id>'s gate was disputed: <reason>`, trigger `<evidence>`.
- **`halt`:** the dispute goes to the operator with no ruling: the task becomes
  `awaiting-operator`, its notes the dispute (`gate disputed: <reason> —
  <evidence>`, as today) then `run.gate-dispute = halt`; no review, no attempt
  charged. Printed: `   GATE DISPUTE T3 — awaits the operator (run.gate-dispute = halt)`.
- **`auto`:** the driver starts a session of the gate review's kind (its agent,
  model and effort) with `/vloop:gate-review <id>`; with an argument the skill
  rules on that task's dispute. The session reads the task, the brief, the gate
  and its folder, the dispute, and the gate's output on the work: the driver runs
  the task's gate on the work first and writes .vloop/tmp/gate-dispute.json,
  `{"task": "<id>", "reason": "<text>", "evidence": "<text>", "verify": "<the current command>", "exit": <the gate's exit code>}`,
  and the gate's output as .vloop/tmp/gate-dispute.log. It writes .vloop/tmp/gate-ruling.json, a new
  schema `gate-ruling/v1`:
  `{"schema": "gate-ruling/v1", "task": "<id>", "ruling": "uphold" | "replace" | "escalate", "reason": "<text>", "verify": "<command>"}`;
  `verify` is required with `replace` and is the new command, or the current one
  when only the folder changes. A replacement gate folder, when there is one, is
  `.vloop/tmp/gate-ruling/<id>/`, whole: it replaces `.vloop/state/gates/<id>/`.
  A `replace` that changes neither, or a missing or invalid ruling, counts as
  `escalate`.
  - **uphold:** the task goes back to work: outcome `rejected`, one attempt
    charged, notes `gate dispute upheld: <reason>`. Printed:
    `   GATE DISPUTE T3 — the gate review upheld the gate; back to work`.
  - **replace:** E5.
  - **escalate:** `awaiting-operator`, notes the dispute then
    `the gate review escalated: <reason>`, no attempt charged. Printed:
    `   GATE DISPUTE T3 — the gate review escalated it; T3 awaits the operator`.
- **A second dispute** on a task whose gate the loop already upheld or replaced
  in this plan goes to the operator with no ruling, notes the dispute then
  `a second dispute on the same task`. Printed:
  `   GATE DISPUTE T3 — a second dispute on the same task; T3 awaits the operator`.
  The count reads the plan's iteration records, so it holds across resumed runs.
- A ruling session that fails to run is handled as a review session that fails
  to run is today.

### E5 — a replacement the driver can check

The driver applies the replacement and keeps it only if all four hold, checked
in this order:

1. `GateShapeProblems` finds nothing for the task with the new gate.
2. Neither the new command nor any file of the new folder contains the `run`
   text of a check the plan holds.
3. **It fails without the task's work:** run on a temporary checkout, outside
   the working tree, of the commit before the task's first iteration in this
   plan (`HEAD` when this is its first), with the new command and folder in
   place, the driver's own and removed after, it exits non-zero and changes
   nothing there, as `baseGates` judges a gate on the base. A gate that fails
   there for a reason of the checkout's own (an ignored dependency it lacks)
   passes this condition: it is the gate review's ruling and verify (E7) that
   judge why.
4. **It passes on the work:** the iteration's gate step runs it as the task's
   gate, and it passes.

- **All hold:** the replacement is recorded as `RecordGate` records one, with
  `by: loop` (a new value of `gate_history`'s `by`, beside `operator` and
  `planner`) and reason `gate review: <reason>`. The iteration goes on as a done
  claim would: the checks, then the review, whose verdict decides the outcome
  as today. Printed:
  `   GATE DISPUTE T3 — the gate review replaced the gate; it fails without the task's work and passes with it`.
- **One fails:** the old gate and folder are restored as they were, nothing is
  recorded in `gate_history`, and the task becomes `awaiting-operator`, notes
  the dispute then `the replacement gate <problem>`, no attempt charged, where
  `<problem>` is `has a shape problem: <the GateShapeProblems line>`,
  `runs the check <name>`, `passes without the task's work`,
  `changes the tree without the task's work` or `fails on the work`. Printed:
  `   GATE DISPUTE T3 — the replacement gate <problem>; T3 awaits the operator`.
- **M-4:** an entry `by: loop` reclassifies the task's earlier gate failures as
  `origin: plan`, exactly as an entry `by: operator` does.
- The run's end-of-run summary lists each replacement made in it:
  `gate replaced by the loop: T3 — <reason>`.

### E6 — metrics

- Each iteration record that had a dispute or a request carries it:
  `"gate_dispute": {"ruling": "uphold" | "replace" | "escalate" | "operator"}`
  (`operator` for `halt`, a second dispute or a failed replacement) and
  `"operator_request": {"ruling": "concur" | "reject"}`. The outcome enum of
  both `iteration/v2` (records without a second review) and `iteration/v3`
  gains `needs_operator`; the new fields are optional in both, so no version
  changes.
- An upheld dispute and a rejected request count in the defects as a review
  rejection counts today (`Derive`: origin `work`, caught by `review`): the work
  was wrong, and an independent session said so.
- `vloop metrics --json` gains, per brief, always present:
  `"escalations": {"gate_disputes": {"raised": n, "replaced": n, "upheld": n, "to_operator": n}, "operator_requests": {"raised": n, "concurred": n, "rejected": n}}`,
  counted from the iteration records (M-1). `to_operator` counts `escalate` and
  `operator`.
- The text report adds one line after `defects` when either `raised` is 1 or
  more, and nothing otherwise:

  ```
   escalations  gate disputes 2 (replaced 1 · upheld 1 · to the operator 0) · operator requests 1 (concurred 1 · rejected 0)
  ```

### E7 — the skills

- **work:** a section on operator requests beside "Disputing a gate": when to
  use one (an action the rules forbid the session, outside the repository, or a
  credential or manual step), the six fields, an example, and that a request the
  work could avoid is rejected and costs an attempt. "Disputing a gate" says
  the gate review rules first and the operator only when it escalates.
- **review:** with `operator_request` in the proposal, rule on the request
  instead of the acceptance, and write request-ruling.json, not
  verdict.json. After a loop replacement the proposal still says `blocked`
  with a `gate_dispute`: judge the work against the acceptance as for a done
  claim, under the new gate.
- **gate-review:** with a task id as its argument, rule on that task's dispute:
  uphold, replace (a gate that keeps the old gate's intent and P-8, with its
  folder under `.vloop/tmp/gate-ruling/<id>/`) or escalate (doubtful, or a
  contract question).
- **verify:** each `gate_history` entry `by: loop` of the plan is judged:
  did the replacement keep the old gate's intent? A weakened gate is a finding.
- **operate:** exit 10 in the halt table; step 2a for a dispute and a request
  awaiting the operator, answered with `vloop task resume`, and for a
  replacement the gate review made; at verify, the `by: loop` entries.
- A skill that outgrows its ceiling in `internal/budget/budget.go` gets the
  ceiling raised to its new word count rounded up to the next 50, with a comment
  dated 2026-12-06 naming B52 and what was added.

### E8 — the documents

- `docs/domain/domain-model.md`: R-3 gains `10 needs the operator`; P-4 names
  `loop` as one who may replace a gate, under E5's conditions; S-3 adds that a
  review of an operator request judges the request against the diff and the
  rules it cites, not the session's word for it.
- `docs/domain/execution/task.md`: the lifecycle diagram gains
  `awaiting-operator`, with its transitions: in from `pending` (a concurred
  request, a dispute that reaches the operator), out to `pending` (`task
  resume`, `task reset`); "The gate"'s dispute paragraph describes E4 and E5.
- `docs/domain/execution/execution-context.md`: the iteration's sequence
  diagram gains, after the proposal, a branch for a dispute (the driver runs
  the gate, the gate review session rules: uphold, replace — checked as E5,
  then the gates and the review as for a done claim — or to the operator) and
  one for an operator request (the review session rules: concur or reject).
- `docs/domain/domain-model.md`'s class diagram: an iteration has up to four
  sessions (work, a ruling, review, second review), and the phases include
  `gate-review`; `Iteration`'s outcome and `Task`'s status are listed as they
  stand after the run.
- `docs/domain/execution/run.md`: the dispute line and the endings.
- `docs/domain/execution/session.md`: `operator_request`.
- `docs/guide/concepts.md`: the exit-code table gains 10; the dispute and the
  request explained where the guide explains a dispute today.
- `docs/guide/configuration.md`: the `run.gate-dispute` row (written with the
  key, in task 1).
- `README.md`: "adds 3–9" becomes "adds 3–10".

#### The diagrams, as SVG

Each diagram above that this brief changes is redrawn as an SVG file and its
mermaid block removed, as the operator asked on 2026-12-06:

| Diagram | Today | After the run |
| --- | --- | --- |
| the iteration's sequence | mermaid in `docs/domain/execution/execution-context.md` | docs/domain/images/iteration-light.svg |
| the task lifecycle | mermaid in `docs/domain/execution/task.md` | docs/domain/images/task-lifecycle-light.svg |
| the domain's classes | mermaid in `docs/domain/domain-model.md` | docs/domain/images/domain-model-light.svg |
| the session types | `docs/guide/images/session-types-light.svg` | the same file, redrawn |

- **The style is `docs/guide/images/session-types-light.svg`'s**: its
  `<style>` block (the same classes, colours and fonts, `proc`, `sess`, `opt`,
  `plate`, `wire`, `head`, `label`, `note`, `mono`, `warm`, `accent`), its
  background, its arrowheads, its legend line at the foot; sessions amber,
  the driver's steps and files green, optional sessions dashed. A class diagram
  or a state diagram uses the same palette: entities and states as `proc`
  boxes unless they are a session or a driver step.
- **Each file** has `role="img"` and an `aria-label` that says, in full
  sentences, everything the diagram shows; the markdown embeds it as
  `![<the same description, shorter>](../images/<name>.svg)` (relative to the
  page), where the mermaid block was.
- **Content:** each says what E8 says for its diagram. The session-types
  diagram gains, under "for each task", the gate review's ruling on a dispute
  and the review's ruling on an operator request, and the path to
  `awaiting-operator`; nothing else in it changes.
- **Gate:** each SVG parses as XML, its root has `role="img"` and a non-empty
  `aria-label`, its `<style>` defines the classes above, every page that held
  a changed mermaid block now holds no mermaid block for it and links the file,
  and every link resolves. Whether it reads well is the review's and, at close,
  the operator's.

### Decided here, because the cited documents leave it underdetermined

- **The plan's status at exit 10 is `blocked`**, with no new plan status: the
  task statuses say why.
- **A loop replacement goes on to the review in the same iteration**, as a done
  claim: the work already exists and passes the new gate; a fresh work session
  would redo it.
- **An upheld gate charges an attempt, a rejected request too**: the worker was
  wrong. An escalation, a concurred request and `halt` charge none.
- **Declining charges no attempt**, and a second request after a decline is
  ruled again: the reviewer and the operator see the decline in the notes.
- **Where a task gate's docs are pinned by tests, the task that changes the
  behaviour updates them**: the `run.gate-dispute` row of
  `docs/guide/configuration.md` with the key (task 1), and
  `docs/guide/commands.md`, regenerated with `go generate ./...`, with each
  change to a command's help.
- **The base checkout is the driver's**, made and removed outside the working
  tree, never inside a session, so S-2's guard has nothing to see.
- **No new schema versions** for the proposal, the plan, the iteration and the
  metrics: the new fields are optional and the new enum values extend the
  current ones. A plan holding a new value cannot be read by an older vloop;
  the binary and the plugin move together (B48).
- **The gate review's and the review's time and cost** in a ruling count under
  their phases, `gate review` and `review`, in the metrics.
- **`vloop task resume` does not commit**: the operator commits, as after
  `vloop task verify`.

### Violations the review must rule on

- A dispute or a request that reaches `awaiting-operator` without the ruling
  E3 to E5 require (other than `halt` and a second dispute).
- A replacement kept when one of E5's four conditions failed, or recorded with
  `by` other than `loop`.
- A session writing under `.vloop/state/` to place a replacement (S-4): the
  driver places it.
- An earlier test changed beyond the dispute's new behaviour: today's tests of
  a dispute that blocks change to the new outcome under `halt` or `auto`, and
  nothing else.
- The stall count or exit 8 triggered by an iteration that left its task
  `awaiting-operator`.

## Worked example

A plan with four tasks, T1 to T4, stub agents; T4 depends on T3. The lines are
`vloop run`'s, abridged to the ones this brief adds. Each block is its own
end-to-end test in `cmd/vloop/b52_e2e_test.go` (it exists only after the run),
named beside it, with its own repository; the verify session runs those tests,
not `vloop run` itself. `<reason>` is the stub ruling's reason, threaded by the
test, not hard-coded.

```
# TestB52DisputeReplaced — run.gate-dispute unset (auto). T1's work disputes;
# the ruling replaces gate.ps1 with one that fails before the work and passes after.
   GATE DISPUTE T1 — the gate review replaced the gate; it fails without the task's work and passes with it
   -> T1's review PASS; T1 done; gate_history[0].by = "loop",
      reason "gate review: <reason>"; iteration record gate_dispute.ruling "replace"
   -> end-of-run summary: gate replaced by the loop: T1 — <reason>

# TestB52ReplacementRefused — one sub-test per condition; each ends exit 10:
#   new gate is `exit 0`
   GATE DISPUTE T1 — the replacement gate passes without the task's work; T1 awaits the operator
#   new gate writes a file in the tree, then exits 1
   GATE DISPUTE T1 — the replacement gate changes the tree without the task's work; T1 awaits the operator
#   new command holds the plan's check run text (go run ./tools/check)
   GATE DISPUTE T1 — the replacement gate runs the check go; T1 awaits the operator
#   new gate fails on the base and on the work
   GATE DISPUTE T1 — the replacement gate fails on the work; T1 awaits the operator
#   new command diffs against a fixed ref (a gate-shape rule)
   GATE DISPUTE T1 — the replacement gate has a shape problem: gate shape rejected: T1  diffs against <ref> rather than HEAD; a gate re-runs for the life of the plan and that baseline decays on the next commit; T1 awaits the operator
   -> in each: gate_history empty; T1's verify and folder as before; attempts 0;
      outcome needs_operator

# TestB52DisputeUpheld — ruling uphold.
   GATE DISPUTE T2 — the gate review upheld the gate; back to work
   -> T2 pending, attempts 1, notes "gate dispute upheld: <reason>"

# TestB52SecondDispute — after the uphold, T2's next work session disputes again.
   GATE DISPUTE T2 — a second dispute on the same task; T2 awaits the operator

# TestB52DisputeEscalated — ruling escalate; and, as a sub-test, no ruling file.
   GATE DISPUTE T1 — the gate review escalated it; T1 awaits the operator

# TestB52DisputeHalt — run.gate-dispute = halt; no gate review session starts.
   GATE DISPUTE T1 — awaits the operator (run.gate-dispute = halt)

# TestB52RequestConcurred — T1 and T2 done in iterations 1 and 2; in iteration 3
# T3's work asks for an operator action and the review concurs.
   OPERATOR REQUEST T3 — the review concurred; T3 awaits the operator
   -> T4 waits on T3; nothing else is ready:
T3 awaits the operator — vloop task show T3; act, then vloop task resume T3 --note '<what you did>' or --decline '<why not>'
   -> exit 10; vloop status:
B20990101-0000-b — blocked · 2/4 done · 0 blocked · 1 awaiting the operator · iteration 3

# TestB52RequestRejected — the review rejects.
   OPERATOR REQUEST T3 — the review rejected it; back to work
   -> T3 pending, attempts 1, notes "operator request rejected: <reason>"

# TestB52NoStall — concurred requests on T1 and on T2 in iterations 1 and 2,
# run.stall-limit = 2, T3 and T4 depend on them:
   -> exit 10, not exit 3

# TestB52Resume — after TestB52RequestConcurred's run:
vloop task resume T3 --note 'granted the token'
   -> T3 resumed — pending; recorded .vloop/interventions/I<stamp>-<slug>.md     exit 0
      the intervention: phase halt, by operator, kind and automatable from the
      request, done "granted the token"; T3 has no escalation
vloop task resume T3 --note 'again'
   -> vloop: T3 is pending, not awaiting the operator                             exit 1
vloop task resume T3
   -> vloop: give exactly one of --note and --decline                             exit 2

# TestB52ResumeDispute — after TestB52DisputeEscalated's run, two sub-tests:
vloop task resume T1 --note 'gate replaced with vloop task verify'
   -> intervention kind verification-finding, origin plan, automatable partly
vloop task resume T1 --decline 'the gate is right'
   -> intervention kind decision, automatable no, no origin; done "declined: the gate is right"
```

Covered by unit tests the plan names, not the end-to-end file:

```
vloop config set run.gate-dispute sometimes
   -> vloop: invalid value "sometimes" for run.gate-dispute: want one of auto, halt    exit 2
vloop metrics <a fixture brief with one replace, one uphold, one concur> --json
   -> escalations.gate_disputes {raised 2, replaced 1, upheld 1, to_operator 0},
      escalations.operator_requests {raised 1, concurred 1, rejected 0},
      counted from the fixture's iteration records
   -> text:  escalations  gate disputes 2 (replaced 1 · upheld 1 · to the operator 0) · operator requests 1 (concurred 1 · rejected 0)
```

## Acceptance, at close (the operator's)

The four diagrams, opened in a browser beside
`docs/guide/images/session-types-light.svg`: the same look, nothing cut off,
every arrow to its box, and what each shows matches E8.

The real-data check, which needs the released binary beside the new one:

```
vloop metrics > before.txt                     # vloop 0.15.0-rc.10, on the work branch
go run ./cmd/vloop metrics > after.txt
   -> identical but for B52's own entry: no brief before B52 has an escalations
      line, and no number of theirs changes
```

## Out of scope

- #51: the brief check and the plan review catching work that touches
  protected paths, which would plan operator steps up front.
- #144: a just-in-time gate review before each task.
- #175: the gate review checking every acceptance clause has an assertion.
- The acceptance-time gate review, its two rounds and their exit 2.
- A `vloop doctor` row for a task awaiting the operator.
- `vloop run` asking the operator anything, or resuming by itself after
  `vloop task resume`.
- Notifying the operator outside the terminal (an issue comment, a push).
- `docs/design-notes/issue-queue.md`'s mandate rules for replacing a gate: the
  queue may later rely on E4, but this run does not edit the note.

## Constraints

- Go as pinned in `go.mod`; the checks are `go run ./tools/check` (the `go`
  check).
- Gates are pwsh and portable: a mixed team, macOS and Windows.
- Sessions never move refs. The driver's base checkout for E5 is the driver's.
- Tests build their fixtures in temporary directories and address them with
  `git -C`.
- **Gates follow the diff surface.** Each task gates on what it touches. No task
  runs the whole test suite: a flake in code the branch never touched will block
  a correct task, attempt after attempt.
- **No task may weaken a check to pass.** A check that is wrong is a blocked task
  with a note, not an edit to the check. An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour.
- **New tooling is proven by fixtures**: each ruling and each E5 condition is
  seen to fail in a test, as the worked example lists.
- Repo-relative paths everywhere. No absolute paths in any file or commit message.

## Shape

9 to 11 tasks, each checkable by one command, in an order the `go` check
survives after every task. Each task updates, with its change, the docs that
tests pin: the configuration row, `docs/guide/commands.md` (`go generate
./...`), and the schema lists.

1. **The records:** the state, proposal and iteration schema changes, the two
   new schemas, `run.gate-dispute` and its configuration row. Gated on schema
   validation of valid and invalid samples and on `vloop config`.
2. **E1:** `awaiting-operator` and `escalation` in the driver and `vloop
   status`, exit 10, `needs_operator`, no stall, the run's help. Gated on driver
   tests.
3. **E2:** `vloop task resume` and its intervention; the fences.
4. **E3:** operator requests in the driver.
5. **E4 and E5:** dispute rulings, the replacement's four conditions,
   `by: loop`.
6. **E6:** metrics, with M-4 for `by: loop`.
7. **E7:** the skills and their ceilings. Prose: if its review fails twice on
   wording, it blocks and the operator finishes it.
8. **E8:** the documents' text.
9. **E8, the diagrams:** the four SVG files and their links. Prose and
   drawing: if its review fails twice on the drawing, it blocks and the
   operator finishes it.
10. **Close:** `cmd/vloop/b52_e2e_test.go` with every block of the worked
   example, every gate at once.

Tasks 2 to 5 may be split differently; each must leave the `go` check green.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-07. Recompute with: vloop metrics B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes.loop-brief

```
B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes  consumed · not merged
 tasks     10 planned (brief said 9–11) · 10 done · 0 blocked · first-pass 7/10
 size      delivered  code 908 · test 1,709 · docs 138 · test:code 1.88
           churn      code 918 · test 1,709 · docs 141 · rework 1.01
 time      agent 100.1 min (work 93.2 · review 6.9) · plan 19.1 min · gate review 3.3 min · verify 1.6 min · gates 2.4 · wall 198.5 min
 rate      9.1 code lines/min · 26.1 incl. tests
 cost      $13.74 · plan 5.57 · work 5.79 · review 1.67 · gate review 0.48 · verify 0.24 · $15.14/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 4 · operator 1 · escaped 0 · removal efficiency 100%
 interventions  1 · recommended 0 · other-option 0 · adjusted 0 · different 0 · no-options 1
 instructions  plan 5,097 · gate review 2,698 · work 2,805 · review 2,734 · verify 2,291 words · guidelines 2 rules
```

```
id   area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1   -     feature  1    90     794    1      0       8.82       6.27    19m01s  $0.56  claude-sonnet-5-5
T2   -     feature  1    82     80     0      0       0.98       8.87    13m12s  $0.73  claude-sonnet-5-5
T3   -     feature  1    91     123    7      6       1.35       7.77    6m02s   $0.71  claude-sonnet-5-5
T4   -     feature  1    85     90     0      0       1.06       6.26    9m30s   $0.53  claude-sonnet-5-5
T5   -     feature  1    465    222    0      0       0.48       3.35    20m28s  $1.56  claude-sonnet-5-5
T6   -     feature  1    102    96     0      0       0.94       5.04    7m17s   $0.51  claude-sonnet-5-5
T7   -     docs     2    3      0      79     0       0.00       202.09  1m49s   $0.61  claude-sonnet-5-5
T8   -     docs     3    0      1      50     0       -          -       11m40s  $0.72  claude-sonnet-5-5
T9   -     docs     2    0      0      4      294     -          -       8m02s   $0.99  claude-sonnet-5-5
T10  -     test     1    0      303    0      0       -          -       3m06s   $0.54  claude-sonnet-5-5
```

- B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes/i7-gate — regression, work, found by gate: check failed
- B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes/i9-gate — regression, work, found by gate: check failed
- B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes/i10-review-1 — bug, work, found by review: task.md's stateDiagram-v2 block was redrawn with two new transitions, though the diagrams belong to T9 and the task says text only
- B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes/i12-gate — regression, work, found by gate: check failed
- I20261207-194650-the-iteration-and-domain-model-diagrams — verification-finding, work, found by operator: the iteration and domain-model diagrams had text past its box, the Ruling note cut off at the SVG's edge; fixed at close by widening the boxes
<!-- vloop:run-record:end -->
