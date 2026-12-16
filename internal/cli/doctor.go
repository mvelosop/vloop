package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/mvelosop/vloop/internal/budget"
	"github.com/mvelosop/vloop/internal/classify"
	"github.com/mvelosop/vloop/internal/config"
	"github.com/mvelosop/vloop/internal/copilot"
	"github.com/mvelosop/vloop/internal/driver"
	"github.com/mvelosop/vloop/internal/gitrun"
	"github.com/mvelosop/vloop/internal/install"
	"github.com/mvelosop/vloop/internal/state"
)

// Doctor check results.
const (
	resPass    = "pass"
	resWarning = "warning"
	resProblem = "problem"
	resNA      = "n/a"
)

type doctorCheck struct {
	Name    string `json:"name"`
	Result  string `json:"result"`
	Message string `json:"message"`
}

func newDoctor(b Build, g *Globals) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check that the repository, the toolchain and the plugin are ready for a run",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := g.root()
			if err != nil {
				return Problem(err)
			}
			checks := runDoctor(b, root, nil)
			return writeDoctor(g, cmd, checks)
		},
	}
}

func writeDoctor(g *Globals, cmd *cobra.Command, checks []doctorCheck) error {
	out := cmd.OutOrStdout()
	problems, warnings := 0, 0
	for _, c := range checks {
		switch c.Result {
		case resProblem:
			problems++
		case resWarning:
			warnings++
		}
	}
	if g.JSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(struct {
			OK     bool          `json:"ok"`
			Checks []doctorCheck `json:"checks"`
		}{problems == 0, checks}); err != nil {
			return err
		}
	} else {
		symbol := map[string]string{resPass: "✓", resWarning: "!", resProblem: "✗", resNA: "-"}
		for _, c := range checks {
			line := symbol[c.Result] + " " + c.Name
			if c.Message != "" {
				line += " " + c.Message
			}
			fmt.Fprintln(out, line)
		}
		fmt.Fprintf(out, "doctor: %d problem(s), %d warning(s)\n", problems, warnings)
	}
	if problems > 0 {
		return Problem(errors.New(""))
	}
	return nil
}

// runDoctor runs the checks. runBrief is nil for the bare doctor; for a run it
// points at the brief the run named, "" when it named none. A complete
// state/v2 plan passes unvalidated for the bare doctor and for a run naming
// another brief — the planner resets it — and is validated otherwise.
func runDoctor(b Build, root string, runBrief *string) []doctorCheck {
	var checks []doctorCheck
	add := func(name, result, msg string) { checks = append(checks, doctorCheck{name, result, msg}) }

	// the run's preflight has no vloop row
	if runBrief == nil {
		add("vloop", resPass, doctorVersion(b))
	}

	isRepo, head := doctorGit(root, add)

	doctorInstall(b, root, add)

	vals, cerr := config.List(root)
	if cerr != nil {
		add("config", resProblem, cerr.Error())
	} else {
		add("config", resPass, "")
	}

	if cerr == nil {
		doctorConfigLocal(root, vals, isRepo, add)
		doctorPlatforms(vals, add)
		doctorConfig(root, vals, isRepo, add)
	}

	if cerr == nil && runBrief == nil {
		doctorSessions(root, add)
	}

	claudeUsed := cerr != nil || claudeInUse(root, runBrief == nil)
	hasClaude := false
	if claudeUsed {
		hasClaude = doctorClaude(add)
	} else {
		add("claude", resNA, claudeNotInUse)
	}

	copilotRow, copilotBad := false, false
	if cerr == nil {
		doctorSecondReview(root, add)
		keys := copilotKeys(root)
		if runBrief == nil {
			keys = append(keys, copilotReviewBriefKey(root)...)
		}
		if len(keys) > 0 {
			doctorCopilot(root, keys, add)
			copilotRow = true
			for _, c := range checks {
				if c.Name == "copilot" && c.Result == resProblem {
					copilotBad = true
				}
			}
		}
	}

	if !claudeUsed {
		add("trust", resNA, claudeNotInUse)
	} else if trusted, from := doctorTrusted(root); trusted {
		msg := ""
		if from != "" {
			msg = "inherited from " + from
		}
		add("trust", resPass, msg)
	} else {
		add("trust", resWarning, "this folder is not marked trusted in the Claude settings — run claude here once and accept the trust dialog")
	}

	plan, hasPlan := doctorPlan(root)
	doctorPlanShell(root, plan, hasPlan, runBrief, vals, isRepo, add)

	if !claudeUsed {
		msg := claudeNotInUse
		if runBrief == nil {
			if v := unusedClaudePlugin(root); v != "" {
				msg = v + " · " + claudeNotInUse
			}
		}
		add("plugin", resNA, msg)
	} else if !hasClaude {
		add("plugin", resNA, "")
	} else {
		add(doctorPlugin(b, root, runBrief == nil))
	}
	// an ignored marketplace breaks Claude in every repository, so the row
	// follows whichever agent the sessions use; the preflight has none
	if runBrief == nil && pathHas("claude") {
		add(doctorMarketplace(root))
	}
	// a run's preflight does not run copilot plugin list (runBrief is set)
	if copilotRow && runBrief == nil {
		if copilotBad {
			add("copilot plugin", resNA, "")
			add("copilot marketplace", resNA, "")
		} else {
			add(doctorCopilotPlugin(b, root))
			add(doctorCopilotMarketplace(root))
		}
	}
	// an installed copilot that no session in use runs on shows its plugin too;
	// with a config that cannot be read, which agents are in use is not known
	if cerr == nil && !copilotRow && runBrief == nil {
		if v := unusedCopilotPlugin(root); v != "" {
			add("copilot plugin", resNA, v+" · "+copilotNotInUse)
			add(doctorCopilotMarketplace(root))
		}
	}
	if !claudeUsed {
		add("gate edits", resNA, claudeNotInUse)
	} else if !hasClaude {
		add("gate edits", resNA, "")
	} else {
		add(doctorGateEdits(root))
	}
	add(doctorGuidelines(root))

	if cerr == nil {
		doctorStacks(root, vals, add)
	}

	doctorSelfHosting(b, root, isRepo, head, add)
	return checks
}

// doctorVersion is the vloop row's text: the version, and for a build that is
// neither a release nor a candidate also its commit or, without one, its module.
func doctorVersion(b Build) string {
	known := b.Commit != "" && b.Commit != "unknown"
	switch {
	case isRelease(b.Module):
		return b.Version
	case known:
		return fmt.Sprintf("%s (commit %s)", b.Version, b.Commit)
	case b.Module != "":
		return fmt.Sprintf("%s (module %s)", b.Version, b.Module)
	}
	return b.Version + " (commit unknown)"
}

// doctorInstall adds the install check: the stamp against this binary.
func doctorInstall(b Build, root string, add func(name, result, msg string)) {
	stamp, serr := install.Read(root)
	switch {
	case errors.Is(serr, os.ErrNotExist):
		add("install", resWarning, "not initialized — run vloop init")
	case serr != nil:
		add("install", resProblem, serr.Error())
	default:
		rel, err := install.Compare(stamp.Version, b.Version)
		switch {
		case err != nil:
			add("install", resProblem, err.Error())
		case rel == install.FromNewer:
			add("install", resProblem, fmt.Sprintf("set up by vloop %s, newer than this binary (%s)", stamp.Version, b.Version))
		case rel == install.Same:
			add("install", resPass, "")
		default:
			add("install", resWarning, fmt.Sprintf("set up by vloop %s, this binary is %s — run vloop upgrade", stamp.Version, b.Version))
		}
	}
}

// doctorConfigLocal adds the config.local row: nothing without a local file; a
// problem when git tracks it or would commit it; else a warning naming the keys
// it overrides, or a pass when it overrides none.
func doctorConfigLocal(root string, vals []config.Value, isRepo bool, add func(name, result, msg string)) {
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(config.LocalFilePath))); err != nil {
		return
	}
	if isRepo {
		if gitrun.At(root, "ls-files", "--error-unmatch", "--", config.LocalFilePath).Run() == nil {
			add("config.local", resProblem, config.LocalFilePath+" is tracked by git — it is shared with everyone who clones: run git rm --cached "+config.LocalFilePath+" and add it to .gitignore")
			return
		}
		if gitrun.At(root, "check-ignore", "-q", "--no-index", "--", config.LocalFilePath).Run() != nil {
			add("config.local", resProblem, config.LocalFilePath+" is not git-ignored — the next git add -A would commit it: add it to .gitignore")
			return
		}
	}
	var keys []string
	for _, v := range vals {
		if v.Source == config.SourceLocal {
			keys = append(keys, v.Key)
		}
	}
	if len(keys) == 0 {
		add("config.local", resPass, "")
		return
	}
	add("config.local", resWarning, "overrides "+strings.Join(keys, ", ")+" — on this machine only")
}

// doctorPlatforms reports the shared mixed-team shell contract and whether the
// current machine is one of the declared platforms.
func doctorPlatforms(vals []config.Value, add func(name, result, msg string)) {
	platforms, shell := config.Value{}, config.Value{}
	for _, v := range vals {
		switch v.Key {
		case "platforms":
			platforms = v
		case "shell":
			shell = v
		}
	}
	if len(platforms.List) == 0 {
		return
	}
	shown := config.FormatPlatforms(platforms.List)
	if config.MixedPlatforms(platforms.List) {
		switch {
		case shell.Source != config.SourceFile:
			add("platforms", resProblem, fmt.Sprintf(`%s need shell = "pwsh" in %s; it is not set`, shown, config.FilePath))
			return
		case shell.Value != "pwsh":
			add("platforms", resProblem, fmt.Sprintf(`%s need shell = "pwsh" in %s; it is %q`, shown, config.FilePath, shell.Value))
			return
		}
	}
	host := hostOS
	if host == "darwin" {
		host = "macos"
	}
	if !slices.Contains(platforms.List, host) {
		add("platforms", resWarning, fmt.Sprintf("this machine (%s) is not one of %s", host, shown))
		return
	}
	add("platforms", resPass, shown)
}

// doctorConfig adds the checks and gate-scratch findings of a readable config.
func doctorConfig(root string, vals []config.Value, isRepo bool, add func(name, result, msg string)) {
	cks, err := config.Checks(root)
	if err == nil && len(cks) == 0 {
		add("checks", resProblem, "no [[check]] is configured — a run needs at least one; see docs/guide/configuration.md")
	}
	platforms := config.Value{}
	shell := config.Value{}
	for _, v := range vals {
		switch v.Key {
		case "platforms":
			platforms = v
		case "shell":
			shell = v
		}
	}
	if len(cks) > 0 {
		switch {
		case len(platforms.List) == 0 && shell.Source != config.SourceFile:
			add("shell", resWarning, fmt.Sprintf("is not set in %s, so each machine runs the checks and gates in its own shell (%s here); add shell = \"pwsh\" (or sh, bash, powershell, cmd) to that file; vloop config set does not set it", config.FilePath, shell.Value))
		case config.MixedPlatforms(platforms.List):
			for _, check := range cks {
				if command := driver.FirstPlatformSpecificCommand(check.Run); command != "" {
					add("checks", resWarning, fmt.Sprintf("%s calls %s, which is not on every platform in platforms (%s)", check.Name, command, config.FormatPlatforms(platforms.List)))
				}
			}
		}
	}
	for _, v := range vals {
		if v.Key != "run.gate-scratch" {
			continue
		}
		var loose []string
		for _, d := range v.List {
			if isRepo && !gitIgnored(root, d) {
				loose = append(loose, d)
			}
		}
		if len(loose) > 0 {
			add("gate scratch", resProblem, strings.Join(loose, ", ")+" is not ignored by git — add it to .gitignore")
		}
	}
}

// doctorClaude adds the claude check, from the Claude adapter's preflight, and
// reports whether claude is found.
func doctorClaude(add func(name, result, msg string)) bool {
	found, problem := driver.AgentPreflight(driver.AgentClaude)
	if problem != "" {
		add("claude", resProblem, problem)
	} else {
		add("claude", resPass, "")
	}
	return found
}

// copilotExperimental is the warning every place that chooses copilot for the
// plan, work, review, gate-review, verify or review-brief sessions gives.
const copilotExperimental = "is copilot: experimental (docs/guide/configuration.md)"

// copilotNoLogin says what is missing when no GitHub login reaches a Copilot
// session; the run preflight's refusal builds on the same words.
const copilotNoLogin = "no GitHub login reaches Copilot sessions: set COPILOT_GITHUB_TOKEN, GH_TOKEN or GITHUB_TOKEN, or run gh auth login"

// copilotLoggedIn reports whether a Copilot session finds a GitHub login: one
// of the token variables set and not empty, or gh auth token exiting 0 and
// printing something. A token is only tested for presence, never kept.
func copilotLoggedIn() bool {
	for _, k := range []string{"COPILOT_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"} {
		if os.Getenv(k) != "" {
			return true
		}
	}
	out, err := exec.Command("gh", "auth", "token").Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

// copilotPlan reports whether agent.plan is copilot. Planning has no switch, so
// the key is in use whenever it is copilot, also on a resume that will not plan.
func copilotPlan(root string) bool {
	v, err := config.Get(root, "agent.plan")
	return err == nil && v.Value == driver.AgentCopilot
}

// copilotWork reports whether agent.work is copilot.
func copilotWork(root string) bool {
	v, err := config.Get(root, "agent.work")
	return err == nil && v.Value == driver.AgentCopilot
}

// copilotReview reports whether agent.review is copilot.
func copilotReview(root string) bool {
	v, err := config.Get(root, "agent.review")
	return err == nil && v.Value == driver.AgentCopilot
}

// copilotGateReview reports whether agent.gate-review is copilot. The gate
// review has no switch, so the key is in use whenever it is copilot.
func copilotGateReview(root string) bool {
	v, err := config.Get(root, "agent.gate-review")
	return err == nil && v.Value == driver.AgentCopilot
}

// copilotVerify reports whether the verify session is in use (run.verify not
// false) and agent.verify is copilot.
func copilotVerify(root string) bool {
	if r, err := config.Get(root, "run.verify"); err == nil && r.Value == "false" {
		return false
	}
	v, err := config.Get(root, "agent.verify")
	return err == nil && v.Value == driver.AgentCopilot
}

// secondReviewMode is run.second-review, "off" when it cannot be read.
func secondReviewMode(root string) string {
	v, err := config.Get(root, "run.second-review")
	if err != nil {
		return "off"
	}
	return v.Value
}

// copilotSecond reports whether the second review is in use and runs on copilot.
func copilotSecond(root string) bool {
	v, err := config.Get(root, "agent.second-review")
	return secondReviewMode(root) != "off" && err == nil && v.Value == driver.AgentCopilot
}

// copilotReviewBriefKey is agent.review-brief when it is copilot, else nothing.
// The key belongs to vloop brief review and to doctor, not to vloop run, so
// copilotKeys leaves it out.
func copilotReviewBriefKey(root string) []string {
	if v, err := config.Get(root, "agent.review-brief"); err == nil && v.Value == driver.AgentCopilot {
		return []string{"agent.review-brief"}
	}
	return nil
}

// copilotKeys names the agent keys that choose copilot, for the plan session,
// the work sessions, the gate review, the reviews and the verify session in use.
func copilotKeys(root string) []string {
	var keys []string
	if copilotPlan(root) {
		keys = append(keys, "agent.plan")
	}
	if copilotWork(root) {
		keys = append(keys, "agent.work")
	}
	if copilotGateReview(root) {
		keys = append(keys, "agent.gate-review")
	}
	if copilotReview(root) {
		keys = append(keys, "agent.review")
	}
	if copilotSecond(root) {
		keys = append(keys, "agent.second-review")
	}
	if copilotVerify(root) {
		keys = append(keys, "agent.verify")
	}
	return keys
}

// claudeNotInUse is the message of the Claude rows when no session in use runs
// on claude.
const claudeNotInUse = "no session in use runs on claude"

// copilotNotInUse is its counterpart in the copilot plugin row.
const copilotNotInUse = "no session in use runs on copilot"

// claudeInUse reports whether a session in use resolves to claude: agent.plan,
// agent.gate-review, agent.work or agent.review; agent.verify while run.verify
// is not false; agent.second-review while run.second-review is not off; and,
// for the bare doctor (withReviewBrief), agent.review-brief. An agent key that
// cannot be read counts as claude, as the default is.
func claudeInUse(root string, withReviewBrief bool) bool {
	isClaude := func(key string) bool {
		v, err := config.Get(root, key)
		return err != nil || v.Value == driver.AgentClaude
	}
	for _, k := range []string{"agent.plan", "agent.gate-review", "agent.work", "agent.review"} {
		if isClaude(k) {
			return true
		}
	}
	if r, err := config.Get(root, "run.verify"); (err != nil || r.Value != "false") && isClaude("agent.verify") {
		return true
	}
	if secondReviewMode(root) != "off" && isClaude("agent.second-review") {
		return true
	}
	return withReviewBrief && isClaude("agent.review-brief")
}

// doctorSecondReview adds the second review's rows; with run.second-review off
// it says nothing.
func doctorSecondReview(root string, add func(name, result, msg string)) {
	mode := secondReviewMode(root)
	if mode == "off" {
		return
	}
	get := func(k string) string {
		v, _ := config.Get(root, k)
		return v.Value
	}
	add("run.second-review:", resPass, fmt.Sprintf("%s, agent %s, model %s", mode, get("agent.second-review"), get("model.second-review")))
	if get("agent.review") == get("agent.second-review") && get("model.review") == get("model.second-review") {
		add("run.second-review:", resWarning, "the second reviewer is the primary's agent and model — it adds no independence")
	}
}

// skillClash is a project skill directory named exactly like one of vloop's
// plugin skills, which a copilot session may load instead of it.
type skillClash struct{ path, name string }

func (c skillClash) message() string {
	return "has the name of vloop's " + c.name + " skill; a copilot session may load it instead — rename it"
}

// skillClashes lists the directories under .claude/skills/ and .github/skills/
// that have the name of a plugin skill, in that order.
func skillClashes(root string) []skillClash {
	var out []skillClash
	for _, dir := range []string{".claude/skills", ".github/skills"} {
		for _, name := range driver.PluginSkillNames() {
			rel := dir + "/" + name
			if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && fi.IsDir() {
				out = append(out, skillClash{rel, name})
			}
		}
	}
	return out
}

// doctorCopilot adds the checks of a copilot plan, work, gate-review, review, verify or review-brief agent: copilot found and
// working, the experimental warning, and a warning for each project skill
// whose name ends in review, which a copilot session may pick instead of
// /vloop:review.
func doctorCopilot(root string, keys []string, add func(name, result, msg string)) {
	if _, problem := driver.AgentPreflight(driver.AgentCopilot); problem != "" {
		add("copilot", resProblem, problem)
	} else {
		add("copilot", resPass, "")
	}
	loggedIn := copilotLoggedIn()
	doctorCopilotModels(root, keys, loggedIn, add)
	if loggedIn {
		add("copilot login", resPass, "")
	} else {
		add("copilot login", resProblem, copilotNoLogin)
	}
	for _, k := range keys {
		add(k, resWarning, copilotExperimental)
	}
	clashes := skillClashes(root)
	for _, c := range clashes {
		add(c.path, resProblem, c.message())
	}
	entries, _ := os.ReadDir(filepath.Join(root, ".claude", "skills"))
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), "review") && !slices.Contains(driver.PluginSkillNames(), e.Name()) {
			add(".claude/skills/"+e.Name(), resWarning, "may be loaded instead of /vloop:review by a copilot session")
		}
	}
}

func doctorCopilotModels(root string, keys []string, loggedIn bool, add func(name, result, msg string)) {
	type configuredModel struct {
		key string
		id  string
	}
	var configured, aliases []configuredModel
	for _, key := range keys {
		modelKey := strings.Replace(key, "agent.", "model.", 1)
		model, err := config.Get(root, modelKey)
		if err != nil {
			continue
		}
		entry := configuredModel{key: modelKey, id: model.Value}
		configured = append(configured, entry)
		if isClaudeAlias(entry.id) {
			aliases = append(aliases, entry)
		}
	}

	aliasProblems := func() []string {
		problems := make([]string, 0, len(aliases))
		for _, model := range aliases {
			problems = append(problems, model.key+" "+model.id+" is a Claude alias")
		}
		return problems
	}
	if len(configured) == 0 {
		return
	}
	if len(aliases) == len(configured) {
		problems := aliasProblems()
		problems = append(problems, "ids not checked against the list")
		add("copilot models", resProblem, strings.Join(problems, "; "))
		return
	}
	if !loggedIn {
		if len(aliases) > 0 {
			problems := append(aliasProblems(), "ids not checked against the list")
			add("copilot models", resProblem, strings.Join(problems, "; "))
		}
		return
	}

	client, err := copilot.New(5 * time.Second)
	if err != nil {
		if errors.Is(err, copilot.ErrNoLogin) {
			if len(aliases) > 0 {
				problems := append(aliasProblems(), "ids not checked against the list")
				add("copilot models", resProblem, strings.Join(problems, "; "))
			}
			return
		}
		add("copilot models", resWarning, fmt.Sprintf("cannot reach Copilot's model list (%s); ids not checked", err))
		return
	}
	models, modelsErr := client.Models(context.Background())
	plan, planErr := client.Plan(context.Background())
	planName := "unknown"
	if planErr == nil && plan != nil {
		planName = *plan
	}
	if modelsErr != nil {
		if len(aliases) > 0 {
			problems := append(aliasProblems(), "ids not checked against the list")
			add("copilot models", resProblem, strings.Join(problems, "; "))
		} else {
			add("copilot models", resWarning, fmt.Sprintf("cannot reach Copilot's model list (%s); ids not checked", modelsErr))
		}
		return
	}

	byID := make(map[string]copilot.Model, len(models))
	for _, model := range models {
		byID[model.ID] = model
	}
	var problems []string
	problems = append(problems, aliasProblems()...)
	for _, model := range configured {
		if isClaudeAlias(model.id) {
			continue
		}
		listed, ok := byID[model.id]
		switch {
		case !ok:
			problems = append(problems, model.key+" "+model.id+" is not listed")
		case listed.Policy != nil && *listed.Policy == "disabled":
			problems = append(problems, model.key+" "+model.id+" is disabled")
		}
	}
	if len(problems) > 0 {
		add("copilot models", resProblem, strings.Join(problems, "; ")+" · plan "+planName+" — vloop models copilot lists them")
		return
	}
	distinct := make(map[string]bool, len(configured))
	for _, model := range configured {
		distinct[model.id] = true
	}
	add("copilot models", resPass, fmt.Sprintf("%d id(s) checked · plan %s", len(distinct), planName))
}

// doctorPlanShell adds the gate shell, plan and branch checks.
func doctorPlanShell(root string, plan doctorPlanInfo, hasPlan bool, runBrief *string, vals []config.Value, isRepo bool, add func(name, result, msg string)) {
	replaced := hasPlan && doctorPlanReplaced(plan, runBrief)
	shell := plan.Shell
	shellOrigin := "plan"
	mixed := false
	usePlanShell := hasPlan && !replaced
	if !usePlanShell {
		shell = ""
		shellOrigin = "default"
		for _, v := range vals {
			if v.Key == "shell" {
				shell = v.Value
				if v.Source == config.SourceFile {
					shellOrigin = config.FilePath
				}
			}
			if v.Key == "platforms" {
				mixed = config.MixedPlatforms(v.List)
			}
		}
	}
	switch {
	case shell == "":
		add("gate shell", resNA, "")
	case pathHas(shell):
		add("gate shell", resPass, fmt.Sprintf("%s (%s)", shell, shellOrigin))
	case usePlanShell:
		add("gate shell", resProblem, fmt.Sprintf("the plan's shell %q is not on PATH", shell))
	case mixed:
		add("gate shell", resProblem, fmt.Sprintf("the configured shell %q is not on PATH", shell))
	default:
		add("gate shell", resWarning, fmt.Sprintf("the configured shell %q is not on PATH", shell))
	}

	if !hasPlan {
		add("plan", resNA, "")
		add("branch", resNA, "")
	} else {
		areas := []string{}
		for _, v := range vals {
			if v.Key == "areas" {
				areas = v.List
			}
		}
		var rep *state.Report
		var err error
		if !replaced {
			rep, err = state.Check(root, areas)
		}
		switch {
		case replaced:
			message := "a complete plan of " + plan.Brief + " — the next brief's plan replaces it"
			if plan.Schema == state.SchemaV1 {
				message = "a complete " + state.SchemaV1 + " plan — the next brief's plan replaces it"
			}
			add("plan", resPass, message)
		case plan.Schema == state.SchemaV1:
			add("plan", resWarning, "a "+state.SchemaV1+" plan — finish it with vloop 1.x or re-plan the brief")
		case err != nil:
			add("plan", resProblem, err.Error())
		case len(rep.Problems) > 0:
			add("plan", resProblem, fmt.Sprintf("%d problem(s) — run vloop task validate", len(rep.Problems)))
		default:
			result, msg := doctorStartedPlan(root)
			add("plan", result, msg)
		}
		if (plan.Status == "running" || plan.Status == "planning") && isRepo && doctorOnDefaultBranch(root) {
			add("branch", resProblem, "a run happens on a work branch, not the default branch")
		} else {
			add("branch", resPass, "")
		}
	}
}

// doctorStartedPlan is the plan row of a valid plan: a pass with no message,
// except for a plan with no tasks yet, planning or halted while planning.
func doctorStartedPlan(root string) (result, msg string) {
	p, err := state.Load(root)
	switch {
	case err != nil || !p.Started():
		return resPass, ""
	case p.Status == "halted":
		return resWarning, "halted while planning " + p.Brief + " — vloop run plans it again"
	}
	return resPass, "planning " + p.Brief + " — no tasks yet"
}

func doctorPlanReplaced(plan doctorPlanInfo, runBrief *string) bool {
	if plan.Status != "complete" {
		return false
	}
	switch plan.Schema {
	case state.SchemaV1:
		return true
	case state.SchemaName:
		return runBrief == nil || *runBrief != "" && *runBrief != plan.Brief
	default:
		return false
	}
}

// doctorStacks adds the stacks check: every scoped stack names a directory.
func doctorStacks(root string, vals []config.Value, add func(name, result, msg string)) {
	var missing []string
	scoped := false
	for _, v := range vals {
		if v.Key != "metrics.stacks" {
			continue
		}
		for _, e := range v.List {
			_, scope, _ := classify.ParseStack(e)
			if scope == "" {
				continue
			}
			scoped = true
			if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(scope))); err != nil || !fi.IsDir() {
				missing = append(missing, e+": no such directory")
			}
		}
	}
	switch {
	case len(missing) > 0:
		add("stacks", resWarning, strings.Join(missing, "; "))
	case scoped:
		add("stacks", resPass, "")
	}
}

// doctorSelfHosting adds the self-hosting check: whether this binary may build
// vloop itself.
func doctorSelfHosting(b Build, root string, isRepo bool, head string, add func(name, result, msg string)) {
	switch {
	case !isRepo || !ownModule(root):
		add("self-hosting", resNA, "")
	case (b.Commit == "" || b.Commit == "unknown") && isRelease(b.Module):
		add("self-hosting", resPass, "")
	case b.Commit == "" || b.Commit == "unknown":
		add("self-hosting", resWarning, "this binary carries no commit — build releases with the stamped build in docs/guide/concepts.md")
	case head != "" && strings.HasPrefix(head, b.Commit):
		add("self-hosting", resWarning, "this binary was built from HEAD — build the next vloop with a released one")
	default:
		add("self-hosting", resPass, "")
	}
}

// doctorGit adds the git check and reports whether root is a git repository
// and its HEAD sha ("" when there is none).
func doctorGit(root string, add func(name, result, msg string)) (bool, string) {
	if _, err := gitOut(root, "rev-parse", "--git-dir"); err != nil {
		add("git", resProblem, "not a git repository")
		return false, ""
	}
	var unset []string
	for _, k := range []string{"user.name", "user.email"} {
		if v, err := gitOut(root, "config", k); err != nil || v == "" {
			unset = append(unset, k)
		}
	}
	if len(unset) > 0 {
		add("git", resProblem, strings.Join(unset, " and ")+" not set")
	} else {
		add("git", resPass, "")
	}
	head, _ := gitOut(root, "rev-parse", "HEAD")
	return true, head
}

func gitIgnored(root, rel string) bool { return driver.GitIgnored(root, rel) }

func gitOut(root string, args ...string) (string, error) {
	out, err := gitrun.At(root, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// doctorOnDefaultBranch reports whether HEAD is on the default branch.
func doctorOnDefaultBranch(root string) bool { return driver.OnDefaultBranch(root) }

func pathHas(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// doctorTrusted reads the user's Claude settings, the one read outside the
// repository (~/.claude.json), and applies Claude's rule: the repository root,
// as given or with its symbolic links resolved, is trusted when a projects
// entry with hasTrustDialogAccepted true names it or any folder above it, up to
// and including the filesystem root. An entry that says false revokes nothing.
// A missing or unreadable file is untrusted.
//
// from is empty when the root has its own trusted entry; otherwise it is the
// nearest trusted folder above, as its key spells it, for display.
func doctorTrusted(root string) (trusted bool, from string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return false, ""
	}
	raw, err := os.ReadFile(filepath.Join(home, ".claude.json"))
	if err != nil {
		return false, ""
	}
	var doc struct {
		Projects map[string]struct {
			Trusted bool `json:"hasTrustDialogAccepted"`
		} `json:"projects"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return false, ""
	}
	var keys []string
	for _, key := range slices.Sorted(maps.Keys(doc.Projects)) {
		if doc.Projects[key].Trusted {
			keys = append(keys, trustFolder(key))
		}
	}
	named := func(folder string) (string, bool) {
		folder = trustFolder(folder)
		for _, key := range keys {
			if trustKeyMatch(hostOS, key, folder) {
				return key, true
			}
		}
		return "", false
	}
	candidates := []string{root}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		candidates = append(candidates, real)
	}
	for _, c := range candidates {
		if _, ok := named(c); ok {
			return true, ""
		}
	}
	for _, c := range candidates {
		for dir := c; filepath.Dir(dir) != dir; {
			dir = filepath.Dir(dir)
			if key, ok := named(dir); ok {
				return true, displaySelfUpdatePath(key)
			}
		}
	}
	return false, ""
}

// doctorPlanInfo is the part of the plan the doctor reads.
type doctorPlanInfo struct{ Schema, Shell, Status, Brief string }

// doctorPlan reads just the plan's shell and status, leniently: validity is
// the plan check's business.
func doctorPlan(root string) (p doctorPlanInfo, ok bool) {
	raw, err := os.ReadFile(state.Path(root))
	if err != nil {
		return p, false
	}
	_ = json.Unmarshal(raw, &p)
	return p, true
}

// pluginOptedOut reports whether the repository's own Claude settings set
// enabledPlugins["vloop@vloop"] to false. A file that is missing, unreadable,
// not an object, or whose enabledPlugins is not an object is ignored.
func pluginOptedOut(root string) bool {
	for _, f := range []string{"settings.json", "settings.local.json"} {
		raw, err := os.ReadFile(filepath.Join(root, ".claude", f))
		if err != nil {
			continue
		}
		var doc map[string]json.RawMessage
		if json.Unmarshal(raw, &doc) != nil {
			continue
		}
		var ep map[string]json.RawMessage
		if json.Unmarshal(doc["enabledPlugins"], &ep) != nil {
			continue
		}
		if string(bytes.TrimSpace(ep["vloop@vloop"])) == "false" {
			return true
		}
	}
	return false
}

// runPluginList runs `<tool> plugin list --json` with root as its working
// directory and decodes the JSON array into out.
func runPluginList(tool, root string, out any) error {
	cmd := exec.Command(tool, "plugin", "list", "--json")
	cmd.Dir = root
	raw, err := cmd.Output()
	var stderr string
	if ee := (*exec.ExitError)(nil); errors.As(err, &ee) {
		stderr = strings.TrimSpace(string(ee.Stderr))
	}
	if err == nil {
		err = json.Unmarshal(raw, out)
	}
	if err != nil && stderr != "" {
		err = errors.New(stderr)
	}
	return err
}

type claudePluginEntry struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	Scope       string `json:"scope"`
	ProjectPath string `json:"projectPath"`
	Enabled     bool   `json:"enabled"`
	// Errors and ErrorDetails are why Claude does not load an enabled entry.
	Errors       []string `json:"errors"`
	ErrorDetails []struct {
		Type string `json:"type"`
	} `json:"errorDetails"`
}

// notLoaded is why Claude does not load the entry, "" when it lists no error.
func (p claudePluginEntry) notLoaded() string {
	if len(p.Errors) == 0 {
		return ""
	}
	for _, d := range p.ErrorDetails {
		if d.Type == "marketplace-not-found" {
			return "its marketplace is ignored — see the marketplace row"
		}
	}
	return p.Errors[0]
}

func claudePluginMatches(root string, p claudePluginEntry) bool {
	if !strings.HasPrefix(p.ID, "vloop@") || p.Version == "" {
		return false
	}
	if p.Scope == "" || p.Scope == "user" {
		return true
	}
	keys := []string{root}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		keys = append(keys, real)
	}
	for _, key := range keys {
		if p.ProjectPath != "" && trustKeyMatch(hostOS, p.ProjectPath, key) {
			return true
		}
	}
	return false
}

type copilotPluginEntry struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Enabled bool   `json:"enabled"`
}

func copilotPluginMatches(p copilotPluginEntry) bool {
	return p.Name == "vloop"
}

// claudePluginInEffect is the plugin Claude loads in this repository: the
// first listed entry that counts for it, is enabled and that the repository
// does not opt out of, else nil. counted reports whether any entry counts.
func claudePluginInEffect(root string, list []claudePluginEntry) (inEffect *claudePluginEntry, counted bool) {
	optedOut := pluginOptedOut(root)
	for i, p := range list {
		if !claudePluginMatches(root, p) {
			continue
		}
		counted = true
		if p.Enabled && !optedOut {
			return &list[i], true
		}
	}
	return nil, counted
}

// shown is the entry's version and, when the list gives one, its scope.
func (p claudePluginEntry) shown() string {
	if p.Scope == "" {
		return p.Version
	}
	return p.Version + " (" + p.Scope + ")"
}

// unusedClaudePlugin is the plugin in effect of a claude on PATH that no
// session in use runs on, "" when there is none to show.
func unusedClaudePlugin(root string) string {
	var list []claudePluginEntry
	if !pathHas("claude") || runPluginList("claude", root, &list) != nil {
		return ""
	}
	if p, _ := claudePluginInEffect(root, list); p != nil {
		return p.shown()
	}
	return ""
}

// doctorPlugin is the plugin row. loadErrors, set for the bare doctor, makes an
// entry Claude does not load a problem; a run's sessions load the plugin with
// --plugin-dir, so its preflight does not judge it.
func doctorPlugin(b Build, root string, loadErrors bool) (string, string, string) {
	var list []claudePluginEntry
	if err := runPluginList("claude", root, &list); err != nil {
		return "plugin", resWarning, "cannot read claude plugin list --json: " + err.Error()
	}
	p, counted := claudePluginInEffect(root, list)
	switch {
	case loadErrors && p != nil && p.notLoaded() != "":
		return "plugin", resProblem, p.shown() + " · Claude does not load it: " + p.notLoaded()
	case p != nil && p.Version == b.Version:
		return "plugin", resPass, p.shown()
	case p != nil:
		return "plugin", resWarning, fmt.Sprintf("the vloop plugin is %s but this binary is %s — vloop run is unaffected; vloop self-update updates the binary and the plugin", p.Version, b.Version)
	case counted:
		return "plugin", resWarning, `installed but not enabled for this repository — vloop run is unaffected (its sessions load the plugin with --plugin-dir); for /vloop:operate here, claude plugin enable vloop@vloop --scope project (or with --scope user, if you disabled it for every repository), or start claude --plugin-dir "$(vloop plugin path)"`
	}
	return "plugin", resWarning, `/vloop:operate is not available in your interactive sessions — claude plugin install vloop@vloop --scope project installs it for this repository (after claude plugin marketplace add mvelosop/vloop@` + pluginRef(b.Module) + ` if claude does not know the marketplace), or claude --plugin-dir "$(vloop plugin path)" for one session` + otherVersionAdvice(b)
}

// copilotPluginInEffect is the first enabled entry named vloop, else nil.
// counted reports whether any entry is named vloop.
func copilotPluginInEffect(list []copilotPluginEntry) (inEffect *copilotPluginEntry, counted bool) {
	for i, p := range list {
		if !copilotPluginMatches(p) {
			continue
		}
		counted = true
		if p.Enabled {
			return &list[i], true
		}
	}
	return nil, counted
}

// unusedCopilotPlugin is the version of the plugin in effect of a copilot on
// PATH that no session in use runs on, "" when there is none to show.
func unusedCopilotPlugin(root string) string {
	var list []copilotPluginEntry
	if !pathHas("copilot") || runPluginList("copilot", root, &list) != nil {
		return ""
	}
	if p, _ := copilotPluginInEffect(list); p != nil {
		return p.Version
	}
	return ""
}

// doctorCopilotPlugin is the copilot plugin row: copilot plugin list --json,
// run in the root, for the entries named vloop.
func doctorCopilotPlugin(b Build, root string) (string, string, string) {
	var list []copilotPluginEntry
	if err := runPluginList("copilot", root, &list); err != nil {
		return "copilot plugin", resWarning, "cannot read copilot plugin list --json: " + err.Error()
	}
	p, counted := copilotPluginInEffect(list)
	switch {
	case p != nil && p.Version == b.Version:
		return "copilot plugin", resPass, p.Version
	case p != nil:
		return "copilot plugin", resWarning, fmt.Sprintf("the vloop plugin for copilot is %s but this binary is %s — vloop run is unaffected; vloop self-update updates the binary and the plugin", p.Version, b.Version)
	case counted:
		return "copilot plugin", resWarning, `installed but not enabled for this repository — vloop run is unaffected (its sessions load the plugin with --plugin-dir); for /vloop:operate here, set enabledPlugins["vloop@vloop"] to true in .claude/settings.json and trust this folder in copilot, or start copilot --plugin-dir "$(vloop plugin path)"`
	}
	return "copilot plugin", resWarning, `/vloop:operate is not available in your copilot sessions — trusting this folder in copilot installs it when .claude/settings.json declares it (vloop init writes the declaration), or copilot plugin install vloop@vloop (after copilot plugin marketplace add mvelosop/vloop#` + pluginRef(b.Module) + `), or copilot --plugin-dir "$(vloop plugin path)" for one session` + otherVersionAdvice(b)
}

// otherVersionAdvice ends a "not available" warning with what to do when the
// commands install another version. A build no tag names gets none:
// self-update refuses a checkout build.
func otherVersionAdvice(b Build) string {
	if !isRelease(b.Module) {
		return ""
	}
	return "; if that installs another version than " + b.Version + ", run vloop self-update here"
}

// userHomeDir is the seam through which doctor finds the user's home, so tests
// can set it on every OS.
var userHomeDir = os.UserHomeDir

// gateEditsWarning names the rule that lets an interactive session edit gate
// folders, which a gate repair needs.
const gateEditsWarning = `no allow rule lets an interactive session edit .vloop/state/gates/ — add "Edit(./.vloop/state/gates/**)" to permissions.allow in .claude/settings.json`

// gateEditsAllows reports whether one permissions.allow entry lets a session
// edit .vloop/state/gates/: exactly Edit, or Edit(<p>) with p one of the
// listed patterns once one leading "./" is removed.
func gateEditsAllows(entry string) bool {
	if entry == "Edit" {
		return true
	}
	if !strings.HasPrefix(entry, "Edit(") || !strings.HasSuffix(entry, ")") {
		return false
	}
	p := strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(entry, "Edit("), ")"), "./")
	switch p {
	case "**", ".vloop/**", ".vloop/state/**", ".vloop/state/gates/**":
		return true
	}
	return false
}

// doctorGateEdits reads permissions.allow of the user, project and local
// Claude Code settings, in that order, and never writes any of them.
func doctorGateEdits(root string) (string, string, string) {
	type file struct{ path, shown string }
	var files []file
	if home, err := userHomeDir(); err == nil {
		files = append(files, file{filepath.Join(home, ".claude", "settings.json"), "~/.claude/settings.json"})
	}
	files = append(files,
		file{filepath.Join(root, ".claude", "settings.json"), ".claude/settings.json"},
		file{filepath.Join(root, ".claude", "settings.local.json"), ".claude/settings.local.json"})
	for _, f := range files {
		raw, err := os.ReadFile(f.path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		var doc struct {
			Permissions struct {
				Allow []any `json:"allow"`
			} `json:"permissions"`
		}
		if err == nil {
			err = json.Unmarshal(raw, &doc)
		}
		if err != nil {
			return "gate edits", resWarning, "cannot read " + f.shown + ": " + err.Error()
		}
		for _, e := range doc.Permissions.Allow {
			if s, ok := e.(string); ok && gateEditsAllows(s) {
				return "gate edits", resPass, ""
			}
		}
	}
	return "gate edits", resWarning, gateEditsWarning
}

// guidelinesBudget is the most rules .vloop/repo-guidelines.md should hold.
const guidelinesBudget = 20

// doctorGuidelines counts the rules of the guidelines file and warns past the
// budget or on a rule with no provenance; it never writes the file.
func doctorGuidelines(root string) (string, string, string) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(".vloop/repo-guidelines.md")))
	if errors.Is(err, os.ErrNotExist) {
		return "guidelines", resNA, ""
	}
	if err != nil {
		return "guidelines", resWarning, "cannot read .vloop/repo-guidelines.md: " + err.Error()
	}
	rules, noID := budget.GuidelineRules(string(raw))
	var msgs []string
	if len(rules) > guidelinesBudget {
		msgs = append(msgs, fmt.Sprintf("%d rules, over the budget of %d — retire or merge some before adding more", len(rules), guidelinesBudget))
	}
	if len(noID) > 0 {
		lines := make([]string, len(noID))
		for i, n := range noID {
			lines[i] = fmt.Sprintf("line %d", n)
		}
		prefix := ""
		if len(msgs) > 0 {
			prefix = "guidelines "
		}
		msgs = append(msgs, fmt.Sprintf("%s%d rule(s) cite no defect or intervention: %s", prefix, len(noID), strings.Join(lines, ", ")))
	}
	if len(msgs) > 0 {
		return "guidelines", resWarning, strings.Join(msgs, "; ")
	}
	return "guidelines", resPass, fmt.Sprintf("%d rule(s)", len(rules))
}

var goModule = regexp.MustCompile(`(?m)^module\s+github\.com/mvelosop/vloop\s*$`)

func ownModule(root string) bool {
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	return err == nil && goModule.Match(raw)
}
