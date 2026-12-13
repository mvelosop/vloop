# Gate T1 (B58 R1, R4 for operate, R5.5's scan): run from the repository root.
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

$path = 'plugin/skills/operate/SKILL.md'
$doc = Squash (Get-Content -Raw -Encoding utf8 $path)
$t = @{}
foreach ($i in 1..6) { $t[$i] = Pinned "r1-$i.txt"; Need ($doc.Contains($t[$i])) "${path}: R1.$i text missing (verbatim, whitespace collapsed)" }

Need ($doc.Contains($t[1] + ' ## 1. Before the run')) "${path}: R1.1 is not the paragraph right before '## 1. Before the run'"
Need ($doc.Contains($t[2] + ' Record an intervention')) "${path}: R1.2 does not stand where the replaced sentence stood, before 'Record an intervention'"
Need (-not $doc.Contains('Run the new gate by hand (`vloop task gate <id>`), then resume.')) "${path}: the replaced sentence '..., then resume.' is still there"
Need ($doc.Contains('halts the run with exit 9. ' + $t[3])) "${path}: R1.3 is not right after 'halts the run with exit 9.'"
Need ($doc.Contains('Record each thing when it happens, not at the end. ' + $t[4])) "${path}: R1.4 is not right after 'Record each thing when it happens, not at the end.'"
Need ($doc.Contains('the printed trailer, `Vloop-Brief: <brief name>`. ' + $t[5])) "${path}: R1.5 is not right after the printed trailer sentence"
Need ($doc.Contains('A gate that passes only in yours is defective. ' + $t[6])) "${path}: R1.6 is not the bullet right after 'Gates run in the repository''s configured shell'"

$n = Words $path
Need ($n -le 2150) "${path}: $n words, over the ceiling of 2150"
Ceiling 'operate' 2150
ScanSkills

if ($fail.Count -gt 0) { $fail | ForEach-Object { Write-Output "FAIL: $_" }; exit 1 }
Write-Output 'T1 gate: pass'
exit 0
