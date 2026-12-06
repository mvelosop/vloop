# T6 - E6: the escalations in vloop metrics, --json and text, and M-4 for a
# replacement by the loop.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B52Gate @("metrics", "metrics-none", "m4")
