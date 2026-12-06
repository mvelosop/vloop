package metrics

import (
	"fmt"
	"io"
	"math"
	"path"
	"strconv"
	"strings"
	"text/tabwriter"
)

// thousands writes n with `,` separators.
func thousands(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

func minutes(ms int64) string { return fmt.Sprintf("%.1f", float64(ms)/60000) }

func optMinutes(ms *int64) string {
	if ms == nil {
		return "n/a"
	}
	return minutes(*ms)
}

func optFloat(f *float64, format string) string {
	if f == nil {
		return "n/a"
	}
	return fmt.Sprintf(format, *f)
}

func minSec(ms int64) string {
	s := int64(math.Round(float64(ms) / 1000))
	return fmt.Sprintf("%dm%02ds", s/60, s%60)
}

func dashPtr(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}

func joinModels(l []string) string { return dash(strings.Join(l, ",")) }

// efficiency is the removal efficiency as a whole percentage, or n/a.
func efficiency(d ReportDefects) string {
	c := DefectCounts{InLoop: d.InLoop, Operator: d.Operator, Escaped: d.Escaped}
	if p := c.RemovalEfficiency(); p != nil {
		return fmt.Sprintf("%d%%", *p)
	}
	return "n/a"
}

// unclassified is true when a brief delivered no line classified as code or
// test, so a zero in those columns would read as delivered nothing.
func unclassified(l JSONLines) bool { return l.Code == 0 && l.Test == 0 }

// codeTestCols is the delivered code and test columns, n/a where nothing was
// classified as either.
func codeTestCols(l JSONLines) (string, string) {
	if unclassified(l) {
		return "n/a", "n/a"
	}
	return thousands(l.Code), thousands(l.Test)
}

func PrintSummary(out io.Writer, r *Report) {
	merged := "not merged"
	if r.Merged != nil {
		merged = "merged " + (*r.Merged)[:min(7, len(*r.Merged))]
	}
	fmt.Fprintf(out, "%s  %s · %s\n", r.RunID, dash(r.Status), merged)
	planned := fmt.Sprintf("%d planned", r.Tasks.Planned)
	if e := r.Tasks.Estimate; e != nil {
		planned += fmt.Sprintf(" (brief said %d–%d)", e.Min, e.Max)
	}
	fmt.Fprintf(out, " tasks     %s · %d done · %d blocked · first-pass %d/%d\n",
		planned, r.Tasks.Done, r.Tasks.Blocked, r.Tasks.FirstPass, r.Tasks.Planned)
	line := func(prefix, name string, l JSONLines, tail string) {
		fmt.Fprintf(out, "%s%-10s code %s · test %s · docs %s · %s\n", prefix, name,
			thousands(l.Code), thousands(l.Test), thousands(l.Docs), tail)
	}
	line(" size      ", "delivered", r.Size.Delivered, "test:code "+optFloat(r.Size.TestCodeRatio, "%.2f"))
	if n := r.Size.Delivered.Other; n > 0 && unclassified(r.Size.Delivered) {
		fmt.Fprintf(out, "           %s delivered lines match no stack in metrics.stacks\n", thousands(n))
	}
	line("           ", "churn", r.Size.Churn, "rework "+optFloat(r.Size.Rework, "%.2f"))
	t := r.Time
	// The gate review (v2) is shown only for a brief that had one, so a v1
	// brief's summary is unchanged.
	gr := r.Cost.GateReview != 0 || t.GateReviewMS != 0 || len(r.Models.GateReview) > 0
	grTime, grCost, grModels := "", "", ""
	if gr {
		grTime = " · gate review " + minutes(t.GateReviewMS) + " min"
		grCost = fmt.Sprintf(" · gate review %.2f", r.Cost.GateReview)
		grModels = " · gate review " + joinModels(r.Models.GateReview)
	}
	if r.Time.VerifyMS != nil && r.Cost.VerifyUSD != nil && r.Models.Verify != nil {
		grTime += " · verify " + minutes(*r.Time.VerifyMS) + " min"
		grCost += fmt.Sprintf(" · verify %.2f", *r.Cost.VerifyUSD)
		grModels += " · verify " + joinModels(*r.Models.Verify)
	}
	second, secondCost := "", ""
	if r.SecondReview.Sessions > 0 {
		second = " · second review " + minutes(r.SecondReview.TimeMS)
		secondCost = fmt.Sprintf(" · second review %.2f", r.SecondReview.CostUSD)
	}
	fmt.Fprintf(out, " time      agent %s min (work %s · review %s%s) · plan %s min%s · gates %s · wall %s min\n",
		minutes(t.AgentMS), minutes(t.WorkMS), minutes(t.ReviewMS), second, minutes(t.PlanMS), grTime, optMinutes(t.GatesMS), optMinutes(t.WallMS))
	fmt.Fprintf(out, " rate      %s code lines/min · %s incl. tests\n",
		optFloat(r.Rate.CodePerMin, "%.1f"), optFloat(r.Rate.CodeTestPerMin, "%.1f"))
	per1k := "n/a"
	if r.Cost.Per1000Code != nil {
		per1k = fmt.Sprintf("$%.2f", *r.Cost.Per1000Code)
	}
	// Credits are reported only by agents whose cost is estimated from them.
	approx := ""
	if r.Credits.Total > 0 {
		approx = "≈"
	}
	fmt.Fprintf(out, " cost      %s$%.2f · plan %.2f · work %.2f · review %.2f%s%s · %s/kloc\n",
		approx, r.Cost.Total, r.Cost.Plan, r.Cost.Work, r.Cost.Review, secondCost, grCost, per1k)
	fmt.Fprintf(out, " models    plan %s · work %s · review %s%s\n",
		joinModels(r.Models.Plan), joinModels(r.Models.Work), joinModels(r.Models.Review), grModels)
	fmt.Fprintf(out, " defects   in-loop %d · operator %d · escaped %d · removal efficiency %s\n",
		r.Defects.InLoop, r.Defects.Operator, r.Defects.Escaped, efficiency(r.Defects))
	if g, o := r.Escalations.GateDisputes, r.Escalations.OperatorRequests; g.Raised >= 1 || o.Raised >= 1 {
		fmt.Fprintf(out, " escalations  gate disputes %d (replaced %d · upheld %d · to the operator %d) · operator requests %d (concurred %d · rejected %d)\n",
			g.Raised, g.Replaced, g.Upheld, g.ToOperator, o.Raised, o.Concurred, o.Rejected)
	}
	ia := r.Interventions.ByAgreement
	fmt.Fprintf(out, " interventions  %d · recommended %d · other-option %d · adjusted %d · different %d · no-options %d\n",
		r.Interventions.Total, ia.Recommended, ia.OtherOption, ia.Adjusted, ia.Different, ia.NoOptions)
	if in := r.Instructions; in != nil {
		w := func(n *int) string {
			if n == nil {
				return "n/a"
			}
			return thousands(*n)
		}
		verify := ""
		if in.Verify != nil {
			verify = " · verify " + w(in.Verify)
		}
		fmt.Fprintf(out, " instructions  plan %s · gate review %s · work %s · review %s%s words · guidelines %d rules\n",
			w(in.Plan), w(in.GateReview), w(in.Work), w(in.Review), verify, in.GuidelinesRules)
	}
	if n := len(r.Records.Missing); n > 0 {
		var l []string
		for _, m := range r.Records.Missing {
			l = append(l, fmt.Sprintf("%s %s (iteration %d)", m.Task, m.Phase, m.Iteration))
		}
		fmt.Fprintf(out, " records   %d session record(s) missing: %s — their time and cost are not counted\n", n, strings.Join(l, ", "))
	}
}

func PrintByTask(out io.Writer, r *Report) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "id\tarea\tkind\tatt\tcode+\ttest+\tdocs+\tother+\ttest:code\t$/kloc\tagent\tcost\tmodel")
	for _, t := range r.ByTask {
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t$%.2f\t%s\n", t.ID, dashPtr(t.Area), dashPtr(t.Kind), t.Attempts,
			thousands(t.Churn.Code), thousands(t.Churn.Test), thousands(t.Churn.Docs), thousands(t.Churn.Other),
			dashFloat(t.TestCodeRatio), dashFloat(t.Per1000CodeUSD), minSec(t.AgentMS), t.CostUSD, joinModels(t.Models))
	}
	w.Flush()
}

// PrintBySession prints the brief's sessions one per row.
func PrintBySession(out io.Writer, r *Report) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "run\t#\tphase\ttask\tagent\tmodel\ttime\tcost\tsource\tcredits\tturns\tdenied\terror")
	for _, s := range r.BySession {
		credits, turns, errc := "-", "-", "-"
		if s.Credits != nil {
			credits = fmt.Sprintf("%.2f", *s.Credits)
		}
		if s.Turns != nil {
			turns = strconv.Itoa(*s.Turns)
		}
		if s.IsError {
			errc = "yes"
		}
		fmt.Fprintf(w, "%s\t%03d\t%s\t%s\t%s\t%s\t%s\t$%.2f\t%s\t%s\t%s\t%d\t%s\n", path.Base(s.Folder), s.Seq, s.Phase,
			dashPtr(s.Task), s.Agent, dashPtr(s.Model), minSec(s.TimeMS), s.CostUSD, dashPtr(s.CostSource), credits, turns, s.PermissionDenials, errc)
	}
	w.Flush()
}

func PrintBriefTable(out io.Writer, rs []*Report) { printBriefTable(out, nil, rs) }

// PrintWorkspaceTable is PrintBriefTable with a leading repo column: repos[i]
// names the repository of rs[i].
func PrintWorkspaceTable(out io.Writer, repos []string, rs []*Report) {
	if repos == nil {
		repos = []string{}
	}
	printBriefTable(out, repos, rs)
}

func printBriefTable(out io.Writer, repos []string, rs []*Report) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	lead, head := "", ""
	if repos != nil {
		head = "repo\t"
	}
	fmt.Fprintln(w, head+"brief\ttasks\tfirst-pass\tcode\ttest\ttest:code\tagent\t$/kloc\tin-loop\toperator\tescaped\tefficiency")
	for i, r := range rs {
		if repos != nil {
			lead = repos[i] + "\t"
		}
		per1k := "n/a"
		if r.Cost.Per1000Code != nil {
			per1k = fmt.Sprintf("%.2f", *r.Cost.Per1000Code)
		}
		code, test := codeTestCols(r.Size.Delivered)
		fmt.Fprintf(w, "%s%s\t%d\t%d/%d\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%s\n", lead, r.RunID, r.Tasks.Planned,
			r.Tasks.FirstPass, r.Tasks.Planned, code, test,
			optFloat(r.Size.TestCodeRatio, "%.2f"), minutes(r.Time.AgentMS), per1k,
			r.Defects.InLoop, r.Defects.Operator, r.Defects.Escaped, efficiency(r.Defects))
	}
	w.Flush()
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// dashFloat is f with two decimals, or - where it is nil.
func dashFloat(f *float64) string {
	if f == nil {
		return "-"
	}
	return fmt.Sprintf("%.2f", *f)
}
