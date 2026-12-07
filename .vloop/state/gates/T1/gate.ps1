# T1 - the records: the schemas (state, proposal, iteration, gate-ruling/v1,
# request-ruling/v1) on the samples beside this gate, run.gate-dispute in
# vloop config, and its row in docs/guide/configuration.md.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B52Gate @("schemas", "config")
