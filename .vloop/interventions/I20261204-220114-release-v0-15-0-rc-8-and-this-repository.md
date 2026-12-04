---
id: I20261204-220114-release-v0-15-0-rc-8-and-this-repository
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
occurred: 2026-12-04
recorded: 2026-12-04T22:01:14Z
---
release v0.15.0-rc.8 and this repository's upgrade

**Trigger.** B49 (#200) and the operator's request for a new candidate

**Done.** the operator approved creating the stable branch at v0.14.0, the merge and the release; prepare opened #201; publish tagged, released, passed its public install and left stable where it was; the operator installed rc.8 and ran vloop upgrade here

**Context.** PR #201, tag v0.15.0-rc.8; the first candidate that follows the next ones with plain self-update

**What would automate it.** one release command that also installs the release and upgrades this repository
