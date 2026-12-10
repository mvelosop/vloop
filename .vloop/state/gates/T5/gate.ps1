# T5 - close: every earlier gate's scenarios at once, the worked example line
# by line with the fakes.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B54Gate @("m3", "p2", "c2", "guide", "commands")
