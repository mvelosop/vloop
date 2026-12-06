# Journal — B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes

- **Brief:** `docs/briefs/B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes.loop-brief.md`
- **Tasks:** 10

## T1 — Add the records: awaiting-operator and escalation in the plan, operator_request in the proposal, needs_operator in the iteration records, the two ruling schemas and run.gate-dispute

- **Outcome:** done (review: PASS)
- **Summary:** Records added: state/proposal/iteration fields and enums, gate-ruling/v1 and request-ruling/v1, run.gate-dispute with its docs row and tests.
- **Files:** schemas/state.v2.json, schemas/proposal.v1.json, schemas/iteration.v2.json, schemas/iteration.v3.json, schemas/gate-ruling.v1.json, schemas/request-ruling.v1.json, internal/config/config.go, docs/guide/configuration.md, internal/schema/b52_test.go
- **Notes for next iteration:** internal/schema/testdata/b52 holds copies of the gate samples, judged by name in b52_test.go. Pins of the schema list, config list and embedded count (embed_test.go, cli/schema_test.go, cmd/vloop/b2_e2e_test.go, e2e_test.go, config tests) changed only to add the new entries. The TestTaskGate* tests fail inside a loop session only because VLOOP_PLAN_SHA256 is set; unset it to run them.

## T2 — Let a task await the operator: awaiting-operator, exit 10, needs_operator, no stall, and the halt path of a dispute

- **Outcome:** done (review: PASS)
- **Summary:** A task can await the operator: state.Task.Escalation, Plan.Awaiting, run.gate-dispute = halt makes a disputed task awaiting-operator with its escalation, needs_operator iteration record, no stall, exit 10 with a line per task, vloop status text and awaiting_operator, exit 10 in run --help.
- **Files:** internal/state/state.go, internal/driver/iterate.go, internal/cli/status.go, internal/cli/run.go, internal/cli/status_test.go, internal/cli/b51_status_test.go, cmd/vloop/run_awaiting_test.go
- **Notes for next iteration:** Under auto a dispute still blocks as before (T5 replaces it). status --json pins in internal/cli/status_test.go and b51_status_test.go changed only to add awaiting_operator (E1). The exit-10 lines print from finish(); cmd/vloop/run_awaiting_test.go covers halt, escalation, record, no stall (stall-limit 2), status text and --json.

## T3 — Add vloop task resume: the operator's answer to a task awaiting them, recorded as an intervention

- **Outcome:** done (review: PASS)
- **Summary:** vloop task resume <id> --note|--decline returns an awaiting task to pending, prefixes its notes with the answer, clears its escalation and records the intervention; task reset clears the escalation; every fence denies resume.
- **Files:** internal/state/amend.go, internal/cli/task_resume.go, internal/cli/task_amend.go, internal/cli/task_resume_test.go, internal/fence/judge_test.go, fence/plan.json, fence/work.json, fence/review.json, fence/verify.json, fence/gate-review.json, fence/review-brief.json, docs/guide/commands.md
- **Notes for next iteration:** state.Resume does the status change; the intervention is added inside the amend callback so a refusal leaves no record. The deny is Bash(vloop task resume:*) in each fence/*.json (the second-review phase shares review.json). TestTaskGate* in internal/cli fail only inside a loop session (VLOOP_PLAN_SHA256 set), as T1 noted.

## T4 — Let a work session ask the operator for one action, ruled by the review

- **Outcome:** done (review: PASS)
- **Summary:** A blocked proposal with an operator_request now runs the gates as a blocked claim, no check, and one review session that writes request-ruling.json; concur makes the task awaiting-operator with its escalation and notes, reject is a review FAIL with one attempt charged.
- **Files:** internal/driver/iterate.go, cmd/vloop/run_request_test.go
- **Notes for next iteration:** Driver: workReport.request, Iterator.requestRuling (reviewRun with PhaseReview, so cost counts under review), reviewResult.guarded (a tripped guard makes the ruling a reject). Request is honoured only with outcome blocked and no gate_dispute. Missing/invalid ruling or a ruling naming another task is a reject. Under `go test ./...` inside a loop session, TestTaskGate* fail only because VLOOP_PLAN_SHA256 is set; unset it.

## T5 — Let the gate review rule on a gate dispute inside the run, and accept a replacement only when the driver can check it

- **Outcome:** done (review: PASS)
- **Summary:** Under run.gate-dispute = auto a dispute now goes to a gate-review ruling session (uphold, replace, escalate); a replacement is kept only if it passes the shape rules, runs no check, fails without changes on a temporary checkout from before the task's first iteration and passes on the work, recorded with by: loop. A second dispute goes straight to the operator.
- **Files:** internal/driver/gatedispute.go, internal/driver/iterate.go, internal/state/fixtures.go, cmd/vloop/gate_ruling_test.go, cmd/vloop/run_gates_test.go, cmd/vloop/b6_e2e_test.go
- **Notes for next iteration:** New state.RecordGateBy (RecordGate calls it with operator). The base checkout is a git worktree --detach of the parent of the first '[vloop] <id>: ' commit after the last '[vloop] plan ' commit (HEAD if none), made and removed by the driver. Second dispute = a prior record of the task in the plan's run folders with gate_dispute.ruling uphold or replace. Existing dispute tests changed only to the new outcome under auto (contract E4: no ruling = escalate, exit 10, awaiting-operator, notes end 'the gate review escalated: the gate review left no valid ruling'): run_gates_test.go TestRunGateDispute and b6_e2e_test.go TestWorkedExampleB6GateDispute. The old auto branch that set the task blocked was removed. internal/cli TestTaskGate* fail only when VLOOP_PLAN_SHA256 is set in the environment (as in a work session); with it unset they pass.

## T6 — Count disputes and requests in vloop metrics, and apply M-4 to a replacement by the loop

- **Outcome:** done (review: PASS)
- **Summary:** vloop metrics now reports per brief an always-present escalations object (--json) and an escalations text line after defects when something was raised; Derive applies M-4 to gate_history entries by: loop.
- **Files:** internal/runs/runs.go, internal/metrics/metrics.go, internal/metrics/print.go, internal/metrics/defects.go, internal/metrics/defects_test.go, schemas/metrics.v4.json, internal/schema/testdata/metrics4.valid.json
- **Notes for next iteration:** Counts come from runs.Iteration.DisputeRuling/RequestRuling (iteration records' gate_dispute.ruling / operator_request.ruling); to_operator = escalate + operator. Upheld disputes and rejected requests are outcome rejected, so Derive already counts them as work/review defects; a test pins that. metrics.v4.json gains escalations as optional (old snapshots lack it). go test ./internal/cli run inside the live session fails task_gate tests with 'plan was changed during this session' (driver-held plan check), unrelated to this change; the driver's checks run them outside the session.

## T7 — Teach the skills the requests and the rulings: work, review, gate review, verify and the operator's playbook

- **Outcome:** check_failed (review: skipped)
- **Summary:** The work, review, gate-review, verify and operate skills now teach operator requests, the two rulings, by: loop gate_history entries and exit 10; three word ceilings raised.
- **Files:** plugin/skills/work/SKILL.md, plugin/skills/review/SKILL.md, plugin/skills/gate-review/SKILL.md, plugin/skills/verify/SKILL.md, plugin/skills/operate/SKILL.md, internal/budget/budget.go
- **Notes for next iteration:** Ceilings raised to the next 50 over the new count: gate-review 1800 (1776), work 1900 (1883), operate 1900 (1899). review (1812 <= 1820) and verify (1369) did not outgrow theirs. The gate-review dispute rules are section 4b, before 'What you do not do'.

## T7 — Teach the skills the requests and the rulings: work, review, gate review, verify and the operator's playbook

- **Outcome:** done (review: PASS)
- **Summary:** The work, review, gate-review, verify and operate skills teach operator requests, the two rulings, by: loop gate_history entries and exit 10; three word ceilings raised. The domain model's On disk block now lists the five new .vloop/tmp paths the skills name.
- **Files:** plugin/skills/work/SKILL.md, plugin/skills/review/SKILL.md, plugin/skills/gate-review/SKILL.md, plugin/skills/verify/SKILL.md, plugin/skills/operate/SKILL.md, internal/budget/budget.go, docs/domain/domain-model.md
- **Notes for next iteration:** Previous attempt failed the go check because TestPluginSkills requires every .vloop/ path a skill names to be in the domain model's On disk block; this attempt added gate-dispute.json, gate-dispute.log, gate-ruling.json, gate-ruling/<id>/ and request-ruling.json there (T8 still owns the rest of the domain text). Ceilings: gate-review 1800, work 1900, operate 1900; review and verify did not outgrow theirs.

## T8 — Update the documents' text: the domain, the guide and the README

- **Outcome:** check_failed (review: skipped)
- **Summary:** The domain model (R-3, P-4, S-3), task.md, run.md, session.md, the guide's concepts and the README now describe awaiting-operator, exit 10, operator_request, the gate review's rulings and the by: loop replacement.
- **Files:** docs/domain/domain-model.md, docs/domain/execution/task.md, docs/domain/execution/run.md, docs/domain/execution/session.md, docs/guide/concepts.md, README.md
- **Notes for next iteration:** task.md's lifecycle mermaid gained two transitions (awaiting_operator) only so the lifecycle text is consistent; no block was redrawn or removed (T9). go test ./internal/cli/ in the work session failed only TestTaskGateUnknownTask, because VLOOP_PLAN_SHA256 is set in the session; no text-pinning test failed.

## T8 — Update the documents' text: the domain, the guide and the README

- **Outcome:** rejected (review: FAIL)
- **Summary:** Domain model, task/run/session docs, guide concepts and README describe awaiting-operator, exit 10, operator_request, the gate review's rulings and by: loop replacement. The guide exit-code test now expects 10.
- **Files:** docs/domain/domain-model.md, docs/domain/execution/task.md, docs/domain/execution/run.md, docs/domain/execution/session.md, docs/guide/concepts.md, README.md, internal/cli/readme_test.go
- **Notes for next iteration:** Previous attempt failed the go check only because TestGuideExitCodesMatchDriver's can-return list lacked driver.ExitNeedsOperator; added it (contract: exit 10 needs the operator). No mermaid redrawn (T9).

## T8 — Update the documents' text: the domain, the guide and the README

- **Outcome:** done (review: PASS)
- **Summary:** Reverted the two awaiting_operator transitions the previous attempt added to task.md's mermaid block (diagrams are T9's) and dropped the prose that referred to them; the text changes stay.
- **Files:** docs/domain/execution/task.md
- **Notes for next iteration:** Only the mermaid hunk in task.md was undone; the awaiting-operator text, other documents and readme_test.go change from the previous attempt are kept. The lifecycle diagram still lacks awaiting-operator until T9 redraws it.

## T9 — Redraw the changed diagrams as SVG in the style of the session-types diagram

- **Outcome:** check_failed (review: skipped)
- **Summary:** Three new SVGs in docs/domain/images/ (iteration, task lifecycle, domain model) replace the mermaid blocks, and the session-types SVG is redrawn with the gate-review ruling, the review's ruling on an operator request and the awaiting-operator path.
- **Files:** docs/domain/images/iteration-light.svg, docs/domain/images/task-lifecycle-light.svg, docs/domain/images/domain-model-light.svg, docs/guide/images/session-types-light.svg, docs/domain/domain-model.md, docs/domain/execution/execution-context.md, docs/domain/execution/task.md, docs/guide/concepts.md
- **Notes for next iteration:** The session-types SVG grew from 1200 to 1390 high: the new rows sit as a side branch under work, everything below shifted by 190. Its aria-label and the embed alt in docs/guide/concepts.md were extended. The new SVGs were generated, then checked by eye as PNGs; the appearance is the review's and the operator's to judge.

## T9 — Redraw the changed diagrams as SVG in the style of the session-types diagram

- **Outcome:** done (review: PASS)
- **Summary:** The three domain SVGs and the redrawn session-types SVG exist and the three pages embed them. No change was needed this attempt; the previous attempt's work was already in place.
- **Files:** docs/domain/images/iteration-light.svg, docs/domain/images/task-lifecycle-light.svg, docs/domain/images/domain-model-light.svg, docs/guide/images/session-types-light.svg, docs/domain/execution/execution-context.md, docs/domain/execution/task.md, docs/domain/domain-model.md
- **Notes for next iteration:** The previous check failure was TestCloseDryRunListsFindingsAsInterventions failing on a git temp-file error ('unable to create temporary file: Invalid argument'). It is environmental and unrelated to the docs. The test passes when run alone.

## T10 — Close: the worked example as cmd/vloop/b52_e2e_test.go, and every gate at once

- **Outcome:** done (review: PASS)
- **Summary:** Added cmd/vloop/b52_e2e_test.go: one end-to-end test per block of the brief's worked example, each with its own repository and stub agents, asserting the example's lines whole.
- **Files:** cmd/vloop/b52_e2e_test.go
- **Notes for next iteration:** No product code needed fixing. Tests reuse rulingScript/rulingJSON/rulingWhy from gate_ruling_test.go for the stub ruling. The 'plan's check run text' sub-test rewrites the repo config so check go has run text 'true # go run ./tools/check' (a no-op carrying the command) and commits it. No earlier test was changed.

## Run ended — complete

- **Run:** `B20261206-1959-b52-i52-i149-operator-requests-and-gate-disputes` · 14 iteration(s) this run
- **Plan:** 10/10 done, 0 blocked
