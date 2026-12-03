# T1 — P1, Claude's pin. Only claude is on PATH.
. (Join-Path $PSScriptRoot "harness.ps1")

$claudeV014 = @'
{
  "theme": "dark",
  "extraKnownMarketplaces": {
    "other": {
      "source": {"source": "github", "repo": "someone/other", "ref": "v0.14.0"}
    },
    "vloop": {
      "source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.14.0"}
    }
  },
  "enabledPlugins": {"vloop@vloop": true}
}
'@
function Set-VloopRef([string]$Text, [string]$Ref) {
    return $Text.Replace('"repo": "mvelosop/vloop", "ref": "v0.14.0"', '"repo": "mvelosop/vloop", "ref": "' + $Ref + '"')
}
$claudeUnpinned = @'
{
  "extraKnownMarketplaces": {
    "vloop": {"source": {"source": "github", "repo": "mvelosop/vloop"}}
  },
  "enabledPlugins": {"vloop@vloop": true}
}
'@
$claudeUnpinnedPinned = @'
{
  "extraKnownMarketplaces": {
    "vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.15.0"}}
  },
  "enabledPlugins": {"vloop@vloop": true}
}
'@

$h = New-GateHarness -Agents @("claude")
try {
    $install = { param($c) @("installing vloop v0.15.0 (from v0.15.0-rc.6)…", "installed vloop v0.15.0 at $($c.GobinShown)") }

    # 1. The worked example: pinned to v0.14.0, the install moves it to v0.15.0.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Set-GateFile $c.ClaudeSettings $claudeV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin claude: marketplace pinned to v0.15.0 (was v0.14.0)", "plugin claude (user): updated", $script:Next)) "pinned v0.14.0"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin update vloop@vloop --scope user") "pinned v0.14.0"
    Assert-FileBytes $c.ClaudeSettings (Set-VloopRef $claudeV014 "v0.15.0") "pinned v0.14.0: only the vloop entry's ref changes"

    # 2. Already at the tag: no write, no pin line, B44's marketplace update.
    $c = New-GateCase $h -Module "v0.15.0" -Latest "v0.15.0"
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Set-GateFile $c.ClaudeSettings (Set-VloopRef $claudeV014 "v0.15.0")
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @("vloop v0.15.0 is up to date (latest release v0.15.0)", "plugin claude (user): updated", $script:Next) "already at the tag"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace update vloop", "claude plugin update vloop@vloop --scope user") "already at the tag"
    Assert-FileBytes $c.ClaudeSettings (Set-VloopRef $claudeV014 "v0.15.0") "already at the tag: file unchanged"

    # 3. The operator's case: a candidate ahead of the latest release.
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.14.0"
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Set-GateFile $c.ClaudeSettings $claudeV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @("vloop v0.15.0-rc.6 is up to date (latest release v0.14.0)", "plugin claude: marketplace pinned to v0.15.0-rc.6 (was v0.14.0)", "plugin claude (user): updated", $script:Next) "operator's case"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0-rc.6", "claude plugin update vloop@vloop --scope user") "operator's case"
    Assert-FileBytes $c.ClaudeSettings (Set-VloopRef $claudeV014 "v0.15.0-rc.6") "operator's case: only the ref changes"

    # 4. The add fails: the file written back, the old pin restored, no update.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:FAKE_CLAUDE_BAD_REFS = "v0.15.0"
    Set-GateFile $c.ClaudeSettings $claudeV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin claude: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at v0.14.0, plugin not updated", $script:Next)) "failed add"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin marketplace add mvelosop/vloop@v0.14.0") "failed add"
    Assert-FileBytes $c.ClaudeSettings $claudeV014 "failed add: the file byte for byte as before"

    # 5. The add fails and so does the restoring add.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:FAKE_CLAUDE_BAD_REFS = "v0.15.0,v0.14.0"
    Set-GateFile $c.ClaudeSettings $claudeV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin claude: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at v0.14.0, plugin not updated; and restoring v0.14.0 failed: Remote branch v0.14.0 not found; run claude plugin marketplace add mvelosop/vloop@v0.14.0 by hand", $script:Next)) "failed restore"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin marketplace add mvelosop/vloop@v0.14.0") "failed restore"
    Assert-FileBytes $c.ClaudeSettings $claudeV014 "failed restore: the file byte for byte as before"

    # 6. Unpinned: "ref" added last in the source object.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Set-GateFile $c.ClaudeSettings $claudeUnpinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin claude: marketplace pinned to v0.15.0 (was unpinned)", "plugin claude (user): updated", $script:Next)) "unpinned"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin update vloop@vloop --scope user") "unpinned"
    Assert-JsonEqual (Get-GateFile $c.ClaudeSettings) $claudeUnpinnedPinned "unpinned: ref added last, the rest equal"

    # 7. Unpinned, the add fails: restored with an add without a tag.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:FAKE_CLAUDE_BAD_REFS = "v0.15.0"
    Set-GateFile $c.ClaudeSettings $claudeUnpinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin claude: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at unpinned, plugin not updated", $script:Next)) "unpinned, failed add"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin marketplace add mvelosop/vloop") "unpinned, failed add"
    Assert-FileBytes $c.ClaudeSettings $claudeUnpinned "unpinned, failed add: the file byte for byte as before"

    # 8. Unpinned, every add fails: the restore's remedy has no tag.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:FAKE_CLAUDE_ADD_FAIL = "network down"
    Set-GateFile $c.ClaudeSettings $claudeUnpinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin claude: cannot pin the marketplace to v0.15.0: network down — left at unpinned, plugin not updated; and restoring unpinned failed: network down; run claude plugin marketplace add mvelosop/vloop by hand", $script:Next)) "unpinned, failed restore"
    Assert-FileBytes $c.ClaudeSettings $claudeUnpinned "unpinned, failed restore: the file byte for byte as before"

    # 9. Undeclared: vloop writes nothing, the agent's add writes the entry.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin claude: marketplace pinned to v0.15.0 (was undeclared)", "plugin claude (user): updated", $script:Next)) "undeclared"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin update vloop@vloop --scope user") "undeclared"
    Assert-Gate (Test-Path $c.ClaudeSettings) "undeclared: the agent's add wrote no settings file"
    $written = Get-GateFile $c.ClaudeSettings | ConvertFrom-Json
    Assert-Equal $written.fakeAgentAdded $true "undeclared: the entry is the agent's add's, not written by vloop"

    # 10. Undeclared, the add fails: B44's steps.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:FAKE_CLAUDE_ADD_FAIL = "network down"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("! plugin claude: cannot pin the marketplace to v0.15.0: network down — left undeclared", "plugin claude (user): updated", $script:Next)) "undeclared, failed add"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin marketplace update vloop", "claude plugin update vloop@vloop --scope user") "undeclared, failed add"
    Assert-Gate (-not (Test-Path $c.ClaudeSettings)) "undeclared, failed add: no settings file written"

    # 11. A settings file that is not JSON: nothing run after the list.
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.14.0"
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Set-GateFile $c.ClaudeSettings "{ not json"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Equal $r.Code 0 "not JSON: exit code"
    $lines = @($r.Out -split "`n")
    Assert-Equal $lines.Count 2 "not JSON: two lines ($($r.Out))"
    Assert-Equal $lines[0] "vloop v0.15.0-rc.6 is up to date (latest release v0.14.0)" "not JSON: first line"
    Assert-Gate ($lines[1] -cmatch '^! plugin claude: cannot read ~/\.claude/settings\.json: \S.* — not pinned, plugin not updated$') "not JSON: the failure line, got <$($lines[1])>"
    Assert-Log $c @("claude plugin list --json") "not JSON"
    Assert-FileBytes $c.ClaudeSettings "{ not json" "not JSON: file unchanged"

    # 12. A directory source, then a fork with a ref: left alone, B44's steps.
    foreach ($foreign in @('{"extraKnownMarketplaces": {"vloop": {"source": {"source": "directory", "path": "/somewhere/vloop"}}}}',
                           '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "someone/vloop", "ref": "v0.14.0"}}}}')) {
        $c = New-GateCase $h
        $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
        Set-GateFile $c.ClaudeSettings $foreign
        $r = Invoke-GateCommand $c.Exe @("self-update")
        Assert-Result $r ((& $install $c) + @("! plugin claude: the vloop marketplace is not github mvelosop/vloop — not pinned", "plugin claude (user): updated", $script:Next)) "foreign source $foreign"
        Assert-Log $c @("claude plugin list --json", "claude plugin marketplace update vloop", "claude plugin update vloop@vloop --scope user") "foreign source"
        Assert-FileBytes $c.ClaudeSettings $foreign "foreign source: file unchanged"
    }

    # 13. No vloop plugin: untouched.
    $c = New-GateCase $h
    Set-GateFile $c.ClaudeSettings $claudeV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin claude: not installed", $script:Next)) "not installed"
    Assert-Log $c @("claude plugin list --json") "not installed"
    Assert-FileBytes $c.ClaudeSettings $claudeV014 "not installed: file unchanged"

    # 14. Two installations: one pin, then each update.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = '[{"id":"vloop@vloop","version":"0.14.0","scope":"user","enabled":true},{"id":"vloop@vloop","version":"0.14.0","scope":"project","projectPath":"' + $script:RepoRoot.Replace('\', '/') + '","enabled":true}]'
    Set-GateFile $c.ClaudeSettings $claudeV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin claude: marketplace pinned to v0.15.0 (was v0.14.0)", "plugin claude (user): updated", "plugin claude (project): updated", $script:Next)) "two installations"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin update vloop@vloop --scope user", "claude plugin update vloop@vloop --scope project") "two installations"

    # 15. CLAUDE_CONFIG_DIR elsewhere: its settings.json is the one pinned.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:CLAUDE_CONFIG_DIR = Join-Path $c.Home "cc-config"
    $ccSettings = Join-Path $env:CLAUDE_CONFIG_DIR "settings.json"
    Set-GateFile $ccSettings $claudeV014
    Set-GateFile $c.ClaudeSettings (Set-VloopRef $claudeV014 "v0.13.0")
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin claude: marketplace pinned to v0.15.0 (was v0.14.0)", "plugin claude (user): updated", $script:Next)) "CLAUDE_CONFIG_DIR"
    Assert-FileBytes $ccSettings (Set-VloopRef $claudeV014 "v0.15.0") "CLAUDE_CONFIG_DIR: its settings pinned"
    Assert-FileBytes $c.ClaudeSettings (Set-VloopRef $claudeV014 "v0.13.0") "CLAUDE_CONFIG_DIR: ~/.claude untouched"

    # 16. CLAUDE_CONFIG_DIR unset: ~/.claude/settings.json.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    Remove-Item env:CLAUDE_CONFIG_DIR
    Set-GateFile $c.ClaudeSettings $claudeV014
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r ((& $install $c) + @("plugin claude: marketplace pinned to v0.15.0 (was v0.14.0)", "plugin claude (user): updated", $script:Next)) "CLAUDE_CONFIG_DIR unset"
    Assert-FileBytes $c.ClaudeSettings (Set-VloopRef $claudeV014 "v0.15.0") "CLAUDE_CONFIG_DIR unset: ~/.claude pinned"
} finally {
    Remove-GateHarness $h
}
