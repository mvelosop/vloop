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
