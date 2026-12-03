# T3 — P3: the --version warning gone, "ref" in --json and in the schema,
# --check unchanged. Both agents are on PATH.
. (Join-Path $PSScriptRoot "..\T1\harness.ps1")

function Get-Settings([string]$Ref) {
    if ($Ref -eq "") { return '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop"}}}}' }
    return '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "' + $Ref + '"}}}}'
}

function Assert-SchemaValid($c, [string]$Json, [string]$Message) {
    $file = Join-Path $c.Dir ("doc-" + [Guid]::NewGuid().ToString("N") + ".json")
    [IO.File]::WriteAllText($file, $Json, $script:Utf8)
    $v = Invoke-GateCommand $h.Runner @("schema", "validate", "self-update/v1", $file)
    Assert-Equal $v.Code 0 "$Message`: the document validates against self-update/v1 ($($v.Out) $($v.Err))"
}

function Assert-HasRef($entry, [string]$Ref, [string]$Message) {
    Assert-Gate ($null -ne $entry.PSObject.Properties["ref"]) "$Message`: the plugin entry has no ref key"
    Assert-Equal $entry.ref $Ref "$Message`: ref"
}

function Invoke-Json($c, [string[]]$Arguments, [string]$Message) {
    $r = Invoke-GateCommand $c.Exe $Arguments
    Assert-Equal $r.Code 0 "$Message`: exit code (stderr: $($r.Err))"
    Assert-Equal @($r.Out -split "`n").Count 1 "$Message`: stdout is one JSON document, got <$($r.Out)>"
    Assert-SchemaValid $c $r.Out $Message
    return ($r.Out | ConvertFrom-Json)
}

$h = New-GateHarness -Agents @("claude", "copilot")
try {
    $both = '[{"id":"vloop@vloop","version":"0.15.0","scope":"user","enabled":true}]'

    # 1. --version to a candidate: pinned, no "! with --version" line.
    $c = New-GateCase $h -Module "v0.15.0" -Latest "v0.15.0"
    $env:FAKE_CLAUDE_LIST = $both
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.ClaudeSettings (Get-Settings "v0.15.0")
    Set-GateFile $c.CopilotSettings (Get-Settings "v0.15.0")
    $r = Invoke-GateCommand $c.Exe @("self-update", "--version", "v0.15.0-rc.6")
    Assert-Result $r @(
        "installing vloop v0.15.0-rc.6 (from v0.15.0)…"
        "installed vloop v0.15.0-rc.6 at $($c.GobinShown)"
        "plugin claude: marketplace pinned to v0.15.0-rc.6 (was v0.15.0)"
        "plugin claude (user): updated"
        "plugin copilot: marketplace pinned to v0.15.0-rc.6 (was v0.15.0)"
        "plugin copilot: updated"
        $script:Next
    ) "--version v0.15.0-rc.6 from v0.15.0"
    Assert-JsonEqual (Get-GateFile $c.ClaudeSettings) (Get-Settings "v0.15.0-rc.6") "--version: claude pinned to the target"
    Assert-JsonEqual (Get-GateFile $c.CopilotSettings) (Get-Settings "v0.15.0-rc.6") "--version: copilot pinned to the target"

    # 2. --version naming the running version: nothing installed, no warning.
    $c = New-GateCase $h -Module "v0.15.0-rc.6" -Latest "v0.15.0"
    $env:FAKE_CLAUDE_LIST = $both
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.ClaudeSettings (Get-Settings "v0.15.0-rc.6")
    Set-GateFile $c.CopilotSettings (Get-Settings "v0.15.0-rc.6")
    $r = Invoke-GateCommand $c.Exe @("self-update", "--version", "v0.15.0-rc.6")
    Assert-Result $r @("plugin claude (user): updated", "plugin copilot: updated", $script:Next) "--version naming the running version"

    # 3. --json, the worked example's first case.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $both
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.ClaudeSettings (Get-Settings "v0.14.0")
    Set-GateFile $c.CopilotSettings (Get-Settings "")
    $doc = Invoke-Json $c @("--json", "self-update") "--json first case"
    Assert-Equal $doc.schema "self-update/v1" "--json: schema stays self-update/v1"
    Assert-Equal $doc.target "v0.15.0" "--json: target"
    Assert-Equal $doc.installed $true "--json: installed"
    Assert-Equal @($doc.plugins).Count 2 "--json: two plugin entries"
    $cl = $doc.plugins[0]; $co = $doc.plugins[1]
    Assert-Equal $cl.agent "claude" "--json: first entry agent"
    Assert-Equal $cl.scope "user" "--json: claude scope"
    Assert-Equal $cl.result "updated" "--json: claude result"
    Assert-Equal $cl.message "" "--json: claude message"
    Assert-HasRef $cl "v0.15.0" "--json: claude"
    Assert-Equal $co.agent "copilot" "--json: second entry agent"
    Assert-Gate ($null -eq $co.PSObject.Properties["scope"]) "--json: copilot has no scope"
    Assert-Equal $co.result "updated" "--json: copilot result"
    Assert-Equal $co.message "" "--json: copilot message"
    Assert-HasRef $co "v0.15.0" "--json: copilot"
    Assert-JsonEqual (Get-GateFile $c.ClaudeSettings) (Get-Settings "v0.15.0") "--json: claude pinned"
    Assert-JsonEqual (Get-GateFile $c.CopilotSettings) (Get-Settings "v0.15.0") "--json: copilot pinned"

    # 4. --json: a restored pin keeps the old tag; a foreign source is "".
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $both
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $env:FAKE_CLAUDE_BAD_REFS = "v0.15.0"
    Set-GateFile $c.ClaudeSettings (Get-Settings "v0.14.0")
    Set-GateFile $c.CopilotSettings '{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "someone/vloop", "ref": "v0.14.0"}}}}'
    $doc = Invoke-Json $c @("--json", "self-update") "--json restore and foreign"
    $cl = @($doc.plugins | Where-Object { $_.agent -eq "claude" })
    $co = @($doc.plugins | Where-Object { $_.agent -eq "copilot" })
    Assert-Equal $cl.Count 1 "--json restore: one claude entry"
    Assert-Equal $cl[0].result "failed" "--json restore: claude result"
    Assert-Equal $cl[0].message "Remote branch v0.15.0 not found" "--json restore: claude message"
    Assert-HasRef $cl[0] "v0.14.0" "--json restore: claude"
    Assert-Equal $co.Count 1 "--json foreign: one copilot entry"
    Assert-Equal $co[0].result "updated" "--json foreign: copilot result"
    Assert-HasRef $co[0] "" "--json foreign: copilot"

    # 5. --json: an unreadable file and an agent without the plugin are "".
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $both
    Set-GateFile $c.ClaudeSettings "{ not json"
    Set-GateFile $c.CopilotSettings (Get-Settings "v0.14.0")
    $doc = Invoke-Json $c @("--json", "self-update") "--json unreadable and not installed"
    $cl = @($doc.plugins | Where-Object { $_.agent -eq "claude" })
    $co = @($doc.plugins | Where-Object { $_.agent -eq "copilot" })
    Assert-Equal $cl.Count 1 "--json unreadable: one claude entry"
    Assert-Equal $cl[0].result "failed" "--json unreadable: claude result"
    Assert-Gate ($cl[0].message -ne "") "--json unreadable: claude message is the reason"
    Assert-HasRef $cl[0] "" "--json unreadable: claude"
    Assert-Equal $co[0].result "not installed" "--json not installed: copilot result"
    Assert-HasRef $co[0] "" "--json not installed: copilot"

    # 6. --json: a failed list; an undeclared add that failed; both "".
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST_FAIL = "list broke"
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $env:FAKE_COPILOT_ADD_FAIL = "network down"
    $doc = Invoke-Json $c @("--json", "self-update") "--json failed list and undeclared"
    $cl = @($doc.plugins | Where-Object { $_.agent -eq "claude" })
    $co = @($doc.plugins | Where-Object { $_.agent -eq "copilot" })
    Assert-Equal $cl[0].result "failed" "--json failed list: claude result"
    Assert-HasRef $cl[0] "" "--json failed list: claude"
    Assert-Equal $co[0].result "updated" "--json undeclared: copilot result is the update's"
    Assert-HasRef $co[0] "" "--json undeclared: copilot"

    # 7. --json: an unpinned entry restored is ""; a copilot pin moved is the tag.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $both
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    $env:FAKE_CLAUDE_BAD_REFS = "v0.15.0"
    Set-GateFile $c.ClaudeSettings (Get-Settings "")
    Set-GateFile $c.CopilotSettings (Get-Settings "v0.14.0")
    $doc = Invoke-Json $c @("--json", "self-update") "--json unpinned restore"
    $cl = @($doc.plugins | Where-Object { $_.agent -eq "claude" })
    $co = @($doc.plugins | Where-Object { $_.agent -eq "copilot" })
    Assert-Equal $cl[0].result "failed" "--json unpinned restore: claude result"
    Assert-HasRef $cl[0] "" "--json unpinned restore: claude"
    Assert-HasRef $co[0] "v0.15.0" "--json: copilot pinned"

    # 8. The schema: ref is an optional string.
    $c = New-GateCase $h
    $base = '{"schema":"self-update/v1","current":"v0.15.0","target":"v0.15.0","newer":false,"installed":false,"dir":"","plugins":[{"agent":"claude","scope":"user","result":"updated","message":""REF}]}'
    Assert-SchemaValid $c ($base.Replace("REF", ',"ref":"v0.15.0"')) "schema: a string ref"
    Assert-SchemaValid $c ($base.Replace("REF", "")) "schema: no ref"
    $file = Join-Path $c.Dir "bad-ref.json"
    [IO.File]::WriteAllText($file, $base.Replace("REF", ',"ref":5'), $script:Utf8)
    $v = Invoke-GateCommand $h.Runner @("schema", "validate", "self-update/v1", $file)
    Assert-Gate ($v.Code -ne 0) "schema: a ref that is not a string must not validate"

    # 9. --check installs nothing and pins nothing.
    $c = New-GateCase $h
    $env:FAKE_CLAUDE_LIST = $both
    $env:FAKE_COPILOT_LIST = $script:CopilotVloop
    Set-GateFile $c.ClaudeSettings (Get-Settings "v0.14.0")
    Set-GateFile $c.CopilotSettings (Get-Settings "")
    $r = Invoke-GateCommand $c.Exe @("self-update", "--check")
    Assert-Result $r @("current  v0.15.0-rc.6", "latest   v0.15.0 — vloop self-update installs it") "--check"
    $r = Invoke-GateCommand $c.Exe @("--json", "self-update", "--check")
    Assert-Equal $r.Code 0 "--json --check: exit code"
    Assert-Equal @(($r.Out | ConvertFrom-Json).plugins).Count 0 "--json --check: no plugin entries"
    Assert-Log $c @() "--check"
    Assert-FileBytes $c.ClaudeSettings (Get-Settings "v0.14.0") "--check: claude settings unchanged"
    Assert-FileBytes $c.CopilotSettings (Get-Settings "") "--check: copilot settings unchanged"
} finally {
    Remove-GateHarness $h
}
