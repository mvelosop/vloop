# T6 - close: every earlier gate's scenarios at once, the worked example line
# by line with the fakes.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B53Gate @("m1", "m2", "l1", "d1", "d1-real", "guide", "commands")
