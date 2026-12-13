package main

import (
	"strings"
	"testing"
)

// vloop init's section of CLAUDE.md ends by saying vloop upgrade rewrites it,
// and the text outside the markers stays byte for byte.
func TestB59SectionLastLine(t *testing.T) {
	t.Parallel()
	r := b5New(t, false, false)
	r.write("go.mod", "module example.com/shop\n")
	const mine = "# Mine\n\nKeep this.\n"
	r.write("CLAUDE.md", mine)
	b5Code(t, r.run("0.2.0", "init"), 0)

	got := r.read("CLAUDE.md")
	if !strings.HasPrefix(got, mine+"\n<!-- vloop:begin -->\n") {
		t.Errorf("text before the section changed: %q", got)
	}
	const end = "\nWritten by vloop 0.2.0. `vloop upgrade` rewrites this section, from its vloop:begin comment to its vloop:end comment, so edits here are lost; put your own rules outside it.\n<!-- vloop:end -->\n"
	if !strings.HasSuffix(got, end) {
		t.Errorf("CLAUDE.md does not end with %q: %q", end, got)
	}
}
