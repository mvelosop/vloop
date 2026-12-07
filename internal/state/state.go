// Package state loads, saves and renders the plan: .vloop/state/state.json.
// The embedded state/v2 schema decides whether a plan is valid; the structs
// here only carry it, in schema order, so a load-save cycle is byte-stable.
package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mvelosop/vloop/internal/schema"
)

// FilePath is the plan's location relative to the repo root, with "/"
// separators on every OS.
const FilePath = ".vloop/state/state.json"

// SchemaName is the schema the plan is validated against.
const SchemaName = "state/v2"

// SchemaV1 is the plan vloop 1.x wrote. vloop 2 reads it for status and metrics
// and refuses to run it.
const SchemaV1 = "state/v1"

// ErrNoPlan is returned by Load when the plan file does not exist.
var ErrNoPlan = errors.New("no plan — vloop run <brief> makes one")

// ErrNotAPlan is returned when the plan file is JSON but not a plan.
var ErrNotAPlan = errors.New(FilePath + " is not a valid plan — vloop task validate lists the problems")

// Plan is the plan document. Field order is the schema's key order.
type Plan struct {
	Schema    string `json:"schema"`
	RunID     string `json:"run_id"`
	Brief     string `json:"brief"`
	Base      string `json:"base"`
	Branch    string `json:"branch"`
	Status    string `json:"status"`
	Iteration int    `json:"iteration"`
	Created   string `json:"created"`
	Updated   string `json:"updated"`
	Shell     string `json:"shell"`

	Checks      []PlanCheck `json:"checks"`
	GateScratch []string    `json:"gate_scratch"`
	GateReview  GateReview  `json:"gate_review"`
	Tasks       []Task      `json:"tasks"`
}

// PlanCheck is a repo check copied into the plan: a name, the paths it covers and
// the command it runs.
type PlanCheck struct {
	Name  string   `json:"name"`
	Paths []string `json:"paths"`
	Run   string   `json:"run"`
}

// GateReview is where the gate-review of the plan stands.
type GateReview struct {
	Rounds  int    `json:"rounds"`
	Verdict string `json:"verdict"`
}

// Task is one task of the plan. Field order is the schema's key order.
type Task struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Goal        string        `json:"goal"`
	Kind        string        `json:"kind"`
	Area        string        `json:"area,omitempty"`
	Fixtures    string        `json:"fixtures"`
	References  []Reference   `json:"references"`
	DependsOn   []string      `json:"depends_on"`
	Acceptance  []string      `json:"acceptance"`
	Verify      string        `json:"verify"`
	Status      string        `json:"status"`
	Attempts    int           `json:"attempts"`
	Notes       string        `json:"notes"`
	Model       *Sessions     `json:"model,omitempty"`
	Effort      *Sessions     `json:"effort,omitempty"`
	GateHistory []GateReplace `json:"gate_history,omitempty"`
	Escalation  *Escalation   `json:"escalation,omitempty"`
}

// Escalation is why a task awaits the operator; only the driver writes it.
type Escalation struct {
	Source      string `json:"source"`
	Summary     string `json:"summary"`
	Trigger     string `json:"trigger"`
	Context     string `json:"context"`
	Kind        string `json:"kind,omitempty"`
	Automatable string `json:"automatable,omitempty"`
	Run         string `json:"run"`
	Iteration   int    `json:"iteration"`
}

// Reference is a file a task is bound by, and why.
type Reference struct {
	Path string `json:"path"`
	Why  string `json:"why"`
}

// Sessions holds a per-session-kind value (model or effort).
type Sessions struct {
	Work   string `json:"work,omitempty"`
	Review string `json:"review,omitempty"`
}

// GateReplace records a replaced verify command.
type GateReplace struct {
	Verify     string `json:"verify"`
	ReplacedAt string `json:"replaced_at"`
	Reason     string `json:"reason"`
	By         string `json:"by"`
	Fixtures   string `json:"fixtures"`
}

// Path returns the plan file's path under root.
func Path(root string) string { return filepath.Join(root, filepath.FromSlash(FilePath)) }

// Load reads the plan under root. It does not validate: a plan that parses
// but fails its schema still loads; use Validate for the verdict. A missing
// plan is ErrNoPlan.
func Load(root string) (*Plan, error) {
	data, err := os.ReadFile(Path(root))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoPlan
	}
	if err != nil {
		return nil, err
	}
	var p Plan
	if err := json.Unmarshal(data, &p); err != nil {
		if msg := schema.JSONError(data); msg != "" {
			return nil, errors.New(FilePath + " is " + msg)
		}
		return nil, ErrNotAPlan
	}
	return &p, nil
}

// Validate checks the plan file under root against the state/v2 schema.
func Validate(root string) ([]schema.Violation, error) {
	data, err := os.ReadFile(Path(root))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoPlan
	}
	if err != nil {
		return nil, err
	}
	return schema.Validate(SchemaName, data)
}

// Marshal returns the canonical bytes of p: 2-space indent, keys in schema
// order, a trailing newline, and <, > and & written literally.
func Marshal(p *Plan) ([]byte, error) {
	q := *p
	if q.Checks == nil {
		q.Checks = []PlanCheck{}
	}
	for i, c := range q.Checks {
		if c.Paths == nil {
			q.Checks[i].Paths = []string{}
		}
	}
	if q.GateScratch == nil {
		q.GateScratch = []string{}
	}
	q.Tasks = make([]Task, len(p.Tasks))
	for i, t := range p.Tasks {
		if t.References == nil {
			t.References = []Reference{}
		}
		if t.DependsOn == nil {
			t.DependsOn = []string{}
		}
		if t.Acceptance == nil {
			t.Acceptance = []string{}
		}
		q.Tasks[i] = t
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(&q); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Save sets Updated to now (RFC 3339, UTC) and writes p under root
// atomically: a temporary file in the plan's directory, renamed over it.
func Save(root string, p *Plan) error {
	p.Updated = time.Now().UTC().Format(time.RFC3339)
	data, err := Marshal(p)
	if err != nil {
		return err
	}
	dest := Path(root)
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".state-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	fail := func(err error) error {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return fail(err)
	}
	if err := tmp.Chmod(0o644); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		return fail(err)
	}
	if err := os.Rename(name, dest); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

// Started reports a plan a run has started and not yet planned: it has no
// tasks, and is planning or halted while planning.
func (p *Plan) Started() bool {
	return len(p.Tasks) == 0 && (p.Status == "planning" || p.Status == "halted")
}

// Counts returns how many tasks are done and blocked.
func (p *Plan) Counts() (done, blocked int) {
	for _, t := range p.Tasks {
		switch t.Status {
		case "done":
			done++
		case "blocked":
			blocked++
		}
	}
	return
}

// Awaiting returns how many tasks await the operator.
func (p *Plan) Awaiting() int {
	n := 0
	for _, t := range p.Tasks {
		if t.Status == "awaiting-operator" {
			n++
		}
	}
	return n
}

func note(t Task) string {
	switch {
	case t.Status == "awaiting-operator":
		return " · **awaiting the operator**"
	case t.Status == "blocked":
		return " · **blocked**"
	case t.Attempts > 0:
		return fmt.Sprintf(" · %d attempt(s)", t.Attempts)
	}
	return ""
}

// mdText escapes &, < and > outside code spans, so a Markdown preview shows
// a task's <from> or <title> as written instead of taking it for an HTML tag.
func mdText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '`' {
			n := 0
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			fence := s[i : i+n]
			if end := closingFence(s[i+n:], fence); end >= 0 {
				span := i + n + end + n
				b.WriteString(s[i:span])
				i = span
				continue
			}
			b.WriteString(fence)
			i += n
			continue
		}
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteByte(s[i])
		}
		i++
	}
	return b.String()
}

// closingFence is the index in s of a backtick run exactly as long as fence,
// or -1.
func closingFence(s, fence string) int {
	for j := 0; j < len(s); {
		if s[j] != '`' {
			j++
			continue
		}
		n := 0
		for j+n < len(s) && s[j+n] == '`' {
			n++
		}
		if n == len(fence) {
			return j
		}
		j += n
	}
	return -1
}

// Markdown renders p for human reading, as .loop/render-plan.sh renders its plan.
func (p *Plan) Markdown() string {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	done, _ := p.Counts()
	w("# Plan — %s", p.RunID)
	w("")
	w("<!-- Rendered from %s by vloop status --markdown. Do NOT edit. -->", FilePath)
	w("")
	w("**Status:** %s · **%d/%d done** · iteration %d", p.Status, done, len(p.Tasks), p.Iteration)
	w("")
	w("**Brief:** `%s` · **Updated:** %s", p.Brief, p.Updated)
	w("")
	w("## Progress")
	w("")
	for _, t := range p.Tasks {
		mark := " "
		if t.Status == "done" {
			mark = "x"
		}
		w("- [%s] **%s** — %s%s", mark, t.ID, mdText(t.Title), note(t))
	}
	w("")
	w("## Tasks")
	w("")
	for _, t := range p.Tasks {
		deps := "none"
		if len(t.DependsOn) > 0 {
			deps = strings.Join(t.DependsOn, ", ")
		}
		w("### %s — %s", t.ID, mdText(t.Title))
		w("")
		w("`%s`%s · depends on: %s", t.Status, note(t), deps)
		w("")
		if t.Goal != "" {
			w("%s", mdText(t.Goal))
		} else {
			w("_no goal recorded_")
		}
		w("")
		w("**Acceptance**")
		w("")
		for _, a := range t.Acceptance {
			w("- %s", mdText(a))
		}
		w("")
		if t.Notes != "" {
			w("**From the last attempt:** %s", mdText(t.Notes))
			w("")
		}
		w("<details><summary>verify command</summary>")
		w("")
		w("```sh")
		w("%s", t.Verify)
		w("```")
		w("")
		w("</details>")
		w("")
	}
	return b.String()
}
