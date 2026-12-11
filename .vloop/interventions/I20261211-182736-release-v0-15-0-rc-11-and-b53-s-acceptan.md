---
id: I20261211-182736-release-v0-15-0-rc-11-and-b53-s-acceptan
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
occurred: 2026-12-11
recorded: 2026-12-11T18:27:36Z
---
release v0.15.0-rc.11 and B53's acceptance

**Trigger.** the review board RB20261211-0204 (point 4.4) and the operator's request to merge and publish a new candidate before B57

**Done.** prepare's clean-tree check refused the untracked review snapshot, moved aside for prepare and publish and put back; prepare opened #224, merged by squash; publish tagged 9d5dbea2, released, proved the public install on the first try; stable stayed where it was; the assistant ran self-update (claude and copilot pins and the project plugin moved to rc.11), then B53's acceptance in a throwaway CLAUDE_CONFIG_DIR: both steps passed

**Context.** PR #224, tag v0.15.0-rc.11; B53 acceptance (board points 1.2 and 4.4)

**What would automate it.** prepare and publish ignoring untracked files under .vloop/reviews/; one release command that also installs the release and upgrades this repository
