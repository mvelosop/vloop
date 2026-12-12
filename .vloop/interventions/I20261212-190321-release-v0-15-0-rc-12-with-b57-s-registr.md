---
id: I20261212-190321-release-v0-15-0-rc-12-with-b57-s-registr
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
occurred: 2026-12-12
recorded: 2026-12-12T19:03:21Z
---
release v0.15.0-rc.12 with B57's registration restore

**Trigger.** the operator's request to release rc.12 once B57 was merged, so that every run restores Claude's registration itself

**Done.** prepare opened #227, merged by squash; publish tagged 192680e6, released, proved the public install; stable stayed where it was; the assistant ran self-update (claude and copilot pins and the project plugin moved to rc.12) and vloop upgrade in this repository

**Context.** PR #227, tag v0.15.0-rc.12; B57 (#226)

**What would automate it.** one release command that also installs the release and upgrades this repository
