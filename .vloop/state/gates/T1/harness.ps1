# Shared harness for the B49 gates: builds the fake go, the fake agents and a
# vloop runner whose module version comes from the environment, then gives
# each case a fresh home directory (HOME, USERPROFILE, CLAUDE_CONFIG_DIR), a
# fresh GOBIN holding the runner, and a fresh agent call log. Nothing is
# written inside the repository.
$ErrorActionPreference = "Stop"
$script:RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..\..")).Path
$script:RealGo = (Get-Command go -ErrorAction Stop).Source
$script:OriginalPath = $env:PATH
$script:OriginalHome = $env:HOME
$script:OriginalProfile = $env:USERPROFILE
$script:CaseCount = 0
$script:Utf8 = New-Object System.Text.UTF8Encoding $false

function Assert-Gate {
    param([bool]$Condition, [string]$Message)
    if (-not $Condition) { throw $Message }
}

function Assert-Equal {
    param($Actual, $Expected, [string]$Message)
    if ($Actual -cne $Expected) {
        throw "$Message`nexpected: <$Expected>`nactual:   <$Actual>"
    }
}

function Join-GateLines {
    param([string[]]$Lines)
    return ($Lines -join "`n")
}

function New-GateHarness {
    param([string[]]$Agents = @("claude", "copilot"), [switch]$WithGit)
    $temp = Join-Path ([IO.Path]::GetTempPath()) ("vloop-gate-" + [Guid]::NewGuid().ToString("N"))
    $fake = Join-Path $temp "fake"
    $pristine = Join-Path $temp "pristine"
    New-Item -ItemType Directory -Force $fake, $pristine | Out-Null
    $suffix = if ([OperatingSystem]::IsWindows()) { ".exe" } else { "" }
    & $script:RealGo build -o (Join-Path $fake ("go" + $suffix)) (Join-Path $PSScriptRoot "fakego.go")
    if ($LASTEXITCODE -ne 0) { throw "building the fake go failed" }
    $agentExe = Join-Path $temp ("fakeagent" + $suffix)
    & $script:RealGo build -o $agentExe (Join-Path $PSScriptRoot "fakeagent.go")
    if ($LASTEXITCODE -ne 0) { throw "building the fake agent failed" }
    foreach ($agent in $Agents) {
        Copy-Item $agentExe (Join-Path $fake ($agent + $suffix))
    }
    $runner = Join-Path $pristine ("vloop" + $suffix)
    Push-Location $script:RepoRoot
    try {
        & $script:RealGo build -o $runner (Join-Path $PSScriptRoot "runner.go")
        if ($LASTEXITCODE -ne 0) { throw "building the vloop gate runner failed" }
    } finally {
        Pop-Location
    }
    $git = (Get-Command git -CommandType Application -ErrorAction Stop | Select-Object -First 1).Source
    $env:PATH = $fake
    if ($WithGit) {
        # The fakes come first, so a real agent beside git is never reached.
        $env:PATH = $fake + [IO.Path]::PathSeparator + (Split-Path -Parent $git)
    }
    return [pscustomobject]@{
        Temp = $temp
        Fake = $fake
        Runner = $runner
        Suffix = $suffix
    }
}

function Remove-GateHarness {
    param($H)
    $env:PATH = $script:OriginalPath
    if ($H) { Remove-Item $H.Temp -Recurse -Force -ErrorAction SilentlyContinue }
}

# A fresh case: the running vloop reports $Module, the fake go answers
# @latest with $Latest and -versions with $Versions (the brief's worked
# example by default). Every fake knob is cleared.
function New-GateCase {
    param($H, [string]$Module, [string]$Latest = "v0.14.0", [string]$Versions = "v0.13.0,v0.14.0,v0.15.0-rc.2,v0.15.0-rc.10,v0.15.0-rc.9")
    $script:CaseCount++
    $case = Join-Path $H.Temp ("case-" + $script:CaseCount)
    $homeDir = Join-Path $case "home"
    $gobin = Join-Path $case "gobin"
    New-Item -ItemType Directory -Force $homeDir, $gobin | Out-Null
    $exe = Join-Path $gobin ("vloop" + $H.Suffix)
    Copy-Item $H.Runner $exe

    $env:HOME = $homeDir
    $env:USERPROFILE = $homeDir
    $env:CLAUDE_CONFIG_DIR = Join-Path $homeDir ".claude"
    $env:VLOOP_GATE_MODULE = $Module
    $env:VLOOP_GATE_VERSION = $Module.TrimStart("v")
    $env:VLOOP_GATE_COMMIT = "gate"
    $env:FAKE_GOBIN = $gobin
    $env:FAKE_GOPATH = ""
    $env:FAKE_GO_LATEST = $Latest
    $env:FAKE_GO_VERSIONS = $Versions
    $env:FAKE_GO_LIST_FAIL = ""
    $env:FAKE_GO_VERSIONS_FAIL = ""
    $env:FAKE_GO_ENV_FAIL = ""
    $env:FAKE_GO_INSTALL_FAIL = ""
    $env:FAKE_GO_INSTALL_EXE = ""
    $env:FAKE_GO_LOG = Join-Path $case "go.log"
    $env:FAKE_AGENT_LOG = Join-Path $case "agent.log"
    foreach ($k in @("CLAUDE", "COPILOT")) {
        foreach ($knob in @("LIST", "LIST_FAIL", "ADD_FAIL", "BAD_REFS", "MARKETPLACE_FAIL", "UPDATE_FAIL")) {
            Set-Item -Path ("env:FAKE_" + $k + "_" + $knob) -Value ""
        }
    }
    $env:FAKE_CLAUDE_LIST = "[]"
    $env:FAKE_COPILOT_LIST = "[]"
    return [pscustomobject]@{
        Dir = $case
        Home = $homeDir
        Exe = $exe
        Gobin = $gobin
        GobinShown = [IO.Path]::GetFullPath($gobin).Replace('\', '/')
        AgentLog = $env:FAKE_AGENT_LOG
        ClaudeSettings = Join-Path (Join-Path $homeDir ".claude") "settings.json"
        CopilotSettings = Join-Path (Join-Path $homeDir ".copilot") "settings.json"
    }
}

function Set-GateFile {
    param([string]$Path, [string]$Content)
    New-Item -ItemType Directory -Force (Split-Path -Parent $Path) | Out-Null
    [IO.File]::WriteAllText($Path, ($Content -replace "`r`n", "`n"), $script:Utf8)
}

function Get-GateFile {
    param([string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { return $null }
    return [IO.File]::ReadAllText($Path, $script:Utf8)
}

function Assert-FileBytes {
    param([string]$Path, [string]$Expected, [string]$Message)
    Assert-Gate (Test-Path -LiteralPath $Path) "$Message`n$Path does not exist"
    $actual = [Convert]::ToBase64String([IO.File]::ReadAllBytes($Path))
    $want = [Convert]::ToBase64String($script:Utf8.GetBytes(($Expected -replace "`r`n", "`n")))
    if ($actual -cne $want) {
        throw "$Message`nexpected bytes of: <$Expected>`nactual:            <$(Get-GateFile $Path)>"
    }
}

# Structural equality of two JSON texts: parsed, key order kept.
function Assert-JsonEqual {
    param([string]$Actual, [string]$Expected, [string]$Message)
    $a = ($Actual | ConvertFrom-Json) | ConvertTo-Json -Depth 32 -Compress
    $e = ($Expected | ConvertFrom-Json) | ConvertTo-Json -Depth 32 -Compress
    if ($a -cne $e) { throw "$Message`nexpected: <$e>`nactual:   <$a>" }
}

function Invoke-GateCommand {
    param([string]$Exe, [string[]]$Arguments, [string]$WorkDir = $script:RepoRoot)
    $id = [Guid]::NewGuid().ToString("N")
    $stdout = Join-Path ([IO.Path]::GetTempPath()) ("vloop-gate-out-" + $id)
    $stderr = Join-Path ([IO.Path]::GetTempPath()) ("vloop-gate-err-" + $id)
    Push-Location $WorkDir
    try {
        & $Exe @Arguments 1> $stdout 2> $stderr
        $code = $LASTEXITCODE
    } finally {
        Pop-Location
    }
    $out = if (Test-Path $stdout) { [IO.File]::ReadAllText($stdout, $script:Utf8).Replace("`r`n", "`n").TrimEnd("`n") } else { "" }
    $err = if (Test-Path $stderr) { [IO.File]::ReadAllText($stderr, $script:Utf8).Replace("`r`n", "`n").TrimEnd("`n") } else { "" }
    Remove-Item $stdout, $stderr -Force -ErrorAction SilentlyContinue
    return [pscustomobject]@{ Code = $code; Out = $out; Err = $err }
}

# The agent call log, one "<agent> <args>" per line, joined with LF.
function Get-GateLog {
    param($Case)
    if (-not (Test-Path $Case.AgentLog)) { return "" }
    return [IO.File]::ReadAllText($Case.AgentLog).Replace("`r`n", "`n").TrimEnd("`n")
}

function Assert-Result {
    param($R, [string[]]$Lines, [string]$Message)
    Assert-Equal $R.Code 0 "$Message`: exit code (stderr: $($R.Err))"
    Assert-Equal $R.Out (Join-GateLines $Lines) "$Message`: stdout"
}

function Assert-Log {
    param($Case, [string[]]$Lines, [string]$Message)
    Assert-Equal (Get-GateLog $Case) (Join-GateLines $Lines) "$Message`: agent calls"
}

# The two lines a run prints when neither agent has the vloop plugin.
$script:NoPlugins = @("plugin claude: not installed", "plugin copilot: not installed")
$script:Next = "next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository"
$script:ClaudeUser = '[{"id":"vloop@vloop","version":"0.14.0","scope":"user","enabled":true}]'
$script:CopilotVloop = '[{"name":"vloop","version":"0.14.0","enabled":true}]'

function Assert-Refusal {
    param($R, [int]$Code, [string]$Stderr, [string]$Message)
    Assert-Equal $R.Code $Code "$Message`: exit code (stderr: $($R.Err))"
    Assert-Equal $R.Err $Stderr "$Message`: stderr"
    Assert-Equal $R.Out "" "$Message`: stdout"
}

# The line that tells a run it left the rc channel for the release $V.
function Get-LeavingLine([string]$V) {
    return "vloop $V is a release: vloop self-update follows releases from now on, and vloop self-update --channel rc moves to the next candidate"
}

function Invoke-GateGit {
    param([string]$Dir, [string[]]$Arguments)
    $out = & git -C $Dir @Arguments 2>&1
    if ($LASTEXITCODE -ne 0) { throw "git $($Arguments -join ' ') failed: $out" }
    return (@($out) -join "`n").Trim()
}

# A git repository of the case's own with one commit. Needs -WithGit.
function New-GateRepo {
    param($Case, [string]$Name = "repo", [string]$GoModule = "example.com/app")
    $repo = Join-Path $Case.Dir $Name
    New-Item -ItemType Directory -Force $repo | Out-Null
    Invoke-GateGit $repo @("init", "-q", "-b", "main") | Out-Null
    Invoke-GateGit $repo @("config", "user.name", "gate") | Out-Null
    Invoke-GateGit $repo @("config", "user.email", "gate@example.com") | Out-Null
    Set-GateFile (Join-Path $repo "go.mod") "module $GoModule`n`ngo 1.22`n"
    Invoke-GateGit $repo @("add", "-A") | Out-Null
    Invoke-GateGit $repo @("commit", "-q", "-m", "Initial") | Out-Null
    return $repo
}

# The named row of vloop doctor --json, run in $Repo.
function Get-DoctorRow {
    param($Case, [string]$Repo, [string]$Name)
    $r = Invoke-GateCommand $Case.Exe @("doctor", "--json") $Repo
    $doc = $r.Out | ConvertFrom-Json
    $row = @($doc.checks | Where-Object { $_.name -ceq $Name })
    Assert-Equal $row.Count 1 "doctor has one $Name row ($($r.Out) $($r.Err))"
    return $row[0]
}
