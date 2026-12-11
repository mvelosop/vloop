---
id: I20261211-003311-fixed-verify-s-two-findings-myself-vloop
brief: B20261210-2137-b55-i219-plan-checks-gate-portability.loop-brief
phase: verify
kind: verification-finding
automatable: partly
by: assistant
origin: brief
schema: intervention/v2
options: 2
recommended: 1
decided: 1
agreement: recommended
occurred: 2026-12-11
recorded: 2026-12-11T00:33:11Z
---
Fixed verify's two findings myself: vloop task's overview help and Amend's comment still described validate as structure-only

**Trigger.** verify.json: internal/cli/task.go:73 (the vloop task Long text) and internal/state/amend.go:28-30 (Amend's comment) were stale; the brief's G1 named only validate's own help and the concepts sentence

**Done.** task.go: 'check the plan's structure and its gates' shape with vloop task validate'; amend.go: Amend refuses a result whose structure would fail task validate; also ran the worked example's 4 not-run lines with a built binary, all as the brief says

**Options.**
1. Fix both by hand before close (two sentences)
2. Resume the loop with a repair task

**Recommended.** two sentences; a loop round costs more than it fixes

**Decided.** fix by hand

**What would automate it.** the brief's G1 could have come from grepping every text that names the command, not only its help and the guide
