package main

import (
	"strings"
	"testing"
)

func TestB59BriefNewWritesExecutiveSummary(t *testing.T) {
	t.Parallel()
	for lang, c := range map[string]struct{ heading, goal string }{
		"en": {"## Executive summary", "**The goal:**"},
		"es": {"## Resumen ejecutivo", "**El objetivo:**"},
	} {
		s := newScratch(t)
		expect(t, s.run(nil, "config", "set", "language", lang), 0, "", "")
		r := s.run(nil, "brief", "new", "demo")
		if r.code != 0 {
			t.Fatalf("%s: %+v", lang, r)
		}
		rel := strings.TrimSpace(strings.SplitN(r.out, "\n", 2)[0])
		text := "\n" + strings.ReplaceAll(s.read(rel), "\r\n", "\n")
		if !strings.Contains(text, "\n"+c.heading+"\n") || !strings.Contains(text, "\n"+c.goal+" ") {
			t.Errorf("%s: no summary or goal line in %s:\n%s", lang, rel, text)
		}
	}
}
