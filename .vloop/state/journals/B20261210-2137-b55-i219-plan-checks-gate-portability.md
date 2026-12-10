# Journal — B20261210-2137-b55-i219-plan-checks-gate-portability

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261210-2137-b55-i219-plan-checks-gate-portability

- **Brief:** `docs/briefs/B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief.md`
- **Tasks:** 3

## T1 — Make vloop task validate run the driver's gate-shape and stray-folder checks

- **Outcome:** done (review: PASS)
- **Summary:** `vloop task validate` now runs the driver's gate-shape and stray-folder checks once the structure has no problem, through the new driver.AcceptanceProblems that loadPlan also calls; its short help and docs/guide/commands.md are updated.
- **Files:** internal/driver/gateshape.go, internal/driver/plan.go, internal/cli/task_validate.go, internal/cli/task_validate_test.go, docs/guide/commands.md
- **Notes for next iteration:** S1 (plan skill) and the docs/guide/concepts.md sentence are not touched; they belong to T2. New tests are the TestTaskValidate{GateShape,StrayGateFolder,OnePlatform,StructureHidesGateShape} functions in internal/cli/task_validate_test.go; no existing test changed. The full internal/cli package was not run, only the tests matching TaskValidate|CommandsReference|Message|Status|Doctor|PlanShell.
