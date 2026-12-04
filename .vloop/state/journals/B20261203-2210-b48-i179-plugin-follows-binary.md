# Journal — B20261203-2210-b48-i179-plugin-follows-binary

Append-only narrative of this plan. Rendered state lives in .vloop/state/plan.md.

## Plan — B20261203-2210-b48-i179-plugin-follows-binary

- **Brief:** `docs/briefs/B20261203-2210-b48-i179-plugin-follows-binary.loop-brief.md`
- **Tasks:** 5

## T1 — Pin the Claude vloop marketplace to the tag of the vloop self-update leaves running

- **Outcome:** done (review: PASS)
- **Summary:** self-update now reads Claude's user settings, moves the vloop marketplace ref to the tag and re-adds the marketplace at it before the per-installation updates, restoring the file byte for byte when the add fails. Every self-update test is isolated from the real user settings.
- **Files:** internal/cli/selfupdate.go, internal/cli/selfupdate_pin.go, internal/cli/selfupdate_test.go, cmd/vloop/b44_selfupdate_e2e_test.go
- **Notes for next iteration:** selfupdate_pin.go holds the settings read, the byte-preserving ref edit (json.Decoder offsets) and the atomic write; T2 can reuse readVloopMarketplace, withVloopRef, writeFileAtomic, pinOld and pinFailureMessage for Copilot (its path is ~/.copilot/settings.json). updateSelfUpdatePlugins now takes the tag (target when installed, else b.Module). Earlier tests changed per the contract: the Claude call logs now show marketplace add mvelosop/vloop@<tag> instead of marketplace update (TestSelfUpdatePluginsReuseDoctorDiscovery, the e2e worked example, the fake claude there); B44's marketplace-failure test now pre-pins the settings to the running tag so the marketplace update path still runs and fails. The fake agent in selfupdate_test.go gained marketplace add with FAKE_CLAUDE_ADD_FAIL and FAKE_CLAUDE_BAD_REFS. go test ./... inside this loop session fails five TestTaskGate* tests in internal/cli with 'the plan was changed during this session' — an environment effect of running under the driver, unrelated to this change; the cli package otherwise passes.

## T2 — Pin the Copilot vloop marketplace the same way, with its new marketplace update

- **Outcome:** done (review: PASS)
- **Summary:** self-update now pins the Copilot vloop marketplace to the tag as it does Claude's: ~/.copilot/settings.json read and written through T1's shared helpers, `#` in the add for an undeclared marketplace, and a `copilot plugin marketplace update vloop` after any write or when already at the tag, restoring the file and the marketplace when that update fails.
- **Files:** internal/cli/selfupdate.go, internal/cli/selfupdate_pin.go, internal/cli/selfupdate_test.go
- **Notes for next iteration:** failClaudePin became failPin(agent, ...), shared by both agents. A marketplace update that fails when already at the tag reports '! plugin copilot: copilot plugin marketplace update vloop failed: <msg> — run it by hand' and skips the plugin update, as Claude does. The fake agent in selfupdate_test.go: marketplace add accepts '#<ref>', and marketplace update fails for refs in FAKE_<AGENT>_BAD_REFS when the settings file named by FAKE_<AGENT>_SETTINGS holds that ref. Earlier test changed per the contract (new marketplace add/pin line for Copilot): TestSelfUpdatePluginsReuseDoctorDiscovery. The five TestTaskGate* failures in internal/cli ('the plan was changed during this session') happen only inside a driver session, as T1 noted.

## Run ended — halted

- **Run:** `B20261203-2210-b48-i179-plugin-follows-binary` · 3 iteration(s) this run
- **Plan:** 2/5 done, 0 blocked

## T3 — Drop the --version plugin warning and report each agent's ref in --json and the schema

- **Outcome:** done (review: PASS)
- **Summary:** The --version plugin warning is gone and every self-update plugin entry reports ref, declared as an optional string in self-update/v1. Most of this was already committed by the halted earlier session; this one fixed ref when writing the settings file fails (old ref) or restoring it fails (the tag) and added tests.
- **Files:** internal/cli/selfupdate.go, internal/cli/selfupdate_test.go, schemas/self-update.v1.json
- **Notes for next iteration:** The earlier session's T3 changes are in commit 465d31eb (the halted-run commit), so this iteration's diff shows only the follow-up: review T3 against base 0be02ab1. No test at the base asserted the --version warning, so none was changed; TestSelfUpdateVersionPrintsNoPluginWarning asserts its absence. selfUpdateWriteSettings is a test seam over writeFileAtomic. Inside a driver session go run ./tools/check fails the TestTaskGate* tests in internal/cli because VLOOP_PLAN_SHA256 is set.

## T4 — Rewrite the guides: self-update pins each agent's marketplace, so the plugins follow the binary

- **Outcome:** done (review: PASS)
- **Summary:** docs/guide/concepts.md and README.md now say vloop self-update pins each agent's vloop marketplace to the installed version, so the plugins follow the binary; the claim that the marketplace follows the main branch is gone. docs/guide/commands.md needed no change.
- **Files:** README.md, docs/guide/concepts.md
- **Notes for next iteration:** README.md must stay under 200 lines (TestReadmeMatchesCommandTree) and is at 199, so the two edited README passages use longer lines instead of adding any. Inside a driver session a plain go run ./tools/check fails the TestTaskGate* tests in internal/cli because VLOOP_PLAN_SHA256 is inherited by the tests; the passing check run above unset it for that command only.

## T5 — Close: every gate at once and the worked example line by line

- **Outcome:** done (review: PASS)
- **Summary:** The T1-T4 gates and the whole worked example pass together with no product fix needed. Added the committed test that runs the worked example's first case and its repeat with both fake agents.
- **Files:** internal/cli/selfupdate_test.go
- **Notes for next iteration:** New test: TestSelfUpdateWorkedExampleFirstRunAndRepeat. No earlier test did the first run plus repeat with both agents. No product code changed. Inside a driver session go run ./tools/check needs VLOOP_PLAN_SHA256 unset, or the TestTaskGate* tests in internal/cli fail.

## Run ended — complete

- **Run:** `B20261203-2210-b48-i179-plugin-follows-binary` · 3 iteration(s) this run
- **Plan:** 5/5 done, 0 blocked
