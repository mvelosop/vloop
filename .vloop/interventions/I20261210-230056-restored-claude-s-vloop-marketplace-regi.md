---
id: I20261210-230056-restored-claude-s-vloop-marketplace-regi
brief: B20261210-2129-b54-i216-marketplace-levels.loop-brief
phase: verify
kind: repair
automatable: no
by: assistant
schema: intervention/v2
options: 2
recommended: 1
decided: 1
agreement: recommended
occurred: 2026-12-10
recorded: 2026-12-10T23:00:56Z
---
Restored Claude's vloop marketplace registration to the user pin after it moved to stable again

**Trigger.** after the run doctor showed: registered as mvelosop/vloop@stable while the user settings say v0.15.0-rc.10; lastUpdated 2026-12-10T21:31:01Z, 4s after the B54 brief review session started (21:30:57Z), the same 4s pattern as B53's plan session

**Done.** ran the remedy; doctor 0 problems; the same session flags did not reproduce on 2026-12-09, so the trigger is likely a throttled background refresh in Claude, not the flags

**Options.**
1. Run claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.10 (doctor's own remedy) and note the timing for the Claude Code issue
2. Leave it at stable until the operator is back

**Recommended.** the operator's rule is that the user pin applies unless overridden; the timing is evidence for the pending Claude Code issue, kept in the finding

**Decided.** restore and record

**What would automate it.** none in vloop: the move is Claude's
