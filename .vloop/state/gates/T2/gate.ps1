# T2 — P2, Copilot's pin. Only copilot is on PATH.
. (Join-Path $PSScriptRoot "..\T1\harness.ps1")

$copilotV014 = @'
{
  "model": "some-model",
  "extraKnownMarketplaces": {
    "other": {"source": {"source": "github", "repo": "someone/other", "ref": "v0.14.0"}},
    "vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.14.0"}}
  }
}
'@
function Set-VloopRef([string]$Text, [string]$Ref) {
    return $Text.Replace('"repo": "mvelosop/vloop", "ref": "v0.14.0"', '"repo": "mvelosop/vloop", "ref": "' + $Ref + '"')
}
# The worked example's Copilot file: the Claude one without "ref".
$copilotUnpinned = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop"}}}}'
$copilotUnpinnedPinned = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.15.0"}}}}'

$h = New-GateHarness -Agents @("copilot")
try {
    $install = { param($c) @("installing vloop v0.15.0 (from v0.15.0-rc.6)…", "installed vloop v0.15.0 at $($c.GobinShown)") }

    # 1. The worked example: unpinned, marketplace update after the write.
    $c = New-GateCase $h
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.CopilotSettings $copilotUnpinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin copilot: marketplace pinned to v0.15.0 (was unpinned)", "plugin copilot: updated", $script:Next)) "unpinned"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace update vloop", "copilot plugin update vloop@vloop") "unpinned"
    Assert-JsonEqual (Get-GateFile $c.CopilotSettings) $copilotUnpinnedPinned "unpinned: ref added last, the rest equal"

    # 2. Pinned to v0.14.0: only that ref's bytes change.
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.14.0"
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.CopilotSettings $copilotV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @("vloop v0.15.0-rc.6 is up to date (latest release v0.14.0)", "plugin copilot: marketplace pinned to v0.15.0-rc.6 (was v0.14.0)", "plugin copilot: updated", $script:Next) "pinned v0.14.0"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace update vloop", "copilot plugin update vloop@vloop") "pinned v0.14.0"
    Assert-FileBytes $c.CopilotSettings (Set-VloopRef $copilotV014 "v0.15.0-rc.6") "pinned v0.14.0: only the vloop entry's ref changes"

    # 3. Already at the tag: no write, no pin line, the marketplace refreshed.
    $c = New-GateCase $h -Module "v0.15.0" -Latest "v0.15.0"
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.CopilotSettings (Set-VloopRef $copilotV014 "v0.15.0")
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @("vloop v0.15.0 is up to date (latest release v0.15.0)", "plugin copilot: updated", $script:Next) "already at the tag"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace update vloop", "copilot plugin update vloop@vloop") "already at the tag"
    Assert-FileBytes $c.CopilotSettings (Set-VloopRef $copilotV014 "v0.15.0") "already at the tag: file unchanged"

    # 4. Undeclared: the agent's add, with '#'.
    $c = New-GateCase $h
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin copilot: marketplace pinned to v0.15.0 (was undeclared)", "plugin copilot: updated", $script:Next)) "undeclared"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace add mvelosop/vloop#v0.15.0", "copilot plugin update vloop@vloop") "undeclared"
    Assert-Gate (Test-Path $c.CopilotSettings) "undeclared: the agent's add wrote no settings file"
    Assert-Equal ((Get-GateFile $c.CopilotSettings | ConvertFrom-Json).fakeAgentAdded) $true "undeclared: the entry is the agent's add's, not written by vloop"

    # 5. Undeclared, the add fails: B44's update.
    $c = New-GateCase $h
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $env:FAKE_COPILOT_ADD_FAIL = "network down"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin copilot: cannot pin the marketplace to v0.15.0: network down — left undeclared", "plugin copilot: updated", $script:Next)) "undeclared, failed add"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace add mvelosop/vloop#v0.15.0", "copilot plugin update vloop@vloop") "undeclared, failed add"
    Assert-Gate (-not (Test-Path $c.CopilotSettings)) "undeclared, failed add: no settings file written"

    # 6. A tag that does not exist: written back, restored, no update.
    $c = New-GateCase $h
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $env:FAKE_COPILOT_BAD_REFS = "v0.15.0"
    Set-GateFile $c.CopilotSettings $copilotV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin copilot: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at v0.14.0, plugin not updated", $script:Next)) "failed marketplace update"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace update vloop", "copilot plugin marketplace update vloop") "failed marketplace update"
    Assert-FileBytes $c.CopilotSettings $copilotV014 "failed marketplace update: the file byte for byte as before"

    # 7. The restoring update fails too.
    $c = New-GateCase $h
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $env:FAKE_COPILOT_BAD_REFS = "v0.15.0,v0.14.0"
    Set-GateFile $c.CopilotSettings $copilotV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin copilot: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at v0.14.0, plugin not updated; and restoring v0.14.0 failed: Remote branch v0.14.0 not found; run copilot plugin marketplace update vloop by hand", $script:Next)) "failed restore"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace update vloop", "copilot plugin marketplace update vloop") "failed restore"
    Assert-FileBytes $c.CopilotSettings $copilotV014 "failed restore: the file byte for byte as before"

    # 8. Unpinned, the marketplace update fails: left at unpinned.
    $c = New-GateCase $h
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $env:FAKE_COPILOT_BAD_REFS = "v0.15.0"
    Set-GateFile $c.CopilotSettings $copilotUnpinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin copilot: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at unpinned, plugin not updated", $script:Next)) "unpinned, failed marketplace update"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin marketplace update vloop", "copilot plugin marketplace update vloop") "unpinned, failed marketplace update"
    Assert-FileBytes $c.CopilotSettings $copilotUnpinned "unpinned, failed marketplace update: the file byte for byte as before"

    # 9. A foreign source: left alone, B44's update only.
    $foreign = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "directory", "path": "/somewhere/vloop"}}}}'
    $c = New-GateCase $h
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.CopilotSettings $foreign
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin copilot: the vloop marketplace is not github mvelosop/vloop — not pinned", "plugin copilot: updated", $script:Next)) "foreign source"
    Assert-Log $c @("copilot plugin list --json", "copilot plugin update vloop@vloop") "foreign source"
    Assert-FileBytes $c.CopilotSettings $foreign "foreign source: file unchanged"

    # 10. A settings file that is not JSON: nothing run after the list.
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.14.0"
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.CopilotSettings "[1, 2"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Equal $r.Code 0 "not JSON: exit code"
    $lines = @($r.Out -split "`n")
    Assert-Equal $lines.Count 2 "not JSON: two lines ($($r.Out))"
    Assert-Equal $lines[0] "vloop v0.15.0-rc.6 is up to date (latest release v0.14.0)" "not JSON: first line"
    Assert-Gate ($lines[1] -cmatch '^! plugin copilot: cannot read ~/\.copilot/settings\.json: \S.* — not pinned, plugin not updated$') "not JSON: the failure line, got <$($lines[1])>"
    Assert-Log $c @("copilot plugin list --json") "not JSON"
    Assert-FileBytes $c.CopilotSettings "[1, 2" "not JSON: file unchanged"

    # 11. No vloop plugin: untouched.
    $c = New-GateCase $h
    Set-GateFile $c.CopilotSettings $copilotV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin copilot: not installed", $script:Next)) "not installed"
    Assert-Log $c @("copilot plugin list --json") "not installed"
    Assert-FileBytes $c.CopilotSettings $copilotV014 "not installed: file unchanged"
} finally {
    Remove-GateHarness $h
}
