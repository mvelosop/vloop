# T3 - V4: the guides. Only what the brief requires each passage to name is
# asserted; the wording and its accuracy are the review's.
$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../../../..")).Path

function Assert-Gate([bool]$Condition, [string]$Message) { if (-not $Condition) { throw $Message } }
function Read-Doc([string]$Rel) { return [IO.File]::ReadAllText((Join-Path $root $Rel)).Replace("`r`n", "`n") }
function Squash([string]$Text) { return ($Text -replace '\s+', ' ').Trim() }

# The text under a heading, to the next heading of the same or a higher level.
function Get-Section([string]$Text, [string]$Heading) {
    $level = ($Heading -replace '^(#+).*', '$1').Length
    $on = $false
    $out = @()
    foreach ($line in ($Text -split "`n")) {
        if ($on -and $line -match '^(#+) ' -and $Matches[1].Length -le $level) { break }
        if ($on) { $out += $line }
        if ($line -ceq $Heading) { $on = $true }
    }
    Assert-Gate $on "heading <$Heading> not found"
    return ($out -join "`n")
}

$concepts = Read-Doc "docs/guide/concepts.md"

# The passage that lists doctor's rows: from where it starts to the next topic.
$setup = Squash (Get-Section $concepts "## Setting up a repository")
$from = $setup.IndexOf('`vloop doctor`')
$to = $setup.IndexOf('The plugin ships inside the binary')
Assert-Gate ($from -ge 0 -and $to -gt $from) "concepts.md, Setting up a repository: the passage that lists doctor's rows is not between its neighbours"
$rows = $setup.Substring($from, $to - $from)
$vloopRow = $rows.IndexOf('`vloop`')
Assert-Gate ($vloopRow -ge 0) "concepts.md: doctor's rows do not name the ``vloop`` row: <$rows>"
Assert-Gate ($vloopRow -lt $rows.IndexOf('`config.local`')) "concepts.md: the ``vloop`` row is not listed before the others: <$rows>"
foreach ($want in @('claude plugin list', 'version', 'scope', 'copilot plugin', 'no session in use runs on')) {
    Assert-Gate ($rows.Contains($want)) "concepts.md: doctor's rows do not name <$want>: <$rows>"
}

$rc = Get-Section $concepts "### Trying a release candidate"
$bullet = Squash ([regex]::Match($rc, '(?s)(?<=^|\n)- \*\*The plugin\*\*.*?(?=\n- |\z)').Value)
Assert-Gate ($bullet -ne "") "concepts.md, Trying a release candidate: no The plugin bullet"
foreach ($want in @('(?i)\binstall', '(?i)\bcommands?\b', 'doctor\b', 'vloop self-update', '(?i)\btag\b')) {
    Assert-Gate ($bullet -cmatch $want) "concepts.md, Trying a release candidate, The plugin: nothing matches <$want>: <$bullet>"
}

$readme = Read-Doc "README.md"
$rrc = Squash (Get-Section $readme "## Trying a release candidate")
foreach ($want in @('vloop doctor', 'vloop self-update', '(docs/guide/concepts.md#trying-a-release-candidate)')) {
    Assert-Gate ($rrc.Contains($want)) "README.md, Trying a release candidate, does not name <$want>: <$rrc>"
}

# The documented install commands stay at stable.
foreach ($doc in @(@("docs/guide/concepts.md", $concepts), @("README.md", $readme))) {
    $lines = @($doc[1] -split "`n")
    foreach ($add in @("claude plugin marketplace add mvelosop/vloop@stable", "copilot plugin marketplace add mvelosop/vloop#stable")) {
        Assert-Gate ($lines -ccontains $add) "$($doc[0]) no longer has the line <$add>"
    }
}
