# T6 - the close: every earlier gate at once (T2 to T4 hold the brief's worked
# example line by line), then one machine going through a whole cycle, its
# channel known only from the vloop that runs.
. (Join-Path $PSScriptRoot "../T1/harness.ps1")

$pwsh = (Get-Process -Id $PID).Path
foreach ($t in @("T1", "T2", "T3", "T4", "T5")) {
    & $pwsh -NoProfile -File (Join-Path $PSScriptRoot "../$t/gate.ps1")
    Assert-Equal $LASTEXITCODE 0 "the $t gate"
}

$h = New-GateHarness
try {
    $c = New-GateCase $h -Module "v0.14.0"
    $env:FAKE_GO_INSTALL_EXE = $h.Runner
    $rcs = "v0.14.0,v0.15.0-rc.9"
    # running, @latest, -versions, arguments, the lines before the plugins', the version left running
    $walk = @(
        @("v0.14.0", "v0.14.0", $rcs, @("--channel", "rc"), "v0.15.0-rc.9", $false),
        @("v0.15.0-rc.9", "v0.14.0", "$rcs,v0.15.0-rc.10", @(), "v0.15.0-rc.10", $false),
        @("v0.15.0-rc.10", "v0.15.0", "$rcs,v0.15.0-rc.10,v0.15.0", @(), "v0.15.0", $true),
        @("v0.15.0", "v0.15.0", "$rcs,v0.15.0-rc.10,v0.15.0,v0.16.0-rc.1", @(), "", $false),
        @("v0.15.0", "v0.15.0", "$rcs,v0.15.0-rc.10,v0.15.0,v0.16.0-rc.1", @("--channel", "rc"), "v0.16.0-rc.1", $false),
        @("v0.16.0-rc.1", "v0.15.0", "$rcs,v0.15.0-rc.10,v0.15.0,v0.16.0-rc.1", @("--channel", "stable"), "v0.15.0", $false),
        @("v0.15.0", "v0.15.0", "$rcs,v0.15.0-rc.10,v0.15.0,v0.16.0-rc.1", @(), "", $false)
    )
    $n = 0
    foreach ($s in $walk) {
        $n++
        $env:VLOOP_GATE_MODULE = $s[0]
        $env:VLOOP_GATE_VERSION = $s[0].TrimStart("v")
        $env:FAKE_GO_LATEST = $s[1]
        $env:FAKE_GO_VERSIONS = $s[2]
        $r = Invoke-GateCommand $c.Exe (@("self-update") + $s[3])
        if ($s[4]) {
            $want = @("installing vloop $($s[4]) (from $($s[0]))…", "installed vloop $($s[4]) at $($c.GobinShown)")
            if ($s[5]) { $want += Get-LeavingLine $s[4] }
            $want += $script:NoPlugins + @($script:Next)
        } else {
            $want = @("vloop $($s[0]) is up to date (latest release $($s[1]))") + $script:NoPlugins
        }
        Assert-Result $r $want "the cycle, step $n"
    }
    $left = @(Get-ChildItem -LiteralPath $c.Home -Recurse -File -Force)
    Assert-Equal $left.Count 0 "the channel is stored nowhere, but the home holds: $($left.FullName -join ', ')"
} finally {
    Remove-GateHarness $h
}
