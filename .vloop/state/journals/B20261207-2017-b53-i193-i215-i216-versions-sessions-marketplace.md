# Journal — B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace

- **Brief:** `docs/briefs/B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief.md`
- **Tasks:** 6

## T1 — Read Claude's vloop registration and add doctor's marketplace row (M1)

- **Outcome:** done (review: PASS)
- **Summary:** Added the registration reader (readMarketplaceSource with shown/named/matches) and doctor's marketplace row right after the plugin row in the bare doctor when claude is on PATH, with tests.
- **Files:** internal/cli/marketplace_registration.go, internal/cli/marketplace_registration_test.go, internal/cli/doctor.go, internal/cli/doctor_test.go, internal/cli/doctor_versions_test.go, cmd/vloop/e2e_test.go, cmd/vloop/b5_e2e_test.go, cmd/vloop/b13_e2e_test.go
- **Notes for next iteration:** marketplaceSource in internal/cli/marketplace_registration.go is the shared reader for T2/T3: readMarketplaceSource(path, key) (key extraKnownMarketplaces for the user settings, empty for known_marketplaces.json), shown(none), named(), matches(), claudeRegistrationPath(). Existing tests changed only for the new row (contract M1): TestDoctorWorkedExampleText, TestDoctorGateEditsFollowsPlugin, TestDoctorCopilotNotInUse (adjacency now follows the marketplace row), TestWorkedExampleB5Session, b13After in TestWorkedExampleB13. Harnesses (doctorEnv, cmd/vloop cleanEnv) now set CLAUDE_CONFIG_DIR in the temp home and unset VLOOP_AGENT_/MODEL_/EFFORT_. TestTaskGate* in internal/cli fail only when run inside a vloop session (plan-held guard), unrelated to this task.

## T2 — Keep Claude's registration in step in self-update: re-register and read back (M2)

- **Outcome:** check_failed (review: skipped)
- **Summary:** self-update now reads Claude's registration at P1.3 and P1.4, re-registers with marketplace add when it differs, reads back, and reports the still-registered, failed-add and unreadable cases (M2), with tests.
- **Files:** internal/cli/selfupdate.go, internal/cli/selfupdate_test.go
- **Notes for next iteration:** New helpers in selfupdate.go: readRegistration (unreadable counts as in step), stillRegistered, updateSelfUpdateClaudeRegistered. Test fake claude registers on a successful add (FAKE_CLAUDE_REGISTRATION, FAKE_CLAUDE_NO_REGISTER disables); claudePinCase writes an in-step registration when settings pin v0.14.0. Existing tests changed only for that (contract M2): TestSelfUpdatePluginMarketplaceFailureAndCheckIsolation and TestSelfUpdateClaudeUsesClaudeConfigDir. A missing registration file counts as not in step.

## T2 — Keep Claude's registration in step in self-update: re-register and read back (M2)

- **Outcome:** done (review: PASS)
- **Summary:** self-update reads Claude's registration at P1.3/P1.4, re-registers with marketplace add, reads back and reports the still-registered, failed-add and unreadable cases (M2). This attempt fixed the failing cmd/vloop worked-example integration test.
- **Files:** internal/cli/selfupdate.go, internal/cli/selfupdate_test.go, cmd/vloop/b44_selfupdate_e2e_test.go
- **Notes for next iteration:** Previous attempt's check failed only because the fake claude in cmd/vloop/b44_selfupdate_e2e_test.go did not register on add; it now writes known_marketplaces.json under CLAUDE_CONFIG_DIR (contract M2: P1.4 read-back). Changed nothing else in that test.

## T3 — Add vloop self-update --list and the self-update-list/v1 schema (L1)

- **Outcome:** check_failed (review: skipped)
- **Summary:** vloop self-update --list lists installable versions newest first with running and channel notes and each agent's marketplace pin (Claude's registration too); --json emits self-update-list/v1, with its schema file. docs/guide/commands.md regenerated.
- **Files:** internal/cli/selfupdate.go, internal/cli/selfupdate_list.go, internal/cli/selfupdate_list_test.go, schemas/self-update-list.v1.json, docs/guide/commands.md, internal/cli/schema_test.go, cmd/vloop/b2_e2e_test.go
- **Notes for next iteration:** Existing tests changed only for the contract's new schema (L1): TestSchemaList and the cmd/vloop b2 schema list expectation gain self-update-list/v1, and TestSchemaList's JSON count goes 30 to 31. New logic lives in internal/cli/selfupdate_list.go and reuses goListVloop, readMarketplaceSource and claudeRegistrationPath. The usage refusal is checked in RunE before the go lookup; --list is checked through Flags().Changed, so --check=false also refuses.

## T3 — Add vloop self-update --list and the self-update-list/v1 schema (L1)

- **Outcome:** done (review: PASS)
- **Summary:** vloop self-update --list and the self-update-list/v1 schema exist (previous attempt's work); this attempt fixed the two tests that pin the embedded schema set.
- **Files:** embed_test.go, internal/schema/schema_test.go, internal/cli/selfupdate_list.go, internal/cli/selfupdate_list_test.go, schemas/self-update-list.v1.json, docs/guide/commands.md
- **Notes for next iteration:** Previous check failed only on TestSchemasAreEmbedded (30->31 entries) and schema TestNames (gains self-update-list/v1), both pinning the schema list the brief's L1 changes (contract L1).

## T4 — Show each session kind's agent, model and effort in doctor (D1)

- **Outcome:** done (review: PASS)
- **Summary:** Bare vloop doctor now prints seven 'session <kind>' rows (agent, model, effort with sources, model id and seen date from session records, n/a rows) before the claude row, plus a 'session overrides' row.
- **Files:** internal/cli/doctor_sessions.go, internal/cli/doctor_sessions_test.go, internal/cli/doctor.go, internal/cli/doctor_test.go, internal/cli/doctor_second_review_test.go, cmd/vloop/b5_e2e_test.go
- **Notes for next iteration:** New logic is in internal/cli/doctor_sessions.go; runDoctor calls doctorSessions when config reads and runBrief is nil. Existing tests changed only for the new rows (contract D1): TestDoctorWorkedExampleText, TestWorkedExampleB5Session (expected output gains the rows), TestDoctorSecondReviewOffSaysNothing (ignores the 'session ' rows, which now name second-review as n/a). TestTaskGate* in internal/cli fail only inside a vloop session (plan-held guard), unrelated.

## T5 — Explain the pin, the stable declaration and Claude's registration in the guides (G1)

- **Outcome:** done (review: PASS)
- **Summary:** concepts.md now explains the pin, the stable declaration and Claude's registration (with the ignored-marketplace message, fix command and self-update --list), and the doctor paragraph lists the session rows and the marketplace row.
- **Files:** docs/guide/concepts.md
- **Notes for next iteration:** commands.md regenerated with go run ./cmd/gendocs and was already current (no diff). Only concepts.md changed.

## T6 — Close: the worked example as a committed end-to-end test, and every gate at once

- **Outcome:** done (review: PASS)
- **Summary:** The worked example's L1, M1, M2 and D1 blocks now live as cmd/vloop/b53_e2e_test.go, driving a built binary with Go fakes for go, claude and copilot in a temporary home.
- **Files:** cmd/vloop/b53_e2e_test.go, cmd/vloop/testdata/b53role/main.go
- **Notes for next iteration:** One program, testdata/b53role, plays vloop (version from B53_MODULE/B53_VERSION) or, copied under the names go, claude and copilot, the call-logging fakes; the test builds it once. HOME, USERPROFILE and CLAUDE_CONFIG_DIR sit in the test's temp dir, VLOOP_* are unset, and go, claude and copilot are hidden from the host PATH. No production code changed. The D1 real-data check stays in the gate only.

## Run ended — complete

- **Run:** `B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace` · 8 iteration(s) this run
- **Plan:** 6/6 done, 0 blocked
