---
id: I20261202-120512-release-v0-15-0-rc-5-and-this-repository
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
occurred: 2026-12-02
recorded: 2026-12-02T12:05:12Z
---
release v0.15.0-rc.5 and this repository's upgrade

**Trigger.** the docs review before rc.5 (#180, with shell made shared only on every team) and the operator's go-ahead to merge, publish, install and upgrade

**Done.** prepare opened #181, merged on the operator's go-ahead; publish tagged, released and its public install passed; the release notes gained a Breaking section by hand (gh release edit), since publish writes the generated notes; installed rc.5; vloop upgrade --yes here (.vloop/README.md, CLAUDE.md, install.json)

**Context.** PR #181, tag v0.15.0-rc.5

**What would automate it.** tools/release could take a breaking-changes note (from a commit trailer or a flag) so the published notes need no hand edit
