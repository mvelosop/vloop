# T3 - V4: the guard lets a push and a fetch through, and still halts on the rest.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B51Gate @("push", "guard")
