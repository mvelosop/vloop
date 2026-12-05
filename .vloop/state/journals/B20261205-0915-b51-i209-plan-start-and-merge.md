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

## T1 — Start every fresh plan with a committed empty plan, and record a halt while planning

- **Outcome:** done (review: PASS)
- **Summary:** vloop run starts a fresh plan with the work branch and a committed empty plan, records a controlled halt before acceptance as a committed halted plan, and plans a started plan again from round 1. This attempt fixes the review finding: a started plan whose brief has a journal is now planned again with no --replan.
- **Files:** internal/driver/plan.go, cmd/vloop/b51_e2e_test.go
- **Notes for next iteration:** preflight passes p.Replan || started to brief.Plannable, so only the 'already run' problem is tolerated for a started plan. New tests: TestB51ReplannedStartedPlanNeedsNoReplan and TestB51PlanningAgainStartsAtRoundOne (the latter covers plannedSessions counting only back to the last 'planning from' run folder). Most of T1 is in the previous attempt's commit; state.Plan.Started() is the test for an empty plan, usable by T2. Earlier tests changed in that commit, only to the new behaviour: V1 (the start commit before the plan commit) in TestRunWorkBranch, TestRunPlanCommit, TestRunFenceBackstopBypassed, TestRun01HappyPath, TestWorkedExampleB6; V2 (a committed halted empty plan instead of nothing) in planRejected (TestRun08, 25, 27, 36), TestRunRefusesStrayGateFolder and wantGapHalt; V1 and V2 (a failing base check leaves the work branch with a halted plan) in TestRunBaseCheckFailureRefuses. This attempt changed no earlier test. go test of cmd/vloop, internal/driver and internal/state passes with VLOOP_PLAN_SHA256 unset; go vet, gofmt, tidy and both cross builds pass. Domain and guide documents are T5's.

## T2 — Show an empty plan in vloop status and vloop doctor

- **Outcome:** done (review: PASS)
- **Summary:** vloop status prints one line, and no task lines, for a plan with no tasks that is planning or halted, and vloop doctor's plan row passes for the planning one and warns for the halted one, naming the brief. The --json shape and every other plan are unchanged.
- **Files:** internal/cli/status.go, internal/cli/doctor.go, internal/cli/b51_status_test.go, cmd/vloop/b51_e2e_test.go
- **Notes for next iteration:** Both texts are keyed on state.Plan.Started(), so a plan with no tasks in any other status prints as before. internal/cli/b51_status_test.go covers the four texts, the running line after the status line, the --json shape and task validate; TestB51StatusDoctor covers a started plan left by vloop run. No earlier test changed. go test of internal/cli and cmd/vloop passes with VLOOP_PLAN_SHA256 unset; go vet, gofmt, tidy and both cross builds pass. Documents are T5's.

## T3 — Let the guard ignore what a push or a fetch changes

- **Outcome:** done (review: PASS)
- **Summary:** The guard of S-2 now ignores every ref under refs/remotes/ and the .git/config keys branch.<name>.remote and branch.<name>.merge for any branch, so a push or a fetch no longer halts a run; everything else it watches still halts as before.
- **Files:** internal/gitcfg/gitcfg.go, internal/driver/gitguard.go, internal/driver/plan.go, internal/driver/gitguard_test.go, cmd/vloop/b51_e2e_test.go, cmd/vloop/run_halt_test.go
- **Notes for next iteration:** The upstream patterns are gitcfg.UpstreamIgnores, separate from the editor patterns in BuiltinIgnores. refsState now also trims every for-each-ref line: before, only the last line lost its trailing space, so a remote ref sorting after the last local ref made that local ref show as moved (covered by TestRefsStateIgnoresRemoteTrackingRefs). One earlier test changed, only to the new behaviour (V4, remote-tracking refs no longer halt): TestRun44RefsMovedHalts, subtest 'the work session plants a remote ref and repoints origin/HEAD', now wants exit 0, no REFS MOVED and one T1 commit. New tests: TestB51PushDuringRun, TestB51GuardStillHalts, TestGitGuardIgnoresUpstreamKeys. go test ./... passes with VLOOP_PLAN_SHA256 unset; go vet, gofmt, tidy and both cross builds pass. Domain and guide documents are T5's.

## T4 — Write the merge rule into vloop's section of CLAUDE.md

- **Outcome:** done (review: PASS)
- **Summary:** vloop's CLAUDE.md section now carries V5's merge-rule paragraph between the interactive paragraph and the Written by line, so vloop init writes it and vloop upgrade rewrites an older section with it.
- **Files:** internal/install/section.go, cmd/vloop/b51_e2e_test.go
- **Notes for next iteration:** New test TestB51Section; no earlier test changed (the tests that check the section use substrings and still pass). This repository's CLAUDE.md is untouched: vloop upgrade writes it at release. go test ./... passes with VLOOP_PLAN_SHA256 unset; go vet, gofmt, tidy and both cross builds pass. The playbook's merge commands that the paragraph points to are T5's.

## T5 — Put the merge commands, the draft pull request and the new lifecycle in the playbook and the documents

- **Outcome:** check_failed (review: skipped)
- **Summary:** The operate playbook now has the draft pull request step, the go-ahead that covers it, and the merge-of-default-branch step with V5's commands; the domain model, plan and run documents and the guide's concepts describe the start commit, the halt while planning, planning a started plan again and the narrowed guard.
- **Files:** plugin/skills/operate/SKILL.md, docs/domain/domain-model.md, docs/domain/execution/plan.md, docs/domain/execution/run.md, docs/guide/concepts.md
- **Notes for next iteration:** Documentation only; no help text changed, so docs/guide/commands.md was not regenerated. Beyond the named sentences, statements the new behaviour made false were corrected: check-gap halt keeps no task (playbook exit table row 2, plan.md, concepts.md), the exit 9 rows say the halt commits nothing, concepts.md says the previous plan's gates are replaced when planning of the next brief starts, and run.md's preflight paragraph puts the base checks after the start commit. go test ./internal/... in this session fails only TestTaskGate* of internal/cli, on the inherited VLOOP_PLAN_SHA256 that earlier entries describe.

## T5 — Put the merge commands, the draft pull request and the new lifecycle in the playbook and the documents

- **Outcome:** done (review: PASS)
- **Summary:** The operate playbook has the draft pull request step, the go-ahead that covers it and V5's merge step; the domain model, plan and run documents and the guide's concepts describe the start commit, the halt while planning, planning a started plan again and the narrowed guard. This attempt fixes the failed go check by tightening the playbook's older prose to 1,795 words, under its 1,800 ceiling.
- **Files:** plugin/skills/operate/SKILL.md, docs/domain/domain-model.md, docs/domain/execution/plan.md, docs/domain/execution/run.md, docs/guide/concepts.md
- **Notes for next iteration:** The documents were committed by the previous attempt (check_failed, review skipped); this attempt changed only plugin/skills/operate/SKILL.md, which was 2,039 words against the 1,800 ceiling in internal/budget. The ceiling is unchanged: older sentences were reworded and rewrapped without dropping a rule, and the exit 9 row now says the halt committed nothing, since the start commit may precede it. The playbook has 5 words of headroom. Statements the new behaviour made false were also corrected in the documents (a check-gap halt keeps no task; the previous plan's gates are replaced when planning of the next brief starts; base checks run after the start commit). No help text changed, so docs/guide/commands.md was not regenerated. No test file changed.

## T6 — Close: prove the whole worked example and every earlier gate together

- **Outcome:** done (review: PASS)
- **Summary:** cmd/vloop/b51_e2e_test.go now asserts the worked-example lines earlier tasks left out: the plan session's vloop status (with the running line) and doctor plan row, the halted status and doctor texts, the 0/2 status after an acceptance halt, and a started draft brief refused with the same message as a fresh one. No block showed anything broken, so no production code changed.
- **Files:** cmd/vloop/b51_e2e_test.go
- **Notes for next iteration:** Test-only change, additions to this brief's own test file plus a wantStatusLine helper; no assertion removed or weakened. TestB51AcceptanceHalt halts by gate review timeout (exit 7), as T1 states, because a non-zero gate review is a FAIL verdict; it takes about 60s, as does TestB51PlanningAgainStartsAtRoundOne. In a loop session go test needs VLOOP_PLAN_SHA256 unset, or the TestTaskGate* tests of internal/cli fail.

## Run ended — complete

- **Run:** `B20261205-0915-b51-i209-plan-start-and-merge` · 8 iteration(s) this run
- **Plan:** 6/6 done, 0 blocked
