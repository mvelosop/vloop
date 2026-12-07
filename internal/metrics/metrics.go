package metrics

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mvelosop/vloop/internal/classify"
	"github.com/mvelosop/vloop/internal/config"
	"github.com/mvelosop/vloop/internal/defect"
	"github.com/mvelosop/vloop/internal/intervention"
	"github.com/mvelosop/vloop/internal/runs"
)

// Schema is the name of the document Report marshals to.
const Schema = "metrics/v4"

// JSONLines is Lines as metrics/v2 to v4 spell it: added counts, deleted apart.
type JSONLines struct {
	Code    int    `json:"code"`
	Test    int    `json:"test"`
	Docs    int    `json:"docs"`
	Other   int    `json:"other"`
	Deleted Counts `json:"deleted"`
}

func jsonLines(l Lines) JSONLines {
	return JSONLines{l.Added.Code, l.Added.Test, l.Added.Docs, l.Added.Other, l.Deleted}
}

// ReportSize is the `size` object.
type ReportSize struct {
	Delivered     JSONLines `json:"delivered"`
	Churn         JSONLines `json:"churn"`
	TestCodeRatio *float64  `json:"test_code_ratio"`
	Rework        *float64  `json:"rework"`
}

// ReportTime is the `time` object, in milliseconds.
type ReportTime struct {
	AgentMS      int64  `json:"agent_ms"`
	WorkMS       int64  `json:"work_ms"`
	ReviewMS     int64  `json:"review_ms"`
	PlanMS       int64  `json:"plan_ms"`
	GatesMS      *int64 `json:"gates_ms"`
	ChecksMS     *int64 `json:"checks_ms"`
	GateReviewMS int64  `json:"gate_review_ms"`
	VerifyMS     *int64 `json:"verify_ms,omitempty"`
	WallMS       *int64 `json:"wall_ms"`
}

// ReportCost is the `cost` object, in unrounded USD.
type ReportCost struct {
	Total       float64  `json:"total_usd"`
	Plan        float64  `json:"plan_usd"`
	Work        float64  `json:"work_usd"`
	Review      float64  `json:"review_usd"`
	GateReview  float64  `json:"gate_review_usd"`
	Per1000Code *float64 `json:"per_1000_code_lines_usd"`
	VerifyUSD   *float64 `json:"verify_usd,omitempty"`
}

// PerPhase holds one value per session phase.
type PerPhase[T any] struct {
	Plan       T  `json:"plan"`
	Work       T  `json:"work"`
	Review     T  `json:"review"`
	GateReview T  `json:"gate-review"`
	Verify     *T `json:"verify,omitempty"`
}

// PerAgents is Agents' per-phase value: PerPhase plus the second review.
type PerAgents struct {
	Plan         []string  `json:"plan"`
	Work         []string  `json:"work"`
	Review       []string  `json:"review"`
	SecondReview []string  `json:"second-review"`
	GateReview   []string  `json:"gate-review"`
	Verify       *[]string `json:"verify,omitempty"`
}

// ReportSecondReview is the `second_review` object.
type ReportSecondReview struct {
	Mode         string   `json:"mode"`
	Sessions     int      `json:"sessions"`
	Dissents     int      `json:"dissents"`
	DissentTasks []string `json:"dissent_tasks"`
	// CostUSD and TimeMS are the second review sessions' share of cost.total_usd
	// and time.agent_ms; Credits, of credits.total.
	CostUSD float64 `json:"cost_usd"`
	TimeMS  int64   `json:"time_ms"`
	Credits float64 `json:"credits,omitempty"`
}

// ReportDefects is the `defects` object.
type ReportDefects struct {
	InLoop            int      `json:"in_loop"`
	Operator          int      `json:"operator"`
	Escaped           int      `json:"escaped"`
	Total             int      `json:"total"`
	RemovalEfficiency *float64 `json:"removal_efficiency"`
}

// ReportEscalations is the `escalations` object: the gate disputes and operator
// requests the loop raised, and how they were ruled, counted from the iteration
// records (M-1).
type ReportEscalations struct {
	GateDisputes struct {
		Raised     int `json:"raised"`
		Replaced   int `json:"replaced"`
		Upheld     int `json:"upheld"`
		ToOperator int `json:"to_operator"` // escalate and operator
	} `json:"gate_disputes"`
	OperatorRequests struct {
		Raised    int `json:"raised"`
		Concurred int `json:"concurred"`
		Rejected  int `json:"rejected"`
	} `json:"operator_requests"`
}

func escalations(m *runs.Model) ReportEscalations {
	var e ReportEscalations
	for _, f := range m.Folders {
		for _, it := range f.Iterations {
			if it.DisputeRuling != "" {
				g := &e.GateDisputes
				g.Raised++
				switch it.DisputeRuling {
				case "replace":
					g.Replaced++
				case "uphold":
					g.Upheld++
				case "escalate", "operator":
					g.ToOperator++
				}
			}
			if it.RequestRuling != "" {
				o := &e.OperatorRequests
				o.Raised++
				switch it.RequestRuling {
				case "concur":
					o.Concurred++
				case "reject":
					o.Rejected++
				}
			}
		}
	}
	return e
}

// ReportInterventions is the `interventions` object: the brief's records, and
// how many fall under each agreement.
type ReportInterventions struct {
	Total       int `json:"total"`
	ByAgreement struct {
		Recommended int `json:"recommended"`
		OtherOption int `json:"other-option"`
		Adjusted    int `json:"adjusted"`
		Different   int `json:"different"`
		NoOptions   int `json:"no-options"`
	} `json:"by_agreement"`
}

// MissingRecord is a session record that should exist and does not.
type MissingRecord struct {
	Task      string `json:"task"`
	Phase     string `json:"phase"`
	Iteration int    `json:"iteration"`
}

// ReportTask is one `by_task` row.
type ReportTask struct {
	ID       string    `json:"id"`
	Area     *string   `json:"area"`
	Kind     *string   `json:"kind"`
	Attempts int       `json:"attempts"`
	Churn    JSONLines `json:"churn"`
	AgentMS  int64     `json:"agent_ms"`
	CostUSD  float64   `json:"cost_usd"`
	Models   []string  `json:"models"`
	// TestCodeRatio and Per1000CodeUSD are nil where the task's code lines are 0.
	TestCodeRatio  *float64 `json:"test_code_ratio"`
	Per1000CodeUSD *float64 `json:"per_1000_code_lines_usd"`
}

// ReportDenial is one permission denial of a `by_session` row.
type ReportDenial struct {
	ToolName string `json:"tool_name"`
	Text     string `json:"text"`
}

// ReportSession is one `by_session` row: a session record the brief's
// metrics count.
type ReportSession struct {
	Folder            string         `json:"folder"`
	Seq               int            `json:"seq"`
	Schema            *string        `json:"schema"`
	Phase             string         `json:"phase"`
	Iteration         int            `json:"iteration"`
	Task              *string        `json:"task"`
	Agent             string         `json:"agent"`
	Model             *string        `json:"model"`
	Effort            *string        `json:"effort"`
	TimeMS            int64          `json:"time_ms"`
	CostUSD           float64        `json:"cost_usd"`
	CostSource        *string        `json:"cost_source"`
	Credits           *float64       `json:"credits"`
	Turns             *int           `json:"turns"`
	PermissionDenials int            `json:"permission_denials"`
	Denials           []ReportDenial `json:"denials"`
	IsError           bool           `json:"is_error"`
}

// bySession lists the sessions the brief's metrics count, in the folders'
// order and then by sequence number.
func bySession(m *runs.Model) []ReportSession {
	out := []ReportSession{}
	for _, f := range m.Folders {
		for _, s := range f.Sessions {
			switch s.Phase {
			case PhasePlan, PhaseWork, PhaseReview, PhaseSecondReview, PhaseGateReview, PhaseVerify:
			default:
				continue
			}
			agent := s.Agent
			if agent == "" {
				agent = "claude"
			}
			den := []ReportDenial{}
			for _, d := range s.DenialList {
				den = append(den, ReportDenial{d.ToolName, d.Text})
			}
			out = append(out, ReportSession{
				Folder: f.Path, Seq: s.Seq, Schema: strp(s.Schema), Phase: s.Phase, Iteration: s.Iteration,
				Task: strp(s.Task), Agent: agent, Model: strp(s.Model), Effort: strp(s.Effort),
				TimeMS: s.TimeMS(), CostUSD: s.CostUSD, CostSource: strp(s.CostSource), Credits: s.CreditsSet,
				Turns: s.Turns, PermissionDenials: s.Denials, Denials: den, IsError: s.IsError,
			})
		}
	}
	return out
}

// Report is the metrics/v4 document for one brief.
type Report struct {
	Schema  string             `json:"schema"`
	Brief   string             `json:"brief"`
	RunID   string             `json:"run_id"`
	Status  string             `json:"status"`
	Merged  *string            `json:"merged"`
	Tasks   ReportTasks        `json:"tasks"`
	Size    ReportSize         `json:"size"`
	Time    ReportTime         `json:"time"`
	Rate    Rate               `json:"rate"`
	Cost    ReportCost         `json:"cost"`
	Credits Credits            `json:"credits"`
	Tokens  TokenTotals        `json:"tokens"`
	Models  PerPhase[[]string] `json:"models"`
	Agents  PerAgents          `json:"agents"`
	// SecondReview is the second review of the run: the configured mode, the
	// sessions it ran and where it dissented.
	SecondReview ReportSecondReview `json:"second_review"`
	Effort       PerPhase[*string]  `json:"effort"`
	Defects      ReportDefects      `json:"defects"`
	// Escalations counts the gate disputes and operator requests and their rulings.
	Escalations ReportEscalations `json:"escalations"`
	// Interventions counts the brief's intervention records by agreement.
	Interventions ReportInterventions `json:"interventions"`
	// Instructions is the words each session kind starts with, at the commit
	// the brief's delivered lines are measured to; absent without a run.
	Instructions *Instructions `json:"instructions,omitempty"`
	Records      struct {
		Missing []MissingRecord `json:"missing"`
	} `json:"records"`
	LeadTime struct {
		PlanToMergeMS *int64 `json:"plan_to_merge_ms"`
	} `json:"lead_time"`
	PermissionDenials   int          `json:"permission_denials"`
	Iterations          int          `json:"iterations"`
	IterationsPerClosed *float64     `json:"iterations_per_closed"`
	ByTask              []ReportTask `json:"by_task"`
	// BySession is one row per session record the metrics count.
	BySession []ReportSession `json:"by_session"`
}

// ReportTasks is the `tasks` object.
type ReportTasks struct {
	Planned   int       `json:"planned"`
	Done      int       `json:"done"`
	Blocked   int       `json:"blocked"`
	FirstPass int       `json:"first_pass"`
	Estimate  *Estimate `json:"estimate"`
}

// secondReviewMode is run.second-review as configured now; off when unreadable.
func secondReviewMode(root string) string {
	if v, err := config.Get(root, "run.second-review"); err == nil {
		return v.Value
	}
	return "off"
}

func splitList(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, ",")
}

func strp(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Build assembles the report of one brief from its run folders and commits.
// It returns nil when the brief has no runs. Nothing is written.
func Build(root, brief string, c *classify.Classifier) (*Report, error) {
	m, err := runs.Read(root, brief)
	if err != nil {
		return nil, err
	}
	if len(m.Folders) == 0 {
		return nil, nil
	}
	r := &Report{Schema: Schema, Brief: defect.LoopBriefName(brief), RunID: m.RunID}
	var briefText string
	if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(m.BriefPath))); err == nil {
		briefText = string(b)
		r.Status = runs.FrontmatterStatus(briefText)
	}
	var plan *runs.PlanDoc
	var size Size
	if o := m.Owned; o != nil {
		if plan, err = runs.PlanAt(root, o.Layout, o.PlanSHA()); err != nil {
			return nil, err
		}
		s, err := Measure(root, o, c)
		if err != nil {
			return nil, err
		}
		size = *s
		r.Instructions = MeasureInstructions(root, o.PlanSHA())
	}
	var released time.Time // the release commit's committer time; zero when not merged
	// A release error only means there is no default branch: not merged.
	if sha, err := runs.Release(root, m.BriefPath); err == nil && sha != "" {
		r.Merged = &sha
		out, err := gitOut(root, "show", "-s", "--format=%ct", sha)
		if err != nil {
			return nil, err
		}
		if secs, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); err == nil {
			released = time.Unix(secs, 0)
			if m.Owned != nil {
				ms := secs*1000 - m.Owned.Plan.Time.UnixMilli()
				r.LeadTime.PlanToMergeMS = &ms
			}
		}
	}

	u := Aggregate(m, size.Delivered.Added)
	t := CountTasks(m, plan, briefText)
	r.Tasks = ReportTasks{t.Planned, t.Done, t.Blocked, t.FirstPass, t.Estimate}
	r.Size = ReportSize{jsonLines(size.Delivered), jsonLines(size.Churn), size.TestCode(), size.Rework()}
	r.Time = ReportTime{u.Time.AgentMS, u.Time.WorkMS, u.Time.ReviewMS, u.Time.PlanMS, u.Time.GateMS, u.Time.ChecksMS, u.Time.GateReviewMS, nil, u.Time.WallMS}
	r.Rate = u.Rate
	r.Cost = ReportCost{u.Cost.Total, u.Cost.Plan, u.Cost.Work, u.Cost.Review, u.Cost.GateReview, u.Cost.Per1kCode, nil}
	r.Credits = u.Credits
	r.Tokens = u.Tokens
	r.Models = PerPhase[[]string]{splitList(u.Models[PhasePlan]), splitList(u.Models[PhaseWork]), splitList(u.Models[PhaseReview]), splitList(u.Models[PhaseGateReview]), nil}
	r.Agents = PerAgents{splitList(u.Agents[PhasePlan]), splitList(u.Agents[PhaseWork]), splitList(u.Agents[PhaseReview]), splitList(u.Agents[PhaseSecondReview]), splitList(u.Agents[PhaseGateReview]), nil}
	r.SecondReview = ReportSecondReview{Mode: secondReviewMode(root), Sessions: u.SecondSessions, Dissents: u.Dissents, DissentTasks: append([]string{}, u.DissentTasks...), CostUSD: u.Cost.SecondReview, TimeMS: u.Time.SecondReviewMS, Credits: u.Credits.SecondReview}
	r.Effort = PerPhase[*string]{strp(u.Effort[PhasePlan]), strp(u.Effort[PhaseWork]), strp(u.Effort[PhaseReview]), strp(u.Effort[PhaseGateReview]), nil}
	if u.Time.VerifyMS != 0 || u.Cost.Verify != 0 || u.Models[PhaseVerify] != "" || u.Agents[PhaseVerify] != "" || u.Effort[PhaseVerify] != "" {
		r.Time.VerifyMS = &u.Time.VerifyMS
		r.Cost.VerifyUSD = &u.Cost.Verify
		vm := splitList(u.Models[PhaseVerify])
		r.Models.Verify = &vm
		va := splitList(u.Agents[PhaseVerify])
		r.Agents.Verify = &va
		ve := strp(u.Effort[PhaseVerify])
		r.Effort.Verify = &ve
	}
	r.PermissionDenials = u.Denials
	r.Iterations = t.Iterations
	r.IterationsPerClosed = t.IterationsPerClosed
	r.Records.Missing = []MissingRecord{}
	for _, s := range u.Missing {
		f := strings.Fields(s) // `<task> <phase> (iteration <i>)`
		i, _ := strconv.Atoi(strings.TrimSuffix(f[len(f)-1], ")"))
		r.Records.Missing = append(r.Records.Missing, MissingRecord{f[0], f[1], i})
	}

	var x Matrix
	x.AddDerived(Derive(m, plan))
	recorded, err := defect.List(root, r.Brief)
	if err != nil {
		return nil, err
	}
	x.AddRecorded(recorded)
	dc := x.Counts()
	dc.Reclassify(recorded, released)
	ivs, err := intervention.List(root, r.Brief)
	if err != nil {
		return nil, err
	}
	dc.AddFindings(ivs)
	r.Defects = ReportDefects{InLoop: dc.InLoop, Operator: dc.Operator, Escaped: dc.Escaped, Total: dc.All()}
	r.Defects.RemovalEfficiency = fratio(float64(dc.InLoop+dc.Operator), float64(dc.All()))

	r.Escalations = escalations(m)

	for _, v := range ivs {
		r.Interventions.Total++
		a := &r.Interventions.ByAgreement
		switch v.Agreement {
		case "recommended":
			a.Recommended++
		case "other-option":
			a.OtherOption++
		case "adjusted":
			a.Adjusted++
		case "different":
			a.Different++
		default:
			a.NoOptions++
		}
	}

	r.ByTask = byTask(m, plan, size)
	r.BySession = bySession(m)
	return r, nil
}

func byTask(m *runs.Model, plan *runs.PlanDoc, size Size) []ReportTask {
	rows := map[string]*ReportTask{}
	models := map[string]map[string]bool{}
	var order []string
	row := func(id string) *ReportTask {
		if rt, ok := rows[id]; ok {
			return rt
		}
		rt := &ReportTask{ID: id, Models: []string{}}
		rows[id] = rt
		order = append(order, id)
		return rt
	}
	if plan != nil {
		for _, pt := range plan.Tasks {
			rt := row(pt.ID)
			rt.Area, rt.Kind = strp(pt.Area), strp(pt.Kind)
		}
	}
	for _, tc := range size.ByTask {
		row(tc.Task).Churn = jsonLines(tc.Lines)
	}
	for _, f := range m.Folders {
		for _, it := range f.Iterations {
			row(it.Task).Attempts++
		}
		for _, s := range f.Sessions {
			if s.Phase != PhaseWork && s.Phase != PhaseReview {
				continue
			}
			if s.Task == "" {
				continue
			}
			rt := row(s.Task)
			rt.AgentMS += s.TimeMS()
			rt.CostUSD += s.CostUSD
			if models[s.Task] == nil {
				models[s.Task] = map[string]bool{}
			}
			for name := range s.Models {
				models[s.Task][name] = true
			}
			if len(s.Models) == 0 && s.Model != "" {
				models[s.Task][s.Model] = true
			}
		}
	}
	out := make([]ReportTask, 0, len(order))
	for _, id := range order {
		rt := rows[id]
		rt.Models = splitList(joinSet(models[id]))
		rt.TestCodeRatio = ratio(rt.Churn.Test, rt.Churn.Code)
		if rt.Churn.Code > 0 {
			c := rt.CostUSD * 1000 / float64(rt.Churn.Code)
			rt.Per1000CodeUSD = &c
		}
		out = append(out, *rt)
	}
	return out
}

// NewClassifier is the file classifier the repo's metrics.* config describes.
// The error is the config's, unwrapped.
func NewClassifier(root string) (*classify.Classifier, error) {
	get := func(k string) ([]string, error) {
		v, err := config.Get(root, k)
		return v.List, err
	}
	var repo classify.Preset
	for _, r := range []struct {
		key string
		dst *[]string
	}{{"metrics.excluded", &repo.Excluded}, {"metrics.test", &repo.Test}, {"metrics.docs", &repo.Docs}, {"metrics.code", &repo.Code}} {
		var err error
		if *r.dst, err = get(r.key); err != nil {
			return nil, err
		}
	}
	stacks, err := get("metrics.stacks")
	if err != nil {
		return nil, err
	}
	return classify.New(repo, stacks), nil
}
