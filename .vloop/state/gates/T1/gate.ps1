# T1 - M1: doctor's marketplace row, on the worked example's M1 lines (with the
# plugin row still passing in the first), the unpinned and foreign pins, the
# repository's declaration not compared, and no call or write.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B53Gate @("m1")
