# T3 - Close: every earlier gate's scenarios at once, the worked example line
# by line among them.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B55Gate @("v1", "parity", "help", "s1")
