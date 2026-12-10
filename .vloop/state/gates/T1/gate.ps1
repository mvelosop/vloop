# T1 - M3: the marketplace row's three levels, on the worked example's M3
# lines, the read-warning order, no warning when the levels differ, and no
# call or write.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B54Gate @("m3")
