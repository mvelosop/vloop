# Gate T4 for B59: R5 and R4, blocks 4 and 5 of the worked example and the pinned texts
# Builds oracle.go from this folder into a temporary directory and runs it from the repository root.
# The oracle builds this checkout of vloop and drives it in scratch repositories of its own.
$ErrorActionPreference = 'Stop'
$temp = Join-Path ([System.IO.Path]::GetTempPath()) ('vloop-b59-gate-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $temp | Out-Null
$exe = Join-Path $temp 'oracle'
if ($IsWindows) { $exe = $exe + '.exe' }
$code = 1
try {
    & go build -buildvcs=false -o $exe (Join-Path $PSScriptRoot 'oracle.go')
    if ($LASTEXITCODE -ne 0) { Write-Output 'FAIL: building the gate oracle failed' }
    else {
        & $exe $PSScriptRoot b4 b5 r4 r5
        $code = $LASTEXITCODE
    }
} finally {
    Remove-Item -LiteralPath $temp -Recurse -Force -ErrorAction SilentlyContinue
}
exit $code
