# T5 - V5's playbook step, V6 and V7: the playbook and the documents.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")
Invoke-B51Gate @("docs")
