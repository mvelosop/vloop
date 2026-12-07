# T8 - E8, the documents' text: R-3, P-4 and S-3 in the domain model, the task
# lifecycle and the dispute paragraph, the run's endings, the proposal's
# operator_request, the guide's exit codes and the README. Phrases are matched
# on flat text (whitespace collapsed): a correct document may wrap anywhere.
$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../../../..")).Path
$failures = [System.Collections.Generic.List[string]]::new()

function Get-Flat([string]$rel) {
    $p = Join-Path $root $rel
    if (-not (Test-Path $p)) { $failures.Add("$rel does not exist"); return "" }
    return ((Get-Content -Raw -Encoding utf8 $p) -replace '\s+', ' ')
}

# The bullet of a rule (- **R-3** ...) up to the next bullet or heading.
function Get-Rule([string]$rel, [string]$id) {
    $p = Join-Path $root $rel
    $lines = Get-Content -Encoding utf8 $p
    $out = [System.Collections.Generic.List[string]]::new()
    $in = $false
    foreach ($l in $lines) {
        if (-not $in) {
            if ($l.StartsWith("- **$id**")) { $in = $true; $out.Add($l) }
            continue
        }
        if ($l.StartsWith("- ") -or $l.StartsWith("#")) { break }
        $out.Add($l)
    }
    if ($out.Count -eq 0) { $failures.Add("$rel has no rule $id") }
    return (($out -join ' ') -replace '\s+', ' ')
}

function Need-Text([string]$text, [string]$phrase, [string]$what) {
    if (-not $text.Contains($phrase)) { $failures.Add("$what does not say ``$phrase``") }
}

function Need-Match([string]$text, [string]$pattern, [string]$what) {
    if ($text -notmatch $pattern) { $failures.Add("$what does not match /$pattern/") }
}

$dm = "docs/domain/domain-model.md"
Need-Text (Get-Rule $dm "R-3") "10 needs the operator" "$dm R-3"
Need-Match (Get-Rule $dm "P-4") '\bloop\b' "$dm P-4 (the loop may replace a gate)"
Need-Match (Get-Rule $dm "S-3") '(?i)operator request' "$dm S-3"

$task = Get-Flat "docs/domain/execution/task.md"
Need-Text $task "awaiting-operator" "docs/domain/execution/task.md"
Need-Text $task "vloop task resume" "docs/domain/execution/task.md"
Need-Match $task '(?i)gate review' "docs/domain/execution/task.md (the gate review rules on a dispute)"

$run = Get-Flat "docs/domain/execution/run.md"
Need-Text $run "awaiting-operator" "docs/domain/execution/run.md"
if ($run.Contains("(``gate_dispute`` in a proposal) blocks its task at once and charges no attempt")) {
    $failures.Add("docs/domain/execution/run.md still says a dispute blocks its task at once")
}

$session = Get-Flat "docs/domain/execution/session.md"
Need-Text $session "operator_request" "docs/domain/execution/session.md"

$concepts = Get-Content -Encoding utf8 (Join-Path $root "docs/guide/concepts.md")
$row10 = $concepts | Where-Object { $_ -match '^\|\s*`10`\s*\|' }
if (-not $row10) { $failures.Add("docs/guide/concepts.md's exit-code table has no row for 10") }
$conceptsFlat = ($concepts -join ' ') -replace '\s+', ' '
Need-Text $conceptsFlat "operator_request" "docs/guide/concepts.md"
Need-Text $conceptsFlat "vloop task resume" "docs/guide/concepts.md"

$readme = Get-Flat "README.md"
Need-Text $readme "adds 3–10" "README.md"
if ($readme.Contains("adds 3–9")) { $failures.Add("README.md still says adds 3–9") }

if ($failures.Count -gt 0) {
    $failures | ForEach-Object { Write-Output "FAIL $_" }
    exit 1
}
Write-Output "ok   the documents"
exit 0
