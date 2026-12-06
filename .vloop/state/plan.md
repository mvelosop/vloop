# Plan — B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **8/10 done** · iteration 12

**Brief:** `docs/briefs/B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes.loop-brief.md` · **Updated:** 2026-12-06T23:38:44Z

## Progress

- [x] **T1** — Add the records: awaiting-operator and escalation in the plan, operator_request in the proposal, needs_operator in the iteration records, the two ruling schemas and run.gate-dispute
- [x] **T2** — Let a task await the operator: awaiting-operator, exit 10, needs_operator, no stall, and the halt path of a dispute
- [x] **T3** — Add vloop task resume: the operator's answer to a task awaiting them, recorded as an intervention
- [x] **T4** — Let a work session ask the operator for one action, ruled by the review
- [x] **T5** — Let the gate review rule on a gate dispute inside the run, and accept a replacement only when the driver can check it
- [x] **T6** — Count disputes and requests in vloop metrics, and apply M-4 to a replacement by the loop
- [x] **T7** — Teach the skills the requests and the rulings: work, review, gate review, verify and the operator's playbook · 1 attempt(s)
- [x] **T8** — Update the documents' text: the domain, the guide and the README · 2 attempt(s)
- [ ] **T9** — Redraw the changed diagrams as SVG in the style of the session-types diagram · 1 attempt(s)
- [ ] **T10** — Close: the worked example as cmd/vloop/b52_e2e_test.go, and every gate at once

## Tasks

### T1 — Add the records: awaiting-operator and escalation in the plan, operator_request in the proposal, needs_operator in the iteration records, the two ruling schemas and run.gate-dispute

`done` · depends on: none

Every later task writes or reads these records, so they come first and change nothing else's behaviour. The state, proposal and iteration schemas gain only optional fields and new enum values (no new versions), two new schemas gate-ruling/v1 and request-ruling/v1 appear in vloop schema list, and the config key run.gate-dispute (auto by default, or halt) exists with its configuration row. No driver behaviour changes here; the go check must stay green.

**Acceptance**

- state/v2's task status enum gains `awaiting-operator`; a task may carry an optional `escalation` object with `source` (`request` or `dispute`), `summary`, `trigger`, `context`, `run`, `iteration`, and optional `kind` (an intervention kind) and `automatable` (`yes`, `partly`, `no`); gate_history's `by` gains `loop`. The schema name stays state/v2.
- proposal/v1 accepts an optional `operator_request` object whose six fields `needed`, `why`, `done`, `check`, `kind` (`repair` or `context-supply`) and `automatable` (`yes`, `partly`, `no`) are all required strings, and refuses a proposal carrying both `operator_request` and `gate_dispute`.
- iteration/v2 and iteration/v3 gain the outcome `needs_operator` and the optional objects `gate_dispute` with `ruling` in `uphold`, `replace`, `escalate`, `operator` and `operator_request` with `ruling` in `concur`, `reject`; their versions do not change.
- New schemas `gate-ruling/v1` (`schema`, `task`, `ruling` in `uphold`, `replace`, `escalate`, `reason`, and `verify`, required when the ruling is `replace`) and `request-ruling/v1` (`schema`, `task`, `ruling` in `concur`, `reject`, `reason`) exist and `vloop schema list` prints both; the tests that pin the list change only to add them. The gate's samples under `.vloop/state/gates/T1/samples/` are judged as their names say.
- `run.gate-dispute` is a config key with default `auto` and the values `auto`, `halt`, settable in .vloop/config.toml and in .vloop/config.local.toml, env `VLOOP_RUN_GATE_DISPUTE`; `vloop config set run.gate-dispute sometimes` exits 2 with stderr exactly `vloop: invalid value "sometimes" for run.gate-dispute: want one of auto, halt`, and an invalid environment value is refused as one for run.second-review is.
- docs/guide/configuration.md has a row for `run.gate-dispute` (default `auto`, values `auto` and `halt`, env `VLOOP_RUN_GATE_DISPUTE`), and every doc the tests pin to the config keys (and docs/guide/commands.md, regenerated with `go generate ./...` if a help text changes) is updated with it.
- The schema changes ship with committed tests the go check runs: valid and invalid testdata for each changed and new schema (internal/schema/testdata or beside the existing ones), and a config test for run.gate-dispute's default, values and refusal. A schema change with no test left behind fails this criterion.
- The gate builds `.vloop/state/gates/T1/b52.go` (stub agents, this checkout's vloop, the oracle) into a temporary directory and runs its scenarios in temporary repositories; its stub plan names tasks T1–T4 with gates `pwsh -NoProfile -File .vloop/state/gates/<id>/gate.ps1`, and its fixture config has `run.verify = "false"` and one check named `go` whose `run` is `Write-Output check-ok`.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Let a task await the operator: awaiting-operator, exit 10, needs_operator, no stall, and the halt path of a dispute

`done` · depends on: T1

This builds E1, the state every path to the operator ends in, and exercises it through the one path that needs no ruling: a gate dispute under run.gate-dispute = halt. Later tasks (requests in T4, rulings in T5) reach the same state and ending, so the escalation, the exit-10 ending, vloop status and the stall rule must be right here. Under `auto` a dispute keeps today's behaviour until T5 replaces it.

**Acceptance**

- Under `run.gate-dispute = halt` (config file, local file or `VLOOP_RUN_GATE_DISPUTE`), a work session's gate_dispute makes its task `awaiting-operator` with no review, no ruling session and no attempt charged, prints `   GATE DISPUTE T3 — awaits the operator (run.gate-dispute = halt)` (its id in place of T3), and sets notes to the dispute (`gate disputed: <reason> — <evidence>`, as today) followed by `run.gate-dispute = halt`.
- The task's `escalation` is written by the driver: source `dispute`, summary `<id>'s gate was disputed: <reason>`, trigger `<evidence>`, context `run <run id>, iteration <n>; run.gate-dispute = halt`, run and iteration; no kind or automatable.
- A task awaiting the operator is not ready (a task depending on it waits, other ready tasks run); the iteration that left it so charges no attempt, has outcome `needs_operator` in its iteration record with `gate_dispute.ruling` `operator`, is not counted as a stall (no `no recorded progress` line) and never reaches exit 8.
- When no task is ready and at least one awaits the operator, the run ends with exit 10 and plan status `blocked`, printing for each such task, in plan order, exactly `T3 awaits the operator — vloop task show T3; act, then vloop task resume T3 --note '<what you did>' or --decline '<why not>'`; with none awaiting, the endings are as today.
- `vloop status` prints ` · N awaiting the operator` after the blocked count when N ≥ 1 and nothing new otherwise (e.g. `B20990101-0000-b — blocked · 0/2 done · 0 blocked · 1 awaiting the operator · iteration 1`), shows the task's status `awaiting-operator` on its line, and `vloop status --json` always has `awaiting_operator`.
- `vloop run --help` lists `10 needs the operator` among its exit codes, and docs/guide/commands.md is regenerated with `go generate ./...`; any test pinning the help or the exit codes changes only to add 10.
- Under `auto` (the default) a dispute behaves exactly as today until T5; the existing dispute tests (cmd/vloop/run_gates_test.go TestRunGateDispute, cmd/vloop/b6_e2e_test.go TestWorkedExampleB6GateDispute) are not changed by this task unless only to set `halt` where they test it.
- The behaviour ships with committed tests the go check runs (driver and/or cmd/vloop end-to-end tests with stub agents, which skip on Windows as today): the halt dispute to exit 10, the escalation, the iteration record, no stall with two awaiting tasks and `run.stall-limit` 2, and vloop status's text and --json. Behaviour with no test left behind fails this criterion.
- The gate builds `.vloop/state/gates/T1/b52.go` (stub agents, this checkout's vloop, the oracle) into a temporary directory and runs its scenarios in temporary repositories; its stub plan names tasks T1–T4 with gates `pwsh -NoProfile -File .vloop/state/gates/<id>/gate.ps1`, and its fixture config has `run.verify = "false"` and one check named `go` whose `run` is `Write-Output check-ok`.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Add vloop task resume: the operator's answer to a task awaiting them, recorded as an intervention

`done` · depends on: T2

The operator answers an awaiting task with one command that returns it to pending, puts the answer in its notes for the next session, and records the intervention from the stored escalation, so the operator digs nothing out of notes. It is gated on a halt dispute (T2's path); requests reach the same command in T4. It commits nothing and is denied to every session, as vloop task verify is.

**Acceptance**

- `vloop task resume <id> --note '<text>'` or `--decline '<text>'`: anything but exactly one of them, non-empty, exits 2 with stderr `vloop: give exactly one of --note and --decline`; a task not awaiting the operator exits 1 with `vloop: T2 is pending, not awaiting the operator` (its own status in place of `pending`); an unknown id is refused as the other `vloop task` commands refuse it.
- On success the task becomes `pending` with attempts unchanged and no `escalation`; its notes become `operator: <text>` (or `operator declined: <text>`), a blank line, then the notes it had; it prints `T3 resumed — pending; recorded .vloop/interventions/I<stamp>-<slug>.md` (the real path) and commits nothing.
- It records one intervention with `Add`: phase `halt`, by `operator`, summary, trigger and context as stored in `escalation`, done the note or `declined: <text>`; for a request, kind and automatable as stored; for a dispute with --note, kind `verification-finding`, origin `plan`, automatable `partly`; for a dispute with --decline, kind `decision`, automatable `no`, no origin.
- `vloop task reset` on a task awaiting the operator returns it to `pending` and removes `escalation`, recording no intervention.
- Every session fence denies `vloop task resume` as it denies `vloop task verify` (`vloop fence check --phase <p> ... "vloop task resume T1 --note x"` prints `deny: ...` and exits 1 for plan, work, review, second-review, gate-review, verify and review-brief), and the Claude settings the fences install deny it too.
- docs/guide/commands.md is regenerated with `go generate ./...` for the new command.
- The command ships with committed tests the go check runs (internal/cli tests for the flags, messages, notes, reset and the intervention fields for a request and for both answers to a dispute; a fence test for the deny). Behaviour with no test left behind fails this criterion.
- The gate builds `.vloop/state/gates/T1/b52.go` (stub agents, this checkout's vloop, the oracle) into a temporary directory and runs its scenarios in temporary repositories; its stub plan names tasks T1–T4 with gates `pwsh -NoProfile -File .vloop/state/gates/<id>/gate.ps1`, and its fixture config has `run.verify = "false"` and one check named `go` whose `run` is `Write-Output check-ok`.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

### T4 — Let a work session ask the operator for one action, ruled by the review

`done` · depends on: T2, T3

A work session that needs an action only the operator can take ends with an operator_request instead of looping through blocks; the review session, which already reads the diff and the acceptance, concurs or rejects. Only a concurred request stops the task, in the state T2 built; a rejected one is a review FAIL and costs an attempt.

**Acceptance**

- A proposal with `outcome: "blocked"` and an `operator_request` runs the gates as a blocked claim, no check, and the review session once (`/vloop:review <id>`), no second review; the driver reads `.vloop/tmp/request-ruling.json` (request-ruling/v1); a missing or invalid ruling is a reject.
- Concur: the task becomes `awaiting-operator` with `escalation` source `request`, summary `<id> needed the operator: <needed>`, trigger `<why>`, kind and automatable from the request, context `run <run id>, iteration <n>; the review concurred: <reason>`; notes are exactly the lines `operator request: <needed>`, `why: <why>`, `check: <check>`, `kind: <kind> · automatable: <automatable>`, `the review concurred: <reason>`; no attempt charged; the work is committed with the iteration; the run prints `   OPERATOR REQUEST T3 — the review concurred; T3 awaits the operator`.
- Reject: as a review FAIL — outcome `rejected`, one attempt charged, notes `operator request rejected: <reason>`, no escalation; the run prints `   OPERATOR REQUEST T3 — the review rejected it; back to work`.
- The iteration record carries `operator_request.ruling` (`concur` or `reject`); a concurred request's outcome is `needs_operator`. Two concurred requests with `--stall-limit 2` end in exit 10, not 3, with both awaiting lines in plan order.
- `vloop task resume` on a concurred request records kind and automatable from the request, no origin, and the stored summary, trigger and context.
- The review session's time and cost in a ruling count under its phase, `review`, in the metrics.
- The behaviour ships with committed tests the go check runs (driver or cmd/vloop stub-agent tests for concur, reject, a missing ruling, no stall and resume). Behaviour with no test left behind fails this criterion.
- The gate builds `.vloop/state/gates/T1/b52.go` (stub agents, this checkout's vloop, the oracle) into a temporary directory and runs its scenarios in temporary repositories; its stub plan names tasks T1–T4 with gates `pwsh -NoProfile -File .vloop/state/gates/<id>/gate.ps1`, and its fixture config has `run.verify = "false"` and one check named `go` whose `run` is `Write-Output check-ok`.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/gate.ps1
```

</details>

### T5 — Let the gate review rule on a gate dispute inside the run, and accept a replacement only when the driver can check it

`done` · depends on: T2

With run.gate-dispute = auto (the default), a dispute goes first to a gate-review session that upholds the gate, replaces it, or escalates; only an escalation, a second dispute or a replacement that fails E5's checks reaches the operator. The driver keeps a replacement only if it passes the gate-shape rules, runs no check, fails on a checkout from before the task's first iteration and passes on the work; this is what stops one session from loosening a gate until anything passes.

**Acceptance**

- Under `auto`, the driver runs the task's gate on the work, writes `.vloop/tmp/gate-dispute.json` (`task`, `reason`, `evidence`, `verify` the current command, `exit` the gate's exit code) and the gate's output as `.vloop/tmp/gate-dispute.log`, then starts a session of the gate review's kind (its agent, model and effort) with `/vloop:gate-review <id>`, and reads `.vloop/tmp/gate-ruling.json` (gate-ruling/v1) and an optional folder `.vloop/tmp/gate-ruling/<id>/`. A missing or invalid ruling, or a `replace` that changes neither the command nor the folder, counts as `escalate`. A ruling session that fails to run is handled as a review session that fails to run.
- uphold: outcome `rejected`, one attempt charged, notes `gate dispute upheld: <reason>`, printed `   GATE DISPUTE T3 — the gate review upheld the gate; back to work`. escalate: `awaiting-operator`, no attempt, notes the dispute then `the gate review escalated: <reason>`, escalation context `run <run id>, iteration <n>; the gate review escalated: <reason>`, printed `   GATE DISPUTE T3 — the gate review escalated it; T3 awaits the operator`.
- A second dispute on a task whose gate the loop already upheld or replaced in this plan (counted from the plan's iteration records, so across resumed runs) goes to the operator with no ruling: notes the dispute then `a second dispute on the same task`, printed `   GATE DISPUTE T3 — a second dispute on the same task; T3 awaits the operator`.
- replace: the driver places the new command and folder itself (no session writes under .vloop/state/) and keeps them only if, in order: GateShapeProblems finds nothing; neither the command nor any folder file contains a plan check's `run` text; on a temporary checkout outside the working tree of the commit before the task's first iteration in this plan (HEAD when this is its first), made and removed by the driver, it exits non-zero and changes nothing there; and it passes as the task's gate on the work. A replacement judged on HEAD instead of the commit before the task's first iteration violates this.
- Kept: recorded as RecordGate records one with `by: loop` and reason `gate review: <reason>`, printed `   GATE DISPUTE T3 — the gate review replaced the gate; it fails without the task's work and passes with it`; the iteration goes on as a done claim (checks, then the review, whose verdict decides the outcome); the end-of-run output lists `gate replaced by the loop: T3 — <reason>`. Refused: the old command and folder restored exactly, nothing in gate_history, `awaiting-operator`, no attempt, notes the dispute then `the replacement gate <problem>`, printed `   GATE DISPUTE T3 — the replacement gate <problem>; T3 awaits the operator`, with &lt;problem&gt; one of `has a shape problem: <the GateShapeProblems line>`, `runs the check <name>`, `passes without the task's work`, `changes the tree without the task's work`, `fails on the work`.
- Each iteration record carries `gate_dispute.ruling` (`uphold`, `replace`, `escalate`, or `operator` for halt, a second dispute or a refused replacement); an iteration that leaves its task awaiting the operator has outcome `needs_operator`. A loop replacement records no intervention. The gate review's time and cost in a ruling count under `gate review`.
- The existing dispute tests (cmd/vloop/run_gates_test.go TestRunGateDispute, cmd/vloop/b6_e2e_test.go TestWorkedExampleB6GateDispute) change only to the new outcome under `halt` or `auto`, and nothing else.
- The behaviour ships with committed tests the go check runs (stub-agent tests for replace, each of the five refusals, uphold, a second dispute across a resumed run, escalate and a missing ruling). Behaviour with no test left behind fails this criterion.
- The gate builds `.vloop/state/gates/T1/b52.go` (stub agents, this checkout's vloop, the oracle) into a temporary directory and runs its scenarios in temporary repositories; its stub plan names tasks T1–T4 with gates `pwsh -NoProfile -File .vloop/state/gates/<id>/gate.ps1`, and its fixture config has `run.verify = "false"` and one check named `go` whose `run` is `Write-Output check-ok`.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/gate.ps1
```

</details>

### T6 — Count disputes and requests in vloop metrics, and apply M-4 to a replacement by the loop

`done` · depends on: T4, T5

The operator needs to see, per brief, how often the loop raised disputes and requests and how they were ruled, counted from the iteration records T2, T4 and T5 write. A gate failure before a loop replacement is the plan's defect, exactly as before an operator's, so the defect matrix stays honest.

**Acceptance**

- `vloop metrics --json` has, per brief and always present, `"escalations": {"gate_disputes": {"raised": n, "replaced": n, "upheld": n, "to_operator": n}, "operator_requests": {"raised": n, "concurred": n, "rejected": n}}`, counted from the iteration records; `to_operator` counts `escalate` and `operator`.
- The text report prints, right after the `defects` line and only when either `raised` is 1 or more, exactly ` escalations  gate disputes 2 (replaced 1 · upheld 1 · to the operator 0) · operator requests 1 (concurred 1 · rejected 0)` (with the brief's numbers); a brief with nothing raised prints no such line, so every report of a brief before B52 is unchanged.
- A gate_history entry `by: loop` reclassifies the task's earlier gate failures as origin `plan`, kind `gate`, exactly as `by: operator` does (`vloop defect list --matrix` shows it). An upheld dispute and a rejected request count as a review rejection does today.
- Any metrics schema or pinned report text changes only to add the escalations; if a metrics schema gains the field, its testdata is updated.
- The behaviour ships with committed unit tests the go check runs: a fixture brief with one replace, one uphold and one concur (raised 2, replaced 1, upheld 1, to_operator 0; requests raised 1, concurred 1, rejected 0) checked in --json and text, a brief with none (zeros, no line), and M-4 for `by: loop`. Behaviour with no test left behind fails this criterion.
- The gate builds `.vloop/state/gates/T1/b52.go` (stub agents, this checkout's vloop, the oracle) into a temporary directory and runs its scenarios in temporary repositories; its stub plan names tasks T1–T4 with gates `pwsh -NoProfile -File .vloop/state/gates/<id>/gate.ps1`, and its fixture config has `run.verify = "false"` and one check named `go` whose `run` is `Write-Output check-ok`.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T6/gate.ps1
```

</details>

### T7 — Teach the skills the requests and the rulings: work, review, gate review, verify and the operator's playbook

`done` · 1 attempt(s) · depends on: T4, T5

The sessions only do what their skills tell them: the work session must know when and how to raise an operator request, the review how to rule on one, the gate review how to rule on a dispute, verify to judge every replacement the loop made, and the operator how to answer exit 10. This is prose; if its review fails twice on wording, it blocks and the operator finishes it.

**Acceptance**

- work: a section on operator requests beside 'Disputing a gate' says when to use one (an action the rules forbid the session, outside the repository, or a credential or manual step), lists the six fields `needed`, `why`, `done`, `check`, `kind` (`repair` or `context-supply`), `automatable` (`yes`, `partly`, `no`), gives an example `operator_request`, says a request the work could avoid is rejected and costs an attempt, and that a proposal never carries both a request and a gate_dispute; 'Disputing a gate' says the gate review rules first and the operator is reached only when it escalates.
- review: with `operator_request` in the proposal, the review rules on the request (concur when necessary, minimal and correct and the work could not be done within the rules; reject otherwise) against the diff and the rules it cites, and writes `.vloop/tmp/request-ruling.json` (request-ruling/v1), not verdict.json; after a loop replacement the proposal still says blocked with a gate_dispute and the review judges the work against the acceptance as for a done claim, under the new gate.
- gate-review: given a task id, it reads the task, the brief, the gate and its folder, `.vloop/tmp/gate-dispute.json` and `.vloop/tmp/gate-dispute.log`, and writes `.vloop/tmp/gate-ruling.json` (gate-ruling/v1): uphold, replace (a gate keeping the old gate's intent and P-8, its folder under `.vloop/tmp/gate-ruling/<id>/`, `verify` required) or escalate (doubtful, or a contract question); it never writes under .vloop/state/.
- verify: each gate_history entry `by: loop` of the plan is judged — did the replacement keep the old gate's intent? — and a weakened gate is a finding.
- operate: exit 10 in the halt table; step 2a covers a dispute and a request awaiting the operator, answered with `vloop task resume` (--note or --decline), and a replacement the gate review made; at verify, the `by: loop` entries are checked.
- Each skill that outgrows its ceiling in internal/budget/budget.go has the ceiling raised to its new word count rounded up to the next 50, with a comment dated 2026-12-06 naming B52 and what was added; the go check (its budget tests) passes, and no ceiling is raised for a skill that did not outgrow it.
- The gate matches phrases on flat text; whether the prose is clear and correct is the review's.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T7/gate.ps1
```

</details>

### T8 — Update the documents' text: the domain, the guide and the README

`done` · 2 attempt(s) · depends on: T3, T4, T5

The domain and the guide are where people and later briefs learn the rules; after this run they must describe the new state, exit code, command, rulings and replacement conditions, not the old 'dispute blocks the task' behaviour. The diagrams are T9's; this task changes text only.

**Acceptance**

- docs/domain/domain-model.md: R-3 lists `10 needs the operator`; P-4 names the loop as one who may replace a gate, under E5's conditions, recorded `by: loop`; S-3 says a review of an operator request judges the request against the diff and the rules it cites, not the session's word for it.
- docs/domain/execution/task.md describes `awaiting-operator` (in from pending by a concurred request or a dispute that reaches the operator; out to pending by `vloop task resume` or `vloop task reset`), and its dispute paragraph in 'The gate' describes E4 and E5 (the gate review's ruling, the replacement's four conditions, `by: loop`, the paths to the operator).
- docs/domain/execution/run.md no longer says a dispute blocks its task at once; it states the dispute's rulings and that a run ends with exit 10 when no task is ready and one awaits the operator.
- docs/domain/execution/session.md lists `operator_request` and its six fields beside `gate_dispute`.
- docs/guide/concepts.md's exit-code table has a row for `10` (needs the operator: a task awaits the operator; resumable after `vloop task resume`), and where it explains a dispute it explains the gate review's ruling, `operator_request` and `vloop task resume`.
- README.md says `vloop run` adds 3–10, not 3–9.
- No mermaid block is removed or redrawn here (that is T9); any test pinning these documents' text (e.g. internal/cli/readme_test.go, guide_test.go) is updated only to the new text, and the go check passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T8/gate.ps1
```

</details>

### T9 — Redraw the changed diagrams as SVG in the style of the session-types diagram

`pending` · 1 attempt(s) · depends on: T8

The operator asked that each diagram this brief changes become an SVG in the guide's session-types style, so the domain reads with one look. Three mermaid diagrams (the iteration's sequence, the task lifecycle, the domain's classes) become files under docs/domain/images/, and the session-types diagram gains the two rulings and the path to awaiting-operator. This is drawing; if its review fails twice on the drawing, it blocks and the operator finishes it.

**Acceptance**

- docs/domain/images/iteration-light.svg, docs/domain/images/task-lifecycle-light.svg and docs/domain/images/domain-model-light.svg exist and docs/guide/images/session-types-light.svg is redrawn; each parses as XML, its root &lt;svg&gt; has role="img" and an aria-label that says in full sentences everything the diagram shows, and its &lt;style&gt; defines the session-types classes (proc, sess, opt, plate, wire, head, label, note, mono, warm, accent) with the same colours and fonts.
- The mermaid blocks in docs/domain/execution/execution-context.md, docs/domain/execution/task.md and docs/domain/domain-model.md are removed, each replaced where it stood by `![<a shorter description>](<relative path>)` that resolves to its SVG from the page.
- Content: the iteration diagram shows after the proposal a dispute branch (the driver runs the gate, the gate review rules: uphold, replace — checked as E5, then the gates and the review as for a done claim — or to the operator) and an operator-request branch (the review rules: concur or reject); the lifecycle shows awaiting-operator with its transitions in from pending and out to pending by `task resume` and `task reset`; the class diagram shows up to four sessions per iteration, the gate-review phase, needs_operator among Iteration's outcomes and awaiting-operator among Task's statuses; the session-types diagram gains under 'for each task' the gate review's ruling on a dispute, the review's ruling on an operator request and the path to awaiting-operator, and nothing else in it changes.
- Appearance (the same look as session-types, nothing cut off, every arrow to its box, sessions amber, driver steps and files green, optional sessions dashed) is the review's to judge from the files, and the operator's at close; the gate does not judge it.
- Any test pinning these pages or the session-types embed (e.g. internal/cli/guide_test.go) still passes or is updated only to the new embed, and the go check passes.

**From the last attempt:** check go failed — see .vloop/state/runs/B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes/20261206-203638/checks/012-go.fail.log

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T9/gate.ps1
```

</details>

### T10 — Close: the worked example as cmd/vloop/b52_e2e_test.go, and every gate at once

`pending` · depends on: T1, T2, T3, T4, T5, T6, T7, T8, T9

Each earlier task was judged on its own part; this task proves they hold together on the brief's worked example, block by block, as committed end-to-end tests the go check keeps running after the run. It reconciles each block with the code, fills any assertion an earlier task left out, and fixes within the brief's contract what a block shows broken. Its gate runs every scenario of every earlier gate at once.

**Acceptance**

- cmd/vloop/b52_e2e_test.go holds TestB52DisputeReplaced, TestB52ReplacementRefused (one sub-test per condition: exit 0, a file written then exit 1, the plan's check run text, a gate failing on the base and the work, a fixed-ref diff), TestB52DisputeUpheld, TestB52SecondDispute, TestB52DisputeEscalated (with a no-ruling sub-test), TestB52DisputeHalt, TestB52RequestConcurred, TestB52RequestRejected, TestB52NoStall, TestB52Resume and TestB52ResumeDispute (two sub-tests), each with its own repository, stub agents and every line of its worked-example block asserted whole, `<reason>` threaded from the stub ruling; they skip on Windows as the other stub-agent tests do, and the go check runs them and passes on macOS.
- Every earlier task's acceptance still holds; any fix made here stays within the brief's contract and changes no earlier test except to the new behaviour.
- None of the brief's violations holds: no dispute or request reaches awaiting-operator without its ruling (other than halt and a second dispute); no replacement is kept when an E5 condition failed, nor recorded with `by` other than `loop`; no session writes under .vloop/state/ to place a replacement; no stall or exit 8 is triggered by an awaiting iteration.
- The gate builds `.vloop/state/gates/T1/b52.go` (stub agents, this checkout's vloop, the oracle) into a temporary directory and runs its scenarios in temporary repositories; its stub plan names tasks T1–T4 with gates `pwsh -NoProfile -File .vloop/state/gates/<id>/gate.ps1`, and its fixture config has `run.verify = "false"` and one check named `go` whose `run` is `Write-Output check-ok`.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T10/gate.ps1
```

</details>

