# T2 - E1 with the halt path of E4: awaiting-operator, its escalation, exit 10
# and its lines, needs_operator, no stall, vloop status, vloop run --help.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B52Gate @("halt", "halt-env", "halt-nostall", "status-zero", "help")
