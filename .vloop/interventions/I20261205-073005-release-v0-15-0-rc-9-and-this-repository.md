---
id: I20261205-073005-release-v0-15-0-rc-9-and-this-repository
brief: ""
phase: next
kind: ceremony
automatable: partly
by: both
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-05
recorded: 2026-12-05T07:30:05Z
---
release v0.15.0-rc.9 and this repository's upgrade

**Trigger.** B50 (#206) and the operator's request for a new candidate

**Done.** the operator approved the merge and the release; prepare opened #207; publish tagged, released, passed its public install and left stable where it was; from a throwaway home, plain self-update took the published rc.8 to rc.9 with both plugins; the assistant, at the operator's request, ran self-update and vloop upgrade here

**Context.** PR #207, tag v0.15.0-rc.9; the first proof that a candidate follows the next one with plain self-update (B49)

**What would automate it.** one release command that also installs the release and upgrades this repository
