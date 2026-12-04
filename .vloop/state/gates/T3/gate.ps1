# T3 - C2: the declaration init and upgrade write, and every command vloop
# prints or documents to add the marketplace, name stable.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")

$claudeAdd = "claude plugin marketplace add mvelosop/vloop@stable"
$copilotAdd = "copilot plugin marketplace add mvelosop/vloop#stable"
$declared = '{"extraKnownMarketplaces":{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"stable"}}},"enabledPlugins":{"vloop@vloop":true}}'

# No command that adds the marketplace without a ref, however it is wrapped.
function Assert-NoBareAdd([string]$Text, [string]$Where) {
    $flat = $Text -replace '\s+', ' '
    $m = [regex]::Match($flat, 'marketplace add mvelosop/vloop(?![@#]stable\b).{0,40}')
    Assert-Gate (-not $m.Success) "$Where still adds the marketplace without stable: <$($m.Value)>"
}

# A repository set up by this vloop at $Module, with $Settings (null: none).
function New-SetUpRepo($H, [string]$Settings) {
    $c = New-GateCase $H -Module "v0.14.0"
    $repo = New-GateRepo $c
    $r = Invoke-GateCommand $c.Exe @("init") $repo
    Assert-Equal $r.Code 0 "init: exit code ($($r.Err))"
    $file = Join-Path $repo ".claude/settings.json"
    Set-GateFile $file $Settings
    return [pscustomobject]@{ Case = $c; Repo = $repo; File = $file }
}
function Invoke-Upgrade($S, [string[]]$Arguments) {
    $env:VLOOP_GATE_MODULE = "v0.14.1"
    $env:VLOOP_GATE_VERSION = "0.14.1"
    $r = Invoke-GateCommand $S.Case.Exe (@("upgrade") + $Arguments) $S.Repo
    Assert-Equal $r.Code 0 "upgrade: exit code ($($r.Err))"
    return $r
}
function Test-Line($R, [string]$Line) { return (@($R.Out -split "`n") -ccontains $Line) }

# One without a ref, with other keys around it; what it becomes.
$bare = '{"model":"x","extraKnownMarketplaces":{"other":{"source":{"source":"github","repo":"someone/other"}},"vloop":{"source":{"source":"github","repo":"mvelosop/vloop"},"autoUpdate":true}},"enabledPlugins":{"vloop@vloop":false,"a@b":true},"n":1.50}'
$bareDone = $bare.Replace('"repo":"mvelosop/vloop"', '"repo":"mvelosop/vloop","ref":"stable"')
# The same source with its two keys the other way round: ref still goes last.
$swapped = '{"extraKnownMarketplaces":{"vloop":{"source":{"repo":"mvelosop/vloop","source":"github"}}},"enabledPlugins":{"vloop@vloop":true}}'
$swappedDone = $swapped.Replace('"source":"github"}', '"source":"github","ref":"stable"}')
$kept = @(
    '{"extraKnownMarketplaces":{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"main"}}},"enabledPlugins":{"vloop@vloop":true}}',
    '{"extraKnownMarketplaces":{"vloop":{"source":{"source":"github","repo":"mvelosop/vloop","ref":"v0.14.0"}}},"enabledPlugins":{"vloop@vloop":true}}',
    $declared,
    '{"extraKnownMarketplaces":{"vloop":{"source":{"source":"github","repo":"someone/vloop"}}},"enabledPlugins":{"vloop@vloop":true}}',
    '{"extraKnownMarketplaces":{"vloop":{"source":{"source":"directory","path":"/somewhere/vloop"}}},"enabledPlugins":{"vloop@vloop":true}}'
)

$h = New-GateHarness -WithGit
try {
    # --- init ---
    $c = New-GateCase $h -Module "v0.14.0"
    $repo = New-GateRepo $c
    $r = Invoke-GateCommand $c.Exe @("init") $repo
    Assert-Equal $r.Code 0 "init: exit code ($($r.Err))"
    Assert-JsonEqual (Get-GateFile (Join-Path $repo ".claude/settings.json")) $declared "init, no settings: the declaration"
    Assert-Gate (Test-Line $r "    $claudeAdd") "init's next steps: no <$claudeAdd> line in:`n$($r.Out)"
    Assert-Gate (Test-Line $r "    $copilotAdd") "init's next steps: no <$copilotAdd> line in:`n$($r.Out)"
    Assert-NoBareAdd $r.Out "init's output"

    # vloop's CLAUDE.md section, which init wrote.
    $section = Get-GateFile (Join-Path $repo "CLAUDE.md")
    Assert-Gate ($section.Contains("after $claudeAdd if Claude does not know the marketplace")) "the CLAUDE.md section does not name <$claudeAdd>"
    Assert-Gate ($section.Contains("copilot plugin install vloop@vloop after $copilotAdd, or copilot --plugin-dir")) "the CLAUDE.md section does not name <$copilotAdd>"
    Assert-NoBareAdd $section "the CLAUDE.md section"

    # --- doctor's two rows, in that repository ---
    foreach ($kv in @(@("agent.review", "copilot"), @("model.review", "gpt-6.1-terra"))) {
        $r = Invoke-GateCommand $c.Exe @("config", "set", $kv[0], $kv[1]) $repo
        Assert-Equal $r.Code 0 "config set $($kv[0]): $($r.Err)"
    }
    Assert-Equal (Get-DoctorRow $c $repo "plugin").message ('/vloop:operate is not available in your interactive sessions — claude plugin install vloop@vloop --scope project installs it for this repository (after ' + $claudeAdd + ' if claude does not know the marketplace), or claude --plugin-dir "$(vloop plugin path)" for one session') "doctor's plugin row"
    Assert-Equal (Get-DoctorRow $c $repo "copilot plugin").message ('/vloop:operate is not available in your copilot sessions — trusting this folder in copilot installs it when .claude/settings.json declares it (vloop init writes the declaration), or copilot plugin install vloop@vloop (after ' + $copilotAdd + '), or copilot --plugin-dir "$(vloop plugin path)" for one session') "doctor's copilot plugin row"

    # --- init over an existing declaration ---
    foreach ($pair in @(@($bare, $bareDone), @($swapped, $swappedDone))) {
        $c = New-GateCase $h -Module "v0.14.0"
        $repo = New-GateRepo $c
        $file = Join-Path $repo ".claude/settings.json"
        Set-GateFile $file $pair[0]
        $r = Invoke-GateCommand $c.Exe @("init", "--dry-run") $repo
        Assert-Gate (Test-Line $r "would update .claude/settings.json") "init --dry-run, no ref: output`n$($r.Out)`n$($r.Err)"
        Assert-FileBytes $file $pair[0] "init --dry-run writes nothing"
        $r = Invoke-GateCommand $c.Exe @("init") $repo
        Assert-Gate (Test-Line $r "updated .claude/settings.json") "init, no ref: output`n$($r.Out)`n$($r.Err)"
        Assert-JsonEqual (Get-GateFile $file) $pair[1] "init, no ref: stable added last in the source, the rest kept"
    }
    foreach ($text in $kept) {
        $c = New-GateCase $h -Module "v0.14.0"
        $repo = New-GateRepo $c
        $file = Join-Path $repo ".claude/settings.json"
        Set-GateFile $file $text
        $r = Invoke-GateCommand $c.Exe @("init") $repo
        Assert-Equal $r.Code 0 "init over $text`: $($r.Err)"
        Assert-FileBytes $file $text "init leaves this declaration as it is"
    }

    # --- upgrade, from an older version ---
    foreach ($pair in @(@($bare, $bareDone), @($swapped, $swappedDone), @("{}", $declared))) {
        $s = New-SetUpRepo $h $pair[0]
        $r = Invoke-Upgrade $s @("--dry-run")
        Assert-Gate (Test-Line $r "would update .claude/settings.json") "upgrade --dry-run over $($pair[0]): output`n$($r.Out)"
        Assert-FileBytes $s.File $pair[0] "upgrade --dry-run writes nothing"
        $r = Invoke-Upgrade $s @()
        Assert-Gate (Test-Line $r "updated .claude/settings.json") "upgrade over $($pair[0]): output`n$($r.Out)"
        Assert-JsonEqual (Get-GateFile $s.File) $pair[1] "upgrade: the declaration names stable, the rest kept"
    }
    foreach ($text in $kept) {
        $s = New-SetUpRepo $h $text
        $r = Invoke-Upgrade $s @()
        Assert-Gate (-not $r.Out.Contains(".claude/settings.json")) "upgrade over $text reports the settings:`n$($r.Out)"
        Assert-FileBytes $s.File $text "upgrade leaves this declaration as it is"
    }
    # At the repository's own version the declaration waits.
    $s = New-SetUpRepo $h $bare
    $r = Invoke-GateCommand $s.Case.Exe @("upgrade") $s.Repo
    Assert-Equal $r.Out "already at 0.14.0" "upgrade at the same version ($($r.Err))"
    Assert-FileBytes $s.File $bare "upgrade at the same version leaves the declaration"

    # --- B48's restore of an unpinned entry still names no ref ---
    $c = New-GateCase $h -Module "v0.14.0"
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:FAKE_CLAUDE_ADD_FAIL = "network down"
    $unpinned = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop"}}}}'
    Set-GateFile $c.ClaudeSettings $unpinned
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Gate (Test-Line $r "! plugin claude: cannot pin the marketplace to v0.14.0: network down — left at unpinned, plugin not updated; and restoring unpinned failed: network down; run claude plugin marketplace add mvelosop/vloop by hand") "self-update's restore of an unpinned entry changed:`n$($r.Out)"
    Assert-Log $c @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.14.0", "claude plugin marketplace add mvelosop/vloop", "copilot plugin list --json") "self-update's restore of an unpinned entry"
    Assert-FileBytes $c.ClaudeSettings $unpinned "self-update's restore of an unpinned entry: settings"

    # --- the documents the brief names ---
    foreach ($rel in @("README.md", "docs/guide/concepts.md")) {
        $doc = Get-GateFile (Join-Path $script:RepoRoot $rel)
        $lines = @($doc.Replace("`r`n", "`n") -split "`n")
        Assert-Gate ($lines -ccontains $claudeAdd) "$rel has no <$claudeAdd> line"
        Assert-Gate ($lines -ccontains $copilotAdd) "$rel has no <$copilotAdd> line"
    }
    $flat = (Get-GateFile (Join-Path $script:RepoRoot "docs/guide/concepts.md")) -replace '\s+', ' '
    Assert-Gate ($flat.Contains("(``$copilotAdd``, then ``copilot plugin install vloop@vloop``)")) "docs/guide/concepts.md, From Copilot CLI, does not name <$copilotAdd>"
    Assert-NoBareAdd (Get-GateFile (Join-Path $script:RepoRoot "README.md")) "README.md"
    foreach ($f in Get-ChildItem (Join-Path $script:RepoRoot "docs/guide") -Recurse -File -Filter *.md) {
        Assert-NoBareAdd (Get-GateFile $f.FullName) "docs/guide/$($f.Name)"
    }
} finally {
    Remove-GateHarness $h
}
