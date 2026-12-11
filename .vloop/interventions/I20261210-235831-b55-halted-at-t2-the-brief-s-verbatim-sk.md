---
id: I20261210-235831-b55-halted-at-t2-the-brief-s-verbatim-sk
brief: B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief
phase: halt
kind: halt
automatable: partly
by: assistant
schema: intervention/v2
options: 3
recommended: 1
decided: 1
agreement: recommended
occurred: 2026-12-10
recorded: 2026-12-10T23:58:31Z
---
B55 halted at T2: the brief's verbatim skill sentences broke the plan skill's 4,200-word ceiling; shortened them in the brief, plan and gates, reset T2

**Trigger.** T2's work session reported blocked twice: its gate passed, but TestPluginSkillsWithinBudget failed (plan skill 4,228 words, ceiling 4,200), and T2 forbade other rewording or Go changes

**Done.** amended the brief (noted in its Review line), plan.md, state.json and the T2/T3 gates; vloop task verify T2/T3 recorded; vloop task reset T2; the budget test passes with the new text

**Options.**
1. Shorten the pinned sentences so the skill stays under its ceiling (4,196 words measured); same meaning
2. Raise Ceilings[plan] to 4,250, as the session suggested
3. Allow T2 to trim 28 words elsewhere in the skill

**Recommended.** keeps the instruction budget, which exists to stop the skills growing; the shorter sentences say the same thing; raising a ceiling is the operator's policy call

**Decided.** shorten

**What would automate it.** vloop brief review or the preflight could count the words a brief pins verbatim into a skill against that skill's ceiling
