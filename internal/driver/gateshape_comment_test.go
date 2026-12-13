package driver

import (
	"testing"

	"github.com/mvelosop/vloop/internal/state"
)

func TestGateShapeProblemsSkipComments(t *testing.T) {
	const refused = "gate shape rejected: T1  .vloop/state/gates/T1/check.ps1 calls bash, which is not on every platform in platforms (macos, windows); use a pwsh cmdlet or the project's own toolchain"
	cases := []struct {
		name, script string
		refused      bool
	}{
		{"shebang", "#!/usr/bin/env pwsh\nWrite-Output ok", false},
		{"line comment", "# runs a step (bash x.sh)\nWrite-Output ok", false},
		{"block comment", "<#\nbash x.sh runs first\n#>\nWrite-Output ok", false},
		{"# in a quoted string", "Write-Output 'a # (bash x.sh)'", false},
		{"call after a comment line", "# a note\n& bash x.sh", true},
		{"# inside a word", "Write-Output a#b (bash x.sh)", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writePlanTestFile(t, root, ".vloop/config.toml", "platforms = [\"windows\", \"macos\"]\n")
			writePlanTestFile(t, root, state.GateFolder("T1")+"/check.ps1", c.script)
			p := &state.Plan{Tasks: []state.Task{{ID: "T1", Verify: "pwsh -NoProfile -File .vloop/state/gates/T1/check.ps1"}}}
			got := GateShapeProblems(root, p)
			if c.refused && (len(got) != 1 || got[0] != refused) {
				t.Errorf("problems = %q, want %q", got, refused)
			}
			if !c.refused && len(got) != 0 {
				t.Errorf("problems = %q, want none", got)
			}
		})
	}
}

func TestFirstPlatformSpecificCommandComments(t *testing.T) {
	for script, want := range map[string]string{
		"\ufeff#!/usr/bin/env pwsh\nok":              "",
		"ok # see (bash x.sh)":                       "",
		"ok;# bash x.sh":                             "",
		"ok |# bash x.sh":                            "",
		"ok &# bash x.sh":                            "",
		"if ($a) {# bash x.sh\n}":                    "",
		"(# bash x.sh\n)":                            "",
		"ok <# (bash x.sh) #> done":                  "",
		"Write-Output \"a # (bash x.sh)\"":           "",
		"Write-Output \"a `\" # (bash x.sh)\"":       "",
		"ok # note\nbash x.sh":                       "bash",
		"ok # note\r\nbash x.sh":                     "bash",
		"<#\nnote\n#>\n& bash x.sh":                  "bash",
		"<# note #> bash x.sh":                       "bash",
		"Write-Output a#b (bash x.sh)":               "bash",
		"Write-Output a<# (bash x.sh) #>":            "bash",
		"Write-Output `# (bash x.sh)":                "bash",
		"Write-Output a` # (bash x.sh)":              "bash",
		"Write-Output ${# }; bash x.sh":              "bash",
		"$a = @\"\nsay \"x\" <# \n\"@\nbash x.sh":    "bash",
		"$a = @'\nit's ' # x\n'@; bash x.sh":         "bash",
		"Write-Output \"a `\" # b `\" \"; bash x.sh": "bash",
	} {
		if got := FirstPlatformSpecificCommand(script); got != want {
			t.Errorf("FirstPlatformSpecificCommand(%q) = %q, want %q", script, got, want)
		}
	}
}
