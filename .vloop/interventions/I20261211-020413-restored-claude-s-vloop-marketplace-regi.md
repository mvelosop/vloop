---
id: I20261211-020413-restored-claude-s-vloop-marketplace-regi
brief: B20261210-2150-b56-i220-trust-from-ancestors.loop-brief
phase: close
kind: repair
automatable: yes
by: assistant
schema: intervention/v2
options: 2
recommended: 1
decided: 1
agreement: recommended
occurred: 2026-12-11
recorded: 2026-12-11T02:04:13Z
---
Restored Claude's vloop marketplace registration after the B55 and B56 runs moved it to stable (anthropics/claude-code#116220)

**Trigger.** doctor after B56: registered as mvelosop/vloop@stable while the user settings say v0.15.0-rc.10; every vloop session runs claude with --setting-sources project

**Done.** claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10; doctor's marketplace row passes

**Options.**
1. Run doctor's remedy now, at the end of the series
2. Leave it for the operator

**Recommended.** the operator's interactive sessions need the plugin in the morning; restoring between runs would be undone by the next run

**Decided.** restore at the end

**What would automate it.** vloop could re-register the user pin after each Claude session, until #116220 is fixed (an open question for the operator)
