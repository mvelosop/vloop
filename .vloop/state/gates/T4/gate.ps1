# T4 - E3: an operator request concurred, rejected or left without a ruling,
# no stall, and resumed.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B52Gate @("request-concur", "request-reject", "request-nostall", "resume-request")
