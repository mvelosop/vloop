package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/mvelosop/vloop/internal/brief"
	"github.com/mvelosop/vloop/internal/config"
	"github.com/mvelosop/vloop/internal/driver"
	"github.com/mvelosop/vloop/internal/state"
)

// runBudgetFlags maps each budget flag to the config key it overrides.
var runBudgetFlags = []struct{ flag, key, usage string }{
	{"max-iterations", config.BudgetKeys.MaxIterations, "stop after `N` iterations in this run (0 or more)"},
	{"cost-ceiling", config.BudgetKeys.CostCeiling, "stop once the run's sessions cost `USD` dollars"},
	{"max-attempts", config.BudgetKeys.MaxAttempts, "block a task after `N` attempts (1 or more)"},
	{"stall-limit", config.BudgetKeys.StallLimit, "stop after `N` iterations in a row that close nothing (1 or more)"},
}

func newRun(b Build, g *Globals) *cobra.Command {
	var planOnly, replan bool
	budgets := make([]string, len(runBudgetFlags))
	cmd := &cobra.Command{
		Use:   "run [<brief>]",
		Short: "Plan a brief and work it, task by task, on a work branch",
		Long: `Plan a brief into tasks and work them one by one on a work branch.

The brief is the argument or, when omitted, the newest brief with status ready;
a plan already in progress is resumed. A run starts by committing an empty plan of
the brief on the work branch, then plans it (a plan session, a gate review, one
commit; a halt while planning is committed too), then per task: a work session, its gate, an
independent review session and one commit.

To resume a run that halted, fix what it reported and run vloop run again on the
work branch. Use --replan to plan a brief again deliberately.

Exit codes: 0 complete; 1 preflight or failure; 2 usage or blocked; 3 stalled; 4 max
iterations; 5 not converging; 6 cost ceiling; 7 session error; 8 repeat blocked;
9 refs or repository configuration moved, or a Copilot session got past its fence;
10 needs the operator. Each is described, with whether the
run can resume, in docs/guide/concepts.md#exit-codes.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := g.root()
			if err != nil {
				return err
			}
			// vloop 2 never resumes a v1 plan; a complete one belongs to an
			// earlier brief, and planning the next brief replaces it.
			if p, err := state.Load(root); err == nil && p.Schema == state.SchemaV1 && p.Status != "complete" {
				return Problem(fmt.Errorf("%s is a %s plan — finish it with vloop 1.x or re-plan the brief", state.FilePath, state.SchemaV1))
			}
			over := map[string]string{}
			for i, f := range runBudgetFlags {
				if !cmd.Flags().Changed(f.flag) {
					continue
				}
				if err := config.Check(root, f.key, budgets[i]); err != nil {
					return Usage(fmt.Errorf("--%s: %v", f.flag, err))
				}
				over[f.key] = budgets[i]
			}
			budget, err := driver.ResolveBudgets(root, over)
			if err != nil {
				return configErr(g, cmd.OutOrStdout(), err)
			}
			if _, err := config.Get(root, "run.git-config-ignore"); err != nil {
				return configErr(g, cmd.OutOrStdout(), err)
			}

			briefPath := ""
			if len(args) == 1 {
				if briefPath, err = runBriefPath(g, root, args[0]); err != nil {
					return err
				}
			}
			if err := runPreflight(b, root, cmd, briefPath); err != nil {
				return err
			}

			if err := driver.CheckRunID(root, briefPath); err != nil {
				return Problem(err)
			}

			lockRun := ""
			if briefPath != "" {
				lockRun = brief.RunID(briefPath)
			}
			errOut := cmd.ErrOrStderr()
			release, err := driver.AcquireLock(root, driver.CurrentBranch(root), lockRun, time.Now(),
				func(f string, a ...any) { fmt.Fprintf(errOut, "warning: "+f+"\n", a...) })
			if err != nil {
				return Problem(err)
			}
			defer release()

			driver.ClearTmp(root, func(entry string, err error) {
				fmt.Fprintf(errOut, "warning: cannot clear .vloop/tmp/%s: %v\n", entry, err)
			})

			awakeWarn := ""
			if budget.KeepAwake {
				if err := driver.KeepAwake(); err != nil {
					awakeWarn = err.Error()
				}
			}

			pl := &driver.Planner{Root: root, Version: b.Version, Brief: briefPath,
				PlanOnly: planOnly, Replan: replan,
				Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), Quiet: g.Quiet, AwakeWarn: awakeWarn,
				SessionTimeout: time.Duration(budget.SessionTimeout) * time.Minute, CostCeiling: budget.CostCeiling, Judge: CallJudge(root)}
			res, err := pl.Plan()
			if err != nil {
				var h *driver.Halt
				if errors.As(err, &h) && h.Code != ExitProblems {
					return &ExitError{Code: h.Code, Err: err}
				}
				return Problem(err)
			}
			if planOnly {
				return nil
			}
			it := &driver.Iterator{Root: root, Version: b.Version, RunDir: res.RunDir, Budgets: budget,
				Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), Quiet: g.Quiet, AwakeWarn: awakeWarn, Judge: CallJudge(root)}
			end, err := it.Run()
			if err != nil {
				var h *driver.Halt
				if errors.As(err, &h) && h.Code != ExitProblems {
					return &ExitError{Code: h.Code, Err: err}
				}
				return Problem(err)
			}
			if end.Code != 0 {
				return &ExitError{Code: end.Code, Err: errors.New("")}
			}
			return nil
		},
	}
	fs := cmd.Flags()
	fs.BoolVar(&planOnly, "plan-only", false, "stop after the plan is committed")
	fs.BoolVar(&replan, "replan", false, "plan a brief again even though its journal exists")
	for i, f := range runBudgetFlags {
		fs.StringVar(&budgets[i], f.flag, "", f.usage+" (default: config key "+f.key+")")
	}
	return cmd
}

// runBriefPath turns the brief argument into its repo-relative path with "/",
// refusing one that does not exist as a usage error: a typo must change nothing.
func runBriefPath(g *Globals, root, arg string) (string, error) {
	start := g.Dir
	if start == "" {
		start, _ = os.Getwd()
	}
	abs := arg
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(start, abs)
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("brief not found: %s", arg)
	}
	rel = path.Clean(filepath.ToSlash(rel))
	if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil || fi.IsDir() {
		return "", fmt.Errorf("brief not found: %s", rel)
	}
	return rel, nil
}

// runPreflight is doctor's checks, refusing on any problem. Two things doctor
// only warns about stop a run: an untrusted workspace, whose settings Claude
// would silently ignore, and — as a warning here — an active pre-commit hook.
// The branch check is not run's business: it creates the work branch itself;
// nor are gate scratch and the checks, which the planner refuses in its own
// words.
func runPreflight(b Build, root string, cmd *cobra.Command, briefPath string) error {
	errOut := cmd.ErrOrStderr()
	runKeys := len(copilotKeys(root)) > 0
	checks := runDoctor(b, root, &briefPath)
	if copilotDefaultModel(root) != "" {
		// A copilot kind left on its default Claude alias is refused below, in
		// run's own words; doctor's copilot models row would only repeat it as
		// an anonymous problem.
		kept := checks[:0]
		for _, c := range checks {
			if c.Name != "copilot models" {
				kept = append(kept, c)
			}
		}
		checks = kept
	}
	bad := writeRunPreflightChecks(errOut, checks, runKeys)
	if hook := preCommitHook(root); hook != "" {
		fmt.Fprintf(errOut, "  ! a pre-commit hook is active (%s) — the driver's commits do not run repository hooks; put what it checks in the gates\n", hook)
	}
	if bad > 0 {
		return Problem(fmt.Errorf("preflight failed — %d problem(s), nothing has run", bad))
	}
	keys := copilotKeys(root)
	if len(keys) > 0 {
		if cl := skillClashes(root); len(cl) > 0 {
			return Problem(fmt.Errorf("%s %s", cl[0].path, cl[0].message()))
		}
		if !copilotLoggedIn() {
			return Problem(fmt.Errorf("%s is copilot but no GitHub login reaches its sessions: set COPILOT_GITHUB_TOKEN, GH_TOKEN or GITHUB_TOKEN, or run gh auth login", keys[0]))
		}
	}
	if msg := copilotDefaultModel(root); msg != "" {
		return Problem(errors.New(msg))
	}
	return nil
}

// copilotDefaultModel is run's refusal of the first copilot kind whose model
// is still the default Claude alias, or "" when there is none.
func copilotDefaultModel(root string) string {
	for _, k := range copilotKeys(root) {
		mk := strings.Replace(k, "agent.", "model.", 1)
		if m, err := config.Get(root, mk); err == nil && m.Source == config.SourceDefault {
			return fmt.Sprintf("%s is copilot but %s is the default %q, a Claude alias: set %s to a Copilot model id", k, mk, m.Value, mk)
		}
	}
	return ""
}

func writeRunPreflightChecks(out io.Writer, checks []doctorCheck, runKeys bool) int {
	bad := 0
	for _, c := range checks {
		switch {
		case !runKeys && (c.Name == "copilot" || c.Name == "copilot login" || strings.HasPrefix(c.Message, "has the name of vloop's ")): // only agent.review-brief is copilot, which vloop run ignores
		case c.Name == "branch", c.Name == "gate scratch": // the planner refuses these itself, in its own words
		case c.Name == "checks" && c.Result != resWarning: // the planner refuses this itself, in its own words
		case c.Name == "checks" && !strings.Contains(c.Message, "which is not on every platform"):
			// The default-shell warning is doctor-only.
		case c.Name == "copilot login": // refused below, in its own words
		case c.Result == resProblem && strings.HasPrefix(c.Message, "has the name of vloop's "): // refused below, in its own words
		case c.Result == resProblem, c.Name == "trust" && c.Result == resWarning:
			fmt.Fprintf(out, "  ✗ %s %s\n", c.Name, c.Message)
			bad++
		case c.Result == resWarning && (c.Name == "platforms" || c.Name == "checks" || c.Name == "shell" || c.Name == "gate shell" || c.Name == "config.local" || c.Name == "copilot models" || c.Name == "agent.plan" || c.Name == "agent.work" || c.Name == "agent.review" || c.Name == "agent.gate-review" || c.Name == "agent.second-review" || c.Name == "agent.verify" || c.Name == "run.second-review:" && c.Result == resWarning || strings.HasPrefix(c.Name, ".claude/skills/")):
			fmt.Fprintf(out, "  ! %s %s\n", c.Name, c.Message)
		}
	}
	return bad
}

// preCommitHook is the executable pre-commit hook git would run, repo-relative
// when it is inside the repository; "" when there is none.
func preCommitHook(root string) string {
	full, err := gitOut(root, "rev-parse", "--path-format=absolute", "--git-path", "hooks")
	if err != nil || full == "" {
		return ""
	}
	hook := filepath.Join(full, "pre-commit")
	fi, err := os.Stat(hook)
	if err != nil || fi.IsDir() || !hookCounts(hostOS, uint32(fi.Mode().Perm())) {
		return ""
	}
	if rel, err := filepath.Rel(root, hook); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return "outside the repository"
}
