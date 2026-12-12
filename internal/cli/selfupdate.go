package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mvelosop/vloop/internal/marketplace"
	"github.com/spf13/cobra"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

const selfUpdateModule = "github.com/mvelosop/vloop"

// The release channels self-update follows. Nothing stores one: the running
// vloop's version says which it is on, and --channel overrides it for one run.
const (
	channelStable = "stable"
	channelRC     = "rc"
)

var selfUpdateExecutable = os.Executable
var selfUpdateGOOS = runtime.GOOS
var selfUpdateRemove = os.Remove
var selfUpdateRename = os.Rename
var selfUpdateWriteSettings = writeFileAtomic

type selfUpdatePlugin struct {
	Agent   string `json:"agent"`
	Scope   string `json:"scope,omitempty"`
	Result  string `json:"result"`
	Message string `json:"message"`
	Ref     string `json:"ref"`
}

type selfUpdateDocument struct {
	Schema    string             `json:"schema"`
	Current   string             `json:"current"`
	Target    string             `json:"target"`
	Channel   string             `json:"channel"`
	Newer     bool               `json:"newer"`
	Installed bool               `json:"installed"`
	Dir       string             `json:"dir"`
	Plugins   []selfUpdatePlugin `json:"plugins"`
}

func newSelfUpdate(b Build, g *Globals) *cobra.Command {
	var check, list bool
	var channel, version string
	cmd := &cobra.Command{
		Use:   "self-update [--check] [--channel <c>] [--version <v>] | --list",
		Short: "Update the vloop binary and installed plugins",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if list {
				if cmd.Flags().Changed("check") || cmd.Flags().Changed("channel") || cmd.Flags().Changed("version") {
					return Usage(errors.New("--list cannot be used with --check, --channel or --version"))
				}
				return runSelfUpdateList(b, g, cmd.OutOrStdout())
			}
			opts := selfUpdateOptions{
				check:      check,
				explicit:   cmd.Flags().Changed("version"),
				version:    version,
				hasChannel: cmd.Flags().Changed("channel"),
				channel:    channel,
			}
			return runSelfUpdate(b, g, opts, cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "report whether an update is available without installing")
	cmd.Flags().StringVar(&channel, "channel", "", "follow the `channel` stable (releases) or rc (candidates too); default: the running vloop's")
	cmd.Flags().StringVar(&version, "version", "", "install the exact `version` instead of following a channel")
	cmd.Flags().BoolVar(&list, "list", false, "list the installable versions, the channels' targets and each agent's marketplace pin; installs nothing")
	return cmd
}

// selfUpdateOptions are the command's flags; explicit and hasChannel say that
// --version and --channel were given, even empty.
type selfUpdateOptions struct {
	check      bool
	explicit   bool
	version    string
	hasChannel bool
	channel    string
}

func runSelfUpdate(b Build, g *Globals, opts selfUpdateOptions, out interface {
	Write([]byte) (int, error)
}) error {
	goPath, err := exec.LookPath("go")
	if err != nil {
		return Problem(errors.New("self-update needs go on PATH — install the release by hand: go install github.com/mvelosop/vloop/cmd/vloop@latest"))
	}
	if checkoutBuild(b.Module) {
		return Problem(errors.New("this vloop was built from a checkout, not installed from a release — build it again from the checkout, or go install github.com/mvelosop/vloop/cmd/vloop@latest"))
	}

	check, explicit := opts.check, opts.explicit
	if opts.hasChannel {
		if opts.channel != channelStable && opts.channel != channelRC {
			return Usage(fmt.Errorf("--channel %s is not stable or rc", opts.channel))
		}
		if explicit {
			return Usage(errors.New("--channel and --version cannot be used together"))
		}
	}

	// With --version there is no channel.
	channel, target := "", opts.version
	if explicit {
		if !strings.HasPrefix(target, "v") || !semver.IsValid(target) {
			return Usage(fmt.Errorf("--version %s is not a version like v0.15.0", target))
		}
	} else {
		channel = selfUpdateChannel(b.Module, opts)
		if channel == channelRC {
			target, err = newestVloopVersion(goPath)
			if err != nil {
				return Problem(fmt.Errorf("cannot find the newest version: %s", err))
			}
		} else {
			target, err = latestVloopVersion(goPath)
			if err != nil {
				return Problem(fmt.Errorf("cannot find the latest release: %s", err))
			}
		}
	}

	newer := semver.Compare(target, b.Module) > 0
	var installNeeded bool
	switch {
	case explicit:
		installNeeded = target != b.Module
	case channel == channelStable && classifyVersion(b.Module) == kindCandidate:
		// Leaving the candidates was asked for, so it may go back.
		installNeeded = true
	default:
		installNeeded = newer
	}
	doc := selfUpdateDocument{
		Schema:  "self-update/v1",
		Current: b.Module,
		Target:  target,
		Channel: channel,
		Newer:   newer,
		Plugins: []selfUpdatePlugin{},
	}
	if check {
		if g.JSON {
			return writeSelfUpdateJSON(out, doc)
		}
		_, err = fmt.Fprintf(out, "current  %s\n", b.Module)
		if err != nil {
			return err
		}
		label, shown, action := "latest", target, "up to date"
		if channel == channelRC {
			shown += " (rc channel)"
		}
		switch {
		case explicit:
			label, action = "target", "already running"
			if installNeeded {
				action = "vloop self-update --version " + target + " installs it"
			}
		case installNeeded && opts.hasChannel:
			action = "vloop self-update --channel " + channel + " installs it"
		case installNeeded:
			action = "vloop self-update installs it"
		}
		_, err = fmt.Fprintf(out, "%s   %s — %s\n", label, shown, action)
		return err
	}

	if !installNeeded {
		if !g.JSON && !explicit {
			found := "latest release"
			if channel == channelRC {
				found = "newest on the rc channel:"
			}
			if _, err = fmt.Fprintf(out, "vloop %s is up to date (%s %s)\n", b.Module, found, target); err != nil {
				return err
			}
		}
	} else {
		dir, err := selfUpdateInstallDir(goPath)
		if err != nil {
			return Problem(err)
		}
		exe, err := selfUpdateExecutable()
		if err != nil {
			return Problem(fmt.Errorf("cannot find running vloop: %s", err))
		}
		expected := filepath.Join(dir, "vloop")
		if selfUpdateGOOS == "windows" {
			expected += ".exe"
		}
		exeResolved, err := resolveSelfUpdatePath(exe)
		if err != nil {
			return Problem(fmt.Errorf("cannot resolve running vloop %s: %s", displaySelfUpdatePath(exe), err))
		}
		expectedResolved, err := resolveSelfUpdatePathAllowMissing(expected)
		if err != nil {
			return Problem(fmt.Errorf("cannot resolve go install path %s: %s", displaySelfUpdatePath(expected), err))
		}
		if !sameSelfUpdatePath(exeResolved, expectedResolved) {
			return Problem(fmt.Errorf(
				"this vloop runs from %s, but go install writes to %s — update it the way you installed it, or put %s first on PATH",
				displaySelfUpdatePath(exe), displaySelfUpdatePath(dir), displaySelfUpdatePath(dir),
			))
		}

		doc.Dir = displaySelfUpdatePath(dir)
		if !g.JSON {
			if _, err := fmt.Fprintf(out, "installing vloop %s (from %s)…\n", target, b.Module); err != nil {
				return err
			}
		}
		if err := installSelfUpdate(goPath, target, exe); err != nil {
			return Problem(err)
		}
		doc.Installed = true
		if !g.JSON {
			if _, err = fmt.Fprintf(out, "installed vloop %s at %s\n", target, displaySelfUpdatePath(dir)); err != nil {
				return err
			}
		}
	}

	// tag is the version of the vloop left running.
	tag := b.Module
	if doc.Installed {
		tag = target
	}
	if !g.JSON && channel == channelRC && classifyVersion(tag) == kindRelease {
		if _, err := fmt.Fprintf(out, "vloop %s is a release: vloop self-update follows releases from now on, and vloop self-update --channel rc moves to the next candidate\n", tag); err != nil {
			return err
		}
	}

	root, err := os.Getwd()
	if err != nil {
		return err
	}
	plugins, updated, err := updateSelfUpdatePlugins(root, tag, out, g.JSON)
	if err != nil {
		return err
	}
	doc.Plugins = plugins
	if g.JSON {
		return writeSelfUpdateJSON(out, doc)
	}
	if doc.Installed || updated {
		_, err = fmt.Fprintln(out, "next: vloop upgrade in each repository that uses vloop, and vloop self-update there for a plugin installed for that repository")
		return err
	}
	return nil
}

func updateSelfUpdatePlugins(root, tag string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) ([]selfUpdatePlugin, bool, error) {
	var plugins []selfUpdatePlugin
	updated := false
	if tool, err := exec.LookPath("claude"); err == nil {
		results, agentUpdated, err := updateSelfUpdateClaude(root, tag, tool, out, jsonOutput)
		if err != nil {
			return plugins, updated, err
		}
		plugins = append(plugins, results...)
		updated = updated || agentUpdated
	}
	if tool, err := exec.LookPath("copilot"); err == nil {
		results, agentUpdated, err := updateSelfUpdateCopilot(root, tag, tool, out, jsonOutput)
		if err != nil {
			return plugins, updated, err
		}
		plugins = append(plugins, results...)
		updated = updated || agentUpdated
	}
	if plugins == nil {
		plugins = []selfUpdatePlugin{}
	}
	return plugins, updated, nil
}

func updateSelfUpdateClaude(root, tag, tool string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) ([]selfUpdatePlugin, bool, error) {
	var list []claudePluginEntry
	if err := runPluginList(tool, root, &list); err != nil {
		message := err.Error()
		result := selfUpdatePlugin{Agent: "claude", Result: "failed", Message: message}
		line := fmt.Sprintf("! plugin claude: cannot read claude plugin list --json: %s — run claude plugin update vloop@vloop by hand", message)
		err := reportSelfUpdatePlugin(out, jsonOutput, line)
		return []selfUpdatePlugin{result}, false, err
	}
	var found []claudePluginEntry
	for _, entry := range list {
		if claudePluginMatches(root, entry) {
			found = append(found, entry)
		}
	}
	if len(found) == 0 {
		result := selfUpdatePlugin{Agent: "claude", Result: "not installed", Message: ""}
		err := reportSelfUpdatePlugin(out, jsonOutput, "plugin claude: not installed")
		return []selfUpdatePlugin{result}, false, err
	}

	file, err := claudeSettingsPath()
	if err != nil {
		return failPin("claude", "read", out, jsonOutput, "~/.claude/settings.json", err.Error(), "")
	}
	state, err := readVloopMarketplace(file)
	if err != nil {
		return failPin("claude", "read", out, jsonOutput, displaySelfUpdatePath(file), err.Error(), "")
	}
	if state.foreign {
		if err := reportSelfUpdatePlugin(out, jsonOutput, "! plugin claude: the vloop marketplace is not github mvelosop/vloop — not pinned"); err != nil {
			return nil, false, err
		}
		return updateSelfUpdateClaudeSteps(tool, found, true, "", out, jsonOutput)
	}
	if state.exists && state.pinned && state.ref == tag {
		return updateSelfUpdateClaudeRegistered(tool, found, tag, out, jsonOutput)
	}

	old := pinOld(state)
	if state.exists {
		changed, err := withVloopRef(state.raw, tag)
		if err == nil {
			err = selfUpdateWriteSettings(file, changed)
		}
		if err != nil {
			return failPin("claude", "write", out, jsonOutput, displaySelfUpdatePath(file), pinFileReason(err), oldRef(state))
		}
	}
	raw, addErr := exec.Command(tool, "plugin", "marketplace", "add", pinRepo+"@"+tag).CombinedOutput()
	if addErr == nil {
		line := fmt.Sprintf("plugin claude: marketplace pinned to %s (was %s)", tag, old)
		if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
			return nil, false, err
		}
		reg, ok, err := readRegistration(tag, out, jsonOutput)
		if err != nil {
			return nil, false, err
		}
		if !ok {
			return stillRegistered(reg, tag, out, jsonOutput)
		}
		return updateSelfUpdateClaudeSteps(tool, found, false, tag, out, jsonOutput)
	}
	message := pinFailureMessage(raw, addErr)
	if !state.exists {
		line := fmt.Sprintf("! plugin claude: cannot pin the marketplace to %s: %s — left undeclared", tag, message)
		if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
			return nil, false, err
		}
		return updateSelfUpdateClaudeSteps(tool, found, true, "", out, jsonOutput)
	}
	line := fmt.Sprintf("! plugin claude: cannot pin the marketplace to %s: %s — left at %s, plugin not updated", tag, message, old)
	restoreArg := pinRepo
	if state.pinned {
		restoreArg += "@" + state.ref
	}
	ref := oldRef(state)
	if err := selfUpdateWriteSettings(file, state.raw); err != nil {
		ref = tag // the file still holds the new pin
		line += fmt.Sprintf("; and restoring %s failed: %s; run claude plugin marketplace add %s by hand", old, pinFileReason(err), restoreArg)
	} else if raw2, err2 := exec.Command(tool, "plugin", "marketplace", "add", restoreArg).CombinedOutput(); err2 != nil {
		line += fmt.Sprintf("; and restoring %s failed: %s; run claude plugin marketplace add %s by hand", old, pinFailureMessage(raw2, err2), restoreArg)
	}
	result := selfUpdatePlugin{Agent: "claude", Result: "failed", Message: message, Ref: ref}
	err = reportSelfUpdatePlugin(out, jsonOutput, line)
	return []selfUpdatePlugin{result}, false, err
}

// registrationInStep reports whether Claude's registration is github
// mvelosop/vloop at tag.
func registrationInStep(reg marketplace.Source, tag string) bool {
	return reg.IsVloopGithub() && reg.Ref == tag
}

// readRegistration reads Claude's registration (M2). ok is false only when it
// was read and is not in step; a registration that cannot be read is reported
// and counts as in step.
func readRegistration(tag string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) (marketplace.Source, bool, error) {
	file, err := claudeRegistrationPath()
	if err == nil {
		var reg marketplace.Source
		reg, err = marketplace.Read(file, "")
		if err == nil {
			return reg, registrationInStep(reg, tag), nil
		}
	}
	shownFile := "~/.claude/plugins/known_marketplaces.json"
	if file != "" {
		shownFile = displaySelfUpdatePath(file)
	}
	line := fmt.Sprintf("! plugin claude: cannot read %s: %s — the registration is not checked", shownFile, pinFileReason(err))
	return marketplace.Source{}, true, reportSelfUpdatePlugin(out, jsonOutput, line)
}

// stillRegistered reports a registration that is not at tag after the add.
func stillRegistered(reg marketplace.Source, tag string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) ([]selfUpdatePlugin, bool, error) {
	message := fmt.Sprintf("the marketplace is still registered at %s, not %s — Claude ignores it, plugin not updated; run claude plugin marketplace remove vloop, then claude plugin marketplace add %s@%s", reg.Shown("not registered"), tag, pinRepo, tag)
	result := selfUpdatePlugin{Agent: "claude", Result: "failed", Message: message, Ref: tag}
	err := reportSelfUpdatePlugin(out, jsonOutput, "! plugin claude: "+message)
	return []selfUpdatePlugin{result}, false, err
}

// updateSelfUpdateClaudeRegistered is P1.3 with M2: the settings are at tag,
// so Claude's registration is checked and re-made when it differs.
func updateSelfUpdateClaudeRegistered(tool string, found []claudePluginEntry, tag string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) ([]selfUpdatePlugin, bool, error) {
	reg, ok, err := readRegistration(tag, out, jsonOutput)
	if err != nil {
		return nil, false, err
	}
	if ok {
		return updateSelfUpdateClaudeSteps(tool, found, true, tag, out, jsonOutput)
	}
	raw, addErr := exec.Command(tool, "plugin", "marketplace", "add", pinRepo+"@"+tag).CombinedOutput()
	if addErr != nil {
		message := fmt.Sprintf("cannot register the marketplace at %s: %s — Claude ignores it, plugin not updated; run claude plugin marketplace add %s@%s", tag, pinFailureMessage(raw, addErr), pinRepo, tag)
		result := selfUpdatePlugin{Agent: "claude", Result: "failed", Message: message, Ref: tag}
		err := reportSelfUpdatePlugin(out, jsonOutput, "! plugin claude: "+message)
		return []selfUpdatePlugin{result}, false, err
	}
	back, ok, err := readRegistration(tag, out, jsonOutput)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return stillRegistered(back, tag, out, jsonOutput)
	}
	line := fmt.Sprintf("plugin claude: marketplace registered again at %s (was %s)", tag, reg.Shown("not registered"))
	if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
		return nil, false, err
	}
	return updateSelfUpdateClaudeSteps(tool, found, false, tag, out, jsonOutput)
}

// oldRef is the ref the marketplace entry carried before the run, "" if none.
func oldRef(state vloopMarketplace) string {
	if state.pinned {
		return state.ref
	}
	return ""
}

// failPin reports a settings file that could not be read or written (verb).
func failPin(agent, verb string, out interface{ Write([]byte) (int, error) }, jsonOutput bool, file, reason, ref string) ([]selfUpdatePlugin, bool, error) {
	result := selfUpdatePlugin{Agent: agent, Result: "failed", Message: reason, Ref: ref}
	line := fmt.Sprintf("! plugin %s: cannot %s %s: %s — not pinned, plugin not updated", agent, verb, file, reason)
	err := reportSelfUpdatePlugin(out, jsonOutput, line)
	return []selfUpdatePlugin{result}, false, err
}

// updateSelfUpdateClaudeSteps runs B44's steps: the marketplace update when
// asked, then each installation's update.
func updateSelfUpdateClaudeSteps(tool string, found []claudePluginEntry, marketplaceUpdate bool, ref string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) ([]selfUpdatePlugin, bool, error) {
	if marketplaceUpdate {
		raw, err := exec.Command(tool, "plugin", "marketplace", "update", "vloop").CombinedOutput()
		if err != nil {
			message := lastSelfUpdateLine(raw)
			if message == "" {
				message = err.Error()
			}
			result := selfUpdatePlugin{Agent: "claude", Result: "failed", Message: message, Ref: ref}
			line := fmt.Sprintf("! plugin claude: claude plugin marketplace update vloop failed: %s — run it by hand", message)
			err = reportSelfUpdatePlugin(out, jsonOutput, line)
			return []selfUpdatePlugin{result}, false, err
		}
	}

	results := make([]selfUpdatePlugin, 0, len(found))
	updated := false
	for _, entry := range found {
		scope := entry.Scope
		if scope == "" {
			scope = "user"
		}
		raw, updateErr := exec.Command(tool, "plugin", "update", "vloop@vloop", "--scope", scope).CombinedOutput()
		result := selfUpdatePlugin{Agent: "claude", Scope: scope, Result: "updated", Message: "", Ref: ref}
		line := fmt.Sprintf("plugin claude (%s): updated", scope)
		if updateErr != nil {
			message := lastSelfUpdateLine(raw)
			if message == "" {
				message = updateErr.Error()
			}
			result.Result = "failed"
			result.Message = message
			line = fmt.Sprintf("! plugin claude (%s): claude plugin update vloop@vloop --scope %s failed: %s — run it by hand", scope, scope, message)
		} else {
			updated = true
		}
		if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
			return results, updated, err
		}
		results = append(results, result)
	}
	return results, updated, nil
}

func updateSelfUpdateCopilot(root, tag, tool string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) ([]selfUpdatePlugin, bool, error) {
	var list []copilotPluginEntry
	if err := runPluginList(tool, root, &list); err != nil {
		message := err.Error()
		result := selfUpdatePlugin{Agent: "copilot", Result: "failed", Message: message}
		line := fmt.Sprintf("! plugin copilot: cannot read copilot plugin list --json: %s — run copilot plugin update vloop@vloop by hand", message)
		err := reportSelfUpdatePlugin(out, jsonOutput, line)
		return []selfUpdatePlugin{result}, false, err
	}
	found := false
	for _, entry := range list {
		if copilotPluginMatches(entry) {
			found = true
			break
		}
	}
	if !found {
		result := selfUpdatePlugin{Agent: "copilot", Result: "not installed", Message: ""}
		err := reportSelfUpdatePlugin(out, jsonOutput, "plugin copilot: not installed")
		return []selfUpdatePlugin{result}, false, err
	}

	file, err := copilotSettingsPath()
	if err != nil {
		return failPin("copilot", "read", out, jsonOutput, "~/.copilot/settings.json", err.Error(), "")
	}
	state, err := readVloopMarketplace(file)
	if err != nil {
		return failPin("copilot", "read", out, jsonOutput, displaySelfUpdatePath(file), err.Error(), "")
	}
	if state.foreign {
		if err := reportSelfUpdatePlugin(out, jsonOutput, "! plugin copilot: the vloop marketplace is not github mvelosop/vloop — not pinned"); err != nil {
			return nil, false, err
		}
		return updateSelfUpdateCopilotSteps(tool, false, "", out, jsonOutput)
	}
	if state.exists && state.pinned && state.ref == tag {
		return updateSelfUpdateCopilotSteps(tool, true, tag, out, jsonOutput)
	}

	old := pinOld(state)
	if !state.exists {
		raw, addErr := exec.Command(tool, "plugin", "marketplace", "add", pinRepo+"#"+tag).CombinedOutput()
		if addErr == nil {
			line := fmt.Sprintf("plugin copilot: marketplace pinned to %s (was %s)", tag, old)
			if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
				return nil, false, err
			}
			return updateSelfUpdateCopilotSteps(tool, false, tag, out, jsonOutput)
		}
		line := fmt.Sprintf("! plugin copilot: cannot pin the marketplace to %s: %s — left undeclared", tag, pinFailureMessage(raw, addErr))
		if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
			return nil, false, err
		}
		return updateSelfUpdateCopilotSteps(tool, false, "", out, jsonOutput)
	}

	changed, err := withVloopRef(state.raw, tag)
	if err == nil {
		err = selfUpdateWriteSettings(file, changed)
	}
	if err != nil {
		return failPin("copilot", "write", out, jsonOutput, displaySelfUpdatePath(file), pinFileReason(err), oldRef(state))
	}
	raw, updErr := exec.Command(tool, "plugin", "marketplace", "update", "vloop").CombinedOutput()
	if updErr == nil {
		line := fmt.Sprintf("plugin copilot: marketplace pinned to %s (was %s)", tag, old)
		if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
			return nil, false, err
		}
		return updateSelfUpdateCopilotSteps(tool, false, tag, out, jsonOutput)
	}
	message := pinFailureMessage(raw, updErr)
	line := fmt.Sprintf("! plugin copilot: cannot pin the marketplace to %s: %s — left at %s, plugin not updated", tag, message, old)
	ref := oldRef(state)
	if err := selfUpdateWriteSettings(file, state.raw); err != nil {
		ref = tag // the file still holds the new pin
		line += fmt.Sprintf("; and restoring %s failed: %s; run copilot plugin marketplace update vloop by hand", old, pinFileReason(err))
	} else if raw2, err2 := exec.Command(tool, "plugin", "marketplace", "update", "vloop").CombinedOutput(); err2 != nil {
		line += fmt.Sprintf("; and restoring %s failed: %s; run copilot plugin marketplace update vloop by hand", old, pinFailureMessage(raw2, err2))
	}
	result := selfUpdatePlugin{Agent: "copilot", Result: "failed", Message: message, Ref: ref}
	err = reportSelfUpdatePlugin(out, jsonOutput, line)
	return []selfUpdatePlugin{result}, false, err
}

// updateSelfUpdateCopilotSteps runs the marketplace update when asked, then
// the plugin update.
func updateSelfUpdateCopilotSteps(tool string, marketplaceUpdate bool, ref string, out interface{ Write([]byte) (int, error) }, jsonOutput bool) ([]selfUpdatePlugin, bool, error) {
	if marketplaceUpdate {
		raw, err := exec.Command(tool, "plugin", "marketplace", "update", "vloop").CombinedOutput()
		if err != nil {
			message := lastSelfUpdateLine(raw)
			if message == "" {
				message = err.Error()
			}
			result := selfUpdatePlugin{Agent: "copilot", Result: "failed", Message: message, Ref: ref}
			line := fmt.Sprintf("! plugin copilot: copilot plugin marketplace update vloop failed: %s — run it by hand", message)
			err = reportSelfUpdatePlugin(out, jsonOutput, line)
			return []selfUpdatePlugin{result}, false, err
		}
	}
	raw, updateErr := exec.Command(tool, "plugin", "update", "vloop@vloop").CombinedOutput()
	result := selfUpdatePlugin{Agent: "copilot", Result: "updated", Message: "", Ref: ref}
	line := "plugin copilot: updated"
	if updateErr != nil {
		message := lastSelfUpdateLine(raw)
		if message == "" {
			message = updateErr.Error()
		}
		result.Result = "failed"
		result.Message = message
		line = fmt.Sprintf("! plugin copilot: copilot plugin update vloop@vloop failed: %s — run it by hand", message)
	}
	if err := reportSelfUpdatePlugin(out, jsonOutput, line); err != nil {
		return nil, false, err
	}
	return []selfUpdatePlugin{result}, updateErr == nil, nil
}

func reportSelfUpdatePlugin(out interface{ Write([]byte) (int, error) }, jsonOutput bool, line string) error {
	if jsonOutput {
		return nil
	}
	_, err := fmt.Fprintln(out, line)
	return err
}

func installSelfUpdate(goPath, target, exe string) error {
	old := exe + ".old"
	moved := false
	if selfUpdateGOOS == "windows" {
		if err := selfUpdateRemove(old); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("cannot remove %s (%s) — delete it and run vloop self-update again", displaySelfUpdatePath(old), err)
		}
		if err := selfUpdateRename(exe, old); err != nil {
			return fmt.Errorf("cannot move %s aside (%s) — nothing was installed", displaySelfUpdatePath(exe), err)
		}
		moved = true
	}

	cmd := exec.Command(goPath, "install", selfUpdateModule+"/cmd/vloop@"+target)
	raw, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	line := lastSelfUpdateLine(raw)
	if line == "" {
		line = err.Error()
	}
	if moved {
		if removeErr := selfUpdateRemove(exe); removeErr != nil && !os.IsNotExist(removeErr) {
			return fmt.Errorf(
				"go install failed: %s; and %s could not be moved back to %s (%s) — rename it back by hand",
				line, displaySelfUpdatePath(old), displaySelfUpdatePath(exe), removeErr,
			)
		}
		if restoreErr := selfUpdateRename(old, exe); restoreErr != nil {
			return fmt.Errorf(
				"go install failed: %s; and %s could not be moved back to %s (%s) — rename it back by hand",
				line, displaySelfUpdatePath(old), displaySelfUpdatePath(exe), restoreErr,
			)
		}
	}
	return fmt.Errorf("go install failed: %s", line)
}

// selfUpdateChannel is --channel's value, else rc when the running vloop is a
// candidate, else stable.
func selfUpdateChannel(running string, opts selfUpdateOptions) string {
	if opts.hasChannel {
		return opts.channel
	}
	if classifyVersion(running) == kindCandidate {
		return channelRC
	}
	return channelStable
}

// goListVloop runs go list -m -json outside any module and returns what it
// printed; a failure is the first line of go's output.
func goListVloop(goPath string, args ...string) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "vloop-self-update-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	cmd := exec.Command(goPath, append([]string{"list", "-m", "-json"}, args...)...)
	cmd.Dir = tmp
	raw, err := cmd.CombinedOutput()
	if err != nil {
		line := firstSelfUpdateLine(raw)
		if line == "" {
			line = err.Error()
		}
		return nil, errors.New(line)
	}
	return raw, nil
}

func latestVloopVersion(goPath string) (string, error) {
	raw, err := goListVloop(goPath, selfUpdateModule+"@latest")
	if err != nil {
		return "", err
	}
	var module struct {
		Version string `json:"Version"`
	}
	if err := json.Unmarshal(raw, &module); err != nil {
		return "", fmt.Errorf("invalid go list -m -json output: %s", firstSelfUpdateLine(raw))
	}
	if !semver.IsValid(module.Version) {
		return "", fmt.Errorf("go list -m -json returned no valid version")
	}
	// @latest falls back to a candidate or a pseudo-version when no release
	// exists, and the stable channel takes neither.
	if classifyVersion(module.Version) != kindRelease {
		return "", fmt.Errorf("go list -m -json returned %s, which is not a release", module.Version)
	}
	return module.Version, nil
}

// newestVloopVersion is the highest release or candidate by semver precedence.
func newestVloopVersion(goPath string) (string, error) {
	raw, err := goListVloop(goPath, "-versions", selfUpdateModule)
	if err != nil {
		return "", err
	}
	var module struct {
		Versions []string `json:"Versions"`
	}
	if err := json.Unmarshal(raw, &module); err != nil {
		return "", fmt.Errorf("invalid go list -m -json output: %s", firstSelfUpdateLine(raw))
	}
	newest := ""
	for _, v := range module.Versions {
		if classifyVersion(v) != kindNeither && (newest == "" || semver.Compare(v, newest) > 0) {
			newest = v
		}
	}
	if newest == "" {
		return "", errors.New("go list returned no versions")
	}
	return newest, nil
}

func selfUpdateInstallDir(goPath string) (string, error) {
	gobin, err := selfUpdateGoEnv(goPath, "GOBIN")
	if err != nil {
		return "", fmt.Errorf("cannot find where go install writes: %s", err)
	}
	if gobin == "" {
		gobin, err = selfUpdateGoEnv(goPath, "GOPATH")
		if err != nil {
			return "", fmt.Errorf("cannot find where go install writes: %s", err)
		}
		if gobin != "" {
			gobin = filepath.Join(gobin, "bin")
		}
	}
	if gobin == "" {
		return "", errors.New("cannot find where go install writes: GOBIN and GOPATH are empty")
	}
	return gobin, nil
}

func selfUpdateGoEnv(goPath, key string) (string, error) {
	cmd := exec.Command(goPath, "env", key)
	raw, err := cmd.CombinedOutput()
	if err != nil {
		line := lastSelfUpdateLine(raw)
		if line == "" {
			line = err.Error()
		}
		return "", errors.New(line)
	}
	return strings.TrimSpace(string(raw)), nil
}

func firstSelfUpdateLine(raw []byte) string {
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if line != "" {
			return line
		}
	}
	return ""
}

func lastSelfUpdateLine(raw []byte) string {
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if lines[i] != "" {
			return lines[i]
		}
	}
	return ""
}

func resolveSelfUpdatePath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return filepath.Clean(resolved), nil
	}
	return "", err
}

func resolveSelfUpdatePathAllowMissing(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(resolved), nil
	}
	parent, err := resolveSelfUpdatePathAllowMissing(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(abs)), nil
}

func sameSelfUpdatePath(a, b string) bool {
	if selfUpdateGOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func displaySelfUpdatePath(path string) string {
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	home, err := os.UserHomeDir()
	if err == nil {
		absHome, homeErr := filepath.Abs(home)
		home = absHome
		if homeErr == nil {
			rel, relErr := filepath.Rel(home, path)
			inside := relErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
			if selfUpdateGOOS == "windows" {
				inside = relErr == nil && rel != ".." && !strings.HasPrefix(strings.ToLower(rel), ".."+string(filepath.Separator))
			}
			if inside {
				if rel == "." {
					return "~"
				}
				return filepath.ToSlash(filepath.Join("~", rel))
			}
		}
	}
	return filepath.ToSlash(path)
}

func writeSelfUpdateJSON(out interface{ Write([]byte) (int, error) }, doc selfUpdateDocument) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	return enc.Encode(doc)
}

// checkoutBuild reports a binary built from a checkout rather than installed
// from a release: no module version, (devel), or the pseudo-version (with
// +dirty when the tree was modified) that Go stamps on a checkout build.
func checkoutBuild(v string) bool {
	return v == "" || v == "(devel)" || strings.Contains(v, "+") || module.IsPseudoVersion(v)
}
