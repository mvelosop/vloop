# T2 - the preflights: vloop brief review and vloop run pass the trust
# preflight with a trust inherited from ~/src (no "✗ trust" line) and refuse
# with ~/sr, printing the untrusted line and exiting 1.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B56Gate @("preflight")
