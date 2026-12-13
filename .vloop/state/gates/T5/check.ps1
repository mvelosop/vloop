# Gate T5 (B58 close): every earlier gate at once, plus the worked example's
# remaining lines (plan's word count unchanged, no other ceiling moved).
# Run from the repository root.
$ErrorActionPreference = 'Stop'
$fail = [System.Collections.Generic.List[string]]::new()
function Need([bool]$ok, [string]$msg) { if (-not $ok) { $fail.Add($msg) } }
function Words([string]$path) { return @((-split (Get-Content -Raw -Encoding utf8 $path)) | Where-Object { $_ -ne '' }).Count }

$gates = Split-Path -Parent $PSScriptRoot
foreach ($id in 'T1', 'T2', 'T3', 'T4') {
    $out = & pwsh -NoProfile -File (Join-Path (Join-Path $gates $id) 'check.ps1') 2>&1
    $code = $LASTEXITCODE
    if ($code -ne 0) { $fail.Add("gate $id exits $code"); $out | ForEach-Object { $fail.Add("  $id> $_") } }
}

# words(plugin/skills/plan/SKILL.md) -> 4197, unchanged
$n = Words 'plugin/skills/plan/SKILL.md'
Need ($n -eq 4197) "plugin/skills/plan/SKILL.md: $n words, want 4197 (unchanged)"

# Only the three ceilings change: the other five keep their numbers.
$want = @{ 'plan' = 4200; 'work' = 1900; 'review' = 1820; 'verify' = 1500; 'review-brief' = 1300 }
$lines = Get-Content -Encoding utf8 internal/budget/budget.go
foreach ($k in $want.Keys) {
    $rx = '^\s*"' + [regex]::Escape($k) + '":\s*(\d+),'
    $m = @($lines | ForEach-Object { [regex]::Match($_, $rx) } | Where-Object { $_.Success })
    Need ($m.Count -eq 1 -and [int]$m[0].Groups[1].Value -eq $want[$k]) "budget.go: the $k ceiling changed (want $($want[$k]))"
}

if ($fail.Count -gt 0) { $fail | ForEach-Object { Write-Output "FAIL: $_" }; exit 1 }
Write-Output 'T5 gate: pass'
exit 0
