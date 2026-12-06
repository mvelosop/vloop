# T7 - E7: the skills name what E3 to E5 give each session. Every phrase is
# matched on flat text (whitespace collapsed): the skills are hard-wrapped, and
# a correct one may wrap inside any phrase. Whether the prose reads well is the
# review's.
$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../../../..")).Path
$failures = [System.Collections.Generic.List[string]]::new()

function Get-Flat([string]$rel) {
    $p = Join-Path $root $rel
    if (-not (Test-Path $p)) { $failures.Add("$rel does not exist"); return "" }
    return ((Get-Content -Raw -Encoding utf8 $p) -replace '\s+', ' ')
}

function Get-Section([string]$rel, [string]$heading) {
    $p = Join-Path $root $rel
    if (-not (Test-Path $p)) { return "" }
    $lines = Get-Content -Encoding utf8 $p
    $out = [System.Collections.Generic.List[string]]::new()
    $level = 0
    foreach ($l in $lines) {
        if ($level -eq 0) {
            if ($l -match '^(#+)\s' -and $l.Contains($heading)) { $level = $Matches[1].Length }
            continue
        }
        if ($l -match '^(#+)\s' -and $Matches[1].Length -le $level) { break }
        $out.Add($l)
    }
    return (($out -join ' ') -replace '\s+', ' ')
}

function Need-Text([string]$text, [string]$phrase, [string]$what) {
    if (-not $text.Contains($phrase)) { $failures.Add("$what does not say ``$phrase``") }
}

function Need-Match([string]$text, [string]$pattern, [string]$what) {
    if ($text -notmatch $pattern) { $failures.Add("$what does not match /$pattern/") }
}

# work: operator requests, beside "Disputing a gate"
$work = Get-Flat "plugin/skills/work/SKILL.md"
foreach ($p in @("operator_request", "needed", "automatable", "context-supply", "repair")) {
    Need-Text $work $p "plugin/skills/work/SKILL.md"
}
foreach ($f in @("needed", "why", "done", "check", "kind", "automatable")) {
    Need-Match $work ('["`]' + $f + '["`]') "plugin/skills/work/SKILL.md (the request's field $f, quoted or in code)"
}
$dispute = Get-Section "plugin/skills/work/SKILL.md" "Disputing a gate"
if ($dispute -eq "") { $failures.Add("plugin/skills/work/SKILL.md has no section headed Disputing a gate") }
Need-Match $dispute '(?i)gate review' "the work skill's Disputing a gate section (the gate review rules first)"

# review: rule on a request, write request-ruling.json
$review = Get-Flat "plugin/skills/review/SKILL.md"
foreach ($p in @("operator_request", "request-ruling.json", "request-ruling/v1", "concur", "reject")) {
    Need-Text $review $p "plugin/skills/review/SKILL.md"
}

# gate-review: with a task id, rule on its dispute
$gr = Get-Flat "plugin/skills/gate-review/SKILL.md"
foreach ($p in @("gate-dispute.json", "gate-dispute.log", "gate-ruling.json", "gate-ruling/v1", ".vloop/tmp/gate-ruling/", "uphold", "replace", "escalate")) {
    Need-Text $gr $p "plugin/skills/gate-review/SKILL.md"
}

# verify: the gate_history entries by the loop
$verify = Get-Flat "plugin/skills/verify/SKILL.md"
Need-Text $verify "gate_history" "plugin/skills/verify/SKILL.md"
Need-Match $verify '(?i)by[`"]?:?\s*[`"]?loop' "plugin/skills/verify/SKILL.md (the entries by: loop)"

# operate: exit 10, vloop task resume, the replacement by the loop
$op = Get-Flat "plugin/skills/operate/SKILL.md"
Need-Text $op "vloop task resume" "plugin/skills/operate/SKILL.md"
Need-Text $op "awaiting-operator" "plugin/skills/operate/SKILL.md"
Need-Match $op '(?i)(exit[^0-9]{0,12}`?10\b|\|\s*`?10`?\s*\|)' "plugin/skills/operate/SKILL.md (exit 10)"
Need-Match $op '(?i)by[`"]?:?\s*[`"]?loop' "plugin/skills/operate/SKILL.md (the entries by: loop)"

if ($failures.Count -gt 0) {
    $failures | ForEach-Object { Write-Output "FAIL $_" }
    exit 1
}
Write-Output "ok   the skills"
exit 0
