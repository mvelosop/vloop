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
