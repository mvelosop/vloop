# Journal — B20261205-0915-b51-i209-plan-start-and-merge

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261205-0915-b51-i209-plan-start-and-merge

- **Brief:** `docs/briefs/B20261205-0915-b51-i209-plan-start-and-merge.loop-brief.md`
- **Tasks:** 6

## T1 — Start every fresh plan with a committed empty plan, and record a halt while planning

- **Outcome:** rejected (review: FAIL)
- **Summary:** vloop run now makes the work branch, replaces the previous plan with an empty planning plan and commits it as [vloop] start <run id> before the base checks; a controlled halt before acceptance is committed as [vloop] halted <run id>, and a started plan is planned again from round 1.
- **Files:** internal/driver/plan.go, internal/state/state.go, cmd/vloop/b51_e2e_test.go, cmd/vloop/run_plan_test.go, cmd/vloop/run_preflight_test.go, cmd/vloop/run_fencecheck_test.go, cmd/vloop/run_gates_test.go, cmd/vloop/run_gatereview_test.go, cmd/vloop/run_iterate_test.go, cmd/vloop/b6_e2e_test.go
- **Notes for next iteration:** state.Plan.Started() (no tasks, status planning or halted) is the test for an empty plan; T2 can use it. Planner.held is the plan a halt keeps; nil means the empty plan is committed (Planner.recordHalt). A failed revision plan session records the empty plan, per V2's plan-session bullet. plannedSessions now counts plan sessions only back to the newest run folder whose run.log has a 'planning from' line, so a re-planned started plan starts its rounds at 1. Earlier tests changed, only to the new behaviour: V1 start commit adds a commit before the plan commit in TestRunWorkBranch, TestRunPlanCommit, TestRunFenceBackstopBypassed, TestRun01HappyPath, TestWorkedExampleB6; V2 halt record (empty halted plan committed instead of nothing) in planRejected (TestRun08, 25, 27, 36), TestRunRefusesStrayGateFolder and wantGapHalt; V1/V2 failing base check now leaves the work branch with a halted plan in TestRunBaseCheckFailureRefuses. go test ./cmd/vloop passes with VLOOP_PLAN_SHA256 unset; in a loop session the TestTaskGate* tests of internal/cli fail only while that variable is inherited, and pass without it. go vet, gofmt, tidy and both cross builds pass. Domain and guide documents are not updated here (T5).
