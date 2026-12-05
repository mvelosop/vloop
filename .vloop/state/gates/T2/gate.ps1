# T2 - V3: what status and doctor print for an empty plan, planning or halted.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B51Gate @("status-doctor")
