package brief

import (
	"strings"
	"testing"
)

func TestExecutiveSummary(t *testing.T) {
	for lang, c := range map[string]struct{ fixture, heading, goal string }{
		"en": {"en", "## Executive summary", "**The goal:**"},
		"es": {"es", "## Resumen ejecutivo", "**El objetivo:**"},
	} {
		noGoal := "executive summary has no " + c.goal + " line"
		const noSummary = "no executive summary — nothing states the goal in a minute"
		const pass = "has an executive summary with its goal"
		cases := []struct {
			name   string
			mutate func(string) string
			marker Marker
			want   string
		}{
			{"both present", func(s string) string { return s }, Pass, pass},
			{"missing section", func(s string) string {
				return strings.Replace(s, c.heading, "## Other", 1)
			}, Warning, noSummary},
			{"missing goal line", func(s string) string {
				return strings.Replace(s, c.goal, "Goal:", 1)
			}, Warning, noGoal},
			{"goal line outside the section only", func(s string) string {
				return strings.Replace(s, c.goal, "Goal:", 1) + "\n## Extra\n\n" + c.goal + " elsewhere\n"
			}, Warning, noGoal},
		}
		for _, k := range cases {
			res := refsRun(t, lang, c.fixture, func(_, s string) string { return k.mutate(s) })
			var got []string
			for _, l := range res.Lines {
				if l.Text == pass || l.Text == noSummary || l.Text == noGoal {
					got = append(got, string(l.Marker)+" "+l.Text)
				}
			}
			if len(got) != 1 || got[0] != string(k.marker)+" "+k.want || res.Failed() {
				t.Errorf("%s/%s: %v", lang, k.name, res.Lines)
			}
		}
	}
}
