# T4 — P4, the guides. Reads the Markdown the brief names; wording is the
# review's, so only what the brief requires each passage to say is asserted.
$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "..\..\..\..")).Path

function Assert-Gate([bool]$Condition, [string]$Message) { if (-not $Condition) { throw $Message } }

function Read-Doc([string]$Rel) {
    return [IO.File]::ReadAllText((Join-Path $root $Rel)).Replace("`r`n", "`n")
}

# The text from a heading line to the next heading of the same or a higher level.
function Get-Section([string]$Text, [string]$Heading) {
    $lines = $Text -split "`n"
    $level = ($Heading -replace '^(#+).*', '$1').Length
    $start = -1
    for ($i = 0; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -ceq $Heading) { $start = $i; break }
    }
    Assert-Gate ($start -ge 0) "heading <$Heading> not found"
    $out = @()
    for ($i = $start + 1; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match '^(#+) ' -and $Matches[1].Length -le $level) { break }
        $out += $lines[$i]
    }
    return ($out -join "`n")
}

function Squash([string]$Text) { return ($Text -replace '\s+', ' ').Trim() }

# The paragraph or list item (blank-line or bullet bounded) that starts with $Prefix.
function Get-Block([string]$Text, [string]$Prefix) {
    $lines = $Text -split "`n"
    for ($i = 0; $i -lt $lines.Count; $i++) {
        if ($lines[$i].StartsWith($Prefix)) {
            $block = @($lines[$i])
            for ($j = $i + 1; $j -lt $lines.Count; $j++) {
                if ($lines[$j].Trim() -eq "" -or $lines[$j] -match '^- ' -or $lines[$j] -match '^#') { break }
                $block += $lines[$j]
            }
            return (Squash ($block -join " "))
        }
    }
    throw "no block starting <$Prefix>"
}

# The paragraph containing $Needle once whitespace is squashed.
function Get-Paragraph([string]$Text, [string]$Needle) {
    foreach ($p in ($Text -split "`n\s*`n")) {
        $s = Squash $p
        if ($s.Contains($Needle)) { return $s }
    }
    throw "no paragraph containing <$Needle>"
}

$concepts = Read-Doc "docs/guide/concepts.md"
$rc = Get-Section $concepts "### Trying a release candidate"

$plugin = Get-Block $rc "- **The plugin**"
Assert-Gate (-not $plugin.Contains("comes from the marketplace, which follows the main branch")) "concepts.md: the plugin bullet still says the marketplace follows the main branch: <$plugin>"
Assert-Gate ($plugin.Contains("vloop self-update")) "concepts.md: the plugin bullet does not name vloop self-update: <$plugin>"
Assert-Gate ($plugin -match '(?i)\bpin') "concepts.md: the plugin bullet does not say self-update pins the marketplace: <$plugin>"
Assert-Gate ($plugin -match '(?i)candidate') "concepts.md: the plugin bullet does not say candidates are included: <$plugin>"
Assert-Gate ($plugin -match '\bmain\b') "concepts.md: the plugin bullet does not say a hand update follows main: <$plugin>"

$next = Get-Block $rc "- **The next candidate:**"
Assert-Gate ($next -ceq '- **The next candidate:** on a candidate, plain `vloop self-update` reports the latest release as up to date and changes nothing; name the next candidate with `--version` again.') "concepts.md: the next-candidate bullet changed: <$next>"

$su = Get-Paragraph $concepts 'Before upgrading repositories, run `vloop self-update`'
Assert-Gate ($su -match '(?i)\bpin') "concepts.md: the self-update paragraph does not say it pins each agent's marketplace: <$su>"
Assert-Gate ($su -match '(?i)user settings') "concepts.md: the self-update paragraph does not name the agents' user settings: <$su>"

$readme = Read-Doc "README.md"
$rrc = Squash (Get-Section $readme "## Trying a release candidate")
Assert-Gate ($rrc -match '(?i)\bpin') "README.md: Trying a release candidate does not say self-update pins the marketplace: <$rrc>"
Assert-Gate ($rrc.Contains("vloop self-update")) "README.md: Trying a release candidate does not name vloop self-update: <$rrc>"
$later = Get-Paragraph $readme "To update later"
Assert-Gate ($later -match '(?i)\bpin') "README.md: the To update later paragraph does not say self-update pins the marketplace: <$later>"

# docs/guide/commands.md is what the help text generates.
$tmp = Join-Path ([IO.Path]::GetTempPath()) ("vloop-gate-" + [Guid]::NewGuid().ToString("N") + ".md")
try {
    Push-Location $root
    try {
        & go run ./cmd/gendocs $tmp
        if ($LASTEXITCODE -ne 0) { throw "go run ./cmd/gendocs failed" }
    } finally { Pop-Location }
    $want = [IO.File]::ReadAllText($tmp).Replace("`r`n", "`n")
    Assert-Gate ($want -ceq (Read-Doc "docs/guide/commands.md")) "docs/guide/commands.md is not what the help text generates"
} finally {
    Remove-Item $tmp -Force -ErrorAction SilentlyContinue
}
