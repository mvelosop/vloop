# T6 - Close: every scenario of the worked example and every earlier gate, at once.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B51Gate @("--v3", "start", "base-check-halt", "no-plan-halt", "acceptance-halt", "exit9", "status-doctor", "push", "guard", "section", "docs")
