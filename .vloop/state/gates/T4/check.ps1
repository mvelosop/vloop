# Gate T4 (B58 R5): run from the repository root.
$ErrorActionPreference = 'Stop'
$fail = [System.Collections.Generic.List[string]]::new()
function Squash([string]$s) { return (($s -replace '\s+', ' ').Trim()) }
function Pinned([string]$name) { return Squash (Get-Content -Raw -Encoding utf8 (Join-Path $PSScriptRoot $name)) }
function Need([bool]$ok, [string]$msg) { if (-not $ok) { $fail.Add($msg) } }
function Rel([string]$p) { return ([System.IO.Path]::GetRelativePath((Get-Location).Path, $p) -replace '\\', '/') }

# R5.1 and R5.2: CLAUDE.md
$doc = Squash (Get-Content -Raw -Encoding utf8 CLAUDE.md)
$t1 = Pinned 'r5-1.txt'; $t2 = Pinned 'r5-2.txt'
Need ($doc.Contains($t1)) "CLAUDE.md: R5.1 bullet missing (verbatim, whitespace collapsed)"
Need ($doc.Contains('You do not commit, you do one task, you set no status. ' + $t1 + ' ## Toolchain')) "CLAUDE.md: R5.1 is not the interactive-session bullet of 'Which rules bind you', right before '## Toolchain'"
Need ($doc.Contains($t2)) "CLAUDE.md: R5.2 section missing (verbatim, whitespace collapsed)"
$iTool = $doc.IndexOf('## Toolchain'); $iSec = $doc.IndexOf($t2)
Need ($doc.Contains($t2 + ' <!-- vloop:begin -->') -and $iTool -ge 0 -and $iTool -lt $iSec) "CLAUDE.md: R5.2 is not after '## Toolchain' and right before '<!-- vloop:begin -->'"

# R5.3: the two local skills are gone
foreach ($d in '.claude/skills/vloop-operator', '.claude/skills/vloop-architect') {
    Need (-not (Test-Path -LiteralPath $d)) "$d still exists"
}

# R5.4: no live text names either local skill, except internal/install/install_test.go.
# Live text is what git tracks or would track; ignored files (.DS_Store) are not text.
$places = 'CLAUDE.md', 'README.md', 'plugin', 'docs/guide', 'docs/domain', '.claude', 'cmd', 'internal', 'tools'
foreach ($p in $places) {
    $files = @(git ls-files --cached --others --exclude-standard -- $p | Where-Object { Test-Path -LiteralPath $_ -PathType Leaf })
    if ($files.Count -eq 0) { continue }
    $hits = Select-String -LiteralPath $files -SimpleMatch -Pattern 'vloop-operator', 'vloop-architect'
    foreach ($h in $hits) {
        $r = Rel $h.Path
        if ($r -eq 'internal/install/install_test.go') { continue }
        $fail.Add("${r}:$($h.LineNumber) names a local skill: $($h.Line.Trim())")
    }
}

# R5.5: nothing particular to this repository under plugin/skills (literal, case-insensitive)
$terms = @('roadmap', 'interventions-index', 'tools/release', 'mvelosop', '.loop/', 'shortener', 'acceptance brief')
$files = @(git ls-files --cached --others --exclude-standard -- plugin/skills | Where-Object { Test-Path -LiteralPath $_ -PathType Leaf })
$hits = if ($files.Count) { Select-String -LiteralPath $files -SimpleMatch -Pattern $terms } else { @() }
foreach ($h in $hits) { $fail.Add("plugin/skills names a repository-specific term: $(Rel $h.Path):$($h.LineNumber): $($h.Line.Trim())") }

if ($fail.Count -gt 0) { $fail | ForEach-Object { Write-Output "FAIL: $_" }; exit 1 }
Write-Output 'T4 gate: pass'
exit 0
