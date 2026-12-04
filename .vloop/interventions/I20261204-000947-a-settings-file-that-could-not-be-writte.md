---
id: I20261204-000947-a-settings-file-that-could-not-be-writte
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
a settings file that could not be written was reported as 'cannot read', with the absolute path of the temporary file in the reason (C-2); the brief gave no message for a failed write; fixed by hand as 'cannot write <file>: <reason>', with a test
