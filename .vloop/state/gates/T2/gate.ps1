# T2 - V3: the marketplace commands doctor and init print match the binary,
# and say what to do when they install another version.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")

function Get-ClaudeText([string]$Ref, [string]$Last) {
    return '! plugin /vloop:operate is not available in your interactive sessions — claude plugin install vloop@vloop --scope project installs it for this repository (after claude plugin marketplace add mvelosop/vloop@' + $Ref + ' if claude does not know the marketplace), or claude --plugin-dir "$(vloop plugin path)" for one session' + $Last
}
function Get-CopilotText([string]$Ref, [string]$Last) {
    return '! copilot plugin /vloop:operate is not available in your copilot sessions — trusting this folder in copilot installs it when .claude/settings.json declares it (vloop init writes the declaration), or copilot plugin install vloop@vloop (after copilot plugin marketplace add mvelosop/vloop#' + $Ref + '), or copilot --plugin-dir "$(vloop plugin path)" for one session' + $Last
}
function Get-InitNext([string]$Ref, [string]$Version) {
    $lines = @(
        'next:',
        '  vloop doctor',
        '  get /vloop:operate for your Claude Code sessions in this repository, once:',
        "    claude plugin marketplace add mvelosop/vloop@$Ref",
        '    claude plugin install vloop@vloop --scope project',
        '  or, for one session: claude --plugin-dir "$(vloop plugin path)"',
        '  for Copilot CLI: trust this folder in copilot (the plugin is declared in .claude/settings.json), or once:',
        "    copilot plugin marketplace add mvelosop/vloop#$Ref",
        '    copilot plugin install vloop@vloop',
        '  or, for one session: copilot --plugin-dir "$(vloop plugin path)"')
    if ($Version) { $lines += "  if either installs another version than ${Version}: vloop self-update, here" }
    $lines += '  then ask Claude Code for what you want ("run the brief docs/briefs/<name>"); /vloop:operate drives vloop'
    return ($lines -join "`n")
}

$h = New-GateHarness
try {
    # module, version, commit, the marketplace's ref, the version the advice names ("" for none)
    foreach ($k in @(
            @("v0.15.0-rc.8", "0.15.0-rc.8", "unknown", "v0.15.0-rc.8", "0.15.0-rc.8"),
            @("v0.9.0-beta.1", "0.9.0-beta.1", "c010", "v0.9.0-beta.1", "0.9.0-beta.1"),
            @("v0.15.0", "0.15.0", "unknown", "stable", "0.15.0"),
            @("", "0.15.0-rc.8", "c010", "stable", ""),
            @("v0.15.0-rc.8.0.20261204094055-abcdef123456", "0.15.0-rc.8", "unknown", "stable", ""),
            @("v0.15.0-rc.8+dirty", "0.15.0-rc.8", "unknown", "stable", ""))) {
        $what = "module <$($k[0])>"
        $last = if ($k[4]) { "; if that installs another version than $($k[4]), run vloop self-update here" } else { "" }
        $build = @{ Module = $k[0]; Version = $k[1]; Commit = $k[2] }

        $d = Get-Doctor (New-GateCase $h @build -Claude "[]" -Copilot "[]" -Config $script:WorkOnCopilot) $what
        Assert-Row $d "plugin" (Get-ClaudeText $k[3] $last) $what
        Assert-Row $d "copilot plugin" (Get-CopilotText $k[3] $last) $what

        $c = New-GateCase $h @build -Config ""
        $r = Invoke-Vloop $c @("init")
        Assert-Equal $r.Code 0 "$what`: init's exit code ($($r.Err))"
        $at = $r.Out.IndexOf("next:`n")
        Assert-Gate ($at -ge 0) "$what`: init printed no next steps:`n$($r.Out)"
        Assert-Equal $r.Out.Substring($at) (Get-InitNext $k[3] $k[4]) "$what`: init's next steps"

        # What the team shares stays at stable.
        $settings = [IO.File]::ReadAllText((Join-Path $c.Repo ".claude/settings.json")) | ConvertFrom-Json
        Assert-Equal $settings.extraKnownMarketplaces.vloop.source.ref "stable" "$what`: the declaration's ref"
        $section = [IO.File]::ReadAllText((Join-Path $c.Repo "CLAUDE.md"))
        foreach ($add in @("claude plugin marketplace add mvelosop/vloop@stable", "copilot plugin marketplace add mvelosop/vloop#stable")) {
            Assert-Gate ($section.Contains($add)) "$what`: vloop's section of CLAUDE.md does not name <$add>"
        }
    }

    # The other warnings take neither the tag nor the new clause.
    $old = '"version":"0.14.0","enabled":true}]'
    $d = Get-Doctor (New-GateCase $h -Module "v0.15.0-rc.8" -Version "0.15.0-rc.8" -Claude ('[{"id":"vloop@vloop","scope":"user",' + $old) -Copilot ('[{"name":"vloop",' + $old) -Config $script:WorkOnCopilot) "a candidate with the release's plugin"
    $rest = "is 0.14.0 but this binary is 0.15.0-rc.8 — vloop run is unaffected; vloop self-update updates the binary and the plugin"
    Assert-Row $d "plugin" "! plugin the vloop plugin $rest" "a candidate with the release's plugin"
    Assert-Row $d "copilot plugin" "! copilot plugin the vloop plugin for copilot $rest" "a candidate with the release's plugin"
} finally {
    Remove-GateHarness $h
}
