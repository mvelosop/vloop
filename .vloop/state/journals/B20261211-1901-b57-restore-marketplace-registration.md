# Journal — B20261211-1901-b57-restore-marketplace-registration

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261211-1901-b57-restore-marketplace-registration

- **Brief:** `docs/briefs/B20261211-1901-b57-restore-marketplace-registration.loop-brief.md`
- **Tasks:** 4

## T1 — Restore Claude's vloop marketplace registration after every Claude session the driver starts

- **Outcome:** done (review: PASS)
- **Summary:** Runner.Run now reads Claude's vloop registration before each Claude session and, when the session moved it, re-runs `claude plugin marketplace add mvelosop/vloop@<ref>`, logging the restored or failed line (run log, or Runner.Notice = stderr in brief review). The reader moved to internal/marketplace, shared by doctor, self-update and the driver; test packages are isolated from the real ~/.claude.
- **Files:** internal/marketplace/marketplace.go, internal/marketplace/marketplace_test.go, internal/driver/registration.go, internal/driver/registration_test.go, internal/driver/session.go, internal/driver/briefreview.go, internal/driver/briefreview_test.go, internal/driver/testmain_test.go, internal/cli/testmain_test.go, internal/cli/marketplace_registration.go, internal/cli/marketplace_registration_test.go, internal/cli/selfupdate.go, internal/cli/selfupdate_list.go, cmd/vloop/e2e_test.go, cmd/vloop/run_harness_test.go, cmd/vloop/b57_e2e_test.go
- **Notes for next iteration:** The test TestReadMarketplaceSourceShownNamedMatch moved to internal/marketplace as TestReadShownNamedMatch, only renamed to the exported API (Read, Source fields, Shown, Named, Matches); assertions unchanged. The cli test file keeps writeIn. Run go test with VLOOP_PLAN_SHA256 unset when inside a loop session: it leaks into internal/cli task-gate tests and fails them unrelated to this task. cmd/vloop TestMain pins GOCACHE/GOMODCACHE/GOPATH before moving HOME. The shared stub claude in run_harness_test.go now answers `plugin marketplace add` (writes the registration, logs to marketplace-add.log). Runner.Notice is the new field routing the lines; claudeRegistrationPath/claudeSettingsPath in cli still read the process's env (doctor and self-update output unchanged).

## T2 — Make TestWorkedExampleB6RealData ignore refs under refs/remotes/

- **Outcome:** done (review: PASS)
- **Summary:** The refs closure in TestWorkedExampleB6RealData now drops refs/remotes/ lines from for-each-ref output; HEAD, other refs and hooks still compared. The comment says why.
- **Files:** cmd/vloop/b6_e2e_test.go
- **Notes for next iteration:** none

## T3 — Say in the docs that the driver restores Claude's vloop registration after each session

- **Outcome:** done (review: PASS)
- **Summary:** Added the two pinned sentences to docs/domain/execution/session.md and docs/guide/concepts.md; no other doc text described the post-session registration behaviour.
- **Files:** docs/domain/execution/session.md, docs/guide/concepts.md
- **Notes for next iteration:** Grep for known_marketplaces, registration and --setting-sources in docs, README.md, internal and plugin found no other text to change. With VLOOP_PLAN_SHA256 set, go run ./tools/check fails in internal/cli tests unrelated to this task.

## T4 — Close: the worked example's brief review lines and every earlier gate at once

- **Outcome:** done (review: PASS)
- **Summary:** Checked the finished contract as a whole; no change was needed. The T4 gate (restore, b6src, docs) passes.
- **Files:** none
- **Notes for next iteration:** No files changed. Inside a driver session VLOOP_PLAN_SHA256 is set, which makes TestTaskGate* in internal/cli fail; with it unset (env -u VLOOP_PLAN_SHA256) they pass. Every other package passes.

## Run ended — complete

- **Run:** `B20261211-1901-b57-restore-marketplace-registration` · 4 iteration(s) this run
- **Plan:** 4/4 done, 0 blocked
