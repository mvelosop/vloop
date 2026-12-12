# T2 - R2: TestWorkedExampleB6RealData's refs closure, read from its source:
# it leaves out refs/remotes/, still compares HEAD, the refs and the hooks, and
# the comment above it says why.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B57Gate @("b6src")
