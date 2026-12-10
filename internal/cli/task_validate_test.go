package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validateRepo(t *testing.T, cfg string) string {
	t.Helper()
	root := taskRepo(t, cfg)
	t.Setenv("VLOOP_AREAS", "")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestTaskValidateOK(t *testing.T) {
	root := validateRepo(t, "")
	code, out, errOut := run(t, "-C", root, "task", "validate")
	if code != 0 || out != "plan ok\n" || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestTaskValidateProblems(t *testing.T) {
	root := validateRepo(t, "areas = [\"cli\", \"docs\"]\n")
	before, _ := os.ReadFile(filepath.Join(root, ".vloop", "state", "state.json"))
	code, out, errOut := run(t, "-C", root, "task", "validate")
	want := "✗ T2: area \"config\" is not in areas (cli, docs)\n" +
		"✗ T3: no area — areas is set\n" +
		"2 problem(s)\n"
	if code != 1 || out != want || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	after, _ := os.ReadFile(filepath.Join(root, ".vloop", "state", "state.json"))
	if string(before) != string(after) {
		t.Fatal("validate modified the plan")
	}
}

func TestTaskValidateJSON(t *testing.T) {
	root := validateRepo(t, "areas = [\"cli\", \"docs\"]\n")
	code, out, _ := run(t, "-C", root, "task", "validate", "--json")
	var got struct {
		OK       bool
		Problems []string
		Warnings []string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 1 || got.OK || len(got.Problems) != 2 {
		t.Fatalf("code %d out %q err %v", code, out, err)
	}
	root = validateRepo(t, "")
	code, out, _ = run(t, "-C", root, "task", "validate", "--json")
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || !got.OK || len(got.Problems) != 0 {
		t.Fatalf("code %d out %q err %v", code, out, err)
	}
}

func TestTaskValidateNoPlan(t *testing.T) {
	root := statusRepo(t, "")
	code, out, errOut := run(t, "-C", root, "task", "validate")
	if code != 1 || out != "" || errOut != "vloop: no plan — vloop run <brief> makes one\n" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	code, out, _ = run(t, "-C", root, "task", "validate", "--json")
	if code != 1 || !strings.Contains(out, `"error"`) {
		t.Fatalf("code %d out %q", code, out)
	}
}

// shapeRepo is a plan with a valid structure whose T1 gate folder holds a
// helper calling sh, on the platforms given.
func shapeRepo(t *testing.T, cfg string) string {
	t.Helper()
	root := validateRepo(t, "shell = \"pwsh\"\n"+cfg)
	writeGateFile(t, root, "T1", "common.ps1", "sh -c \"echo hi\"\n")
	return root
}

func writeGateFile(t *testing.T, root, id, name, content string) {
	t.Helper()
	dir := filepath.Join(root, ".vloop", "state", "gates", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const shapeProblem = "gate shape rejected: T1  .vloop/state/gates/T1/common.ps1 calls sh, which is not on every platform in platforms (macos, windows); use a pwsh cmdlet or the project's own toolchain"

func TestTaskValidateGateShape(t *testing.T) {
	root := shapeRepo(t, "platforms = [\"macos\", \"windows\"]\n")
	code, out, errOut := run(t, "-C", root, "task", "validate")
	if code != 1 || out != "✗ "+shapeProblem+"\n1 problem(s)\n" || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	code, out, _ = run(t, "-C", root, "task", "validate", "--json")
	var got struct {
		OK       bool
		Problems []string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 1 || got.OK || len(got.Problems) != 1 || got.Problems[0] != shapeProblem {
		t.Fatalf("code %d out %q err %v", code, out, err)
	}
}

func TestTaskValidateStrayGateFolder(t *testing.T) {
	root := validateRepo(t, "")
	writeGateFile(t, root, "T9", "gate.ps1", "Write-Output hi\n")
	code, out, errOut := run(t, "-C", root, "task", "validate")
	want := "✗ .vloop/state/gates/T9 is a gate folder for T9, which is not a task of the plan\n1 problem(s)\n"
	if code != 1 || out != want || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestTaskValidateOnePlatform(t *testing.T) {
	root := shapeRepo(t, "platforms = [\"macos\"]\n")
	code, out, errOut := run(t, "-C", root, "task", "validate")
	if code != 0 || out != "plan ok\n" || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestTaskValidateStructureHidesGateShape(t *testing.T) {
	root := shapeRepo(t, "platforms = [\"macos\", \"windows\"]\nareas = [\"cli\", \"docs\"]\n")
	writeGateFile(t, root, "T9", "gate.ps1", "Write-Output hi\n")
	code, out, _ := run(t, "-C", root, "task", "validate")
	if code != 1 || strings.Contains(out, "gate shape") || strings.Contains(out, "T9") || !strings.HasSuffix(out, "2 problem(s)\n") {
		t.Fatalf("code %d out %q", code, out)
	}
}
