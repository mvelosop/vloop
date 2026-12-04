# T2 - C3: the rc channel in self-update. The fake go answers the two lookups;
# the fake agents have no vloop plugin unless a case says so.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")

function Get-InstallLines($Case, [string]$From, [string]$To) {
    return @("installing vloop $To (from $From)…", "installed vloop $To at $($Case.GobinShown)")
}
function Get-GoInstall($Case) {
    if (-not (Test-Path $env:FAKE_GO_LOG)) { return "" }
    return [IO.File]::ReadAllText($env:FAKE_GO_LOG).Trim()
}
$withRelease = "v0.13.0,v0.14.0,v0.15.0-rc.2,v0.15.0-rc.10,v0.15.0,v0.15.0-rc.9"

$h = New-GateHarness
try {
    # --- the worked example, line by line ---
    $c = New-GateCase $h -Module "v0.14.0"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r (@("vloop v0.14.0 is up to date (latest release v0.14.0)") + $script:NoPlugins) "a release, plain"

    $c = New-GateCase $h -Module "v0.14.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "rc", "--check")
    Assert-Result $r @("current  v0.14.0", "latest   v0.15.0-rc.10 (rc channel) — vloop self-update --channel rc installs it") "a release, --channel rc --check"
    Assert-Equal (Get-GoInstall $c) "" "--check installs nothing"
    Assert-Log $c @("") "--check runs no agent command"

    $c = New-GateCase $h -Module "v0.14.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "rc")
    Assert-Result $r ((Get-InstallLines $c "v0.14.0" "v0.15.0-rc.10") + $script:NoPlugins + @($script:Next)) "a release, --channel rc"
    Assert-Equal (Get-GoInstall $c) "install github.com/mvelosop/vloop/cmd/vloop@v0.15.0-rc.10" "a release, --channel rc: go install"

    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--check")
    Assert-Result $r @("current  v0.15.0-rc.9", "latest   v0.15.0-rc.10 (rc channel) — vloop self-update installs it") "a candidate, --check"

    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.9" "v0.15.0-rc.10") + $script:NoPlugins + @($script:Next)) "a candidate, plain"
    Assert-Equal (Get-GoInstall $c) "install github.com/mvelosop/vloop/cmd/vloop@v0.15.0-rc.10" "a candidate, plain: go install"

    $c = New-GateCase $h -Module "v0.15.0-rc.10"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r (@("vloop v0.15.0-rc.10 is up to date (newest on the rc channel: v0.15.0-rc.10)") + $script:NoPlugins) "the newest candidate, plain"

    $c = New-GateCase $h -Module "v0.15.0-rc.10" -Versions $withRelease
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.10" "v0.15.0") + @(Get-LeavingLine "v0.15.0") + $script:NoPlugins + @($script:Next)) "the release ends the cycle"

    $c = New-GateCase $h -Module "v0.15.0" -Versions $withRelease
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "rc")
    Assert-Result $r (@("vloop v0.15.0 is up to date (newest on the rc channel: v0.15.0)", (Get-LeavingLine "v0.15.0")) + $script:NoPlugins) "a release, --channel rc, nothing newer"

    $c = New-GateCase $h -Module "v0.15.0-rc.10"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "stable", "--check")
    Assert-Result $r @("current  v0.15.0-rc.10", "latest   v0.14.0 — vloop self-update --channel stable installs it") "a candidate, --channel stable --check"

    $c = New-GateCase $h -Module "v0.15.0-rc.10"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "stable")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.10" "v0.14.0") + $script:NoPlugins + @($script:Next)) "a candidate, --channel stable goes back"
    Assert-Equal (Get-GoInstall $c) "install github.com/mvelosop/vloop/cmd/vloop@v0.14.0" "--channel stable: go install"

    $c = New-GateCase $h -Module "v0.15.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "stable")
    Assert-Result $r (@("vloop v0.15.0 is up to date (latest release v0.14.0)") + $script:NoPlugins) "a release never goes back"

    $c = New-GateCase $h -Module "v0.14.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "rc", "--check", "--json")
    Assert-Equal $r.Code 0 "--json: exit code ($($r.Err))"
    Assert-JsonEqual $r.Out '{"schema":"self-update/v1","current":"v0.14.0","target":"v0.15.0-rc.10","channel":"rc","newer":true,"installed":false,"dir":"","plugins":[]}' "--channel rc --check --json"

    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $env:FAKE_GO_VERSIONS_FAIL = "proxy down"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Refusal $r 1 "vloop: cannot find the newest version: proxy down" "the versions lookup fails"
    Assert-Equal (Get-GoInstall $c) "" "a failed lookup installs nothing"

    # --- the usage errors: before any lookup, after the checkout refusal ---
    foreach ($case in @(
            @(@("--channel", "beta"), "vloop: --channel beta is not stable or rc"),
            @(@("--channel="), "vloop: --channel  is not stable or rc"),
            @(@("--channel", "RC"), "vloop: --channel RC is not stable or rc"),
            @(@("--channel", "rc", "--version", "v0.14.0"), "vloop: --channel and --version cannot be used together"),
            @(@("--channel", "stable", "--version", "v0.14.0", "--check"), "vloop: --channel and --version cannot be used together"))) {
        $c = New-GateCase $h -Module "v0.14.0"
        $env:FAKE_GO_LIST_FAIL = "looked up too early"
        $env:FAKE_GO_VERSIONS_FAIL = "looked up too early"
        $r = Invoke-GateCommand $c.Exe (@("self-update") + $case[0])
        Assert-Refusal $r 2 $case[1] "usage: $($case[0] -join ' ')"
    }
    $c = New-GateCase $h -Module ""
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "beta")
    Assert-Refusal $r 1 "vloop: this vloop was built from a checkout, not installed from a release — build it again from the checkout, or go install github.com/mvelosop/vloop/cmd/vloop@latest" "the checkout refusal comes first"

    # --- the rest of the channel table ---
    $c = New-GateCase $h -Module "v0.13.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--check")
    Assert-Result $r @("current  v0.13.0", "latest   v0.14.0 — vloop self-update installs it") "an older release, --check: stable, as today"

    $c = New-GateCase $h -Module "v0.13.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "stable", "--check")
    Assert-Result $r @("current  v0.13.0", "latest   v0.14.0 — vloop self-update --channel stable installs it") "an older release, --channel stable --check"

    $c = New-GateCase $h -Module "v0.14.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "stable", "--check")
    Assert-Result $r @("current  v0.14.0", "latest   v0.14.0 — up to date") "the latest release, --channel stable --check"

    $c = New-GateCase $h -Module "v0.15.0-rc.10"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "rc", "--check")
    Assert-Result $r @("current  v0.15.0-rc.10", "latest   v0.15.0-rc.10 (rc channel) — up to date") "the newest candidate, --check"

    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "rc")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.9" "v0.15.0-rc.10") + $script:NoPlugins + @($script:Next)) "a candidate, --channel rc"

    # A proxy that lags behind a running candidate does not take it back.
    $c = New-GateCase $h -Module "v0.15.0-rc.11"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r (@("vloop v0.15.0-rc.11 is up to date (newest on the rc channel: v0.15.0-rc.10)") + $script:NoPlugins) "a candidate ahead of the list"

    # The release is newer than the candidate: --channel stable moves forward,
    # and nothing says it left the channel, since that was asked.
    $c = New-GateCase $h -Module "v0.15.0-rc.10" -Latest "v0.15.0" -Versions $withRelease
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "stable")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.10" "v0.15.0") + $script:NoPlugins + @($script:Next)) "a candidate, --channel stable, forward"

    # A beta is a candidate too.
    $c = New-GateCase $h -Module "v0.15.0-beta.1"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--check")
    Assert-Result $r @("current  v0.15.0-beta.1", "latest   v0.15.0-rc.10 (rc channel) — vloop self-update installs it") "a beta is on the rc channel"

    # Neither a pseudo-version nor a + suffix is a release or a candidate.
    $c = New-GateCase $h -Module "v0.15.0-rc.9" -Versions "v0.14.0,v0.15.0-rc.10,v0.15.0-rc.10.0.20261204094055-abcdef123456,v0.15.1-0.20261204094055-abcdef123456,v2.0.0+incompatible"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--check")
    Assert-Result $r @("current  v0.15.0-rc.9", "latest   v0.15.0-rc.10 (rc channel) — vloop self-update installs it") "pseudo-versions and + suffixes are not chosen"

    foreach ($none in @("", "v0.15.1-0.20261204094055-abcdef123456")) {
        $c = New-GateCase $h -Module "v0.15.0-rc.9" -Versions $none
        $r = Invoke-GateCommand $c.Exe @("self-update")
        Assert-Refusal $r 1 "vloop: cannot find the newest version: go list returned no versions" "a list with no release or candidate <$none>"
    }

    # The stable channel's lookup is today's, with today's failure.
    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $env:FAKE_GO_LIST_FAIL = "proxy down"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--channel", "stable")
    Assert-Refusal $r 1 "vloop: cannot find the latest release: first line" "the latest lookup fails"

    # --version keeps what it does and prints, and has no channel.
    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--version", "v0.14.0")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.9" "v0.14.0") + $script:NoPlugins + @($script:Next)) "--version from a candidate"
    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--version", "v0.15.0-rc.10", "--check")
    Assert-Result $r @("current  v0.15.0-rc.9", "target   v0.15.0-rc.10 — vloop self-update --version v0.15.0-rc.10 installs it") "--version --check"

    # --- the plugins follow (B48), the leaving line before them ---
    $pinned = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.15.0-rc.9"}}}}'
    $c = New-GateCase $h -Module "v0.15.0-rc.9"
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Set-GateFile $c.ClaudeSettings $pinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.9" "v0.15.0-rc.10") + @("plugin claude: marketplace pinned to v0.15.0-rc.10 (was v0.15.0-rc.9)", "plugin claude (user): updated", "plugin copilot: not installed", $script:Next)) "the plugin follows the candidate"
    Assert-FileBytes $c.ClaudeSettings $pinned.Replace("rc.9", "rc.10") "the plugin follows the candidate: settings"

    $c = New-GateCase $h -Module "v0.15.0-rc.9" -Versions $withRelease
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Set-GateFile $c.ClaudeSettings $pinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((Get-InstallLines $c "v0.15.0-rc.9" "v0.15.0") + @((Get-LeavingLine "v0.15.0"), "plugin claude: marketplace pinned to v0.15.0 (was v0.15.0-rc.9)", "plugin claude (user): updated", "plugin copilot: not installed", $script:Next)) "the leaving line comes before the plugin lines"

    # --- --json: channel after target, every document valid ---
    $none = '"plugins":[{"agent":"claude","result":"not installed","message":"","ref":""},{"agent":"copilot","result":"not installed","message":"","ref":""}]'
    $docs = @(
        @("v0.14.0", @("--check"), '{"schema":"self-update/v1","current":"v0.14.0","target":"v0.14.0","channel":"stable","newer":false,"installed":false,"dir":"","plugins":[]}'),
        @("v0.15.0-rc.9", @("--check"), '{"schema":"self-update/v1","current":"v0.15.0-rc.9","target":"v0.15.0-rc.10","channel":"rc","newer":true,"installed":false,"dir":"","plugins":[]}'),
        @("v0.15.0-rc.9", @("--check", "--version", "v0.15.0-rc.10"), '{"schema":"self-update/v1","current":"v0.15.0-rc.9","target":"v0.15.0-rc.10","channel":"","newer":true,"installed":false,"dir":"","plugins":[]}'),
        @("v0.15.0-rc.9", @("--channel", "stable"), '{"schema":"self-update/v1","current":"v0.15.0-rc.9","target":"v0.14.0","channel":"stable","newer":false,"installed":true,"dir":"<DIR>",<NONE>}')
    )
    $file = Join-Path $h.Temp "doc.json"
    foreach ($d in $docs) {
        $c = New-GateCase $h -Module $d[0]
        $r = Invoke-GateCommand $c.Exe (@("self-update", "--json") + $d[1])
        Assert-Equal $r.Code 0 "--json $($d[1] -join ' '): exit code ($($r.Err))"
        Assert-JsonEqual $r.Out $d[2].Replace("<DIR>", $c.GobinShown).Replace("<NONE>", $none) "$($d[0]) --json $($d[1] -join ' ')"
        Set-GateFile $file $r.Out
        $v = Invoke-GateCommand $h.Runner @("schema", "validate", "self-update/v1", $file)
        Assert-Equal $v.Code 0 "the document validates ($($v.Out) $($v.Err))"
    }
    # No leaving line in --json, which stays one document.
    $c = New-GateCase $h -Module "v0.15.0-rc.10" -Versions $withRelease
    $r = Invoke-GateCommand $c.Exe @("self-update", "--json")
    Assert-JsonEqual $r.Out ('{"schema":"self-update/v1","current":"v0.15.0-rc.10","target":"v0.15.0","channel":"rc","newer":true,"installed":true,"dir":"' + $c.GobinShown + '",' + $none + '}') "leaving the channel, --json"

    # The schema: channel is optional, and holds one of three values.
    $old = '{"schema":"self-update/v1","current":"v0.14.0","target":"v0.14.0","newer":false,"installed":false,"dir":"","plugins":[]}'
    foreach ($s in @(@($old, 0), @($old.Replace('"newer"', '"channel":"","newer"'), 0), @($old.Replace('"newer"', '"channel":"beta","newer"'), 1), @($old.Replace('"newer"', '"channel":1,"newer"'), 1))) {
        Set-GateFile $file $s[0]
        $v = Invoke-GateCommand $h.Runner @("schema", "validate", "self-update/v1", $file)
        Assert-Equal $v.Code $s[1] "schema validate of $($s[0]): $($v.Out) $($v.Err)"
    }

    # --- the help, and the command reference generated from it ---
    $r = Invoke-GateCommand $h.Runner @("self-update", "--help")
    $help = ($r.Out -replace '\s+', ' ')
    Assert-Gate ($help.Contains("vloop self-update [--check] [--channel <c>] [--version <v>]")) "--help: the usage line, got <$help>"
    Assert-Gate ($help.Contains("--channel channel follow the channel stable (releases) or rc (candidates too); default: the running vloop's")) "--help: the flag, got <$help>"
    $md = Join-Path $h.Temp "commands.md"
    Push-Location $script:RepoRoot
    try {
        $env:PATH = $script:OriginalPath
        $env:HOME = $script:OriginalHome
        $env:USERPROFILE = $script:OriginalProfile
        & $script:RealGo run ./cmd/gendocs $md
        Assert-Equal $LASTEXITCODE 0 "go run ./cmd/gendocs"
    } finally { Pop-Location }
    Assert-Gate ((Get-GateFile $md).Replace("`r`n", "`n") -ceq (Get-GateFile (Join-Path $script:RepoRoot "docs/guide/commands.md")).Replace("`r`n", "`n")) "docs/guide/commands.md is not what the help text generates"
} finally {
    Remove-GateHarness $h
}
