# T1 - R1: Claude's vloop registration is restored after a session that moved
# it, through vloop brief review: the worked example's brief review lines and
# the contract's edges (an entry removed, an add that leaves it moved, no
# CLAUDE_CONFIG_DIR, a registration with no ref).
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B57Gate @("restore")
