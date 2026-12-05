# T4 - V5: vloop's section of CLAUDE.md carries the merge rule, once, in place.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B51Gate @("section")
