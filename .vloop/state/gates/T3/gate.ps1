# T3 - L1: vloop self-update --list and the self-update-list/v1 schema, on the
# worked example's L1 lines, the document validating, no file written and no
# agent called; and docs/guide/commands.md regenerated.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B53Gate @("l1", "commands")
