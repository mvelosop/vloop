# T4 - the close: every earlier gate at once, then the brief's worked example,
# line by line, in the order it is written.
$ErrorActionPreference = "Stop"
$pwsh = (Get-Process -Id $PID).Path
foreach ($t in @("T1", "T2", "T3")) {
    & $pwsh -NoProfile -File (Join-Path $PSScriptRoot "../$t/gate.ps1")
    if ($LASTEXITCODE -ne 0) { throw "the $t gate failed" }
}
. (Join-Path $PSScriptRoot "../T1/harness.ps1")

$user = '{"id":"vloop@vloop","version":"0.1.0","scope":"user","enabled":true}'
$oldUser = $user.Replace("0.1.0", "0.0.9")
$oldHere = '{"id":"vloop@vloop","version":"0.0.9","scope":"project","projectPath":"{repo}","enabled":true}'
$oldThere = $oldHere.Replace("{repo}", "{other}")
$rcHere = $oldHere.Replace("0.0.9", "0.15.0-rc.8")
$copilot = '[{"name":"vloop","marketplace":"vloop","version":"0.1.0","enabled":true,"source":"installed"}]'
$copilotOld = $copilot.Replace("0.1.0", "0.0.9")
$pseudo = "v0.1.1-0.20260101000000-abcdef123456"
$rc = @{ Module = "v0.15.0-rc.8"; Version = "0.15.0-rc.8"; Commit = "unknown" }
$release = @{ Module = "v0.15.0"; Version = "0.15.0"; Commit = "unknown" }

$claudeNone = '! plugin /vloop:operate is not available in your interactive sessions — claude plugin install vloop@vloop --scope project installs it for this repository (after claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.8 if claude does not know the marketplace), or claude --plugin-dir "$(vloop plugin path)" for one session; if that installs another version than 0.15.0-rc.8, run vloop self-update here'
$copilotNone = '! copilot plugin /vloop:operate is not available in your copilot sessions — trusting this folder in copilot installs it when .claude/settings.json declares it (vloop init writes the declaration), or copilot plugin install vloop@vloop (after copilot plugin marketplace add mvelosop/vloop#v0.15.0-rc.8), or copilot --plugin-dir "$(vloop plugin path)" for one session; if that installs another version than 0.15.0-rc.8, run vloop self-update here'
function Get-AtRelease([string]$Text) { return $Text.Replace("mvelosop/vloop@v0.15.0-rc.8", "mvelosop/vloop@stable").Replace("mvelosop/vloop#v0.15.0-rc.8", "mvelosop/vloop#stable").Replace("than 0.15.0-rc.8", "than 0.15.0") }
function Get-AtNeither([string]$Text) { return (Get-AtRelease $Text).Replace("; if that installs another version than 0.15.0, run vloop self-update here", "") }

$h = New-GateHarness
try {
    # the case, then its rows ("name" => the line; $null => no such row)
    $example = @(
        @(@{ Module = "v0.1.0"; Claude = "[$user]" }, @{ "vloop" = "✓ vloop 0.1.0"; "plugin" = "✓ plugin 0.1.0 (user)" }),
        @(($rc + @{ Claude = "[$rcHere]" }), @{ "vloop" = "✓ vloop 0.15.0-rc.8"; "plugin" = "✓ plugin 0.15.0-rc.8 (project)" }),
        @(@{ Claude = "[$user]" }, @{ "vloop" = "✓ vloop 0.1.0 (commit c010)" }),
        @(@{ Module = $pseudo; Commit = "unknown"; Claude = "[$user]" }, @{ "vloop" = "✓ vloop 0.1.0 (module $pseudo)" }),
        @(@{ Commit = ""; Claude = "[$user]" }, @{ "vloop" = "✓ vloop 0.1.0 (commit unknown)" }),
        @(@{ Claude = "[$oldHere,$user]" }, @{ "plugin" = "! plugin the vloop plugin is 0.0.9 but this binary is 0.1.0 — vloop run is unaffected; vloop self-update updates the binary and the plugin" }),
        @(@{ Claude = "[$user,$oldHere]" }, @{ "plugin" = "✓ plugin 0.1.0 (user)" }),
        @(@{ Claude = "[$oldThere,$user]" }, @{ "plugin" = "✓ plugin 0.1.0 (user)" }),
        @(@{ Claude = "[$user]"; Copilot = $copilot; Config = $script:WorkOnCopilot }, @{ "copilot plugin" = "✓ copilot plugin 0.1.0" }),
        @(@{ Claude = "[$user]"; Copilot = $copilotOld }, @{ "copilot plugin" = "- copilot plugin 0.0.9 · no session in use runs on copilot" }),
        @(@{ Claude = "[$user]"; Copilot = "[]" }, @{ "copilot plugin" = $null }),
        @(@{ Claude = "[$user]"; Copilot = "[]"; CopilotFail = "boom" }, @{ "copilot plugin" = $null }),
        @(@{ Claude = "[$user]"; Copilot = $copilot; Config = "language = `n" }, @{ "copilot plugin" = $null }),
        @(@{ Claude = "[$oldUser]"; Copilot = $copilot; Config = $script:AllOnCopilot }, @{ "plugin" = "- plugin 0.0.9 (user) · no session in use runs on claude" }),
        @(@{ Claude = "[]"; Copilot = $copilot; Config = $script:AllOnCopilot }, @{ "plugin" = "- plugin no session in use runs on claude" }),
        @(($rc + @{ Claude = "[]" }), @{ "plugin" = $claudeNone }),
        @(($rc + @{ Copilot = "[]"; Config = $script:WorkOnCopilot }), @{ "copilot plugin" = $copilotNone }),
        @(($release + @{ Claude = "[]" }), @{ "plugin" = (Get-AtRelease $claudeNone) }),
        @(($release + @{ Copilot = "[]"; Config = $script:WorkOnCopilot }), @{ "copilot plugin" = (Get-AtRelease $copilotNone) }),
        @(@{ Claude = "[]" }, @{ "plugin" = (Get-AtNeither $claudeNone) }),
        @(@{ Copilot = "[]"; Config = $script:WorkOnCopilot }, @{ "copilot plugin" = (Get-AtNeither $copilotNone) })
    )
    $n = 0
    foreach ($e in $example) {
        $n++
        $case = $e[0]
        $d = Get-Doctor (New-GateCase $h @case) "worked example, case $n"
        Assert-Equal $d.Names[0] "vloop" "worked example, case $n`: the first row"
        foreach ($name in $e[1].Keys) {
            if ($null -eq $e[1][$name]) { Assert-NoRow $d $name "worked example, case $n" }
            else { Assert-Row $d $name $e[1][$name] "worked example, case $n" }
        }
    }

    # One candidate user: init, then the plugin that does not match, then the one that does.
    $c = New-GateCase $h @rc -Config "" -Claude "[$($oldHere.Replace('0.0.9', '0.14.0')),$($user.Replace('0.1.0', '0.15.0-rc.8'))]"
    $r = Invoke-Vloop $c @("init")
    Assert-Equal $r.Code 0 "init on a candidate ($($r.Err))"
    Assert-Equal (($r.Out -split "`n")[-2]) "  if either installs another version than 0.15.0-rc.8: vloop self-update, here" "init on a candidate: the line before the last"
    Assert-Row (Get-Doctor $c "after init") "plugin" "! plugin the vloop plugin is 0.14.0 but this binary is 0.15.0-rc.8 — vloop run is unaffected; vloop self-update updates the binary and the plugin" "a candidate, the release's plugin first"
    $env:FAKE_CLAUDE_LIST = $env:FAKE_CLAUDE_LIST.Replace("0.14.0", "0.15.0-rc.8")
    $d = Get-Doctor $c "after self-update"
    Assert-Row $d "plugin" "✓ plugin 0.15.0-rc.8 (project)" "a candidate, its own plugin"
    Assert-Row $d "vloop" "✓ vloop 0.15.0-rc.8" "a candidate, its own plugin"
} finally {
    Remove-GateHarness $h
}
