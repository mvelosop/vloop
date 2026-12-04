# T5 - C4: the guides describe the two channels. Only what the brief requires
# each passage to name is asserted; the wording is the review's.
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
$rc = Squash (Get-Section $concepts "### Trying a release candidate")
foreach ($want in @("vloop self-update --channel rc", "--channel stable")) {
    Assert-Gate ($rc.Contains($want)) "concepts.md, Trying a release candidate, does not name <$want>: <$rc>"
}
foreach ($old in @("reports the latest release as up to date and keeps the binary", "name the next candidate with ``--version`` again")) {
    Assert-Gate (-not $rc.Contains($old)) "concepts.md still says plain self-update keeps a candidate: <$old>"
}
Assert-Gate ($rc.Contains("- **Repositories:** once ``vloop upgrade`` runs in a repository on a candidate, an older vloop refuses that repository")) "concepts.md: the Repositories bullet is gone: <$rc>"

$step = [regex]::Match($concepts, '(?ms)^3\. \*\*Publish\*\*.*?(?=^4\. )').Value
Assert-Gate ($step -ne "") "concepts.md: release step 3 (Publish) not found"
Assert-Gate ($step -cmatch '\bstable\b') "concepts.md, release step 3, does not name the stable branch: <$(Squash $step)>"
Assert-Gate ($step -match '(?i)candidate') "concepts.md, release step 3, does not say what a candidate does: <$(Squash $step)>"

$tool = Squash (Get-Section (Read-Doc "tools/release/README.md") "## publish")
Assert-Gate ($tool -cmatch '\bstable\b') "tools/release/README.md, publish, does not name the stable branch: <$tool>"
Assert-Gate ($tool -match '(?i)candidate') "tools/release/README.md, publish, does not say what a candidate does: <$tool>"

$readme = Read-Doc "README.md"
$rrc = Squash (Get-Section $readme "## Trying a release candidate")
Assert-Gate ($rrc.Contains("vloop self-update --channel rc")) "README.md, Trying a release candidate, does not name --channel rc: <$rrc>"
Assert-Gate ($rrc -match 'go install github\.com/mvelosop/vloop/cmd/vloop@') "README.md, Trying a release candidate, lost the go install way: <$rrc>"
Assert-Gate ($rrc.Contains("docs/guide/concepts.md#trying-a-release-candidate")) "README.md, Trying a release candidate, lost its link: <$rrc>"
Assert-Gate (-not $rrc.Contains("``vloop self-update`` never install one")) "README.md still says self-update never installs a candidate: <$rrc>"
