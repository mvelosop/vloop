# T5 - G1: the guides' texts present, and docs/guide/commands.md what the
# binary generates.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B53Gate @("guide", "commands")
