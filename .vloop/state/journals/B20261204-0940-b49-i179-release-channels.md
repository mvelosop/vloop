# Journal — B20261204-0940-b49-i179-release-channels

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261204-0940-b49-i179-release-channels

- **Brief:** `docs/briefs/B20261204-0940-b49-i179-release-channels.loop-brief.md`
- **Tasks:** 6

## T1 — Make doctor accept an installed release candidate as a released binary

- **Outcome:** done (review: PASS)
- **Summary:** classifyVersion in internal/cli/buildinfo.go now tells release, candidate and neither apart, and isRelease is true for the first two, so doctor's self-hosting row passes an installed candidate. Pseudo-versions, + suffixes and builds with no module version still warn with the same text.
- **Files:** internal/cli/buildinfo.go, internal/cli/doctor_test.go, internal/cli/root_test.go
- **Notes for next iteration:** T2: use classifyVersion (kindRelease, kindCandidate, kindNeither); isRelease means 'installed from a tag', candidates included, so it does not tell a release from a candidate. root_test.go table rows changed per C5 and the brief's Constraints. Inside a loop session, internal/cli task gate tests inherit VLOOP_PLAN_SHA256 and fail with 'the plan was changed during this session'; run tests as env -u VLOOP_PLAN_SHA256 go run ./tools/check.

## T2 — Add the rc channel to vloop self-update

- **Outcome:** done (review: PASS)
- **Summary:** vloop self-update now has the stable and rc channels: inferred from the running binary and overridable with --channel, with the newest-version lookup, the new lines, `channel` in --json and in schemas/self-update.v1.json, and docs/guide/commands.md regenerated with cmd/gendocs.
- **Files:** internal/cli/selfupdate.go, internal/cli/selfupdate_test.go, schemas/self-update.v1.json, docs/guide/commands.md
- **Notes for next iteration:** Earlier tests changed in internal/cli/selfupdate_test.go, all per C3: TestSelfUpdateJSONNonCheckBranches (candidate now uses the -versions lookup; `channel` in both documents), TestSelfUpdateInstallLocationChecksOnlyWhenNeeded (candidate lookup and the rc up-to-date line), TestSelfUpdateInstalls (`channel`:"" in the --version document), TestSelfUpdateWorkedExampleFirstRunAndRepeat (the release line after leaving rc). The fake go and harness there gained FAKE_GO_VERSIONS and FAKE_GO_VERSIONS_FAIL. cmd/vloop/b44_selfupdate_e2e_test.go was read and needs no change: it runs a release on stable and compares no --json document. One addition beyond the contract's messages: if go's @latest returns something that is not a release (it falls back to a candidate when none exists), the stable channel exits 1 with `cannot find the latest release: go list -m -json returned <v>, which is not a release`, so stable never chooses a candidate.

## T3 — Name the stable branch in the plugin declaration and in every marketplace command

- **Outcome:** done (review: PASS)
- **Summary:** init and upgrade now declare the vloop marketplace at ref stable and add that ref to an existing github mvelosop/vloop declaration without one; the marketplace add commands in init, doctor, the CLAUDE.md section, README.md and docs/guide/concepts.md name stable.
- **Files:** internal/install/settings.go, internal/cli/init.go, internal/cli/doctor.go, internal/install/section.go, README.md, docs/guide/concepts.md, internal/cli/init_test.go, internal/cli/upgrade_test.go, internal/cli/doctor_test.go, internal/cli/b11_verify_test.go, internal/install/install_test.go, cmd/vloop/b13_e2e_test.go, cmd/vloop/b5_e2e_test.go
- **Notes for next iteration:** The ref is added by addStableRef in internal/install/settings.go; self-update's pin and restore code is untouched. Earlier tests changed for C2 only (new command text and declaration): init_test.go, doctor_test.go, b11_verify_test.go, install_test.go, b13_e2e_test.go, b5_e2e_test.go; upgrade_test.go only gains tests. This repository's CLAUDE.md and .claude/settings.json are unchanged. README.md 'Trying a release candidate' and the concepts.md section of that name are left for T5.

## T4 — Move the stable branch when publish publishes a release

- **Outcome:** check_failed (review: skipped)
- **Summary:** go run ./tools/release publish now ends, after the install check and before `published …`, by creating, fast-forwarding or keeping origin's stable branch for a release, and by saying a candidate does not move it; --dry-run prints the matching line.
- **Files:** tools/release/publish.go, tools/release/main.go, tools/release/publish_test.go
- **Notes for next iteration:** moveStable and isAncestor are in tools/release/publish.go. git() in main.go now returns a *gitError that unwraps to the exec error, text unchanged, so merge-base exit 1 is told from a git failure. No earlier test changed: e2e_test.go and TestPublishProxyAndRerun match publish output by suffix or substring. New tests: TestPublishStable and TestPublishStableGitFailure. tools/release/README.md and the guides do not mention stable yet (C4, T5).

## T4 — Move the stable branch when publish publishes a release

- **Outcome:** done (review: PASS)
- **Summary:** go run ./tools/release publish now ends, after the install check and before `published …`, by creating, fast-forwarding or keeping origin's stable branch for a release, and by saying a candidate does not move it; --dry-run prints the matching line.
- **Files:** tools/release/publish.go, tools/release/main.go, tools/release/publish_test.go
- **Notes for next iteration:** The implementation is in the previous T4 commit; this attempt only adds tests to tools/release/publish_test.go (install failure leaves stable unmoved; candidate and dry run never read stable, TestPublishStableNotRead). The previous check_failed was TestCloseRefusals/both_flags in internal/cli, where git commit in a temp repository failed with `unable to create temporary file: Invalid argument`; internal/cli does not depend on tools/release. moveStable and isAncestor are in tools/release/publish.go; git() in main.go returns a *gitError that unwraps to the exec error, text unchanged, so merge-base exit 1 is told from a git failure. No earlier test changed: e2e_test.go and TestPublishProxyAndRerun match publish output by suffix or substring. tools/release/README.md and the guides do not mention stable yet (C4, T5).

## T5 — Describe the two channels in the guides

- **Outcome:** done (review: PASS)
- **Summary:** The guides now describe the stable and rc channels: how to join rc, that the release ends it, how to go back, what going back does to an upgraded repository, and that a release moves the stable branch while a candidate does not.
- **Files:** README.md, docs/guide/concepts.md, tools/release/README.md
- **Notes for next iteration:** README.md is 199 lines and TestReadmeMatchesCommandTree caps it under 200: any added README line must be paid for by removing one. docs/guide/commands.md was not touched. No new test (docs only).

## T6 — Close: prove every contract together and walk a whole release cycle

- **Outcome:** done (review: PASS)
- **Summary:** The T1 to T5 pieces hold together: the T6 gate passed with no fix to the product code. internal/cli/selfupdate_test.go now has TestSelfUpdateChannelWholeCycle, which walks one machine from v0.14.0 through rc, the release and back with the Go fakes, asserting each step's output and that nothing is written in the home directory.
- **Files:** internal/cli/selfupdate_test.go
- **Notes for next iteration:** Only a test was added; no earlier test changed and no dependency was added. Inside a loop session, internal/cli tests inherit VLOOP_PLAN_SHA256, so the check and the gate were run with env -u VLOOP_PLAN_SHA256.

## Run ended — complete

- **Run:** `B20261204-0940-b49-i179-release-channels` · 7 iteration(s) this run
- **Plan:** 6/6 done, 0 blocked
