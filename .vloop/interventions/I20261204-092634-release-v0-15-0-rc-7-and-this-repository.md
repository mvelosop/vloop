---
id: I20261204-092634-release-v0-15-0-rc-7-and-this-repository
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
recorded: 2026-12-04T09:26:34Z
---
release v0.15.0-rc.7 and this repository's upgrade

**Trigger.** B48 (#196) and the operator's request to create a new RC if its verification succeeded

**Done.** prepare opened #197, merged on the operator's request; publish tagged, released and its public install passed; the published binary moved both agents' plugins in throwaway config folders; the operator installed rc.7 with vloop self-update --version, ran vloop self-update again so rc.7's own code pinned the plugins, and ran vloop upgrade here

**Context.** PR #197, tag v0.15.0-rc.7; the second self-update was needed only because rc.6's code ran the first

**What would automate it.** one release command that also installs the release and upgrades this repository
