---
id: I20261204-000946-self-update-replaced-a-symlinked-setting
brief: B20261203-2210-b48-i179-plugin-follows-binary.loop-brief
phase: verify
kind: verification-finding
automatable: partly
by: operator
origin: work
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-04
recorded: 2026-12-04T00:09:46Z
---
self-update replaced a symlinked settings.json with a regular file, leaving the linked file at the old pin; fixed by hand on the work branch, with a test for both agents
