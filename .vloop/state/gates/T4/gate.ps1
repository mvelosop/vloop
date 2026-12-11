# T4 - close: every earlier gate at once -- the worked example line by line
# (doctor, brief review, run) and the guides' texts.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B56Gate @("doctor", "preflight", "docs")
