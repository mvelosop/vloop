# T1 - C5: doctor's self-hosting row accepts an installed candidate.
. (Join-Path $PSScriptRoot "harness.ps1")

$noCommit = "this binary carries no commit — build releases with the stamped build in docs/guide/concepts.md"

$h = New-GateHarness -WithGit
try {
    $rows = @(
        @("v0.15.0-rc.7", "unknown", "pass", "", "an installed candidate"),
        @("v0.9.0-beta.1", "unknown", "pass", "", "any pre-release suffix is a candidate"),
        @("v0.8.0-rc1", "unknown", "pass", "", "a suffix without a dot"),
        @("v0.8.0", "unknown", "pass", "", "an installed release"),
        @("v0.15.0-rc.7.0.20261204094055-abcdef123456", "unknown", "warning", $noCommit, "a pseudo-version after a candidate"),
        @("v0.8.1-0.20260101000000-abcdef123456", "unknown", "warning", $noCommit, "a pseudo-version after a release"),
        @("v0.0.0-20260101000000-abcdef123456", "unknown", "warning", $noCommit, "a pseudo-version with no tag before it"),
        @("v0.15.0-rc.7+dirty", "unknown", "warning", $noCommit, "a candidate with a + suffix"),
        @("v0.15.0+dirty", "unknown", "warning", $noCommit, "a release with a + suffix"),
        @("", "unknown", "warning", $noCommit, "no module version"),
        @("v0.15.0-rc.7", "", "pass", "", "an installed candidate, empty commit")
    )
    foreach ($row in $rows) {
        $c = New-GateCase $h -Module $row[0]
        $env:VLOOP_GATE_VERSION = "0.15.0"
        $env:VLOOP_GATE_COMMIT = $row[1]
        $repo = New-GateRepo $c -GoModule "github.com/mvelosop/vloop"
        $got = Get-DoctorRow $c $repo "self-hosting"
        Assert-Equal $got.result $row[2] "$($row[4]) ($($row[0])): result"
        Assert-Equal $got.message $row[3] "$($row[4]) ($($row[0])): message"
    }
} finally {
    Remove-GateHarness $h
}
