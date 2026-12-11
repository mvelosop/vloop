---
id: I20261210-231144-filed-anthropics-claude-code-116220-a-se
brief: ""
phase: design
kind: carry-forward
automatable: no
by: assistant
schema: intervention/v2
options: 2
recommended: 1
decided: 1
agreement: recommended
occurred: 2026-12-10
recorded: 2026-12-10T23:11:44Z
---
Filed anthropics/claude-code#116220: a --setting-sources project session rewrites the user-level marketplace registration

**Trigger.** the registration moved to stable again during the B55 brief review (lastUpdated 23:05:56Z, session start 23:05:52Z)

**Done.** filed anthropics/claude-code#116220; restored the registration to the user pin

**Context.** reproduced 2026-12-10 on Claude Code 2.1.345: a 13s claude -p session with --setting-sources project moved the registration 4s in; the same session with every setting source, or one ending in 2-3s, did not. The 2026-12-09 attempts used short sessions

**Options.**
1. File the issue now with generic placeholders (the operator's earlier instruction: reproduce, then file)
2. Wait for the operator

**Recommended.** the operator asked to file once it reproduced; the body names no user repository or path

**Decided.** file

**What would automate it.** a vloop workaround: re-register the user pin after each session, or drop --setting-sources project; not taken overnight
