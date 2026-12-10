# T3 - C2: the copilot marketplace row, on the worked example's C2 lines and
# its position after the copilot plugin row, the read-warning order, and the
# Claude marketplace row unaffected; no call or write.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B54Gate @("c2")
