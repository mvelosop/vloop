# T1 - V1 and V2: the versions doctor shows, the plugin it judges, and the
# agents no session in use runs on.
. (Join-Path $PSScriptRoot "harness.ps1")

function Get-ClaudeEntry([string]$Version, [string]$Scope, [string]$Where = "", [string]$Enabled = "true") {
    $e = '{"id":"vloop@vloop","version":"' + $Version + '"'
    if ($Scope) { $e += ',"scope":"' + $Scope + '"' }
    if ($Where) { $e += ',"projectPath":"' + $Where + '"' }
    return $e + ',"enabled":' + $Enabled + '}'
}
function Get-CopilotEntry([string]$Version, [string]$Enabled = "true") {
    return '{"name":"vloop","marketplace":"vloop","version":"' + $Version + '","enabled":' + $Enabled + ',"source":"installed"}'
}

$user = Get-ClaudeEntry "0.1.0" "user"
$oldUser = Get-ClaudeEntry "0.0.9" "user"
$oldHere = Get-ClaudeEntry "0.0.9" "project" "{repo}"
$oldThere = Get-ClaudeEntry "0.0.9" "project" "{other}"
$mismatch = "! plugin the vloop plugin is 0.0.9 but this binary is 0.1.0 — vloop run is unaffected; vloop self-update updates the binary and the plugin"
$copilotMismatch = "! copilot plugin the vloop plugin for copilot is 0.0.9 but this binary is 0.1.0 — vloop run is unaffected; vloop self-update updates the binary and the plugin"
$notEnabled = '! plugin installed but not enabled for this repository — vloop run is unaffected (its sessions load the plugin with --plugin-dir); for /vloop:operate here, claude plugin enable vloop@vloop --scope project (or with --scope user, if you disabled it for every repository), or start claude --plugin-dir "$(vloop plugin path)"'
$copilotNotEnabled = '! copilot plugin installed but not enabled for this repository — vloop run is unaffected (its sessions load the plugin with --plugin-dir); for /vloop:operate here, set enabledPlugins["vloop@vloop"] to true in .claude/settings.json and trust this folder in copilot, or start copilot --plugin-dir "$(vloop plugin path)"'
$noClaude = "- plugin no session in use runs on claude"
$optOut = '{"enabledPlugins":{"vloop@vloop":false}}'

$h = New-GateHarness
try {
    # --- V1: the vloop row, first and a pass ---
    $pseudo = "v0.1.1-0.20260101000000-abcdef123456"
    foreach ($v in @(
            @("v0.1.0", "0.1.0", "unknown", "0.1.0"),
            @("v0.1.0", "0.1.0", "c010", "0.1.0"),
            @("v0.15.0-rc.8", "0.15.0-rc.8", "unknown", "0.15.0-rc.8"),
            @("v0.15.0-rc.8", "0.15.0-rc.8", "", "0.15.0-rc.8"),
            @("", "0.1.0", "c010", "0.1.0 (commit c010)"),
            @($pseudo, "0.1.0", "c010", "0.1.0 (commit c010)"),
            @($pseudo, "0.1.0", "unknown", "0.1.0 (module $pseudo)"),
            @("v0.1.0+dirty", "0.1.0", "", "0.1.0 (module v0.1.0+dirty)"),
            @("", "0.1.0", "", "0.1.0 (commit unknown)"),
            @("", "0.1.0", "unknown", "0.1.0 (commit unknown)"))) {
        $what = "module <$($v[0])>, version $($v[1]), commit <$($v[2])>"
        $d = Get-Doctor (New-GateCase $h -Module $v[0] -Version $v[1] -Commit $v[2] -Claude "[$user]") $what
        Assert-Row $d "vloop" "✓ vloop $($v[3])" $what
        Assert-Equal $d.Names[0] "vloop" "$what`: the first row"
    }

    # --- V1 and V2: the plugin row, sessions on claude ---
    foreach ($p in @(
            @("[$user]", "✓ plugin 0.1.0 (user)"),
            @("[$(Get-ClaudeEntry '0.1.0' 'project' '{repo}')]", "✓ plugin 0.1.0 (project)"),
            @("[$(Get-ClaudeEntry '0.1.0' 'local' '{repo}')]", "✓ plugin 0.1.0 (local)"),
            @("[$(Get-ClaudeEntry '0.1.0' '')]", "✓ plugin 0.1.0"),
            @("[$oldHere,$user]", $mismatch),
            @("[$user,$oldHere]", "✓ plugin 0.1.0 (user)"),
            @("[$oldThere,$user]", "✓ plugin 0.1.0 (user)"),
            @("[$(Get-ClaudeEntry '0.0.9' 'project' '{repo}' 'false'),$user]", "✓ plugin 0.1.0 (user)"),
            @("[$oldUser,$(Get-ClaudeEntry '0.1.0' 'local' '{repo}')]", $mismatch),
            @("[$(Get-ClaudeEntry '0.1.0' 'user' '' 'false')]", $notEnabled))) {
        $d = Get-Doctor (New-GateCase $h -Claude $p[0]) "claude lists $($p[0])"
        Assert-Row $d "plugin" $p[1] "claude lists $($p[0])"
        Assert-NoRow $d "copilot plugin" "no copilot on PATH"
    }
    $c = New-GateCase $h -Claude "[$user]"
    Set-GateFile (Join-Path $c.Repo ".claude/settings.json") $optOut
    Assert-Row (Get-Doctor $c "opted out") "plugin" $notEnabled "the repository opts out"
    $d = Get-Doctor (New-GateCase $h -ClaudeFail "the registry is locked") "claude's list fails"
    Assert-Row $d "plugin" "! plugin cannot read claude plugin list --json: the registry is locked" "claude's list fails"
    Assert-Row (Get-Doctor (New-GateCase $h -Claude $null) "no claude") "plugin" "- plugin" "sessions on claude, no claude on PATH"

    # --- the copilot plugin row, a session on copilot ---
    foreach ($p in @(
            @("[$(Get-CopilotEntry '0.1.0')]", "✓ copilot plugin 0.1.0"),
            @("[$(Get-CopilotEntry '0.0.9'),$(Get-CopilotEntry '0.1.0')]", $copilotMismatch),
            @("[$(Get-CopilotEntry '0.1.0'),$(Get-CopilotEntry '0.0.9')]", "✓ copilot plugin 0.1.0"),
            @("[$(Get-CopilotEntry '0.0.9' 'false'),$(Get-CopilotEntry '0.1.0')]", "✓ copilot plugin 0.1.0"),
            @("[$(Get-CopilotEntry '0.1.0' 'false')]", $copilotNotEnabled))) {
        $d = Get-Doctor (New-GateCase $h -Claude "[$user]" -Copilot $p[0] -Config $script:WorkOnCopilot) "copilot lists $($p[0])"
        Assert-Row $d "copilot plugin" $p[1] "copilot lists $($p[0])"
        Assert-Row $d "plugin" "✓ plugin 0.1.0 (user)" "copilot lists $($p[0])"
    }
    $d = Get-Doctor (New-GateCase $h -Claude "[$user]" -Config $script:WorkOnCopilot) "no copilot"
    Assert-Row $d "copilot plugin" "- copilot plugin" "work on copilot, no copilot on PATH"

    # --- sessions on claude, copilot installed: at most one n/a row more ---
    $without = Get-Doctor (New-GateCase $h -Claude "[$user]") "no copilot on PATH"
    foreach ($version in @("0.0.9", "0.1.0")) {
        $what = "sessions on claude, copilot lists $version"
        $d = Get-Doctor (New-GateCase $h -Claude "[$user]" -Copilot "[$(Get-CopilotEntry $version)]") $what
        $line = "- copilot plugin $version · no session in use runs on copilot"
        Assert-Row $d "copilot plugin" $line $what
        Assert-Equal $d.Names[[array]::IndexOf($d.Names, "plugin") + 1] "copilot plugin" "$what`: the row after plugin"
        Assert-Equal (($d.Text -split "`n" | Where-Object { $_ -cne $line }) -join "`n") $without.Text "$what`: everything else"
        Assert-Equal $d.Code $without.Code "$what`: exit code"
    }
    foreach ($n in @(
            @('[]', ""),
            @('[{"name":"browser-use","version":"0.0.4","enabled":true}]', ""),
            @("[$(Get-CopilotEntry '0.1.0' 'false')]", ""),
            @('garbage', ""),
            @('[]', "boom"))) {
        $what = "sessions on claude, copilot lists <$($n[0])>, failing with <$($n[1])>"
        $d = Get-Doctor (New-GateCase $h -Claude "[$user]" -Copilot $n[0] -CopilotFail $n[1]) $what
        Assert-Equal $d.Text $without.Text "$what`: the output without copilot"
        Assert-Equal $d.Code $without.Code "$what`: exit code"
    }
    $d = Get-Doctor (New-GateCase $h -Claude "[$user]" -Copilot "[$(Get-CopilotEntry '0.1.0')]" -Config "language = `n") "an unreadable config"
    Assert-Row $d "vloop" "✓ vloop 0.1.0 (commit c010)" "an unreadable config"
    Assert-NoRow $d "copilot plugin" "an unreadable config"

    # --- every session on copilot, claude installed ---
    $copilot = "[$(Get-CopilotEntry '0.1.0')]"
    $without = Get-Doctor (New-GateCase $h -Claude $null -Copilot $copilot -Config $script:AllOnCopilot) "no claude on PATH"
    Assert-Row $without "plugin" $noClaude "every session on copilot, no claude on PATH"
    foreach ($n in @(
            @("[$oldUser]", "", "- plugin 0.0.9 (user) · no session in use runs on claude"),
            @("[$user]", "", "- plugin 0.1.0 (user) · no session in use runs on claude"),
            @("[$oldHere,$user]", "", "- plugin 0.0.9 (project) · no session in use runs on claude"),
            @("[$oldThere]", "", $noClaude),
            @("[$(Get-ClaudeEntry '0.1.0' 'user' '' 'false')]", "", $noClaude),
            @("[]", "", $noClaude),
            @("[]", "boom", $noClaude))) {
        $what = "every session on copilot, claude lists <$($n[0])>, failing with <$($n[1])>"
        $d = Get-Doctor (New-GateCase $h -Claude $n[0] -ClaudeFail $n[1] -Copilot $copilot -Config $script:AllOnCopilot) $what
        Assert-Row $d "plugin" $n[2] $what
        Assert-Row $d "copilot plugin" "✓ copilot plugin 0.1.0" $what
        Assert-Equal $d.Summary $without.Summary "$what`: the summary"
        Assert-Equal $d.Code $without.Code "$what`: exit code"
    }
    $c = New-GateCase $h -Claude "[$user]" -Copilot $copilot -Config $script:AllOnCopilot
    Set-GateFile (Join-Path $c.Repo ".claude/settings.json") $optOut
    Assert-Row (Get-Doctor $c "opted out") "plugin" $noClaude "every session on copilot, the repository opts out"

    # --- vloop run's preflight: today's output, no list of an agent not in use ---
    $brief = "docs/briefs/B20260101-0900-a.loop-brief.md"
    $noShell = '  ! gate shell the configured shell "pwsh" is not on PATH'
    $preflightClaude = @(
        "  ✗ trust this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog",
        $noShell,
        "vloop: preflight failed — 1 problem(s), nothing has run") -join "`n"
    $preflightCopilot = (@("plan", "work", "gate-review", "review", "verify" | ForEach-Object { "  ! agent.$_ is copilot: experimental (docs/guide/configuration.md)" }) + @(
            $noShell,
            "vloop: agent.plan is copilot but no GitHub login reaches its sessions: set COPILOT_GITHUB_TOKEN, GH_TOKEN or GITHUB_TOKEN, or run gh auth login")) -join "`n"
    foreach ($p in @(
            @($script:OnClaude, "copilot plugin list --json", $preflightClaude),
            @($script:AllOnCopilot, "claude plugin list --json", $preflightCopilot))) {
        $c = New-GateCase $h -Claude "[$oldUser]" -Copilot "[$(Get-CopilotEntry '0.0.9')]" -Config $p[0]
        Set-GateFile (Join-Path $c.Repo $brief) "x`n"
        $r = Invoke-Vloop $c @("run", $brief)
        Assert-Equal $r.Err $p[2] "vloop run's preflight: stderr"
        Assert-Equal $r.Out "" "vloop run's preflight: stdout"
        Assert-Equal $r.Code 1 "vloop run's preflight: exit code"
        Assert-Gate ((Get-AgentCalls $c) -cnotcontains $p[1]) "vloop run's preflight ran $($p[1])"
    }
} finally {
    Remove-GateHarness $h
}
