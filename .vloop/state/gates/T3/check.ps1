# Gate T3 (B58 R3, R4 for gate-review, R5.5's scan): run from the repository root.
$ErrorActionPreference = 'Stop'
$fail = [System.Collections.Generic.List[string]]::new()
function Squash([string]$s) { return (($s -replace '\s+', ' ').Trim()) }
function Pinned([string]$name) { return Squash (Get-Content -Raw -Encoding utf8 (Join-Path $PSScriptRoot $name)) }
function Words([string]$path) { return @((-split (Get-Content -Raw -Encoding utf8 $path)) | Where-Object { $_ -ne '' }).Count }
function Need([bool]$ok, [string]$msg) { if (-not $ok) { $fail.Add($msg) } }
function Ceiling([string]$skill, [int]$want) {
    $rx = '^\s*"' + [regex]::Escape($skill) + '":\s*(\d+),\s*//\s*(.*)$'
    $m = @(Get-Content -Encoding utf8 internal/budget/budget.go | ForEach-Object { [regex]::Match($_, $rx) } | Where-Object { $_.Success })
    if ($m.Count -ne 1) { $fail.Add("budget.go: expected one Ceilings entry for $skill, found $($m.Count)"); return }
    Need ([int]$m[0].Groups[1].Value -eq $want) "budget.go: $skill ceiling is $($m[0].Groups[1].Value), want $want"
    Need ($m[0].Groups[2].Value.StartsWith('2026-12-12, B58:')) "budget.go: $skill comment does not start with '2026-12-12, B58:'"
}
function ScanSkills {
    $terms = @('roadmap', 'interventions-index', 'tools/release', 'mvelosop', '.loop/', 'shortener', 'acceptance brief')
    $files = @(git ls-files --cached --others --exclude-standard -- plugin/skills | Where-Object { Test-Path -LiteralPath $_ -PathType Leaf })
    $hits = if ($files.Count) { Select-String -LiteralPath $files -SimpleMatch -Pattern $terms } else { @() }
    foreach ($h in $hits) { $fail.Add("plugin/skills names a repository-specific term: $($h.Filename):$($h.LineNumber): $($h.Line.Trim())") }
}

$path = 'plugin/skills/gate-review/SKILL.md'
$doc = Squash (Get-Content -Raw -Encoding utf8 $path)
$t = Pinned 'r3.txt'

Need ($doc.Contains($t)) "${path}: R3 text missing (verbatim, whitespace collapsed)"
Need ($doc.Contains($t + ' A gate that passes on the base is a failure of check 1')) "${path}: R3 is not the paragraph right before 'A gate that passes on the base is a failure of check 1'"

$n = Words $path
Need ($n -le 1850) "${path}: $n words, over the ceiling of 1850"
Ceiling 'gate-review' 1850
ScanSkills

if ($fail.Count -gt 0) { $fail | ForEach-Object { Write-Output "FAIL: $_" }; exit 1 }
Write-Output 'T3 gate: pass'
exit 0
