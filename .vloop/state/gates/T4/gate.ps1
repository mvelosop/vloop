# T4 - C1: publish moves the stable branch. The release tool runs in a
# temporary clone whose origin is a local bare repository, with a fake gh and
# go in front of PATH. Where stable is on origin is asserted after every run.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")

$temp = Join-Path ([IO.Path]::GetTempPath()) ("vloop-gate-" + [Guid]::NewGuid().ToString("N"))
$suffix = if ([OperatingSystem]::IsWindows()) { ".exe" } else { "" }
$origin = Join-Path $temp "origin.git"
$repo = Join-Path $temp "repo"
$other = Join-Path $temp "other"

function Get-Stable { return (Invoke-GateGit $origin @("for-each-ref", "--format=%(objectname)", "refs/heads/stable")) }
function Add-Commit([string]$Subject, [string]$Version) {
    if ($Version) { Set-GateFile (Join-Path $repo "plugin/.claude-plugin/plugin.json") "{`n  `"name`": `"vloop`",`n  `"version`": `"$Version`"`n}`n" }
    else { Set-GateFile (Join-Path $repo "work.txt") "$Subject`n" }
    Invoke-GateGit $repo @("add", "-A") | Out-Null
    Invoke-GateGit $repo @("commit", "-q", "-m", $Subject) | Out-Null
    Invoke-GateGit $repo @("push", "-q", "origin", "main") | Out-Null
    return (Invoke-GateGit $repo @("rev-parse", "HEAD"))
}
function Publish([string[]]$Arguments) { return (Invoke-GateCommand $tool (@("publish") + $Arguments) $repo) }

# A run that succeeds: the stable line right before today's three last lines,
# and no other line about stable.
function Assert-Published($R, [string]$Version, [string]$StableLine, [string]$Message) {
    Assert-Equal $R.Code 0 "$Message`: exit code ($($R.Err))"
    Assert-Equal $R.Err "" "$Message`: stderr"
    $lines = @($R.Out -split "`n")
    Assert-Gate ($lines.Count -ge 4) "$Message`: output <$($R.Out)>"
    Assert-Equal (Join-GateLines $lines[-4..-1]) (Join-GateLines @(
            $StableLine,
            "published ${Version}: https://github.example/releases/tag/$Version",
            "install: go install github.com/mvelosop/vloop/cmd/vloop@$Version",
            "then: vloop self-update, and vloop upgrade in each repository")) "$Message`: the last lines"
    Assert-Equal @($lines | Where-Object { $_.StartsWith("stable:") }).Count 1 "$Message`: one stable line in <$($R.Out)>"
}
function Assert-Failed($R, [string]$Stderr, [string]$Message) {
    Assert-Equal $R.Code 1 "$Message`: exit code ($($R.Out))"
    if ($Stderr) { Assert-Equal $R.Err $Stderr "$Message`: stderr" }
    Assert-Gate ($R.Err.StartsWith("release: ") -and -not $R.Err.Contains("`n")) "$Message`: stderr is one release: line, got <$($R.Err)>"
    Assert-Gate (-not $R.Out.Contains("published ")) "$Message`: says published: <$($R.Out)>"
}
function Assert-Stable([string]$Want, [string]$Message) { Assert-Equal (Get-Stable) $Want "$Message`: where stable is on origin" }

try {
    $bin = Join-Path $temp "bin"
    $fakes = Join-Path $temp "fakes"
    New-Item -ItemType Directory -Force $bin, $fakes | Out-Null
    $tool = Join-Path $bin ("release" + $suffix)
    Push-Location $script:RepoRoot
    try {
        & $script:RealGo build -o $tool ./tools/release
        Assert-Equal $LASTEXITCODE 0 "building tools/release"
        & $script:RealGo build -o (Join-Path $fakes ("gh" + $suffix)) (Join-Path $PSScriptRoot "fake.go")
        Assert-Equal $LASTEXITCODE 0 "building the fakes"
    } finally { Pop-Location }
    Copy-Item (Join-Path $fakes ("gh" + $suffix)) (Join-Path $fakes ("go" + $suffix))
    $env:PATH = $fakes + [IO.Path]::PathSeparator + $script:OriginalPath
    $env:FAKE_DIR = $temp
    $env:FAKE_INSTALL_FAIL = ""
    $env:GIT_CONFIG_NOSYSTEM = "1"
    $env:GIT_CONFIG_GLOBAL = Join-Path $temp "gitconfig"
    Set-GateFile $env:GIT_CONFIG_GLOBAL "[user]`n`tname = gate`n`temail = gate@example.com`n[core]`n`tautocrlf = false`n"

    Invoke-GateGit $temp @("init", "-q", "--bare", "-b", "main", $origin) | Out-Null
    Invoke-GateGit $temp @("init", "-q", "-b", "main", $repo) | Out-Null
    Invoke-GateGit $repo @("remote", "add", "origin", $origin) | Out-Null
    Set-GateFile (Join-Path $repo "go.mod") "module github.com/mvelosop/vloop`n`ngo 1.22`n"
    $first = Add-Commit "Initial" "0.1.0"
    $rc1 = Add-Commit "Release v0.2.0-rc.1 (#1)" "0.2.0-rc.1"
    $work = Add-Commit "Work (#2)" ""
    $r2 = Add-Commit "Release v0.2.0 (#3)" "0.2.0"
    $null = Add-Commit "Later work (#4)" ""

    # A candidate: stable neither read nor written.
    $r = Publish @("v0.2.0-rc.1", "--dry-run")
    Assert-Equal $r.Code 0 "dry run, candidate: exit code ($($r.Err))"
    $lines = @($r.Out -split "`n")
    Assert-Gate ($lines[-3].StartsWith("install: would go install ")) "dry run, candidate: the install line comes before, in <$($r.Out)>"
    Assert-Equal (Join-GateLines $lines[-2..-1]) "stable: not moved, v0.2.0-rc.1 is a candidate`ndry run: nothing written" "dry run, candidate"
    $r = Publish @("v0.2.0-rc.1")
    Assert-Published $r "v0.2.0-rc.1" "stable: not moved, v0.2.0-rc.1 is a candidate" "a candidate"
    Assert-Stable "" "a candidate, no stable on origin"

    # A release: the dry run writes nothing.
    $r = Publish @("v0.2.0", "--dry-run")
    Assert-Equal $r.Code 0 "dry run, release: exit code ($($r.Err))"
    $lines = @($r.Out -split "`n")
    Assert-Gate ($lines[-3].StartsWith("install: would go install ")) "dry run, release: the install line comes before, in <$($r.Out)>"
    Assert-Equal (Join-GateLines $lines[-2..-1]) "stable: would move to v0.2.0`ndry run: nothing written" "dry run, release"
    Assert-Stable "" "dry run, release"

    # A release that does not install never reaches stable.
    $env:FAKE_INSTALL_FAIL = "install broke"
    $r = Publish @("v0.2.0")
    Assert-Failed $r "" "the install fails"
    Assert-Stable "" "the install fails"
    $env:FAKE_INSTALL_FAIL = ""

    # Absent, then the same commit.
    $r = Publish @("v0.2.0")
    Assert-Published $r "v0.2.0" "stable: created at v0.2.0" "the first release"
    Assert-Stable $r2 "the first release: the release commit, not main's head"
    $r = Publish @("v0.2.0")
    Assert-Published $r "v0.2.0" "stable: already done" "the first release again"
    Assert-Stable $r2 "the first release again"

    # A candidate after a release leaves stable at the release.
    $null = Add-Commit "Release v0.3.0-rc.1 (#5)" "0.3.0-rc.1"
    $r = Publish @("v0.3.0-rc.1")
    Assert-Published $r "v0.3.0-rc.1" "stable: not moved, v0.3.0-rc.1 is a candidate" "a candidate after a release"
    Assert-Stable $r2 "a candidate after a release"

    # An ancestor: the push origin refuses fails, and publishing again finishes.
    $r3 = Add-Commit "Release v0.3.0 (#6)" "0.3.0"
    Invoke-GateGit $origin @("config", "receive.hideRefs", "refs/heads/stable") | Out-Null
    $r = Publish @("v0.3.0")
    Assert-Failed $r "" "the push fails"
    Assert-Stable $r2 "the push fails"
    Invoke-GateGit $origin @("config", "--unset", "receive.hideRefs") | Out-Null
    $r = Publish @("v0.3.0")
    Assert-Published $r "v0.3.0" "stable: moved to v0.3.0" "the next release"
    Assert-Stable $r3 "the next release"

    # A descendant: the older release published again.
    $r = Publish @("v0.2.0")
    Assert-Published $r "v0.2.0" "stable: kept, it is already past v0.2.0" "an older release again"
    Assert-Stable $r3 "an older release again"

    # Outside main, on a commit only origin has: refused, stable unmoved.
    Invoke-GateGit $temp @("clone", "-q", $origin, $other) | Out-Null
    Invoke-GateGit $other @("checkout", "-q", "-b", "side", $r3) | Out-Null
    Invoke-GateGit $other @("commit", "-q", "--allow-empty", "-m", "Aside") | Out-Null
    $aside = Invoke-GateGit $other @("rev-parse", "HEAD")
    Invoke-GateGit $other @("push", "-q", "origin", "side:refs/heads/stable") | Out-Null
    Assert-Stable $aside "the fixture"
    $r4 = Add-Commit "Release v0.4.0 (#7)" "0.4.0"
    $refusal = "release: stable is not an ancestor of v0.4.0 — move it by hand, then publish again"
    $r = Publish @("v0.4.0")
    Assert-Failed $r $refusal "stable outside main"
    Assert-Stable $aside "stable outside main"

    # A candidate does not look at it.
    $null = Add-Commit "Release v0.5.0-rc.1 (#8)" "0.5.0-rc.1"
    $r = Publish @("v0.5.0-rc.1")
    Assert-Published $r "v0.5.0-rc.1" "stable: not moved, v0.5.0-rc.1 is a candidate" "a candidate, stable outside main"
    Assert-Stable $aside "a candidate, stable outside main"

    # Moved by hand, then published again.
    Invoke-GateGit $origin @("update-ref", "refs/heads/stable", $r3) | Out-Null
    $r = Publish @("v0.4.0")
    Assert-Published $r "v0.4.0" "stable: moved to v0.4.0" "published again after the hand move"
    Assert-Stable $r4 "published again after the hand move"
} finally {
    $env:PATH = $script:OriginalPath
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
