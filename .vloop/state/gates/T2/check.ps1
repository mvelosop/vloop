# Gate T2 (B58 R2, R4 for create-brief, R5.5's scan): run from the repository root.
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

$skill = 'plugin/skills/create-brief/SKILL.md'
$guide = 'plugin/skills/create-brief/guidelines.md'
$s = Squash (Get-Content -Raw -Encoding utf8 $skill)
$g = Squash (Get-Content -Raw -Encoding utf8 $guide)
$t1 = Pinned 'r2-1.txt'; $t2 = Pinned 'r2-2.txt'; $t3 = Pinned 'r2-3.txt'

Need ($s.Contains($t1)) "${skill}: R2.1 text missing (verbatim, whitespace collapsed)"
Need ($s.Contains('one left out is found only after the run. ' + $t1)) "${skill}: R2.1 is not right after 'one left out is found only after the run.'"
Need ($g.Contains($t2)) "${guide}: R2.2 text (two bullets and '## Numbers and evidence') missing (verbatim, whitespace collapsed)"
Need ($g.Contains('Paths outside the repository cannot bind: sessions cannot read them. ' + $t2 + ' ## What the loop can and cannot do')) "${guide}: R2.2 is not right after the last 'Binding references' bullet and right before '## What the loop can and cannot do'"
Need ($g.Contains($t3)) "${guide}: R2.3 text missing (verbatim, whitespace collapsed)"
Need ($g.Contains($t3 + ' - **The environment is part of the brief**')) "${guide}: R2.3 is not the bullet right before '**The environment is part of the brief**'"

$n = Words $skill
Need ($n -le 1750) "${skill}: $n words, over the ceiling of 1750"
Ceiling 'create-brief' 1750
ScanSkills

if ($fail.Count -gt 0) { $fail | ForEach-Object { Write-Output "FAIL: $_" }; exit 1 }
Write-Output 'T2 gate: pass'
exit 0
