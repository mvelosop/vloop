---
id: I20261210-212200-pushed-the-work-branch-while-the-base-ch
brief: B20261207-2017-b53-i193-i215-i216-versions-sessions-marketplace.loop-brief
phase: halt
kind: halt
automatable: yes
by: assistant
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-10
recorded: 2026-12-10T21:22:00Z
---
Pushed the work branch while the base checks ran; the new remote-tracking ref failed TestWorkedExampleB6RealData and halted the run

**Trigger.** the run halted on the base check: the real-data check moved this repository refs

**Done.** diagnosed: git push -u created refs/remotes/origin/<run id> during the check; resumed vloop run with no further pushes

**What would automate it.** the test ignores refs/remotes/*, as the guard does; or the playbook pushes only once status shows planning after the base checks
