# Shared by the B52 gates that run the product: builds b52.go (the stub agent,
# this checkout's vloop and the oracle, in one program) into a temporary
# directory and runs the named scenarios. Each scenario builds its repositories
# in a temporary directory of its own; nothing is written inside this
# repository.
$ErrorActionPreference = "Stop"

function Invoke-B52Gate {
    param([string[]]$Scenarios)
    $root = (Resolve-Path (Join-Path $PSScriptRoot "../../../..")).Path
    $temp = Join-Path ([IO.Path]::GetTempPath()) ("vloop-b52-" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Force $temp | Out-Null
    $suffix = if ([OperatingSystem]::IsWindows()) { ".exe" } else { "" }
    $exe = Join-Path $temp ("oracle" + $suffix)
    $env:B52_GATE_DIR = $PSScriptRoot
    Push-Location $root
    try {
        & go build -o $exe (Join-Path $PSScriptRoot "b52.go")
        if ($LASTEXITCODE -ne 0) { throw "building the B52 gate harness failed" }
        & $exe @Scenarios
        $code = $LASTEXITCODE
    } finally {
        Pop-Location
        Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
    }
    exit $code
}
