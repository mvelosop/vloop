# T4 - D1: doctor's session rows and session overrides, on the worked
# example's D1 lines, and the real-data check computed from this tree.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B53Gate @("d1", "d1-real")
