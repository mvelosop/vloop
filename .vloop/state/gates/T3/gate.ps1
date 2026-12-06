# T3 - E2: vloop task resume (--note, --decline, its refusals), the
# intervention it records, vloop task reset, and the fences that deny it.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B52Gate @("resume-dispute", "resume-errors", "reset", "fence")
