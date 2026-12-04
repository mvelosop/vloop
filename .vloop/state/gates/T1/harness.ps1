# Shared harness for the B50 gates. It builds a vloop whose module version,
# version and commit each case names, and stub tools; a case is a fresh git
# repository, a fresh home and a PATH that holds only the stubs the case wants.
# Nothing is written inside this repository, and no real agent can start.
$ErrorActionPreference = "Stop"
$script:RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "../../../..")).Path
$script:Utf8 = New-Object System.Text.UTF8Encoding $false
$script:CaseCount = 0
$script:Symbols = @{ "pass" = "✓"; "warning" = "!"; "problem" = "✗"; "n/a" = "-" }

$script:Check = "[[check]]`nname = `"all`"`npaths = [`"**`"]`nrun = `"true`"`n"
$script:OnClaude = "shell = `"pwsh`"`n`n" + $script:Check
$script:WorkOnCopilot = "shell = `"pwsh`"`n`n[agent]`nwork = `"copilot`"`n`n" + $script:Check
$script:AllOnCopilot = "shell = `"pwsh`"`n`n[agent]`nplan = `"copilot`"`ngate-review = `"copilot`"`nwork = `"copilot`"`nreview = `"copilot`"`nverify = `"copilot`"`nreview-brief = `"copilot`"`n`n" + $script:Check

function Assert-Gate {
    param([bool]$Condition, [string]$Message)
    if (-not $Condition) { throw $Message }
}

function Assert-Equal {
    param($Actual, $Expected, [string]$Message)
    if ($Actual -cne $Expected) { throw "$Message`nexpected: <$Expected>`nactual:   <$Actual>" }
}

function Set-GateFile {
    param([string]$Path, [string]$Content)
    New-Item -ItemType Directory -Force (Split-Path -Parent $Path) | Out-Null
    [IO.File]::WriteAllText($Path, $Content.Replace("`r`n", "`n"), $script:Utf8)
}

function New-GateHarness {
    $temp = Join-Path ([IO.Path]::GetTempPath()) ("vloop-gate-" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Force $temp | Out-Null
    $suffix = if ($IsWindows) { ".exe" } else { "" }
    $h = [pscustomobject]@{
        Temp = $temp; Suffix = $suffix; Path = $env:PATH
        Vloop = Join-Path $temp ("vloop" + $suffix); Fake = Join-Path $temp ("fake" + $suffix)
    }
    $git = (Get-Command git -CommandType Application -ErrorAction Stop | Select-Object -First 1).Source
    Push-Location $script:RepoRoot
    try {
        go build -o $h.Vloop (Join-Path $PSScriptRoot "runner.go")
        if ($LASTEXITCODE -ne 0) { throw "building the gate's vloop failed" }
        go build -o $h.Fake (Join-Path $PSScriptRoot "fake.go")
        if ($LASTEXITCODE -ne 0) { throw "building the stub tools failed" }
    } finally {
        Pop-Location
    }
    # Nothing of the machine's vloop, git, GitHub or agent settings reaches a case.
    foreach ($v in @(Get-ChildItem env: | Where-Object { $_.Name -match '^(VLOOP_|GIT_|COPILOT_|CLAUDE)' })) {
        Remove-Item -LiteralPath ("env:" + $v.Name)
    }
    foreach ($k in @("GH_TOKEN", "GITHUB_TOKEN")) { Remove-Item -LiteralPath "env:$k" -ErrorAction SilentlyContinue }
    $env:VLOOP_COPILOT_API_URL = "http://127.0.0.1:9"
    $env:VLOOP_GITHUB_API_URL = "http://127.0.0.1:9"
    $env:GIT_CONFIG_NOSYSTEM = "1"
    $env:FAKE_REAL_GIT = $git
    return $h
}

function Remove-GateHarness {
    param($H)
    if ($H) {
        $env:PATH = $H.Path
        Remove-Item $H.Temp -Recurse -Force -ErrorAction SilentlyContinue
    }
}

function Invoke-Tool {
    param([string]$Exe, [string[]]$Arguments, [string]$WorkDir)
    $psi = New-Object System.Diagnostics.ProcessStartInfo $Exe
    foreach ($a in $Arguments) { $psi.ArgumentList.Add($a) }
    $psi.WorkingDirectory = $WorkDir
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = $script:Utf8
    $psi.StandardErrorEncoding = $script:Utf8
    # The directory a shell would report, not the one this gate runs in.
    $psi.Environment["PWD"] = $WorkDir
    $p = [System.Diagnostics.Process]::Start($psi)
    $err = $p.StandardError.ReadToEndAsync()
    $out = $p.StandardOutput.ReadToEnd()
    $p.WaitForExit()
    return [pscustomobject]@{
        Code = $p.ExitCode
        Out = $out.Replace("`r`n", "`n").TrimEnd("`n")
        Err = $err.Result.Replace("`r`n", "`n").TrimEnd("`n")
    }
}

# A fresh case. -Claude and -Copilot are what the agent's plugin list prints,
# $null when that agent is not on PATH; {repo} in them is the case's
# repository and {other} another folder. -Config is .vloop/config.toml.
function New-GateCase {
    param($H, [string]$Module = "", [string]$Version = "0.1.0", [string]$Commit = "c010",
        $Claude = "[]", $Copilot = $null, [string]$ClaudeFail = "", [string]$CopilotFail = "",
        [string]$Config = $script:OnClaude)
    $script:CaseCount++
    $dir = Join-Path $H.Temp ("case-" + $script:CaseCount)
    $bin = Join-Path $dir "bin"
    $homeDir = Join-Path $dir "home"
    $repo = Join-Path $dir "repo"
    $other = Join-Path $dir "other"
    New-Item -ItemType Directory -Force $bin, $homeDir, $repo, $other | Out-Null
    $tools = @("git")
    if ($null -ne $Claude) { $tools += "claude" }
    if ($null -ne $Copilot) { $tools += "copilot" }
    foreach ($t in $tools) { Copy-Item $H.Fake (Join-Path $bin ($t + $H.Suffix)) }
    $env:PATH = $bin
    $env:HOME = $homeDir
    $env:USERPROFILE = $homeDir
    $env:GIT_CONFIG_GLOBAL = Join-Path $homeDir "gitconfig"
    Set-GateFile $env:GIT_CONFIG_GLOBAL "[user]`n`tname = gate`n`temail = gate@example.com`n"
    $env:VLOOP_GATE_MODULE = $Module
    $env:VLOOP_GATE_VERSION = $Version
    $env:VLOOP_GATE_COMMIT = $Commit
    $git = Join-Path $bin ("git" + $H.Suffix)
    foreach ($a in @(@("init", "-q", "-b", "main"), @("commit", "-q", "--allow-empty", "-m", "base"))) {
        $r = Invoke-Tool $git $a $repo
        Assert-Equal $r.Code 0 "git $($a -join ' '): $($r.Err)"
    }
    # As the agents record it: the resolved path.
    $real = (Invoke-Tool $git @("rev-parse", "--show-toplevel") $repo).Out
    $env:FAKE_AGENT_LOG = Join-Path $dir "agent.log"
    $env:FAKE_CLAUDE_LIST = ([string]$Claude).Replace("{repo}", $real).Replace("{other}", $other.Replace("\", "/"))
    $env:FAKE_COPILOT_LIST = [string]$Copilot
    $env:FAKE_CLAUDE_LIST_FAIL = $ClaudeFail
    $env:FAKE_COPILOT_LIST_FAIL = $CopilotFail
    if ($Config) { Set-GateFile (Join-Path $repo ".vloop/config.toml") $Config }
    return [pscustomobject]@{ Vloop = $H.Vloop; Repo = $repo; Log = $env:FAKE_AGENT_LOG }
}

function Invoke-Vloop {
    param($Case, [string[]]$Arguments)
    return Invoke-Tool $Case.Vloop $Arguments $Case.Repo
}

function Get-AgentCalls {
    param($Case)
    if (-not (Test-Path -LiteralPath $Case.Log)) { return @() }
    return @([IO.File]::ReadAllLines($Case.Log))
}

# vloop doctor, as text and as --json. Lines is the rows as the text form
# prints them, built from the JSON; the two forms must say the same.
function Get-Doctor {
    param($Case, [string]$What)
    $text = Invoke-Vloop $Case @("doctor")
    $json = Invoke-Vloop $Case @("doctor", "--json")
    Assert-Equal $json.Code $text.Code "$What`: exit codes of doctor and doctor --json"
    $doc = $json.Out | ConvertFrom-Json
    $lines = @($doc.checks | ForEach-Object {
            $l = $script:Symbols[$_.result] + " " + $_.name
            if ($_.message) { $l += " " + $_.message }
            $l
        })
    $shown = @($text.Out -split "`n")
    Assert-Equal (($shown | Select-Object -SkipLast 1) -join "`n") ($lines -join "`n") "$What`: doctor's rows as text (actual) and as --json (expected)"
    return [pscustomobject]@{
        Code = $text.Code; Names = @($doc.checks | ForEach-Object { $_.name }); Lines = $lines; Summary = $shown[-1]; Text = $text.Out
    }
}

# The one row named $Name is exactly $Line.
function Assert-Row {
    param($Doctor, [string]$Name, [string]$Line, [string]$What)
    $at = @(0..($Doctor.Names.Count - 1) | Where-Object { $Doctor.Names[$_] -ceq $Name })
    Assert-Equal $at.Count 1 "$What`: number of $Name rows in`n$($Doctor.Text)`n"
    Assert-Equal $Doctor.Lines[$at[0]] $Line "$What`: the $Name row"
}

function Assert-NoRow {
    param($Doctor, [string]$Name, [string]$What)
    Assert-Gate ($Doctor.Names -cnotcontains $Name) "$What`: there is a $Name row in`n$($Doctor.Text)"
}
