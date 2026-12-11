# T3 - G1, the guides: the verbatim sentence in docs/guide/concepts.md right
# after the one ending "and `self-hosting`.", and the README's Workspace trust
# bullet, compared with runs of whitespace collapsed.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B56Gate @("docs")
