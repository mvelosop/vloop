# T4 - G2: the "Three things name the marketplace" bullet of concepts.md, and
# docs/guide/commands.md as the binary generates it.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B54Gate @("guide", "commands")
