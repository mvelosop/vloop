# T5 — close: every earlier gate, then the brief's worked example line by line.
$ErrorActionPreference = "Stop"
foreach ($task in @("T1", "T2", "T3", "T4")) {
    & pwsh -NoProfile -File (Join-Path $PSScriptRoot ("..\$task\gate.ps1"))
    if ($LASTEXITCODE -ne 0) { throw "the $task gate fails" }
}

. (Join-Path $PSScriptRoot "..\T1\harness.ps1")

$claudeFile = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v0.14.0"}}}}'
$copilotFile = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop"}}}}'
function Pinned([string]$Ref) { return '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "' + $Ref + '"}}}}' }

# The binary self-update left running now reports $Module; a fresh call log.
function Set-Running($h, $c, [string]$Module, [string]$Latest) {
    Remove-Item $c.Exe, ($c.Exe + ".old") -Force -ErrorAction SilentlyContinue
    Copy-Item $h.Runner $c.Exe
    $env:VLOOP_GATE_MODULE = $Module
    $env:VLOOP_GATE_VERSION = $Module.TrimStart("v")
    $env:FAKE_GO_LATEST = $Latest
    Remove-Item $c.AgentLog -Force -ErrorAction SilentlyContinue
}

function Use-WorkedExample($c) {
    $env:FAKE_CLAUDE_LIST = $script:ClaudeUser
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.ClaudeSettings $claudeFile
    Set-GateFile $c.CopilotSettings $copilotFile
}

$h = New-GateHarness -Agents @("claude", "copilot")
try {
    # vloop self-update
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    Use-WorkedExample $c
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @(
        "installing vloop v0.15.0 (from v0.15.0-rc.6)…"
        "installed vloop v0.15.0 at $($c.GobinShown)"
        "plugin claude: marketplace pinned to v0.15.0 (was v0.14.0)"
        "plugin claude (user): updated"
        "plugin copilot: marketplace pinned to v0.15.0 (was unpinned)"
        "plugin copilot: updated"
        $script:Next
    ) "worked example: vloop self-update"
    Assert-Log $c @(
        "claude plugin list --json"
        "claude plugin marketplace add mvelosop/vloop@v0.15.0"
        "claude plugin update vloop@vloop --scope user"
        "copilot plugin list --json"
        "copilot plugin marketplace update vloop"
        "copilot plugin update vloop@vloop"
    ) "worked example: vloop self-update"
    Assert-FileBytes $c.ClaudeSettings (Pinned "v0.15.0") "worked example: the Claude file pinned, every other byte as before"
    Assert-JsonEqual (Get-GateFile $c.CopilotSettings) (Pinned "v0.15.0") "worked example: the Copilot file pinned"

    # the same again
    Set-Running $h $c "v0.15.0" "v0.15.0"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @("vloop v0.15.0 is up to date (latest release v0.15.0)", "plugin claude (user): updated", "plugin copilot: updated", $script:Next) "worked example: the same again"
    Assert-Log $c @(
        "claude plugin list --json"
        "claude plugin marketplace update vloop"
        "claude plugin update vloop@vloop --scope user"
        "copilot plugin list --json"
        "copilot plugin marketplace update vloop"
        "copilot plugin update vloop@vloop"
    ) "worked example: the same again"

    # vloop self-update --version v0.15.0-rc.6 (from v0.15.0)
    Set-Running $h $c "v0.15.0" "v0.15.0"
    $r = Invoke-GateCommand $c.Exe @("self-update", "--version", "v0.15.0-rc.6")
    Assert-Result $r @(
        "installing vloop v0.15.0-rc.6 (from v0.15.0)…"
        "installed vloop v0.15.0-rc.6 at $($c.GobinShown)"
        "plugin claude: marketplace pinned to v0.15.0-rc.6 (was v0.15.0)"
        "plugin claude (user): updated"
        "plugin copilot: marketplace pinned to v0.15.0-rc.6 (was v0.15.0)"
        "plugin copilot: updated"
        $script:Next
    ) "worked example: --version v0.15.0-rc.6"

    # a binary at v0.15.0-rc.6 with latest v0.14.0, Claude pinned to v0.14.0
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.14.0"
    Use-WorkedExample $c
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @(
        "vloop v0.15.0-rc.6 is up to date (latest release v0.14.0)"
        "plugin claude: marketplace pinned to v0.15.0-rc.6 (was v0.14.0)"
        "plugin claude (user): updated"
        "plugin copilot: marketplace pinned to v0.15.0-rc.6 (was unpinned)"
        "plugin copilot: updated"
        $script:Next
    ) "worked example: the operator's case"

    # a fake claude whose marketplace add of @v0.15.0 exits 1
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    Use-WorkedExample $c
    $env:FAKE_CLAUDE_BAD_REFS = "v0.15.0"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @(
        "installing vloop v0.15.0 (from v0.15.0-rc.6)…"
        "installed vloop v0.15.0 at $($c.GobinShown)"
        "! plugin claude: cannot pin the marketplace to v0.15.0: Remote branch v0.15.0 not found — left at v0.14.0, plugin not updated"
        "plugin copilot: marketplace pinned to v0.15.0 (was unpinned)"
        "plugin copilot: updated"
        $script:Next
    ) "worked example: failed add"
    $claudeCalls = @((Get-GateLog $c) -split "`n" | Where-Object { $_.StartsWith("claude ") })
    Assert-Equal ($claudeCalls -join "`n") (Join-GateLines @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin marketplace add mvelosop/vloop@v0.14.0")) "worked example: failed add: claude's calls"
    Assert-FileBytes $c.ClaudeSettings $claudeFile "worked example: failed add: the Claude file byte for byte as before"

    # no Claude settings file (undeclared)
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    Use-WorkedExample $c
    Remove-Item $c.ClaudeSettings -Force
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @(
        "installing vloop v0.15.0 (from v0.15.0-rc.6)…"
        "installed vloop v0.15.0 at $($c.GobinShown)"
        "plugin claude: marketplace pinned to v0.15.0 (was undeclared)"
        "plugin claude (user): updated"
        "plugin copilot: marketplace pinned to v0.15.0 (was unpinned)"
        "plugin copilot: updated"
        $script:Next
    ) "worked example: undeclared"
    $claudeCalls = @((Get-GateLog $c) -split "`n" | Where-Object { $_.StartsWith("claude ") })
    Assert-Equal ($claudeCalls -join "`n") (Join-GateLines @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin update vloop@vloop --scope user")) "worked example: undeclared: claude's calls"
    Assert-Gate (Test-Path $c.ClaudeSettings) "worked example: undeclared: the agent's add wrote no settings file"
    Assert-Equal ((Get-GateFile $c.ClaudeSettings | ConvertFrom-Json).fakeAgentAdded) $true "worked example: undeclared: no settings file written by vloop"

    # the same, the fake's add exiting 1 printing "network down"
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    Use-WorkedExample $c
    Remove-Item $c.ClaudeSettings -Force
    $env:FAKE_CLAUDE_ADD_FAIL = "network down"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @(
        "installing vloop v0.15.0 (from v0.15.0-rc.6)…"
        "installed vloop v0.15.0 at $($c.GobinShown)"
        "! plugin claude: cannot pin the marketplace to v0.15.0: network down — left undeclared"
        "plugin claude (user): updated"
        "plugin copilot: marketplace pinned to v0.15.0 (was unpinned)"
        "plugin copilot: updated"
        $script:Next
    ) "worked example: undeclared, failed add"
    $claudeCalls = @((Get-GateLog $c) -split "`n" | Where-Object { $_.StartsWith("claude ") })
    Assert-Equal ($claudeCalls -join "`n") (Join-GateLines @("claude plugin list --json", "claude plugin marketplace add mvelosop/vloop@v0.15.0", "claude plugin marketplace update vloop", "claude plugin update vloop@vloop --scope user")) "worked example: undeclared, failed add: claude's calls"

    # a Claude settings file that is not JSON
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    Use-WorkedExample $c
    Set-GateFile $c.ClaudeSettings "{ not json"
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Equal $r.Code 0 "worked example: not JSON: exit code"
    $lines = @($r.Out -split "`n")
    Assert-Equal $lines.Count 6 "worked example: not JSON: six lines ($($r.Out))"
    Assert-Gate ($lines[2] -cmatch '^! plugin claude: cannot read ~/\.claude/settings\.json: \S.* — not pinned, plugin not updated$') "worked example: not JSON: the failure line, got <$($lines[2])>"
    Assert-Equal ($lines[3..5] -join "`n") (Join-GateLines @("plugin copilot: marketplace pinned to v0.15.0 (was unpinned)", "plugin copilot: updated", $script:Next)) "worked example: not JSON: the rest"
    $claudeCalls = @((Get-GateLog $c) -split "`n" | Where-Object { $_.StartsWith("claude ") })
    Assert-Equal ($claudeCalls -join "`n") "claude plugin list --json" "worked example: not JSON: no claude call after plugin list"
    Assert-FileBytes $c.ClaudeSettings "{ not json" "worked example: not JSON: the file unchanged"

    # a Claude entry whose source is a directory
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    Use-WorkedExample $c
    $dir = '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "directory", "path": "/somewhere/vloop"}}}}'
    Set-GateFile $c.ClaudeSettings $dir
    $r = Invoke-GateCommand $c.Exe @("self-update")
    Assert-Result $r @(
        "installing vloop v0.15.0 (from v0.15.0-rc.6)…"
        "installed vloop v0.15.0 at $($c.GobinShown)"
        "! plugin claude: the vloop marketplace is not github mvelosop/vloop — not pinned"
        "plugin claude (user): updated"
        "plugin copilot: marketplace pinned to v0.15.0 (was unpinned)"
        "plugin copilot: updated"
        $script:Next
    ) "worked example: directory source"
    Assert-FileBytes $c.ClaudeSettings $dir "worked example: directory source: the file unchanged"

    # --json, first case
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    Use-WorkedExample $c
    $r = Invoke-GateCommand $c.Exe @("--json", "self-update")
    Assert-Equal $r.Code 0 "worked example: --json: exit code"
    $doc = $r.Out | ConvertFrom-Json
    Assert-Equal $doc.schema "self-update/v1" "worked example: --json: schema"
    Assert-Equal @($doc.plugins).Count 2 "worked example: --json: two plugin entries"
    $want = @(
        [ordered]@{ agent = "claude"; scope = "user"; result = "updated"; message = ""; ref = "v0.15.0" },
        [ordered]@{ agent = "copilot"; result = "updated"; message = ""; ref = "v0.15.0" }
    )
    for ($i = 0; $i -lt 2; $i++) {
        $got = $doc.plugins[$i]
        $names = @($got.PSObject.Properties | ForEach-Object { $_.Name } | Sort-Object)
        Assert-Equal ($names -join ",") (@($want[$i].Keys | Sort-Object) -join ",") "worked example: --json: entry $i keys"
        foreach ($k in $want[$i].Keys) {
            Assert-Equal $got.$k $want[$i][$k] "worked example: --json: entry $i $k"
        }
    }
    $file = Join-Path $c.Dir "doc.json"
    [IO.File]::WriteAllText($file, $r.Out, $script:Utf8)
    $v = Invoke-GateCommand $h.Runner @("schema", "validate", "self-update/v1", $file)
    Assert-Equal $v.Code 0 "worked example: --json: validates against self-update/v1 ($($v.Out) $($v.Err))"
} finally {
    Remove-GateHarness $h
}
