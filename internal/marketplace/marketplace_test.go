package marketplace

import (
	"os"
	"path/filepath"
	"testing"
)

func writeIn(t *testing.T, dir, rel, content string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadShownNamedMatch(t *testing.T) {
	dir := t.TempDir()
	reg := writeIn(t, dir, "reg.json", `{"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "stable"}}}`)
	got, err := Read(reg, "")
	if err != nil || !got.Exists {
		t.Fatalf("registration: %+v %v", got, err)
	}
	if got.Shown("not registered") != "stable" || got.Named() != "mvelosop/vloop@stable" {
		t.Errorf("shown %q named %q", got.Shown("x"), got.Named())
	}
	unpinned := Source{Exists: true, Source: "github", Repo: "mvelosop/vloop"}
	if unpinned.Shown("x") != "unpinned" || unpinned.Named() != "mvelosop/vloop" {
		t.Errorf("unpinned: %q %q", unpinned.Shown("x"), unpinned.Named())
	}
	other := Source{Exists: true, Source: "git", URL: "https://example.com/v.git"}
	if other.Shown("x") != "not github mvelosop/vloop" || other.Named() != "git https://example.com/v.git" {
		t.Errorf("other: %q %q", other.Shown("x"), other.Named())
	}
	if p := (Source{Exists: true, Source: "directory", Path: "/p"}); p.Named() != "directory /p" {
		t.Errorf("path: %q", p.Named())
	}
	if (Source{}).Shown("undeclared") != "undeclared" {
		t.Error("missing source")
	}
	if !got.Matches(Source{Exists: true, Source: "github", Repo: "mvelosop/vloop", Ref: "stable"}) || got.Matches(unpinned) {
		t.Error("match")
	}

	pin := writeIn(t, dir, "settings.json", `{"extraKnownMarketplaces": {"vloop": {"source": {"source": "github", "repo": "mvelosop/vloop", "ref": "v1"}}}}`)
	if p, err := Read(pin, "extraKnownMarketplaces"); err != nil || p.Ref != "v1" {
		t.Errorf("pin: %+v %v", p, err)
	}
	none := writeIn(t, dir, "none.json", `{"model": "x"}`)
	if p, err := Read(none, "extraKnownMarketplaces"); err != nil || p.Exists {
		t.Errorf("no entry: %+v %v", p, err)
	}
	if p, err := Read(filepath.Join(dir, "missing.json"), ""); err != nil || p.Exists {
		t.Errorf("missing file: %+v %v", p, err)
	}
	bad := writeIn(t, dir, "bad.json", "{")
	if _, err := Read(bad, ""); err == nil {
		t.Error("unparsable file read without error")
	}
}
