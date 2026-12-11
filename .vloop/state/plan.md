# Plan — B20261210-2137-b55-i219-plan-checks-gate-portability

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **1/3 done** · iteration 4

**Brief:** `docs/briefs/B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief.md` · **Updated:** 2026-12-11T00:04:47Z

## Progress

- [x] **T1** — Make vloop task validate run the driver's gate-shape and stray-folder checks
- [ ] **T2** — Tell the plan skill the platform rule covers helper scripts, and update the concepts sentence · **blocked**
- [ ] **T3** — Close: the worked example as a committed end-to-end test, and every gate at once

## Tasks

### T1 — Make vloop task validate run the driver's gate-shape and stray-folder checks

`done` · depends on: none

In #219 a plan whose shared gate helper called sh passed `vloop task validate` and was then refused whole by the driver on acceptance, losing the planning spend. This task moves the acceptance step that follows the structure check (GateShapeProblems, then the stray gate folders) out of loadPlan into one exported function of internal/driver, and has both loadPlan and `vloop task validate` call it, so the plan session can find, before it finishes, exactly the problems the driver would refuse the plan for. The command's short help and the generated docs/guide/commands.md change with it.

**Acceptance**

- With the plan's structure valid, `vloop task validate` adds as problems, in order, every line driver.GateShapeProblems returns, word for word, then one line per stray gate folder worded `.vloop/state/gates/<name> is a gate folder for <name>, which is not a task of the plan`; with any structure problem it reports the structure problems only, as today.
- Output and exit codes are today's: each problem as `✗ <problem>`, then `plan ok` (exit 0) or `<n> problem(s)` (exit 1); `--json` prints `{"ok":…,"problems":[…],"warnings":[…]}` with the problem lines without `✗ `. The worked example's six blocks hold line by line, the platform text being config.FormatPlatforms' output.
- The step after the structure check lives in one exported function of internal/driver, called by both loadPlan and `vloop task validate`; the stray-folder message is built only there. Violations: a second copy of the shape or stray-folder rules anywhere, a message worded differently from the driver's, or the CLI re-implementing the walk over gate folders.
- Unchanged: the M3 list, GateShapeProblems' rules and messages, what the driver does with a refused plan (discard and halt), the acceptance warnings (blind folder references, the HEAD-diff advisory, which V1 does not add), the `vloop task` commands that change a plan (structure only) and `vloop doctor`'s plan row; no new exit code or JSON field.
- `vloop task validate`'s Short is exactly `Check the plan's structure and its gates' shape`, and docs/guide/commands.md is regenerated with `go generate ./...` (TestCommandsReferenceIsCurrent in the go check passes).
- Committed tests the go check runs cover the new behaviour: at least a shape problem from a helper .ps1 on a mixed-platform repo (text and --json), a stray folder, a single-platform repo passing, and a structure problem hiding the shape checks (e.g. in internal/cli); a change that leaves no such test fails review. Tests build their repositories in temporary directories, use no agent or network, and an existing test changes only where it pinned behaviour this contract changes (e.g. a fixture repository that now carries a stray gate folder), and only to the new behaviour.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/gate.ps1
```

</details>

### T2 — Tell the plan skill the platform rule covers helper scripts, and update the concepts sentence

`blocked` · **blocked** · depends on: T1

The plan skill states the M3 rule only for verify commands and never says a shared helper .ps1 in a gate folder counts, nor that `vloop task validate` now runs the driver's acceptance checks. This task adds the brief's two verbatim sentences to plugin/skills/plan/SKILL.md and rewrites the sentence in docs/guide/concepts.md that names `vloop task validate`, so plan sessions and readers know what the command checks.

**Acceptance**

- In plugin/skills/plan/SKILL.md, right after the sentence ending `never an M3 listed command.`, the bullet carries verbatim: `The rule covers every .ps1 file in the gate folder, shared helpers included.` (line wrapping is free).
- 'Before you finish' step 2 reads verbatim: 2. `vloop task validate` passes; it also runs the driver's gate-shape and stray-folder checks. — with `vloop task validate` in backticks; no other step changes.
- docs/guide/concepts.md says verbatim `refuse a result whose structure fails `vloop task validate`; the command also runs the gate-shape and stray-folder checks the driver applies when it accepts a plan.` in place of `refuse a result that fails `vloop task validate`.`; the rest of the paragraph is unchanged.
- No other skill changes (the gate-review skill in particular), no other wording of the skill is rewritten, and no Go code changes in this task. If a committed test or eval pins the old skill or concepts text, it is brought to the new text and nothing else, and the go check passes.

**From the last attempt:** gate disputed: The gate was not fully updated when the step 2 sentence was shortened: it requires exactly one occurrence of '2. `vloop task validate` passes.' (with a period), which the amended sentence, 'passes; it also runs ...', never contains. Only a duplicated or leftover old step 2 would satisfy it. — scenarioS1 in .vloop/state/gates/T2/b55.go: strings.Count(skill, "2. `vloop task validate` passes.") != 1 fails with 'step 2 appears more than once'. The same function first requires the new 'passes;' sentence, which is present; acceptance 2 says step 2 reads exactly that.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/gate.ps1
```

</details>

### T3 — Close: the worked example as a committed end-to-end test, and every gate at once

`pending` · depends on: T1, T2

The gates are scaffolding archived with the plan; what outlives the run is the committed tests the go check runs. This task leaves the brief's worked example as an end-to-end test driving the built vloop binary against fixture repositories in temporary directories, and its gate runs every earlier gate's scenarios together.

**Acceptance**

- A committed test the go check runs (e.g. cmd/vloop/b55_e2e_test.go) reproduces the worked example's six blocks line by line against the built binary — whole output lines, problem counts and exit codes, text and --json — computing the platform text with config.FormatPlatforms rather than hard-coding it.
- The test builds its repositories in temporary directories, addresses them with git -C, unsets VLOOP_* variables, and reaches no agent, network or real user settings; it runs on macOS and Windows alike.
- No production code changes in this task unless the end-to-end test exposes a contract defect, which is then fixed to the contract and named in the proposal.
- Every earlier gate's scenarios pass together.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/gate.ps1
```

</details>

