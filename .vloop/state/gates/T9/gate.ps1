# T9 - E8, the diagrams as SVG: each file parses as XML, its root is an svg
# with role="img" and a non-empty aria-label, its <style> defines the classes
# of docs/guide/images/session-types-light.svg, and what it shows names what
# E8 says it shows; every page that held a changed mermaid block holds none and
# embeds the file with a link that resolves. Whether it reads well is the
# review's and the operator's.
$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../../../..")).Path
$failures = [System.Collections.Generic.List[string]]::new()
$classes = @("proc", "sess", "opt", "plate", "wire", "head", "label", "note", "mono", "warm", "accent")

function Test-Svg([string]$rel, [string[]]$mentions) {
    $p = Join-Path $root $rel
    if (-not (Test-Path $p)) { $failures.Add("$rel does not exist"); return }
    try {
        $doc = [System.Xml.XmlDocument]::new()
        $doc.XmlResolver = $null
        $doc.LoadXml((Get-Content -Raw -Encoding utf8 $p))
    } catch {
        $failures.Add("$rel does not parse as XML: $($_.Exception.Message)"); return
    }
    $svg = $doc.DocumentElement
    if ($svg.LocalName -ne "svg") { $failures.Add("$rel's root is <$($svg.LocalName)>, not <svg>") }
    if ($svg.GetAttribute("role") -ne "img") { $failures.Add("$rel's root has no role=""img""") }
    $label = $svg.GetAttribute("aria-label")
    if ([string]::IsNullOrWhiteSpace($label)) { $failures.Add("$rel's root has no aria-label") }
    $style = ($doc.GetElementsByTagName("style") | ForEach-Object { $_.InnerText }) -join "`n"
    foreach ($c in $classes) {
        if ($style -notmatch "(^|[\s,}])\.$c\b[^{]*\{") { $failures.Add("$rel's <style> does not define .$c") }
    }
    $shown = ($label + " " + (($doc.GetElementsByTagName("text") | ForEach-Object { $_.InnerText }) -join " ")) -replace '\s+', ' '
    foreach ($m in $mentions) {
        if ($shown -notmatch "(?i)$m") { $failures.Add("$rel does not show /$m/ (in its text or aria-label)") }
    }
}

# The page embeds the file with ![alt](target), the target resolving to the
# file from the page's folder, and holds no mermaid block.
function Test-Page([string]$page, [string]$svgRel, [bool]$noMermaid) {
    $p = Join-Path $root $page
    $text = Get-Content -Raw -Encoding utf8 $p
    if ($noMermaid -and $text -match '(?m)^\s*```\s*mermaid') { $failures.Add("$page still holds a mermaid block") }
    $want = [System.IO.Path]::GetFullPath((Join-Path $root $svgRel))
    $found = $false
    foreach ($m in [regex]::Matches($text, '!\[([^\]]+)\]\(([^)\s]+)\)')) {
        $target = $m.Groups[2].Value
        if ($target -match '^[a-z]+:') { continue }
        $resolved = [System.IO.Path]::GetFullPath((Join-Path (Split-Path $p -Parent) $target))
        if ($resolved -eq $want -and (Test-Path $resolved) -and $m.Groups[1].Value.Trim() -ne "") { $found = $true }
    }
    if (-not $found) { $failures.Add("$page does not embed $svgRel with a description and a link that resolves") }
}

Test-Svg "docs/domain/images/iteration-light.svg" @("work", "gate[ -]review", "uphold", "replace", "review", "concur", "reject", "operator")
Test-Svg "docs/domain/images/task-lifecycle-light.svg" @("pending", "done", "blocked", "awaiting-operator", "task resume", "task reset")
Test-Svg "docs/domain/images/domain-model-light.svg" @("Iteration", "Task", "needs_operator", "awaiting-operator", "gate[ -]review")
Test-Svg "docs/guide/images/session-types-light.svg" @("gate[ -]review", "operator request", "awaiting-operator")

Test-Page "docs/domain/execution/execution-context.md" "docs/domain/images/iteration-light.svg" $true
Test-Page "docs/domain/execution/task.md" "docs/domain/images/task-lifecycle-light.svg" $true
Test-Page "docs/domain/domain-model.md" "docs/domain/images/domain-model-light.svg" $true
Test-Page "docs/guide/concepts.md" "docs/guide/images/session-types-light.svg" $false

if ($failures.Count -gt 0) {
    $failures | ForEach-Object { Write-Output "FAIL $_" }
    exit 1
}
Write-Output "ok   the diagrams"
exit 0
