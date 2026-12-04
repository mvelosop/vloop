---
id: I20261204-000938-b48-s-run-was-started-on-the-wrong-claud
brief: B20261203-2210-b48-i179-plugin-follows-binary.loop-brief
phase: halt
kind: halt
automatable: yes
by: both
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-04
recorded: 2026-12-04T00:09:38Z
---
B48's run was started on the wrong Claude account; the operator stopped it during T3 and resumed it on the right one

**Trigger.** the operator noticed the claude login belonged to another account, after the plan, T1 and T2 ($5.69)

**Done.** the run was interrupted during T3 (no attempt charged, nothing half-done), the operator logged in to the right account, and vloop run resumed at T3

**What would automate it.** an account per agent in config.local.toml, checked before every session (issue #195)
