# T2 - M2: self-update keeps Claude's registration in step, on the worked
# example's M2 lines, their call logs and the --json cases.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B53Gate @("m2")
