# Shared by the B57 gates: builds this checkout's vloop (./cmd/vloop) and the
# oracle (b57.go, standard library only) into a temporary directory, then runs
# the named scenarios. The oracle builds every fixture -- a home, a Claude
# config folder, a repository, a stub claude (the oracle itself, copied) -- in
# a temporary directory of its own; nothing is written inside this repository,
# and nothing reads or writes the real ~/.claude/.
$ErrorActionPreference = "Stop"

function Invoke-B57Gate {
    param([string[]]$Scenarios)
    $root = (Resolve-Path (Join-Path $PSScriptRoot "../../../..")).Path
    $temp = Join-Path ([IO.Path]::GetTempPath()) ("vloop-b57-gate-" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Force $temp | Out-Null
    $suffix = if ([OperatingSystem]::IsWindows()) { ".exe" } else { "" }
    $vloop = Join-Path $temp ("vloop" + $suffix)
    $oracle = Join-Path $temp ("oracle" + $suffix)
    $code = 1
    Push-Location $root
    try {
        & go build -buildvcs=false -o $vloop ./cmd/vloop
        if ($LASTEXITCODE -ne 0) { throw "building vloop from ./cmd/vloop failed" }
        & go build -buildvcs=false -o $oracle (Join-Path $PSScriptRoot "b57.go")
        if ($LASTEXITCODE -ne 0) { throw "building the B57 gate oracle failed" }
        & $oracle $vloop $root @Scenarios
        $code = $LASTEXITCODE
    } finally {
        Pop-Location
        Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
    }
    exit $code
}
