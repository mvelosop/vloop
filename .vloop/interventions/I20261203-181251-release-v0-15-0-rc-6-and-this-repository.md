---
id: I20261203-181251-release-v0-15-0-rc-6-and-this-repository
brief: ""
phase: next
kind: ceremony
automatable: partly
by: assistant
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-03
recorded: 2026-12-03T18:12:51Z
---
release v0.15.0-rc.6 and this repository's upgrade

**Trigger.** the brief skills' update (#189) and the operator's request to create and publish a new RC

**Done.** prepare opened #190, merged on the operator's request; publish tagged, released and its public install passed; installed rc.6 with vloop self-update --version; vloop upgrade --yes here

**Context.** PR #190, tag v0.15.0-rc.6

**What would automate it.** one release command that also installs the release and upgrades this repository
