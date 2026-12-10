---
id: I20261210-230051-fixed-verify-s-finding-myself-the-doctor
brief: B20261210-2129-b54-i216-marketplace-levels.loop-brief
phase: verify
kind: verification-finding
automatable: partly
by: assistant
origin: work
schema: intervention/v2
options: 2
recommended: 1
decided: 1
agreement: recommended
occurred: 2026-12-10
recorded: 2026-12-10T23:00:51Z
---
Fixed verify's finding myself: the doctor row list in concepts.md missed the copilot marketplace row and called an ignored marketplace a warning

**Trigger.** verify.json: concepts.md:529-530 still described the marketplace row as the registration alone, a warning, and had no copilot marketplace row

**Done.** rewrote the sentence: the marketplace row shows user, project and registered, a problem when Claude ignores it; added the copilot marketplace row

**Options.**
1. Fix the sentence by hand before close (one paragraph of docs)
2. Resume the loop with a repair task

**Recommended.** a three-line docs fix; a loop round costs more than it fixes

**Decided.** fix by hand

**What would automate it.** the plan's docs task could grep the guides for every row name doctor prints
