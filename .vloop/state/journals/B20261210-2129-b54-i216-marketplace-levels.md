# Journal — B20261210-2129-b54-i216-marketplace-levels

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261210-2129-b54-i216-marketplace-levels

- **Brief:** `docs/briefs/B20261210-2129-b54-i216-marketplace-levels.loop-brief.md`
- **Tasks:** 5

## T1 — Show the user pin, the project declaration and the registration in doctor's marketplace row (M3)

- **Outcome:** done (review: PASS)
- **Summary:** Doctor's marketplace row now reads `user <pin> · project <declaration> · registered <registration>`, with a warning for an unreadable .claude/settings.json that never hides the problem or the other files' warnings.
- **Files:** internal/cli/marketplace_registration.go, internal/cli/doctor.go, internal/cli/marketplace_registration_test.go, internal/cli/doctor_test.go, cmd/vloop/b5_e2e_test.go, cmd/vloop/b53_e2e_test.go
- **Notes for next iteration:** T3 can reuse readProjectDeclaration(root) in internal/cli/marketplace_registration.go. Repos in newDoctorEnv already declare `stable` in .claude/settings.json (vloop init), so their expected rows say `project stable`; B53's e2e uses a bare git repo, so `project undeclared`. The driver sets VLOOP_PLAN_SHA256 in the session, which fails internal/cli TaskGate tests unrelated to the change: run them with `env -u VLOOP_PLAN_SHA256`. Contract M3: the changed expectations in the four test files are the new row text only.

## T2 — Report a Claude plugin that Claude does not load in doctor's plugin row (P2)

- **Outcome:** done (review: PASS)
- **Summary:** The bare doctor's plugin row is now a problem when the entry in effect carries errors, naming the ignored marketplace on marketplace-not-found and otherwise quoting the first error; the preflight and n/a plugin rows are unchanged.
- **Files:** internal/cli/doctor.go, internal/cli/doctor_test.go
- **Notes for next iteration:** doctorPlugin takes a loadErrors flag, true only for the bare doctor. No earlier test needed a change: no existing stub entry carries errors. New test: TestDoctorPluginLoadErrors.

## T3 — Add doctor's copilot marketplace row: Copilot's user pin and the project declaration (C2)

- **Outcome:** done (review: PASS)
- **Summary:** The bare doctor now prints a copilot marketplace row right after the copilot plugin row: Copilot's user pin and the project declaration, n/a when the plugin row is n/a without a version, a warning for an unreadable file, never a problem.
- **Files:** internal/cli/doctor.go, internal/cli/marketplace_registration.go, internal/cli/marketplace_registration_test.go
- **Notes for next iteration:** Row is doctorCopilotMarketplace in internal/cli/marketplace_registration.go; no existing test expectation needed changing. go test ./internal/cli ./cmd/vloop passed with VLOOP_PLAN_SHA256 unset; the two packages take about 5 minutes each.

## T4 — Explain every marketplace level, and which one Claude checks, in the guides (G2)

- **Outcome:** done (review: PASS)
- **Summary:** The 'Three things name the marketplace' bullet of docs/guide/concepts.md now explains doctor's marketplace row (three levels, only the user settings checked), the plugin row's `Claude does not load it` problem and the two-level copilot marketplace row. docs/guide/commands.md already matched the binary and is unchanged.
- **Files:** docs/guide/concepts.md
- **Notes for next iteration:** Only docs/guide/concepts.md changed; no help text changed in T1-T3, so commands.md needed no regeneration.

## T5 — Close: the worked example as a committed end-to-end test, and every gate at once

- **Outcome:** done (review: PASS)
- **Summary:** cmd/vloop/b54_e2e_test.go now reproduces the worked example's M3, P2 and C2 blocks as whole doctor rows, exit codes and problem counts against the built binary, with logging fakes in temporary homes.
- **Files:** cmd/vloop/b54_e2e_test.go, cmd/vloop/testdata/b53role/main.go
- **Notes for next iteration:** No production code changed; no contract defect found. testdata/b53role, shared with the B53 test, gained two additions only: the fake copilot answers plugin list from FAKE_COPILOT_PLUGINS (default [] as before), and a fake gh exits 1 so no real login is read. The fakes are compiled Go, so the test has no Windows skip.

## Run ended — complete

- **Run:** `B20261210-2129-b54-i216-marketplace-levels` · 5 iteration(s) this run
- **Plan:** 5/5 done, 0 blocked
