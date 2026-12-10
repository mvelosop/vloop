package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sessionRecord(t *testing.T, root, rel, agent, model, ended string, used map[string]float64) {
	t.Helper()
	doc := map[string]any{"model": model, "ended": ended}
	if agent != "" {
		doc["agent"] = agent
	}
	mu := map[string]any{}
	for k, v := range used {
		mu[k] = map[string]any{"cost_usd": v}
	}
	doc["models_used"] = mu
	raw, _ := json.Marshal(doc)
	writeIn(t, root, rel, string(raw))
}

func sessionRows(e *doctorEnv) map[string]doctorCheck {
	m := map[string]doctorCheck{}
	for _, c := range e.rows() {
		if strings.HasPrefix(c.Name, "session ") {
			m[c.Name] = c
		}
	}
	return m
}

func TestDoctorSessionRows(t *testing.T) {
	e := newDoctorEnv(t)
	e.t.Setenv("VLOOP_MODEL_REVIEW", "haiku")
	e.write(".vloop/config.toml", "model.work = \"opus\"\nrun.verify = \"false\"\n")
	e.write(".vloop/config.local.toml", "effort.plan = \"high\"\n")
	sessionRecord(t, e.repo, ".vloop/state/runs/A/1/sessions/1.json", "claude", "sonnet", "2026-12-01T10:00:00Z", map[string]float64{"claude-sonnet-5-5": 0.2, "claude-haiku-4-5": 0.01})
	sessionRecord(t, e.repo, ".vloop/state/runs/A/1/sessions/2.json", "", "sonnet", "2026-11-01T10:00:00Z", map[string]float64{"claude-sonnet-5": 0.3})
	sessionRecord(t, e.repo, ".vloop/state/runs/A/1/sessions/3.json", "claude", "opus", "2026-11-20T10:00:00Z", map[string]float64{"claude-opus-5-5": 1, "claude-opus-5": 1})
	// skipped alone: bad time, empty models_used, unparsable
	sessionRecord(t, e.repo, ".vloop/state/runs/A/2/sessions/1.json", "claude", "sonnet", "nope", map[string]float64{"x": 9})
	sessionRecord(t, e.repo, ".vloop/state/runs/A/2/sessions/2.json", "claude", "sonnet", "2026-12-05T10:00:00Z", nil)
	e.write(".vloop/state/runs/A/2/sessions/3.json", "{")
	// the model is its own id: nothing shown
	sessionRecord(t, e.repo, ".vloop/state/runs/A/3/sessions/1.json", "copilot", "mai-code-2", "2026-12-01T10:00:00Z", map[string]float64{"mai-code-2": 1})
	e.plan("running", "sh")
	var plan map[string]any
	p := filepath.Join(e.repo, ".vloop", "state", "state.json")
	raw, _ := os.ReadFile(p)
	_ = json.Unmarshal(raw, &plan)
	task := func(id, status string, extra map[string]any) map[string]any {
		m := map[string]any{"id": id, "status": status}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	plan["tasks"] = []any{
		task("T1", "done", map[string]any{"effort": map[string]any{"review": "low"}}),
		task("T2", "pending", map[string]any{"model": map[string]any{"review": "opus", "work": "sonnet"}, "effort": map[string]any{"work": "high"}}),
	}
	raw, _ = json.Marshal(plan)
	e.write(".vloop/state/state.json", string(raw))

	rows := sessionRows(e)
	want := map[string]string{
		"session plan":         "claude (default) · model opus (default) → claude-opus-5, seen 2026-11-20 · effort high (local)",
		"session gate-review":  "claude (default) · model sonnet (default) → claude-sonnet-5-5, seen 2026-12-01 · effort not set (default)",
		"session work":         "claude (default) · model opus (file) → claude-opus-5, seen 2026-11-20 · effort not set (default)",
		"session review":       "claude (default) · model haiku (env) · effort not set (default)",
		"session review-brief": "claude (default) · model opus (default) → claude-opus-5, seen 2026-11-20 · effort not set (default)",
		"session overrides":    "T2 model.work = sonnet · T2 model.review = opus · T2 effort.work = high",
	}
	for name, msg := range want {
		if c := rows[name]; c.Result != resPass || c.Message != msg {
			t.Errorf("%s = %s %q, want pass %q", name, c.Result, c.Message, msg)
		}
	}
	if c := rows["session second-review"]; c.Result != resNA || c.Message != "off: run.second-review = off" {
		t.Errorf("second-review: %+v", c)
	}
	if c := rows["session verify"]; c.Result != resNA || c.Message != "off: run.verify = false" {
		t.Errorf("verify: %+v", c)
	}

	// the rows sit immediately before the claude row
	all := e.rows()
	for i, c := range all {
		if c.Name == "claude" && all[i-1].Name != "session overrides" {
			t.Errorf("claude follows %q", all[i-1].Name)
		}
	}

	// the id of an alias, agent-by-agent: a Copilot kind shows no id equal to its model
	e.write(".vloop/config.toml", "agent.work = \"copilot\"\nmodel.work = \"mai-code-2\"\n")
	if c := sessionRows(e)["session work"]; c.Message != "copilot (file) · model mai-code-2 (file) · effort not set (default)" {
		t.Errorf("copilot work: %+v", c)
	}

	// a complete plan lists no overrides
	plan["status"] = "complete"
	raw, _ = json.Marshal(plan)
	e.write(".vloop/state/state.json", string(raw))
	if _, ok := sessionRows(e)["session overrides"]; ok {
		t.Error("a complete plan lists overrides")
	}
}
