# T1 - V1: vloop task validate runs the driver's gate-shape and stray-folder
# checks (the worked example, block by block, and the driver's own lines for a
# plan with several problems), with the new help text and the regenerated
# commands reference.
. (Join-Path $PSScriptRoot "harness.ps1")
Invoke-B55Gate @("v1", "parity", "help")
