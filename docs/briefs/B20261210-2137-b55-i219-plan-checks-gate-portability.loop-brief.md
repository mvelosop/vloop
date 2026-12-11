---
name: B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief
description: Let the plan session find a gate that breaks the platform rule before it finishes — vloop task validate runs the gate-shape and stray-folder checks the driver runs when it accepts a plan, and the plan skill says the rule covers every script in a gate folder, shared helpers included
kind: brief
status: consumed
created: 2026-12-10
seeds: Issue #219 (plan sessions are not told the platform rule the gate shape check enforces)
depends-on: [B20261210-2129-b54-i216-marketplace-levels.loop-brief]
---
# Brief — vloop B55: the plan session checks its own gates

- **Starting point:** extends `main` as it stands when the run starts (B54's
  merge), with this brief's ready commit on the run branch. The planner pins
  that SHA as the **base** every gate compares against — never `HEAD~n`.
- **Produced by:** issue #219; on 2026-12-10 the operator chose to tell the
  plan session the rule and let it check its own gates before it finishes. The
  details are the author's, listed under "Decided here"; the operator was away
  when they were taken.
- **Roadmap:** the row for B55 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-10, macOS (darwin/arm64): go1.27.1, pwsh 7.6.7, Claude Code 2.1.345; `go run ./tools/check` passes on `92175f96` (B54's merge); `vloop task validate` and `--json` print today's output (`plan ok`, `{"ok":true,"problems":[],"warnings":[]}`); `vloop doctor` 0 problems, 0 warnings. The run creates no new paths outside tests' temporary directories.
- **Review:** 2026-12-10, `vloop brief review` (opus): FIX, 3 findings, all fixed (the S1 and concepts texts pinned verbatim; a copied helper is no exception; the summary's account of the skill corrected); 0 operator questions (the operator was away). No re-review: no structural change. **Amended during the run (2026-12-10, halt at T2):** the two plan-skill sentences were shortened to the ones above, because the longer ones put the skill at 4,228 words, over its 4,200 ceiling (`internal/budget`); the meaning is unchanged and the ceiling is not raised.
- **Run environment:** macOS or Windows, gates in pwsh. No session uses the
  network or a real agent.

## Executive summary

On a repository whose `platforms` lists more than one platform, the driver
refuses a plan whose gate scripts call a command missing on one of them
(`sh`, `bash`, `grep`, … — the M3 list in `internal/driver/gateshape.go`). It
finds this only when it loads the finished plan, and a refused plan is
discarded whole: in #219 a shared helper, `common.ps1`, called `sh`, all six
gates used it, and about 8 USD and 20 minutes of planning were lost. The plan
skill states the rule in its "In the plan's shell" bullet, under "Each
`verify` command must be", and never says that a helper script in a gate
folder counts too; and the plan session's own last check, `vloop task validate`, checks only the plan's
structure, so it passes such a plan.

**The goal:** the plan session finds a gate that breaks the shape rules before
it finishes, with the same check the driver applies.

- **V1 — `vloop task validate` runs the acceptance checks**: after the
  structure, the gate-shape problems and the stray gate folders, exactly as
  the driver finds them when it loads a plan, in the same words.
- **S1 — the plan skill** says the platform rule covers every `.ps1` file in a
  gate folder, shared helpers included, and that `vloop task validate` (its
  "Before you finish" step 2) runs the check the driver applies.
- **G1 — the guides**: `vloop task validate`'s help and
  `docs/guide/commands.md`, and the sentence in `docs/guide/concepts.md` that
  names it.

Unchanged: the rules themselves, the M3 list, when the driver refuses a plan
and what it does then, and the `vloop task` commands that change a plan.

## What it is

A change to one command and to the plan skill. The check is not new: V1 calls
what the driver calls, so the two cannot disagree.

## Why this shape, and what was rejected

- **Reuse `vloop task validate`**, already step 2 of the plan skill's "Before
  you finish" and allowed to the plan session. Rejected: a new command, which
  the skill and the fence would have to learn, for the same check.
- **Rejected: keeping a refused plan for a revision round** (the issue's other
  option, and the operator's third): the operator chose the self-check; with
  it the refusal should become rare.
- **Rejected: the driver writing the shell and platforms into the plan
  session's prompt.** The skill already has the session read them (`vloop
  config get shell`, `vloop config get platforms`); what #219 shows missing is
  the helper files in the rule and a way to run the check.
- **The gate-review skill does not change**: it already rules a gate calling
  a tool missing on a declared platform `unpassable`, and it reviews an
  accepted plan, after the check.

## Binding references

- `docs/domain/domain-model.md` — P-4 and P-5: gates are authored before the work and written for the plan's shell; C-5, `platforms` and `shell`; P-8, what a gate judges
- `internal/driver/gateshape.go` — `GateShapeProblems`, the M3 list and its messages, which V1 reuses unchanged
- `internal/driver/plan.go` — `loadPlan`: the order of the checks on acceptance (structure; then, with no structure problem, gate shape and stray folders) V1 follows
- `internal/cli/task_validate.go` — `newTaskValidate`, `writeReport`: the command and its output, text and `--json`
- `plugin/skills/plan/SKILL.md` — the "In the plan's shell" bullet and "Before you finish", which S1 changes
- `docs/guide/concepts.md` — the sentence naming `vloop task validate`, which G1 checks

## Behaviour contract

### V1 — `vloop task validate`

1. It reads the plan as today and reports its structure problems and
   warnings as today.
2. When the structure has no problem, it adds, as problems, in this order:
   every line `GateShapeProblems` returns, word for word (each begins
   `gate shape rejected: `), then one line per stray gate folder, in the
   driver's words: `.vloop/state/gates/<name> is a gate folder for <name>, which is not a task of the plan`.
3. Output, text and `--json`, and the exit codes are today's: each problem as
   `✗ <problem>`, then `plan ok` (exit 0) or `<n> problem(s)` (exit 1);
   `--json` `{"ok": …, "problems": […], "warnings": […]}`.
4. Step 2 moves out of `loadPlan` into one exported function of
   `internal/driver` that returns those lines for a plan whose structure
   passed; `loadPlan` and V1 both call it, and the stray-folder message is
   built only there. The driver's acceptance and V1 call the same code for step 2, so a plan
   V1 passes is not refused by the driver for gate shape or stray folders.

### S1 — the plan skill

- The "In the plan's shell" bullet gains, right after the sentence ending
  "never an M3 listed command.", this sentence, verbatim:
  `The rule covers every .ps1 file in the gate folder, shared helpers included.`
  A copied helper is no exception: each copy is checked, so a helper calling
  an M3 command is a problem in every folder that holds it.
- "Before you finish", step 2 becomes, verbatim:
  `2. vloop task validate passes; it also runs the driver's gate-shape and stray-folder checks.`
  (with `vloop task validate` in backticks in the skill).

### G1 — the guides

- `vloop task validate`'s short help becomes `Check the plan's structure and its gates' shape`,
  and `docs/guide/commands.md` is regenerated.
- `docs/guide/concepts.md`: the words "refuse a result that fails `vloop
  task validate`." become, verbatim, "refuse a result whose structure fails
  `vloop task validate`; the command also runs the gate-shape and
  stray-folder checks the driver applies when it accepts a plan." (the
  commands that change a plan do not run the shape checks).

### Decided here, because the cited documents leave it underdetermined

- **The commands that change a plan keep checking structure only**: adding
  the shape checks to them would refuse operator repairs in ways this brief
  did not weigh.
- **`vloop doctor`'s plan row does not gain the shape checks.**
- **Warnings the driver prints on acceptance** (blind folder references, the
  HEAD-diff advisory) stay out of V1: they do not refuse a plan.
- **No new exit code or JSON field**: a shape problem is a problem.

### Violations the review must rule on

- A second copy of the shape or stray-folder rules, or a message worded
  differently from the driver's.
- A change to the M3 list, to `GateShapeProblems`' rules, or to what the
  driver does with a refused plan.
- A test that runs a real agent or the network, or a gate that runs the suite
  or the check (P-8).

## Worked example

A fixture repository with `platforms = ["macos", "windows"]`, `shell = "pwsh"`,
and a plan with task `T1` whose structure is valid:

```
.vloop/state/gates/T1/common.ps1 holding: sh -c "echo hi"
vloop task validate
  -> ✗ gate shape rejected: T1  .vloop/state/gates/T1/common.ps1 calls sh, which is not on every platform in platforms (macos, windows); use a pwsh cmdlet or the project's own toolchain
     1 problem(s)                                                  exit 1

vloop task validate --json
  -> "ok" false; "problems" holding exactly the line above, without "✗ "; "warnings" as today
                                                                   exit 1

common.ps1 holding: Write-Output hi
  -> plan ok                                                       exit 0

and a folder .vloop/state/gates/T9 with no task T9
  -> ✗ .vloop/state/gates/T9 is a gate folder for T9, which is not a task of the plan
     1 problem(s)                                                  exit 1

platforms = ["macos"], common.ps1 calling sh
  -> plan ok                                                       exit 0

a plan with a structure problem and common.ps1 calling sh
  -> the structure problem only, as today                          exit 1
```

The platform text in the message is `config.FormatPlatforms`' output; the
gate computes it from the fixture's config rather than hard-coding it.

## Out of scope

- False positives of the M3 lint (#192).
- Keeping a refused plan for a revision round.
- The shape checks in the commands that change a plan, or in `vloop doctor`.
- Writing the shell and platforms into a session's prompt.
- Changing the gate-review skill.

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows).
- **Gates follow the diff surface.** Each gate runs the tests it needs
  (`go test ./internal/cli -run …`, `go test ./internal/driver -run …`),
  never the whole suite or the check (P-8).
- **No task may weaken a check to pass.** An earlier test changes only where it
  pins behaviour the contract changes, and only to the new behaviour.
- Tests build their fixtures in temporary directories and address repositories
  with `git -C`. Sessions never move refs. Repo-relative paths everywhere.

## Shape

3 to 4 tasks, in this order:

1. **V1**, with the help text and `docs/guide/commands.md` regenerated in the
   same task. Gated on the worked example's lines, in fixtures.
2. **S1 and the concepts sentence.** Gated on the verbatim sentences above, present in their files. If it fails
   review twice on wording rather than on its gate, it is blocked and the
   operator finishes it by hand.
3. **Close:** every earlier gate at once, and the worked example line by
   line, as a gate.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-11. Recompute with: vloop metrics B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief

```
B20261210-2137-b55-i219-plan-checks-gate-portability  consumed · not merged
 tasks     3 planned (brief said 3–4) · 3 done · 0 blocked · first-pass 2/3
 size      delivered  code 29 · test 193 · docs 11 · test:code 6.66
           churn      code 29 · test 193 · docs 14 · rework 1.00
 time      agent 42.7 min (work 41.8 · review 1.0) · plan 3.8 min · gate review 0.9 min · verify 1.4 min · gates 0.2 · wall 75.1 min
 rate      0.7 code lines/min · 5.2 incl. tests
 cost      $3.78 · plan 1.32 · work 1.34 · review 0.48 · gate review 0.31 · verify 0.33 · $130.42/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 0 · operator 2 · escaped 0 · removal efficiency 100%
 interventions  5 · recommended 4 · other-option 0 · adjusted 0 · different 0 · no-options 1
 instructions  plan 5,119 · gate review 2,698 · work 2,805 · review 2,734 · verify 2,291 words · guidelines 2 rules
```

```
id  area  kind     att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     feature  1    29     58     1      0       2.00       17.52   12m29s  $0.51  claude-sonnet-5-5
T2  -     docs     4    0      0      13     0       -          -       29m14s  $0.90  claude-sonnet-5-5
T3  -     test     1    0      135    0      0       -          -       1m02s   $0.42  claude-sonnet-5-5
```

- I20261211-003311-fixed-verify-s-two-findings-myself-vloop — verification-finding, brief, found by assistant: Fixed verify's two findings myself: vloop task's overview help and Amend's comment still described validate as structure-only
- I20261211-003844-the-verbatim-plan-skill-sentences-the-br — verification-finding, brief, found by operator: the verbatim plan-skill sentences the brief pinned did not fit the skill's 4,200-word ceiling (halt at T2); shortened during the run
<!-- vloop:run-record:end -->
