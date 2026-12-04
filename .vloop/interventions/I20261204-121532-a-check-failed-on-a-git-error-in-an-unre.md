---
id: I20261204-121532-a-check-failed-on-a-git-error-in-an-unre
brief: B20261204-0940-b49-i179-release-channels.loop-brief
phase: run
kind: verification-finding
automatable: yes
by: assistant
origin: env
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-04
recorded: 2026-12-04T12:15:31Z
---
a check failed on a git error in an unrelated test and charged T4 an attempt

**Trigger.** TestCloseRefusals failed in the check after T4: git commit in its temporary repository said 'unable to create temporary file: Invalid argument'

**Done.** nothing by hand: the driver retried T4 and the same check passed; the cause was not found (32 GB free, load about 10)

**Context.** T4 touches only tools/release; first-pass 5/6 is this failure, not T4's work

**What would automate it.** re-run a failed check once before charging the attempt
