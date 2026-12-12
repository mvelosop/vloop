---
name: B20261212-1934-b58-i176-repo-skills-into-plugin.loop-brief
description: Move what the repository's two local skills say that every project needs into the plugin's operate and create-brief skills, the rest into CLAUDE.md, delete both local skills, and add the checks B54–B55 showed missing, gate review's included (#176)
kind: brief
status: consumed
created: 2026-12-12
seeds: Issue #230; review board RB20261211-0204-I193-I216-I219+1, change point 5.2 (from points 2.3, 3.2 and 4.3); issue #176's optional gate-review half
depends-on: [B20261211-1901-b57-restore-marketplace-registration.loop-brief]
---
# Brief — vloop B58: the plugin's skills carry what the local skills knew

- **Starting point:** extends `main` as it stands when the run starts (the
  design note's merge, `46763aed`, or later), with this brief's ready commit on
  the run branch. The planner pins that SHA as the **base** every gate compares
  against — never `HEAD~n`.
- **Produced by:** the review board RB20261211-0204 (2026-12-11): the operator
  agreed change point 5.2 (points 2.3, 3.2 and 4.3: merge
  `.claude/skills/vloop-operator` into `plugin/skills/operate` and
  `.claude/skills/vloop-architect` into `plugin/skills/create-brief`, the
  repository's own parts to `CLAUDE.md`, plus three missing checks); on
  2026-12-12 the operator asked to include #176. #176's acceptance (the plan
  skill's sentence) shipped in #177; what is left is its optional half, gate
  review reporting the gate. The details are the author's, listed under
  "Decided here".
- **Roadmap:** the row for B58 in `docs/design-notes/vloop-roadmap-b18-b21.md`
  points at this brief.
- **Preflight:** 2026-12-12, macOS (darwin/arm64), on `46763aed`: `go run
  ./tools/check` passes; `vloop doctor` (0.15.0-rc.12): 0 problems, 0 warnings.
  Every text this brief pins into a skill was pasted into a copy of the
  plugin's skills and counted as `internal/budget` counts (whitespace-separated
  words): operate 1,899 → 2,115, create-brief 1,692 → 1,722, gate-review
  1,776 → 1,810, plan unchanged at 4,197; `guidelines.md` is not budgeted
  (1,041 → 1,157). On the base, `plugin/skills/` holds none of the terms R5
  forbids, and only `CLAUDE.md`, `internal/install/install_test.go` and the two
  local skills name either local skill outside history. Loop sessions have
  edited `.claude/skills/` before (B45's T5). The Windows side of the gates is
  unproven here.
- **Review:** 2026-12-12, `vloop brief review` (opus): FIX, 2 findings, both fixed (R5.5's terms are matched literally, since `.loop/` as a regex matches `.vloop/`; the old R1.2 sentence's absence is checked on squashed text, like every other line); 0 operator questions. No re-review: no structural change.
- **Run environment:** macOS or Windows, gates in pwsh. No session or gate uses
  the network or a real agent; this run changes text, two ceilings and no code.

## Executive summary

This repository adds two local skills on top of the plugin's:
`.claude/skills/vloop-operator` (on `/vloop:operate`) and
`.claude/skills/vloop-architect` (on `/vloop:create-brief`). About half of what
they say is generic, every project using vloop needs it, and the plugin's
skills do not say it. B54 and B55 also showed three checks nobody makes: a
text a brief pins into a skill is not measured against the skill's word
ceiling before the run (B55 blocked twice on it); stale texts naming a changed
command are found only by the verify session; an amended gate is first run by a
work session. And gate review does not report a gate whose result depends on
the operator's local config (#176).

**The goal:** the plugin's skills carry every rule the local skills held that
any project needs, plus the missing checks; what is particular to this
repository lives in `CLAUDE.md`; the two local skills are gone.

- **R1 — operate** gains the pinned-text size check at ready, `vloop task
  validate` and the gate run after an amendment, and the generic rules moved
  in from vloop-operator.
- **R2 — create-brief** gains the grep for stale texts in its survey; its
  guidelines gain the generic rules moved in from vloop-architect.
- **R3 — gate review** reports a gate that runs `vloop` without setting what
  it depends on through the environment (#176).
- **R4 — the ceilings** of operate, create-brief and gate-review rise, dated.
- **R5 — `CLAUDE.md`** gains a section with this repository's own parts, its
  interactive-session paragraph stops naming the local skills, and both local
  skills are deleted.

Unchanged: every command, exit code, schema and the Go code (budget numbers
aside); the plan, work, review, verify and review-brief skills.

## What it is

Text edits in four plugin files (`plugin/skills/operate/SKILL.md`,
`plugin/skills/create-brief/SKILL.md`,
`plugin/skills/create-brief/guidelines.md`,
`plugin/skills/gate-review/SKILL.md`), three numbers and their comments in
`internal/budget/budget.go`, a section and a paragraph in `CLAUDE.md`, and the
deletion of `.claude/skills/vloop-operator/` and
`.claude/skills/vloop-architect/`.

## Why this shape, and what was rejected

- **The pinned-text check goes in operate, at ready, not only in
  create-brief's preflight** (point 2.3): checked when a brief is marked ready,
  it catches every brief, whoever wrote it. Rejected: doing nothing (it was
  preventable in seconds).
- **The generic architect rules go in create-brief's `guidelines.md`, not its
  SKILL.md.** The guidelines are the skill's own file on what makes a brief
  good, read before writing, and they are not budgeted; the SKILL.md stays near
  its ceiling. Rejected: all of it in SKILL.md (about 120 more words, a much
  larger ceiling raise).
- **Raise the ceilings rather than trim** (the board's choice between the
  two): the additions are rules the board agreed, and trimming other rules to
  make room would reopen decisions nobody asked to reopen.
- **The repository's own parts go in `CLAUDE.md`**, outside the
  `<!-- vloop:begin -->` … `<!-- vloop:end -->` section that `vloop upgrade`
  rewrites. Rejected: a third local skill (the problem this brief removes);
  a file under `docs/` (one more pointer to follow, and `CLAUDE.md` already
  points interactive sessions at their rules).
- **#176's optional half only.** Its acceptance, the plan skill's sentence on
  the local config (plan SKILL.md, the paragraph starting "A `vloop` a gate
  runs"), shipped in #177; adding it again would duplicate it.

## Binding references

- `docs/domain/domain-model.md` — C-1 (environment beats the local config, R3's rule); P-8 (what a gate judges and never runs); S-4 (what a session may write)
- `internal/budget/budget.go` — `Ceilings`, the three numbers R4 changes and the comment form each keeps
- `plugin/skills/operate/SKILL.md` — the playbook R1 edits
- `plugin/skills/create-brief/SKILL.md` — step 2's survey, which R2 extends
- `plugin/skills/create-brief/guidelines.md` — "Binding references" and "What the loop can and cannot do", which R2 extends
- `plugin/skills/gate-review/SKILL.md` — "3. Name the findings", which R3 extends
- `.claude/skills/vloop-operator/SKILL.md` — the source of R1's moved rules and R5's section, deleted by R5
- `.claude/skills/vloop-architect/SKILL.md` — the source of R2's moved rules and R5's section, deleted by R5
- `CLAUDE.md` — "Which rules bind you" and the place of R5's section

## Behaviour contract

Every text below is pinned verbatim; line wrapping and indentation are free.
A gate comparing a text compares it with runs of whitespace collapsed to one
space. The texts are in fenced blocks only to keep their backticks; the fences
are not part of them.

### R1 — operate

In `plugin/skills/operate/SKILL.md`:

1. **The pinned-text size check**, a paragraph of its own right before
   `## 1. Before the run`:

   ```
   Before marking a brief ready, measure each text it pins verbatim into a file with a size limit, such as a skill's word ceiling: paste the text into a copy of that file and run the limit's test. A text over the limit is the brief's to fix, by shortening it or raising the limit, before the run.
   ```

2. **After an amendment**, in "2a. A disputed gate, or a request": the
   sentence "Run the new gate by hand (`vloop task gate <id>`), then resume."
   is replaced by:

   ```
   Then run `vloop task validate`: the commands that change a plan check only its structure, not a gate's shape. Run the new gate by hand (`vloop task gate <id>`) before resuming, and do both after amending a sentence the brief pins together with the gates that check it.
   ```

3. **VS Code's keys**, in step 1.3 right after "halts the run with exit 9.":

   ```
   VS Code's `branch.*.vscode-merge-base` and `branch.*.github-pr-*` keys are the exception: the guard ignores them.
   ```

4. **Invariants by ID**, in "4. Recording as it happens", right after "Record
   each thing when it happens, not at the end.":

   ```
   When a finding breaks a rule the project's domain documents number, cite the invariant by its ID in what you report and record; when they are silent, propose the rule to the operator.
   ```

5. **The trailer's paragraph**, in "5. Closing and merging" step 5, right
   after "the printed trailer, `Vloop-Brief: <brief name>`.":

   ```
   Put it in the same paragraph as any other trailer (`Co-Authored-By:`…), with no blank line between: git reads only the last paragraph as trailers. Check it after the merge with `git log -1 --format='%(trailers:key=Vloop-Brief,valueonly)'`.
   ```

6. **BSD tools**, a bullet in "Lessons, where they bite", right after the
   bullet "**Gates run in the repository's configured shell**":

   ```
   - **A gate in `sh` on macOS runs BSD tools:** no empty alternative in `grep -E`, no `sed -i` without a suffix, no `\+` or `\|` in a basic regex, no `date -d`. A gate that uses one is a gate defect.
   ```

vloop-operator's `git remote set-head origin` rule is already in operate's
lessons and is not added again.

### R2 — create-brief

1. In `plugin/skills/create-brief/SKILL.md`, step "2. Survey what exists", the
   bullet "**The documentation the change makes stale**": right after "one
   left out is found only after the run.":

   ```
   Find them by searching (`grep`) the whole repository for every name the change touches (a command, a flag, a doctor row, a message), not only the help and the guide.
   ```

2. In `plugin/skills/create-brief/guidelines.md`, "## Binding references",
   after its last bullet ("Paths outside the repository cannot bind…"), these
   two bullets, then a new section before "## What the loop can and cannot
   do":

   ```
   - **Cite invariants by ID** where the project's domain documents number them, one path per entry: ``- `docs/domain/domain-model.md` — B-4 and M-2: where the estimate is read``.
   - A path that exists only after the run is written without backticks: `vloop brief check` resolves every backticked path.

   ## Numbers and evidence

   - **Real numbers from the telemetry** (`vloop metrics`, the run records under `.vloop/state/runs/`), never from hand-rounded run records.
   - **A real-data check** where the slice can read the repository's own history: a gate or a test runs it on the repository itself, not only on fixtures.
   ```

3. In the same file, "## What the loop can and cannot do", right before the
   bullet "**The environment is part of the brief**":

   ```
   - **Tests build their fixtures in temporary directories** and address repositories with `git -C`, never through the working directory.
   ```

### R3 — gate review (#176)

In `plugin/skills/gate-review/SKILL.md`, "3. Name the findings", a paragraph
of its own right before the paragraph starting "A gate that passes on the base
is a failure of check 1":

```
A gate that runs `vloop` and depends on an agent, a model or the shell without setting it through the environment (`VLOOP_<KEY>`, C-1) is judged by the operator's local config: report it as `wrong-reason`.
```

### R4 — the ceilings

In `internal/budget/budget.go`, `Ceilings`: `"operate"` becomes `2150`,
`"create-brief"` `1750`, `"gate-review"` `1850`. Each comment starts with
`2026-12-12, B58:`, says what the words are for, and keeps the earlier reason
in parentheses, as the existing comments do. After the run each of the three
skills is within its new ceiling, counted as `CountWords` counts.

### R5 — `CLAUDE.md` and the local skills

1. In "## Which rules bind you", the bullet "**An interactive session with the
   operator**" becomes, verbatim:

   ```
   - **An interactive session with the operator**: you are the operator's hands, not a loop session. Writing a brief follows `/vloop:create-brief` (the design act, reviewed once with `/vloop:review-brief` in a separate session); running, verifying and closing one follows `/vloop:operate`. What this repository adds to both is in "Writing and operating briefs here" below. You may commit on work branches; merging, pushing and anything outward-facing wait for the operator's go-ahead. Rules 1, 2 and 8 below bind you too.
   ```

2. A new section right after "## Toolchain" and before
   `<!-- vloop:begin -->`, verbatim:

   ```
   ## Writing and operating briefs here

   What this repository adds to `/vloop:create-brief` and `/vloop:operate`:

   - **Scope comes from the roadmap.** A brief's row in the roadmap (`docs/design-notes/vloop-roadmap.md`, continued in `docs/design-notes/vloop-roadmap-b18-b21.md`) says what it owns; the rows after it are its out-of-scope list. At hand-over, point the row at the brief; at close, mark it **consumed**.
   - **Bind by invariant:** walk `docs/domain/README-domain.md` → `domain-model.md` → the context and entity pages each part of the brief touches, and cite the invariants that apply by ID.
   - **Every brief carries** real numbers from `.vloop/state/runs/` and `vloop metrics` (B1–B7's history is the shell loop's, under `.loop/state/runs/`), and gates in pwsh, portable: this is a mixed team, on macOS and Windows.
   - **Verifying** runs every check in "Toolchain" above, by you.
   - **Interventions:** after recording any, `tools/interventions-index.sh --write`; `--check` when verifying.
   - **Releasing**, only when the operator asks: `go run ./tools/release prepare <version>` opens the release PR (it and `publish` refuse an untracked file: move it aside); merge it on the operator's go-ahead; then `go run ./tools/release publish <version>` tags, releases, proves the public install and, for a release that is not a candidate, moves `stable`. Record a `ceremony` intervention, install the release, and `vloop upgrade` each repository that uses vloop. See `tools/release/README.md`.
   - **The acceptance briefs' flaws stay where they are.** A brief used for acceptance runs (the URL shortener template's) can hold a flaw kept on purpose from an earlier run, to see how the loop and the agents handle it. Don't fix it, and don't describe it anywhere a session or a later fix could learn it: issues, skills, evals, anything under `plugin/`. Record what the run showed in the operator notes and the design notes, in words that don't give the flaw away; a fix to vloop uses a synthetic case.
   ```

3. `.claude/skills/vloop-operator/` and `.claude/skills/vloop-architect/` are
   deleted, with everything in them.
4. No live text names either local skill afterwards: `vloop-operator` and
   `vloop-architect` appear nowhere in `CLAUDE.md`, `README.md`, `plugin/`,
   `docs/guide/`, `docs/domain/`, `.claude/`, `cmd/`, `internal/` or `tools/`,
   except `internal/install/install_test.go`, whose check asserts the name's
   absence and stays as it is. Design notes, briefs, `.vloop/` and `.loop/`
   are history and stay as they are.
5. Nothing particular to this repository enters `plugin/skills/`: none of
   `roadmap`, `interventions-index`, `tools/release`, `mvelosop`, `.loop/`,
   `shortener` or `acceptance brief` appears there (case-insensitive), as on
   the base. Each term is matched as literal text, never as a regular
   expression: as a regex, `.loop/` would match `.vloop/`, which the skills name
   throughout.

### Decided here, because the cited documents leave it underdetermined

- **Verbatim texts** for every addition, so the size check above could be run
  before the run (it was: see Preflight) and the gates compare exact text.
- **Ceilings with headroom of about 35–40 words** over the measured counts
  (2,115 → 2,150; 1,722 → 1,750; 1,810 → 1,850).
- **The invariant rule in operate is worded for any project** ("where the
  project's domain documents number…"); the walk through this repository's
  domain pages stays in `CLAUDE.md`.
- **vloop-operator's "the run id is the brief's file name minus
  `.loop-brief`"** and **"the repository's checks are the ones in
  `CLAUDE.md`"** are not moved: operate already says both, in its own words.
- **The sh/BSD rules move to operate's lessons**, though this repository's
  gates are pwsh: they are generic, and they were in the local skill only
  because no plugin skill had them.
- **`CLAUDE.md` holds the acceptance-flaw rule**, as the board agreed. The
  rule names no flaw; the acceptance runs happen in the template's repository,
  where this file is not read.
- **#176 is closed by this brief** once merged: its acceptance shipped in
  #177 and its optional half is R3.

### Violations the review must rule on

- A pinned text paraphrased, split or placed elsewhere than stated.
- Any repository-specific rule (the roadmap, `tools/`, the acceptance briefs)
  under `plugin/`.
- A skill over its new ceiling, or a ceiling raised beyond the stated number.
- A change to Go code other than the three numbers and their comments.
- A gate that runs the suite, a check, or a test a task writes (P-8).

## Worked example

Run from the repository root in pwsh after the run; `Squash` collapses runs of
whitespace to one space.

```
(Get-Content -Raw plugin/skills/operate/SKILL.md | Squash).Contains(<each R1 text, squashed>)   -> True, six times
(Get-Content -Raw plugin/skills/create-brief/SKILL.md | Squash).Contains(<R2.1 text>)           -> True
(Get-Content -Raw plugin/skills/create-brief/guidelines.md | Squash).Contains(<R2.2, R2.3>)     -> True, twice
(Get-Content -Raw plugin/skills/gate-review/SKILL.md | Squash).Contains(<R3 text>)              -> True
(Get-Content -Raw CLAUDE.md | Squash).Contains(<R5.1>, <R5.2>)                                  -> True, twice
(Get-Content -Raw plugin/skills/operate/SKILL.md | Squash).Contains('Run the new gate by hand (`vloop task gate <id>`), then resume.')  -> False
Test-Path .claude/skills/vloop-operator, .claude/skills/vloop-architect                       -> False, False
words(plugin/skills/operate/SKILL.md)       -> at most 2150 (2115 expected)
words(plugin/skills/create-brief/SKILL.md)  -> at most 1750 (1722 expected)
words(plugin/skills/gate-review/SKILL.md)   -> at most 1850 (1810 expected)
words(plugin/skills/plan/SKILL.md)          -> 4197, unchanged
internal/budget/budget.go                   -> "operate": 2150, "create-brief": 1750, "gate-review": 1850, each comment starting "2026-12-12, B58:"
search vloop-operator|vloop-architect in R5.4's places  -> only internal/install/install_test.go
search R5.5's terms in plugin/skills/, literal, case-insensitive -> nothing
```

Planted failures a gate must catch: a pinned text paraphrased (one word
changed); the old "then resume." sentence kept beside the new one; a local
skill left in place; `vloop-operator` left in `CLAUDE.md`; `roadmap` written
into `plugin/skills/operate/SKILL.md`; a ceiling left at its old number.
**Who covers which lines:** every line is gated; the budget test itself runs
in the check, never in a gate (P-8).

## Out of scope

- Any change to the plan, work, review, verify or review-brief skills.
- Rewording existing skill text beyond the one replaced sentence in R1.2.
- The design note's open questions (`docs/design-notes/plugin-pinning-and-the-agents.md`).
- The doctor check that warns about directories under `.claude/skills/`
  (`skillClashes`): it stays; with the local skills gone it has nothing to warn
  about here.
- Rewriting history: design notes, consumed briefs, `.vloop/` and `.loop/`
  records that name the local skills.

## Constraints

- Go, as pinned in `go.mod`; `go run ./tools/check` is the `[[check]]` and
  passes after every task. No new dependency.
- **Gates are pwsh and portable** (a mixed team: macOS and Windows).
- **Each task raises a ceiling together with the text that needs it**, so the
  budget test in the check passes after every task.
- **Gates judge from outside the work (P-8).** A gate never runs the suite, a
  check or a test a task writes; it reads the files and counts words itself,
  splitting on whitespace as `CountWords` does.
- **No task may weaken a check to pass.** No ceiling rises beyond its stated
  number; no earlier test changes.
- Sessions never move refs. Repo-relative paths everywhere.

## Shape

4 to 5 tasks, in this order:

1. **R1 and operate's ceiling.** Gated on R1's six texts, the replaced
   sentence's absence, the word count and the number in `budget.go`.
2. **R2 and create-brief's ceiling.** Gated on R2's texts, the count and the
   number.
3. **R3 and gate-review's ceiling.** Gated on R3's text, the count and the
   number.
4. **R5.** Gated on R5.1 and R5.2's texts, the two folders' absence, R5.4's
   search and R5.5's search. If a session cannot delete the folders, it says
   so and the task blocks; the operator deletes them by hand.
5. **Close:** every earlier gate at once, and the worked example line by line,
   as a gate.

If a prose task fails review twice on wording rather than on its gate, it is
blocked and the operator finishes it by hand.
<!-- vloop:run-record:begin -->
## Run record

Generated by vloop brief close on 2026-12-12. Recompute with: vloop metrics B20261212-1934-b58-i176-repo-skills-into-plugin.loop-brief

```
B20261212-1934-b58-i176-repo-skills-into-plugin  consumed · not merged
 tasks     5 planned (brief said 4–5) · 5 done · 0 blocked · first-pass 5/5
 size      delivered  code 3 · test 2 · docs 55 · test:code 0.67
           churn      code 3 · test 2 · docs 55 · rework 1.00
 time      agent 36.1 min (work 34.3 · review 1.7) · plan 8.4 min · gate review 0.8 min · verify 1.1 min · gates 0.1 · wall 80.0 min
 rate      0.1 code lines/min · 0.1 incl. tests
 cost      $4.18 · plan 1.75 · work 0.98 · review 0.81 · gate review 0.31 · verify 0.33 · $1394.44/kloc
 models    plan claude-opus-5-5 · work claude-sonnet-5-5 · review claude-sonnet-5-5 · gate review claude-sonnet-5-5 · verify claude-sonnet-5-5
 defects   in-loop 0 · operator 1 · escaped 0 · removal efficiency 100%
 interventions  2 · recommended 0 · other-option 0 · adjusted 0 · different 0 · no-options 2
 instructions  plan 5,421 · gate review 3,034 · work 3,107 · review 3,036 · verify 2,593 words · guidelines 2 rules
```

```
id  area  kind   att  code+  test+  docs+  other+  test:code  $/kloc  agent   cost   model
T1  -     docs   1    1      0      22     0       0.00       454.26  11m26s  $0.45  claude-sonnet-5-5
T2  -     docs   1    1      2      16     0       2.00       352.70  6m08s   $0.35  claude-sonnet-5-5
T3  -     docs   1    1      0      3      0       0.00       274.64  6m03s   $0.27  claude-sonnet-5-5
T4  -     chore  1    0      0      14     0       -          -       6m15s   $0.36  claude-sonnet-5-5
T5  -     chore  1    0      0      0      0       -          -       6m12s   $0.35  claude-sonnet-5-5
```

- I20261212-211908-the-brief-forbade-any-go-change-but-the — verification-finding, brief, found by operator: the brief forbade any Go change but the three ceilings, yet internal/budget/budget_test.go's TestCheckCreateBriefOverCeiling pins create-brief's ceiling (1,700); the run moved it to 1,751/1,750, numbers only, as the plan licensed. The author's survey missed the test that pins a ceiling the brief raises.
<!-- vloop:run-record:end -->
