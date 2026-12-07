package schema

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

var invalidAt = map[string]string{
	"state":        "/status",
	"proposal":     "/outcome",
	"verdict":      "/criteria/0/met",
	"session":      "/is_error",
	"iteration":    "/gate/exit",
	"defect":       "/found-by",
	"intervention": "/phase",
	"install":      "/version",
	"metrics":      "/tasks/done",

	// The v2 contracts and gate-verdict/v1; a name ending in 2 is the v2 of the part before it.
	"state2":        "/status",
	"iteration2":    "/checks/0/exit",
	"session2":      "",
	"metrics2":      "/tasks/done",
	"metrics3":      "/agents/work",
	"metrics4":      "/agents/work",
	"iteration3":    "/second_review/verdict",
	"session4":      "",
	"gate-verdict":  "/tasks/0/findings/0/kind",
	"gate-verdict2": "/tasks/0/findings/0/kind",
	"verify":        "/findings/0/kind",
	"verify2":       "/not_run/0",

	// export/v1 has one fixture pair per record type; the name is the part before the dash.
	"export-brief":        "",
	"export-task":         "/attempts",
	"export-defect":       "/found_by",
	"export-intervention": "/phase",
}

// schemaName maps a fixture base to its schema: state2 is state/v2, export-task is export/v1,
// gate-verdict is gate-verdict/v1.
func schemaName(base string) string {
	if base == "gate-verdict" {
		return "gate-verdict/v1"
	}
	if n, ok := strings.CutSuffix(base, "2"); ok {
		return n + "/v2"
	}
	if n, ok := strings.CutSuffix(base, "3"); ok {
		return n + "/v3"
	}
	if n, ok := strings.CutSuffix(base, "4"); ok {
		return n + "/v4"
	}
	return strings.SplitN(base, "-", 2)[0] + "/v1"
}

func fixture(t *testing.T, n string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + n)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestNames(t *testing.T) {
	want := []string{"brief-review/v1", "copilot-models/v1", "defect/v1", "export/v1", "gate-ruling/v1", "gate-verdict/v1", "gate-verdict/v2", "install/v1", "intervention/v1", "intervention/v2", "iteration/v1", "iteration/v2", "iteration/v3", "metrics/v1", "metrics/v2", "metrics/v3", "metrics/v4", "proposal/v1", "request-ruling/v1", "self-update-list/v1", "self-update/v1", "session/v1", "session/v2", "session/v3", "session/v4", "session/v5", "state/v1", "state/v2", "verdict/v1", "verify/v1", "verify/v2"}
	if got := Names(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
}

func TestFixturesValidateAndFail(t *testing.T) {
	for base, ptr := range invalidAt {
		name := schemaName(base)
		t.Run(base, func(t *testing.T) {
			vs, err := Validate(name, fixture(t, base+".valid.json"))
			if err != nil || len(vs) != 0 {
				t.Fatalf("valid fixture: %v, %v", vs, err)
			}
			vs, err = Validate(name, fixture(t, base+".invalid.json"))
			if err != nil {
				t.Fatal(err)
			}
			if len(vs) != 1 || vs[0].Pointer != ptr || vs[0].Message == "" {
				t.Fatalf("invalid fixture violations = %+v, want one at %q", vs, ptr)
			}
		})
	}
}

func TestSchemaNameMustMatch(t *testing.T) {
	doc := strings.Replace(string(fixture(t, "verdict.valid.json")), "verdict/v1", "state/v1", 1)
	vs, _ := Validate("verdict/v1", []byte(doc))
	if len(vs) != 1 || vs[0].Pointer != "/schema" {
		t.Fatalf("got %+v", vs)
	}
}

func TestSessionTaskRule(t *testing.T) {
	valid := string(fixture(t, "session.valid.json"))
	plan := strings.Replace(valid, `"phase":"work"`, `"phase":"plan"`, 1)
	if vs, _ := Validate("session/v1", []byte(plan)); len(vs) != 1 {
		t.Fatalf("plan session with task: %+v", vs)
	}
	plan = strings.Replace(plan, `"task":"T1",`, "", 1)
	if vs, _ := Validate("session/v1", []byte(plan)); len(vs) != 0 {
		t.Fatalf("plan session without task: %+v", vs)
	}
	work := strings.Replace(valid, `"task":"T1",`, "", 1)
	if vs, _ := Validate("session/v1", []byte(work)); len(vs) != 1 {
		t.Fatalf("work session without task: %+v", vs)
	}
}

func TestNotJSONIsOneViolation(t *testing.T) {
	vs, err := Validate("state/v1", []byte("nope"))
	if err != nil || len(vs) != 1 || vs[0].Pointer != "" {
		t.Fatalf("got %+v, %v", vs, err)
	}
	vs, _ = Validate("state/v1", []byte("{} {}"))
	if len(vs) != 1 || vs[0].Pointer != "" {
		t.Fatalf("trailing data: %+v", vs)
	}
}

func TestUnknownName(t *testing.T) {
	for _, n := range []string{"nope/v1", "state", "../state/v1", "state/v9"} {
		if _, err := Document(n); err == nil {
			t.Errorf("Document(%q) succeeded", n)
		}
	}
}

func TestUnknownKeysAllowed(t *testing.T) {
	doc := strings.Replace(string(fixture(t, "proposal.valid.json")), `"task"`, `"x_new":{"a":1},"task"`, 1)
	if vs, _ := Validate("proposal/v1", []byte(doc)); len(vs) != 0 {
		t.Fatalf("%+v", vs)
	}
}

func TestSessionV2VerifyHasNoTask(t *testing.T) {
	valid := string(fixture(t, "session2.valid.json"))
	verify := strings.Replace(valid, `"phase":"gate-review"`, `"phase":"verify"`, 1)
	if vs, _ := Validate("session/v2", []byte(verify)); len(vs) != 0 {
		t.Fatalf("verify session without task: %+v", vs)
	}
	withTask := strings.Replace(verify, `"phase":"verify",`, `"phase":"verify","task":"T1",`, 1)
	if vs, _ := Validate("session/v2", []byte(withTask)); len(vs) != 1 {
		t.Fatalf("verify session with task: %+v", vs)
	}
}

func TestInstallModuleIsOptionalString(t *testing.T) {
	valid := string(fixture(t, "install.valid.json"))
	withModule := strings.Replace(valid, `"commit":"abc1234",`, `"commit":"abc1234","module":"v0.1.0",`, 1)
	for name, doc := range map[string]string{"without module": valid, "string module": withModule} {
		if vs, err := Validate("install/v1", []byte(doc)); err != nil || len(vs) != 0 {
			t.Errorf("%s: %+v %v", name, vs, err)
		}
	}
	notString := strings.Replace(valid, `"commit":"abc1234",`, `"commit":"abc1234","module":5,`, 1)
	if vs, _ := Validate("install/v1", []byte(notString)); len(vs) == 0 {
		t.Error("a module that is not a string was accepted")
	}
}

// The B29 schemas: brief-review/v1 and session/v5 are checked against the same fixtures as the gate.
func TestBriefReviewAndSession5(t *testing.T) {
	brief := func(extra string) string {
		return `{"schema":"brief-review/v1","brief":"B1-x.loop-brief","verdict":"PASS","findings":[]` + extra + `}`
	}
	finding := `{"kind":"fact","section":"S","summary":"x"}`
	cases := []struct {
		name, schema, doc string
		ok                bool
	}{
		{"pass empty", "brief-review/v1", brief(""), true},
		{"pass with finding", "brief-review/v1", strings.Replace(brief(""), `[]`, `[`+finding+`]`, 1), true},
		{"fix full", "brief-review/v1", `{"schema":"brief-review/v1","brief":"B1-x.loop-brief","verdict":"FIX","findings":[{"kind":"decision","section":"S","summary":"x","evidence":"e","fix":"f"}],"decisions":["d"],"checked":"c","header":"h"}`, true},
		{"fix empty", "brief-review/v1", strings.Replace(brief(""), "PASS", "FIX", 1), false},
		{"ask empty", "brief-review/v1", strings.Replace(brief(""), "PASS", "ASK", 1), false},
		{"verdict ok", "brief-review/v1", strings.Replace(brief(""), "PASS", "OK", 1), false},
		{"extra key", "brief-review/v1", brief(`,"extra":1`), false},
		{"bad kind", "brief-review/v1", strings.Replace(brief(""), `[]`, `[{"kind":"style","section":"S","summary":"x"}]`, 1), false},
		{"empty section", "brief-review/v1", strings.Replace(brief(""), `[]`, `[{"kind":"fact","section":"","summary":"x"}]`, 1), false},
		{"empty summary", "brief-review/v1", strings.Replace(brief(""), `[]`, `[{"kind":"fact","section":"S","summary":""}]`, 1), false},
		{"decisions number", "brief-review/v1", brief(`,"decisions":[1]`), false},
		{"no brief", "brief-review/v1", `{"schema":"brief-review/v1","verdict":"PASS","findings":[]}`, false},
		{"brief bare suffix", "brief-review/v1", strings.Replace(brief(""), "B1-x.loop-brief", ".loop-brief", 1), true},
		{"brief slash path", "brief-review/v1", strings.Replace(brief(""), "B1-x.loop-brief", "docs/briefs/B1-x.loop-brief", 1), false},
		{"brief backslash path", "brief-review/v1", strings.Replace(brief(""), "B1-x.loop-brief", `docs\\briefs\\B1-x.loop-brief`, 1), false},
		{"brief with md", "brief-review/v1", strings.Replace(brief(""), "B1-x.loop-brief", "B1-x.loop-brief.md", 1), false},
		{"brief b", "brief-review/v1", strings.Replace(brief(""), "B1-x.loop-brief", "b", 1), false},
	}
	sess := func(phase, extra string) string {
		return `{"schema":"session/v5","run_id":"r","iteration":0,"phase":"` + phase + `","agent":"claude","model":"opus","effort":null,"models_used":{},"started":"2099-01-01T00:00:00Z","ended":"2099-01-01T00:01:00Z","duration_ms":1,"wall_ms":1,"cost_usd":0,"cost_source":"reported","turns":1,"is_error":false,"permission_denials":[]` + extra + `}`
	}
	cases = append(cases, []struct {
		name, schema, doc string
		ok                bool
	}{
		{"v5 review-brief", "session/v5", sess("review-brief", ""), true},
		{"v5 review-brief with task", "session/v5", sess("review-brief", `,"task":"T1"`), false},
		{"v5 work with task", "session/v5", sess("work", `,"task":"T1"`), true},
		{"v5 work without task", "session/v5", sess("work", ""), false},
		{"v5 bad phase", "session/v5", sess("deploy", ""), false},
		{"v5 claude estimated", "session/v5", strings.Replace(sess("plan", ""), `"reported"`, `"estimated"`, 1), false},
		{"v4 refuses review-brief", "session/v4", strings.Replace(sess("review-brief", ""), "session/v5", "session/v4", 1), false},
	}...)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			vs, err := Validate(c.schema, []byte(c.doc))
			if err != nil {
				t.Fatal(err)
			}
			if (len(vs) == 0) != c.ok {
				t.Fatalf("violations = %+v, want ok=%v", vs, c.ok)
			}
		})
	}
}

// The planted verify/v2 reports: each is refused, and a verify/v1 report is not a verify/v2 one.
func TestVerifyV2PlantedInvalid(t *testing.T) {
	for _, n := range []string{"verify2-v1-report", "verify2-no-complete", "verify2-not-run-no-reason"} {
		vs, err := Validate("verify/v2", fixture(t, n+".invalid.json"))
		if err != nil || len(vs) == 0 {
			t.Fatalf("%s: violations = %v, err = %v, want a refusal", n, vs, err)
		}
	}
}
