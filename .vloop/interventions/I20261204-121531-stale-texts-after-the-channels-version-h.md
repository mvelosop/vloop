---
id: I20261204-121531-stale-texts-after-the-channels-version-h
brief: B20261204-0940-b49-i179-release-channels.loop-brief
phase: verify
kind: verification-finding
automatable: partly
by: assistant
origin: brief
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-04
recorded: 2026-12-04T12:15:31Z
---
stale texts after the channels: --version help, publish in the operator skill

**Trigger.** the run's verify session named two texts the brief did not list: the --version help (and its line in docs/guide/commands.md) and the operator skill's account of publish; its notes named the release tool's package comment

**Done.** reworded all of them by hand on the work branch; the repository's checks pass

**Context.** the verify session's third finding, a refusal when @latest is not a release, is kept: it enforces the brief's rule that the stable channel never chooses a candidate

**What would automate it.** a brief preflight that lists every text describing a command the brief changes
