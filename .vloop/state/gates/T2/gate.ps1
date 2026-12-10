# T2 - P2: the plugin row's load failure, on the worked example's P2 lines,
# the two-problem count, the first error, the version compared only after the
# errors, and the n/a row unchanged; no call or write.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B54Gate @("p2")
