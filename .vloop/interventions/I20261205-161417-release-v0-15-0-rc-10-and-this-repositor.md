---
id: I20261205-161417-release-v0-15-0-rc-10-and-this-repositor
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
recorded: 2026-12-05T16:14:17Z
---
release v0.15.0-rc.10 and this repository's upgrade

**Trigger.** B51 (#210) and the operator's request to prepare and publish a new candidate, then update this machine and repository

**Done.** the operator asked for the release; prepare's checks failed once on a transient temporary-file error in an unrelated test and passed on the re-run; prepare opened #211, merged by squash; publish tagged and released, then its public install met a cached 404 from the module proxy and the checksum database, and a retry loop passed on its eighth try about 25 minutes later; stable stayed where it was; the assistant ran self-update (both plugins, user and project scope) and vloop upgrade here, which wrote the merge paragraph into CLAUDE.md

**Context.** PR #211, tag v0.15.0-rc.10; the proxy's negative cache after an early lookup, as with rc.9

**What would automate it.** publish waiting out the proxy's negative cache by itself, and one release command that also installs the release and upgrades this repository
