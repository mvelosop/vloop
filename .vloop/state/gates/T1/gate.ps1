# T1 - the trust rule and doctor's trust row: the worked example's doctor
# lines, plus the rule's edges (trailing separator, a sibling prefix, the home
# folder, the filesystem root, a missing settings file).
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B56Gate @("doctor")
