# Plan — B20261212-1934-b58-i176-repo-skills-into-plugin

<!-- Rendered from .vloop/state/state.json by vloop status --markdown. Do NOT edit. -->

**Status:** running · **0/5 done** · iteration 0

**Brief:** `docs/briefs/B20261212-1934-b58-i176-repo-skills-into-plugin.loop-brief.md` · **Updated:** 2026-12-12T20:02:44Z

## Progress

- [ ] **T1** — Add R1's six texts to the operate skill and raise its ceiling to 2150
- [ ] **T2** — Add R2's texts to create-brief and its guidelines and raise its ceiling to 1750
- [ ] **T3** — Add R3's paragraph to gate-review and raise its ceiling to 1850
- [ ] **T4** — Move the repository's own rules into CLAUDE.md and delete both local skills
- [ ] **T5** — Close: every earlier gate and the worked example hold together

## Tasks

### T1 — Add R1's six texts to the operate skill and raise its ceiling to 2150

`pending` · depends on: none

The repository's local vloop-operator skill holds rules every project using vloop needs, and B54–B55 showed two checks the operator's playbook never asks for (a pinned text measured against a skill's word ceiling before the run, and validating and running a gate after amending it). This task puts the brief's six pinned texts (R1) into plugin/skills/operate/SKILL.md, each verbatim at the place R1 names, and raises operate's word ceiling in internal/budget/budget.go to 2150 in the same change so the budget test in the check keeps passing. The texts are already measured (2,115 words expected); the job is exact placement, not rewording.

**Acceptance**

- plugin/skills/operate/SKILL.md contains each of R1.1–R1.6's texts verbatim (line wrapping and indentation free): R1.1 as its own paragraph right before '## 1. Before the run'; R1.2 in place of the sentence 'Run the new gate by hand (`vloop task gate <id>`), then resume.', followed by the existing 'Record an intervention…' sentence; R1.3 right after 'halts the run with exit 9.' in step 1.3; R1.4 right after 'Record each thing when it happens, not at the end.'; R1.5 right after the printed-trailer sentence of step 5 in '5. Closing and merging'; R1.6 as the bullet right after '**Gates run in the repository's configured shell**'.
- The sentence 'Run the new gate by hand (`vloop task gate <id>`), then resume.' no longer appears; no other existing sentence of the skill is reworded, moved or removed (violation: any change to operate's text beyond the six insertions and the one replacement).
- vloop-operator's `git remote set-head origin` rule is not added again, and nothing particular to this repository (roadmap, interventions-index, tools/release, mvelosop, .loop/, shortener, acceptance brief) appears anywhere under plugin/skills/.
- In internal/budget/budget.go, Ceilings' "operate" is exactly 2150 and its comment starts with '2026-12-12, B58:', says what the added words are for, and keeps the earlier reason in parentheses as the other comments do; no other entry, line or Go file changes.
- plugin/skills/operate/SKILL.md counts at most 2150 words split on whitespace (2,115 expected); the existing budget test in internal/budget, run by the check `go` (`go run ./tools/check`), is the committed test this text change leaves covered, and the check passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T1/check.ps1
```

</details>

### T2 — Add R2's texts to create-brief and its guidelines and raise its ceiling to 1750

`pending` · depends on: T1

The repository's local vloop-architect skill holds brief-writing rules every project needs, and B54–B55 showed that stale texts naming a changed command were found only by the verify session. This task adds R2.1 (the grep for stale texts) to plugin/skills/create-brief/SKILL.md's survey step and R2.2–R2.3 (the generic architect rules, plus a new '## Numbers and evidence' section) to its guidelines.md, verbatim, and raises create-brief's ceiling to 1750 in the same change. Raising it breaks the existing TestCheckCreateBriefOverCeiling, which pins the old ceiling as an over-by-one case, so that test's numbers move with the ceiling, exactly as the 2026-12-03 raise (#189) moved them.

**Acceptance**

- plugin/skills/create-brief/SKILL.md contains R2.1's text verbatim right after 'one left out is found only after the run.' in the bullet '**The documentation the change makes stale**'.
- plugin/skills/create-brief/guidelines.md contains R2.2 verbatim (the bullets '**Cite invariants by ID**…' and 'A path that exists only after the run…', then '## Numbers and evidence' with its two bullets) right after the bullet 'Paths outside the repository cannot bind: sessions cannot read them.' and right before '## What the loop can and cannot do'; and R2.3's bullet verbatim right before the bullet '**The environment is part of the brief**'.
- No other existing text of either file is reworded, moved or removed, and nothing particular to this repository (roadmap, interventions-index, tools/release, mvelosop, .loop/, shortener, acceptance brief) appears under plugin/skills/.
- In internal/budget/budget.go, Ceilings' "create-brief" is exactly 1750 and its comment starts with '2026-12-12, B58:', says what the added words are for, and keeps the earlier reason in parentheses.
- TestCheckCreateBriefOverCeiling in internal/budget/budget_test.go keeps its meaning, one word over the ceiling is reported, with only its numbers moved: it writes 1751 words and expects 'create-brief: 1,751 words, over its ceiling of 1,750'. No other test and no other Go line changes (violation: a test weakened, removed or made to read the ceiling differently).
- plugin/skills/create-brief/SKILL.md counts at most 1750 words split on whitespace (1,722 expected); the budget tests, run by the check `go` (`go run ./tools/check`), are the committed tests that cover it, and the check passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T2/check.ps1
```

</details>

### T3 — Add R3's paragraph to gate-review and raise its ceiling to 1850

`pending` · depends on: T2

Issue #176's optional half: a gate that runs vloop and depends on an agent, a model or the shell without setting it through the environment is judged by the operator's local config (C-1 says the environment beats it), and gate review does not report it today. This task adds R3's pinned paragraph to plugin/skills/gate-review/SKILL.md's '3. Name the findings', verbatim, and raises gate-review's ceiling to 1850 in the same change so the budget test keeps passing. The plan skill's matching sentence already shipped in #177 and is not touched.

**Acceptance**

- plugin/skills/gate-review/SKILL.md contains R3's text verbatim as its own paragraph in '3. Name the findings', right before the paragraph starting 'A gate that passes on the base is a failure of check 1'.
- No other existing text of the gate-review skill is reworded, moved or removed; the plan, work, review, verify and review-brief skills are untouched; nothing particular to this repository (roadmap, interventions-index, tools/release, mvelosop, .loop/, shortener, acceptance brief) appears under plugin/skills/.
- In internal/budget/budget.go, Ceilings' "gate-review" is exactly 1850 and its comment starts with '2026-12-12, B58:', says what the added words are for, and keeps the earlier reason in parentheses; no other Go line changes.
- plugin/skills/gate-review/SKILL.md counts at most 1850 words split on whitespace (1,810 expected); the existing budget test, run by the check `go` (`go run ./tools/check`), is the committed test that covers it, and the check passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T3/check.ps1
```

</details>

### T4 — Move the repository's own rules into CLAUDE.md and delete both local skills

`pending` · depends on: T3

With T1–T3 done, the plugin's skills carry everything generic the two local skills said; what is left is particular to this repository. This task replaces CLAUDE.md's interactive-session bullet with R5.1, adds R5.2's section 'Writing and operating briefs here' after '## Toolchain' and before the vloop:begin marker (outside the part vloop upgrade rewrites), and deletes .claude/skills/vloop-operator/ and .claude/skills/vloop-architect/ entirely. If the session cannot delete the folders (a fence or permission refuses it), it says so in its report and does not fake the deletion: the task blocks and the operator deletes them by hand.

**Acceptance**

- In CLAUDE.md's '## Which rules bind you', the bullet '**An interactive session with the operator**' is R5.1's text verbatim, and nothing of the old bullet remains.
- CLAUDE.md contains R5.2's section verbatim ('## Writing and operating briefs here' and its seven bullets) after the '## Toolchain' section and right before '&lt;!-- vloop:begin --&gt;'; the text between vloop:begin and vloop:end is unchanged.
- .claude/skills/vloop-operator/ and .claude/skills/vloop-architect/ no longer exist, with everything in them.
- Neither 'vloop-operator' nor 'vloop-architect' appears in CLAUDE.md, README.md, plugin/, docs/guide/, docs/domain/, .claude/, cmd/, internal/ or tools/, except internal/install/install_test.go, which stays as it is; design notes, briefs, .vloop/ and .loop/ are not edited.
- No Go code changes, and nothing particular to this repository (roadmap, interventions-index, tools/release, mvelosop, .loop/, shortener, acceptance brief) appears under plugin/skills/; the check `go` (`go run ./tools/check`) passes. This task changes text and deletes files, so it ships no behaviour needing a new test: the doctor's skillClashes check stays as it is.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T4/check.ps1
```

</details>

### T5 — Close: every earlier gate and the worked example hold together

`pending` · depends on: T1, T2, T3, T4

Each earlier gate proves its own slice; this task proves the brief's worked example as a whole on the finished tree: all four earlier gates at once, the plan skill's word count unchanged at 4197, and no ceiling moved except the three R4 names. If everything already holds, the expected work is none: the session confirms it and changes nothing. If something drifted, it fixes only that, within the brief.

**Acceptance**

- Every line of the brief's worked example holds on the finished tree: R1's six texts, R2.1, R2.2, R2.3, R3, R5.1 and R5.2 verbatim; the replaced 'then resume.' sentence absent; both local skill folders absent; operate, create-brief and gate-review within 2150, 1750 and 1850 words; plan/SKILL.md at 4197 words; the three ceilings at their new numbers with comments starting '2026-12-12, B58:'; R5.4's and R5.5's searches clean.
- No ceiling other than operate, create-brief and gate-review changed, and the plan, work, review, verify and review-brief skills are untouched.
- If the tree already satisfies the above, the diff is empty; any change this task makes is a fix within the brief's R1–R5, named in the report. The check `go` (`go run ./tools/check`) passes.

<details><summary>verify command</summary>

```sh
pwsh -NoProfile -File .vloop/state/gates/T5/check.ps1
```

</details>

