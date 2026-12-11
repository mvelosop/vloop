---
id: I20261211-020414-on-macos-a-trust-key-whose-home-part-dif
brief: B20261210-2150-b56-i220-trust-from-ancestors.loop-brief
phase: verify
kind: verification-finding
automatable: partly
by: operator
origin: brief
schema: intervention/v2
options: 0
recommended: 0
decided: ""
agreement: no-options
occurred: 2026-12-11
recorded: 2026-12-11T02:04:14Z
---
on macOS a trust key whose home part differs only in case grants trust but is shown as an absolute path, not ~/...: the reused self-update display helper compares case-sensitively (internal/cli/selfupdate.go displaySelfUpdatePath); left open
