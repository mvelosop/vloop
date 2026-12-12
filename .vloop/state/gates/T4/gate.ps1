# T4 - close: every earlier gate at once -- the worked example's vloop brief
# review lines one by one, the B6 test's refs closure and the texts.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B57Gate @("restore", "b6src", "docs")
