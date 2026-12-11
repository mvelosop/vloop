# T3 - G1: the verbatim sentences in docs/domain/execution/session.md and
# docs/guide/concepts.md, compared with runs of whitespace collapsed.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B57Gate @("docs")
