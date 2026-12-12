package cli

import (
	"path/filepath"

	"github.com/mvelosop/vloop/internal/marketplace"
)

// claudeRegistrationPath is Claude's registration file under the process's own
// environment: <config dir>/plugins/known_marketplaces.json, <config dir> being
// $CLAUDE_CONFIG_DIR else ~/.claude.
func claudeRegistrationPath() (string, error) {
	settings, err := claudeSettingsPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(settings), "plugins", "known_marketplaces.json"), nil
}

// readProjectDeclaration is the vloop marketplace the repository at root
// declares in .claude/settings.json (not settings.local.json).
func readProjectDeclaration(root string) (marketplace.Source, error) {
	return marketplace.Read(filepath.Join(root, ".claude", "settings.json"), "extraKnownMarketplaces")
}

// doctorMarketplace is the marketplace row: the user settings' pin, the
// repository's declaration and Claude's registration. Only the pin against the
// registration is judged. It reads three files and runs nothing.
func doctorMarketplace(root string) (string, string, string) {
	const name = "marketplace"
	settings, err := claudeSettingsPath()
	if err != nil {
		return name, resWarning, "cannot read the Claude user settings: " + err.Error()
	}
	pin, err := marketplace.Read(settings, "extraKnownMarketplaces")
	if err != nil {
		return name, resWarning, "cannot read " + displaySelfUpdatePath(settings) + ": " + pinFileReason(err)
	}
	file, err := claudeRegistrationPath()
	if err != nil {
		return name, resWarning, "cannot read the Claude registration: " + err.Error()
	}
	reg, err := marketplace.Read(file, "")
	if err != nil {
		return name, resWarning, "cannot read " + displaySelfUpdatePath(file) + ": " + pinFileReason(err)
	}
	if !pin.Exists || !reg.Exists || pin.Matches(reg) {
		project, err := readProjectDeclaration(root)
		if err != nil {
			return name, resWarning, "cannot read .claude/settings.json: " + pinFileReason(err)
		}
		return name, resPass, "user " + pin.Shown("undeclared") + " · project " + project.Shown("undeclared") + " · registered " + reg.Shown("not registered")
	}
	msg := "Claude ignores the vloop marketplace: the user settings say " + pin.Named() + ", it is registered as " + reg.Named() + " — "
	if pin.Source == "github" {
		return name, resProblem, msg + "run claude plugin marketplace add " + pin.Named()
	}
	return name, resProblem, msg + "make them agree: claude plugin marketplace remove vloop, then add it from the source the user settings name"
}

// doctorCopilotMarketplace is the copilot marketplace row: Copilot's user pin
// and the repository's declaration. Copilot keeps no registration apart from
// its user settings, so it is never a problem. It reads two files and runs
// nothing.
func doctorCopilotMarketplace(root string) (string, string, string) {
	const name = "copilot marketplace"
	settings, err := copilotSettingsPath()
	if err != nil {
		return name, resWarning, "cannot read the Copilot user settings: " + err.Error()
	}
	pin, err := marketplace.Read(settings, "extraKnownMarketplaces")
	if err != nil {
		return name, resWarning, "cannot read " + displaySelfUpdatePath(settings) + ": " + pinFileReason(err)
	}
	project, err := readProjectDeclaration(root)
	if err != nil {
		return name, resWarning, "cannot read .claude/settings.json: " + pinFileReason(err)
	}
	return name, resPass, "user " + pin.Shown("undeclared") + " · project " + project.Shown("undeclared")
}
