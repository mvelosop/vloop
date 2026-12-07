package cli

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mvelosop/vloop/internal/config"
	"github.com/mvelosop/vloop/internal/state"
)

// sessionKinds is the order of doctor's session rows.
var sessionKinds = []string{"plan", "gate-review", "work", "review", "second-review", "verify", "review-brief"}

// doctorSessions adds the session rows: per kind, the agent, model and effort
// P-6 resolves without a task, each with its source, the model id the alias
// last ran as, and the current plan's task overrides. Read-only.
func doctorSessions(root string, add func(name, result, msg string)) {
	for _, kind := range sessionKinds {
		name := "session " + kind
		switch {
		case kind == "second-review" && secondReviewMode(root) == "off":
			add(name, resNA, "off: run.second-review = off")
			continue
		case kind == "verify" && verifyOff(root):
			add(name, resNA, "off: run.verify = false")
			continue
		}
		get := func(k string) config.Value {
			v, _ := config.Get(root, k+"."+kind)
			return v
		}
		agent, model, effort := get("agent"), get("model"), get("effort")
		msg := fmt.Sprintf("%s (%s) · model %s (%s)", agent.Value, agent.Source, model.Value, model.Source)
		if id, seen, ok := sessionModelID(root, agent.Value, model.Value); ok && id != model.Value {
			msg += fmt.Sprintf(" → %s, seen %s", id, seen)
		}
		if effort.Set {
			msg += fmt.Sprintf(" · effort %s (%s)", effort.Value, effort.Source)
		} else {
			msg += " · effort not set (default)"
		}
		add(name, resPass, msg)
	}
	if o := sessionOverrides(root); o != "" {
		add("session overrides", resPass, o)
	}
}

func verifyOff(root string) bool {
	v, err := config.Get(root, "run.verify")
	return err == nil && v.Value == "false"
}

// sessionModelID is the id the newest session record of this agent and model
// ran as: its models_used key with the highest cost, and the date it ended.
func sessionModelID(root, agent, model string) (id, seen string, ok bool) {
	var newest time.Time
	_ = filepath.WalkDir(filepath.Join(root, ".vloop", "state"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".json" || filepath.Base(filepath.Dir(path)) != "sessions" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var doc struct {
			Agent      *string `json:"agent"`
			Model      string  `json:"model"`
			Ended      string  `json:"ended"`
			ModelsUsed map[string]struct {
				Cost float64 `json:"cost_usd"`
			} `json:"models_used"`
		}
		if json.Unmarshal(raw, &doc) != nil {
			return nil
		}
		a := "claude"
		if doc.Agent != nil {
			a = *doc.Agent
		}
		if a != agent || doc.Model != model || len(doc.ModelsUsed) == 0 {
			return nil
		}
		ended, err := time.Parse(time.RFC3339, doc.Ended)
		if err != nil || (ok && !ended.After(newest)) {
			return nil
		}
		ids := make([]string, 0, len(doc.ModelsUsed))
		for k := range doc.ModelsUsed {
			ids = append(ids, k)
		}
		sort.Strings(ids)
		best := ids[0]
		for _, k := range ids {
			if doc.ModelsUsed[k].Cost > doc.ModelsUsed[best].Cost {
				best = k
			}
		}
		newest, id, ok = ended, best, true
		seen = ended.UTC().Format("2006-01-02")
		return nil
	})
	return id, seen, ok
}

// sessionOverrides lists the model and effort overrides of the current plan's
// unfinished tasks, in task order.
func sessionOverrides(root string) string {
	raw, err := os.ReadFile(state.Path(root))
	if err != nil {
		return ""
	}
	var plan struct {
		Status string       `json:"status"`
		Tasks  []state.Task `json:"tasks"`
	}
	if json.Unmarshal(raw, &plan) != nil || plan.Status == "complete" {
		return ""
	}
	var parts []string
	for _, t := range plan.Tasks {
		if t.Status == "done" {
			continue
		}
		for _, o := range []struct {
			name string
			s    *state.Sessions
		}{{"model", t.Model}, {"effort", t.Effort}} {
			if o.s == nil {
				continue
			}
			if o.s.Work != "" {
				parts = append(parts, fmt.Sprintf("%s %s.work = %s", t.ID, o.name, o.s.Work))
			}
			if o.s.Review != "" {
				parts = append(parts, fmt.Sprintf("%s %s.review = %s", t.ID, o.name, o.s.Review))
			}
		}
	}
	return strings.Join(parts, " · ")
}
