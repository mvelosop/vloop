# T5 - E4 and E5: the gate review's ruling on a dispute (replace, uphold,
# escalate), a second dispute, and each condition a replacement must meet.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B52Gate @("replaced", "replace-after-fail", "refused", "upheld-second", "escalated")
