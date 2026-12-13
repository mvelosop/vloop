# Plan — B20261213-1215-b59-i192-i173-i134-i54-before-v0-15

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/7 done** · iteration 0

**Brief:** `docs/briefs/B20261213-1215-b59-i192-i173-i134-i54-before-v0-15.loop-brief.md` · **Updated:** 2026-12-13T12:55:33Z

## Progress

- [ ] **T1** — Make the gate shape check skip pwsh comments
- [ ] **T2** — Run every gate without VLOOP_PLAN_SHA256 in its environment
- [ ] **T3** — Remove the Write(...) rules from the six fences
- [ ] **T4** — Put the executive summary in vloop's templates and brief check; fix operate's decision template
- [ ] **T5** — Make CLAUDE.md's vloop section say vloop upgrade rewrites it
- [ ] **T6** — Say it in the domain pages and the guide, and drop the stale names
- [ ] **T7** — Close: the whole worked example and every pinned text at once

## Tasks

### T1 — Make the gate shape check skip pwsh comments

`pending` · depends on: none

On a team with macOS and Windows, a gate script starting `#!/usr/bin/env pwsh` gets the whole plan refused, because the shape check reads the shebang as a call to `env` (#192); a comment mentioning `(bash x.sh)` is refused the same way. This task makes `FirstPlatformSpecificCommand` skip what pwsh treats as a comment before looking for commands, for the verify command and every `.ps1` in a gate folder alike, while every real call is still refused. Only pwsh comment syntax matters: the check runs only for pwsh plans (C-5).

**Acceptance**

- `FirstPlatformSpecificCommand` skips, before looking for commands: a first line starting `#!`; a `#` that starts a token (at the start of a line, or after whitespace or one of `;` `|` `&` `{` `(`), to the end of its line; and `<#` … `#>` block comments, across lines. A `#` inside a quoted string or inside a word (`a#b`) is not a comment.
- Worked-example block 1, in a scratch repository with `platforms = ["macos", "windows"]` and `shell = "pwsh"`: `vloop task validate` exits 0 with no "gate shape rejected" for the shebang, the `# runs a step (bash x.sh)` line comment, the `<#` … `#>` block, and `Write-Output 'a # (bash x.sh)'`; it exits 1 with the line `gate shape rejected: T1  .vloop/state/gates/T1/check.ps1 calls bash, which is not on every platform in platforms (macos, windows); use a pwsh cmdlet or the project's own toolchain` for `# a note` then `& bash x.sh`, and for `Write-Output a#b (bash x.sh)`.
- Violation the review must rule against: a comment rule that lets a real call through. `& bash x.sh` on the line after a comment, `bash x.sh` on the line after an end-of-line comment or after a closed `#>`, and `(bash x.sh)` after `a#b` are still refused.
- What the check finds outside comments is unchanged: `PlatformSpecificCommands`, the problem messages and the two callers in `GateShapeProblems` do not change, and the existing tests of the tokenizer keep passing without their expectations weakened. No data-file exemption and no keeping of a rejected plan are added (out of scope).
- The task leaves committed tests in `internal/driver` covering every row of block 1, the refused rows included, which the `go` check runs; a change that leaves no such test fails.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/check.ps1
```

</details>

### T2 — Run every gate without VLOOP_PLAN_SHA256 in its environment

`pending` · depends on: none

A gate that runs `vloop` in a scratch repository inherits the outer session's `VLOOP_PLAN_SHA256`, so the nested vloop refuses its own plan (#173). The hash is the driver's check on the plan a session holds, not something a gate needs: this task removes it from the environment of every gate `vloop task gate` or the driver runs, after `vloop task gate` has checked it as today. Only that variable goes: the operator's VLOOP_* overrides (C-1) and VLOOP_ACTIVE_TASK / VLOOP_GATE_TASK stay.

**Acceptance**

- `vloop task gate <id>` checks `VLOOP_PLAN_SHA256` exactly as before, then runs the gate with `VLOOP_PLAN_SHA256` absent from the gate's environment. Worked-example block 2: with the right hash, a verify of `if ($env:VLOOP_PLAN_SHA256) { 'leaked'; exit 3 }; 'clean'` prints the stdout line `clean` and no line `leaked`, exit 0; with 64 zeros, exit 1 with "the plan was changed during this session" and the gate does not run.
- Every gate the driver runs has `VLOOP_PLAN_SHA256` absent, even when the driver's own environment (`it.Env` or the process's) holds it: `runGate` in internal/driver/iterate.go, the base gate runs in internal/driver/acceptance.go, the proposed gate's run in internal/driver/gatedispute.go, and any other place the task finds that builds a gate's environment.
- Violation the review must rule against: a gate environment that loses anything but `VLOOP_PLAN_SHA256`. `VLOOP_ACTIVE_TASK` and `VLOOP_GATE_TASK` are still set as today, and every other variable, other `VLOOP_*` ones included, still reaches the gate. Stripping all `VLOOP_*` variables fails this.
- The hash check itself is unchanged: same comparison, same message, same `.vloop/tmp/gate-refused` note, same exit code.
- The task leaves committed tests, run by the `go` check: one for `vloop task gate` (the gate does not see the hash; a wrong hash still refuses), and ones for the driver's gate runs with the hash in the driver's environment (with stub agents, as the driver's existing tests do), showing each gate does not see it and still sees `VLOOP_ACTIVE_TASK` and `VLOOP_GATE_TASK`. A change that leaves no such test fails. No gate or test drives a real agent.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/check.ps1
```

</details>

### T3 — Remove the Write(...) rules from the six fences

`pending` · depends on: none

Every Claude session vloop starts prints one warning per `Write(…)` rule in its fence, 9 in a work session (#134), because Claude Code does not match file-permission rules by Write. Each `Write(…)` rule already has an `Edit(…)` twin, which Claude Code applies to every file-editing tool, Write included (proven in the brief's preflight), so this task removes them and changes nothing else. The fence test that models Claude Code's matching changes to match.

**Acceptance**

- Worked-example block 3: in each of the six `fence/*.json`, no list entry starts with `Write(`, and each file's lists equal its base version's minus its `Write(` entries, in the same order. Nothing else in the files changes (the bare `"Write"` allow entry stays).
- Violation the review must rule against: a fence that changes anything but losing its `Write(…)` entries, such as a converted, reordered or removed `Edit(…)` or `Bash(…)` rule.
- A committed test fails when any list in any `fence/*.json` holds an entry starting `Write(`; the `go` check runs it.
- `TestPhaseFenceWrites`' matcher (`writeAllowed`) treats an `Edit(path)` rule as applying to both the Edit and the Write tool, as Claude Code applies it; a bare tool rule (`Edit`, `Write`) still matches its own tool only. Its table of paths and what each fence allows does not change, and it passes.
- No Go code outside tests changes; the Copilot fence's judge (which decides writes by path) is untouched.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/check.ps1
```

</details>

### T4 — Put the executive summary in vloop's templates and brief check; fix operate's decision template

`pending` · depends on: none

`vloop brief new` writes no executive summary, while the create-brief skill keeps its own copies of the templates to add one, held in step by a test, and nothing warns when a brief lacks the summary (#54). This task moves the summary into vloop's two templates, deletes the skill's copies and their test, points the skill at what `vloop brief new` writes, and adds two warnings and a pass line to `brief check`. It also fixes operate's decision template, which invites the option's text where the flags take its number (#99), and says when `--origin` goes. Warnings, not problems: a brief without a summary can still be planned.

**Acceptance**

- R5.1: `internal/brief/templates/en.md` and `es.md` are byte-equal to the base's `plugin/skills/create-brief/templates/brief-en.md` and `brief-es.md` (the summary section between the header note and `## What it is` / `## Qué es`, nothing else changed). Worked-example block 4: `vloop brief new demo` in `en` writes a brief with `## Executive summary` and a `**The goal:**` line, and in `es` with `## Resumen ejecutivo` and `**El objetivo:**`.
- R5.2: `plugin/skills/create-brief/templates/` (both files) and `internal/cli/plugin_templates_test.go` are deleted.
- R5.3: in `plugin/skills/create-brief/SKILL.md`, the paragraph "The two files next to this one are part of the skill:" with its two bullets becomes, verbatim (whitespace free): "The file next to this one, `guidelines.md`, is part of the skill: what makes a brief good. Read it before you write. The brief's shape is the template `vloop brief new` writes."; step 4's "Fill it following `templates/brief-<language>.md` and `guidelines.md`." becomes "Fill it following the template it wrote and `guidelines.md`."; no `templates/brief-` remains in the skill.
- R5.4, worked-example block 5: `vloop brief check` on a `ready` brief prints `! no executive summary — nothing states the goal in a minute` without the summary section, `! executive summary has no **The goal:** line` (`es`: `! executive summary has no **El objetivo:** line`) when the section lacks the goal line, and `✓ has an executive summary with its goal` with 0 warnings when both are present; exit 0 in every case (warnings never fail a check). The heading and the label come from the repository's language heading set, from config (B-3); messages stay English, only the quoted label follows the language (C-4). The summary's line comes right after the journal check, first among the section checks.
- Violation the review must rule against: the goal line looked for anywhere in the brief rather than in the executive-summary section only (B-4), or a warning printed for a brief that has its summary.
- Every test fixture expected to check with 0 warnings gains an executive summary with its goal line (at least `internal/brief/testdata/en/pass` and `es/pass`, the inline fixtures in `internal/brief/check_test.go`, the fixtures in `internal/cli/brief_test.go` and the one in `cmd/vloop/e2e_test.go`; grep the tests for `0 warning`), and the brief check test's list of pass lines gains the new one. No earlier test changes otherwise, and the eval briefs under `plugin/evals/` are not changed.
- R4, in `plugin/skills/operate/SKILL.md` step 4: `--recommended <which option you recommended>` becomes `--recommended <n>` and `--decided-option <the option they took>` becomes `--decided-option <n>`, the rest of both lines unchanged; the paragraph right after the decision template starts with "`<n>` is the option's number, in the order of the `--option`s, from 1."; a paragraph of its own right after the intervention template, before the one starting "`automatable` answers", reads "With `--kind verification-finding`, add `--origin <brief|plan|work|env>`; vloop refuses `--origin` with any other kind." (verbatim, whitespace free).
- No word ceiling changes (internal/budget is untouched); operate and create-brief stay within theirs, which the `go` check's tests judge.
- The task leaves committed tests run by the `go` check: unit tests of the summary rule (missing section, missing goal line, goal line only outside the section, both present; `en` and `es`), and an end-to-end test in `cmd/vloop` that `vloop brief new` writes a brief with the summary heading and goal line (the verify session cannot run `vloop brief new`, so this test is its evidence). A change that leaves no such test fails.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/check.ps1
```

</details>

### T5 — Make CLAUDE.md's vloop section say vloop upgrade rewrites it

`pending` · depends on: none

The section vloop writes into `CLAUDE.md` ends with "Written by vloop &lt;version&gt;." only, and its markers are HTML comments a rendered view hides, so nothing tells a reader that `vloop upgrade` replaces the section and an edit inside it is lost. This task changes the section's last line to say so, and nothing else: the merge keeps every byte outside the markers as today. This repository's own `CLAUDE.md` picks the line up at the next `vloop upgrade`, not in this run.

**Acceptance**

- `Section(version)`'s last line before `<!-- vloop:end -->` reads, verbatim: "Written by vloop &lt;version&gt;. `vloop upgrade` rewrites this section, from its vloop:begin comment to its vloop:end comment, so edits here are lost; put your own rules outside it." with `<version>` the version. Nothing else in the section changes.
- Worked-example block 6: `vloop init` in a scratch repository whose `CLAUDE.md` holds `# Mine\n\nKeep this.\n` leaves that text first, byte for byte, then the section with the new last line.
- Violation the review must rule against: a section that changes anything but its last line, or a `CLAUDE.md` whose text outside the markers changes; `MergeClaudeMD` is not modified.
- Tests that pin the old line (at least `b51WantSection` in `cmd/vloop/b51_e2e_test.go`; grep the tests for `Written by vloop`, `internal/cli/init_test.go` and `cmd/vloop/b5_e2e_test.go` among them) change to the new line, and only that. `.vloop/README.md`'s own line (`internal/cli/vloop_readme.go`) is not this section and does not change.
- This repository's `CLAUDE.md` is not edited.
- The task leaves a committed end-to-end test in `cmd/vloop`, run by the `go` check, showing that `vloop init` writes the new last line and keeps the text outside the markers (the verify session cannot run `vloop init`, so this test is its evidence). A change that leaves no such test fails.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/check.ps1
```

</details>

### T6 — Say it in the domain pages and the guide, and drop the stale names

`pending` · depends on: T2, T3, T4

The domain pages and the guide must describe what this run changed: the executive summary row in the brief's Sections table, that a gate runs without `VLOOP_PLAN_SHA256`, and that a brief opens with an executive summary `brief check` asks for. And no live text may still name the skill's template copies or the fences' `Write(…)` rules. The sentences are pinned verbatim by the brief; if this task fails review twice on wording rather than on its gate, it is blocked and the operator finishes it by hand.

**Acceptance**

- `docs/domain/briefing/brief.md`, "Sections": the table's first row, right before "What it is", is verbatim `| Executive summary | Resumen ejecutivo | a missing section is a warning, and so is one with no **The goal:** (**El objetivo:**) line |`.
- `docs/domain/execution/task.md`, the gate bullet "Run by the driver through one gate runner": right after "checked against `VLOOP_PLAN_SHA256`." comes, verbatim (whitespace free), "A gate itself runs without `VLOOP_PLAN_SHA256`, so a `vloop` it runs in a scratch repository plans freely."
- `docs/guide/concepts.md`, "The brief file": right after the sentence ending "checked with `vloop brief check`." comes, verbatim (whitespace free), "It opens with an executive summary: the problem, a **The goal:** line and one bullet per item; `brief check` warns when either is missing."
- None of `create-brief/templates`, `templates/brief-`, `brief-en.md`, `brief-es.md`, `Write(.` and `Write(~` appears, as literal text, in any file under `docs/` (except `docs/design-notes/` and `docs/briefs/`, which are history), in `README.md` or under `plugin/`.
- No other text changes: the design notes, the briefs (this one included), the roadmap and this repository's `CLAUDE.md` are untouched.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T6/check.ps1
```

</details>

### T7 — Close: the whole worked example and every pinned text at once

`pending` · depends on: T1, T2, T3, T4, T5, T6

Each earlier task was judged alone; this task confirms the finished contract holds together on the finished tree: every block of the worked example (1 to 6) and every pinned text of R4, R5.3 and G1, in one gate. Its work is to check, and to fix only what the combined run reveals within the brief's R1 to R6 and G1, not to add behaviour. If everything already holds, the expected work is none: the session confirms it and changes nothing.

**Acceptance**

- Every block of the brief's worked example holds on the finished tree: block 1's six rows; block 2's clean and refused runs; block 3's six fences; block 4's templates, briefs and absent copies; block 5's four lines; block 6's last line and kept text. R4's and R5.3's texts and G1's sentences are verbatim, and G1's search for stale names is clean.
- If the tree already satisfies the above, the diff is empty; any change this task makes is a fix within R1 to R6 and G1, comes with its test where it changes behaviour, and is named in the report. Nothing out of scope changes: other `VLOOP_*` variables, the fences' `Edit(…)` and `Bash(…)` rules, the eval briefs under `plugin/evals/`, and this repository's `CLAUDE.md`.
- The `go` check (`go run ./tools/check`) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T7/check.ps1
```

</details>

