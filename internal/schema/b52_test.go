package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestB52Records judges each document in testdata/b52 as its name says:
// <schema>-v<N>.valid.* must validate, <schema>-v<N>.invalid.* must not.
func TestB52Records(t *testing.T) {
	files, err := filepath.Glob("testdata/b52/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no b52 fixtures: %v", err)
	}
	for _, f := range files {
		base := filepath.Base(f)
		stem, rest, _ := strings.Cut(base, ".")
		i := strings.LastIndex(stem, "-v")
		name := stem[:i] + "/" + stem[i+1:]
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		vs, err := Validate(name, b)
		if err != nil {
			t.Fatalf("%s: %v", base, err)
		}
		if strings.HasPrefix(rest, "valid") && len(vs) != 0 {
			t.Errorf("%s should be valid: %+v", base, vs)
		}
		if strings.HasPrefix(rest, "invalid") && len(vs) == 0 {
			t.Errorf("%s should be invalid", base)
		}
	}
}
