# T1 - V1 and V2: the start commit, the halt while planning recorded, a started plan planned again, exit 9 committing nothing.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B51Gate @("start", "base-check-halt", "no-plan-halt", "acceptance-halt", "exit9")
