package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMain points HOME, USERPROFILE and CLAUDE_CONFIG_DIR at a temporary
// directory before any test runs, so no test reads or writes the real
// ~/.claude/ or ~/.claude.json, or can run the real claude on its registration.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "vloop-driver-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	os.Setenv("HOME", dir)
	os.Setenv("USERPROFILE", dir)
	os.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(dir, ".claude"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
