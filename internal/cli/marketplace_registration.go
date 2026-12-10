package cli

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// marketplaceSource is a marketplace source object: what Claude compares
// between its registration and the user settings' declaration.
type marketplaceSource struct {
	exists                       bool
	source, repo, url, path, ref string
}

// claudeRegistrationPath is Claude's registration file:
// <config dir>/plugins/known_marketplaces.json, <config dir> being
// $CLAUDE_CONFIG_DIR else ~/.claude.
func claudeRegistrationPath() (string, error) {
	settings, err := claudeSettingsPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(settings), "plugins", "known_marketplaces.json"), nil
}

func sourceMember(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func newMarketplaceSource(m map[string]any) marketplaceSource {
	return marketplaceSource{
		exists: true,
		source: sourceMember(m, "source"),
		repo:   sourceMember(m, "repo"),
		url:    sourceMember(m, "url"),
		path:   sourceMember(m, "path"),
		ref:    sourceMember(m, "ref"),
	}
}

// readMarketplaceSource reads the source object of the vloop member of the
// JSON object at path, under key when key is not empty (the user settings'
// extraKnownMarketplaces). A missing file or member has no source.
func readMarketplaceSource(path, key string) (marketplaceSource, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return marketplaceSource{}, nil
		}
		return marketplaceSource{}, errors.New(pinFileReason(err))
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return marketplaceSource{}, err
	}
	members := doc
	if key != "" {
		inner, ok := doc[key]
		if !ok {
			return marketplaceSource{}, nil
		}
		members = nil
		if err := json.Unmarshal(inner, &members); err != nil {
			return marketplaceSource{}, err
		}
	}
	entry, ok := members["vloop"]
	if !ok {
		return marketplaceSource{}, nil
	}
	var e struct {
		Source map[string]any `json:"source"`
	}
	if err := json.Unmarshal(entry, &e); err != nil {
		return marketplaceSource{}, err
	}
	if e.Source == nil {
		return marketplaceSource{}, nil
	}
	return newMarketplaceSource(e.Source), nil
}

// isVloopGithub reports whether the source is github mvelosop/vloop.
func (s marketplaceSource) isVloopGithub() bool {
	return s.source == "github" && s.repo == pinRepo
}

// shown is the source as doctor and --list show it; none is what a missing
// source shows ("undeclared" for the pin, "not registered" for the registration).
func (s marketplaceSource) shown(none string) string {
	switch {
	case !s.exists:
		return none
	case !s.isVloopGithub():
		return "not github " + pinRepo
	case s.ref == "":
		return "unpinned"
	}
	return s.ref
}

// named is the source as a message names it: <repo>@<ref> (<repo> without a
// ref) for github, else <source> <url or path>.
func (s marketplaceSource) named() string {
	if s.source == "github" {
		if s.ref == "" {
			return s.repo
		}
		return s.repo + "@" + s.ref
	}
	where := s.url
	if where == "" {
		where = s.path
	}
	return s.source + " " + where
}

// matches reports whether two sources are equal in source, repo, url, path
// and ref, a missing member equal to an empty one.
func (s marketplaceSource) matches(o marketplaceSource) bool {
	return s.source == o.source && s.repo == o.repo && s.url == o.url && s.path == o.path && s.ref == o.ref
}

// readProjectDeclaration is the vloop marketplace the repository at root
// declares in .claude/settings.json (not settings.local.json).
func readProjectDeclaration(root string) (marketplaceSource, error) {
	return readMarketplaceSource(filepath.Join(root, ".claude", "settings.json"), "extraKnownMarketplaces")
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
	pin, err := readMarketplaceSource(settings, "extraKnownMarketplaces")
	if err != nil {
		return name, resWarning, "cannot read " + displaySelfUpdatePath(settings) + ": " + pinFileReason(err)
	}
	file, err := claudeRegistrationPath()
	if err != nil {
		return name, resWarning, "cannot read the Claude registration: " + err.Error()
	}
	reg, err := readMarketplaceSource(file, "")
	if err != nil {
		return name, resWarning, "cannot read " + displaySelfUpdatePath(file) + ": " + pinFileReason(err)
	}
	if !pin.exists || !reg.exists || pin.matches(reg) {
		project, err := readProjectDeclaration(root)
		if err != nil {
			return name, resWarning, "cannot read .claude/settings.json: " + pinFileReason(err)
		}
		return name, resPass, "user " + pin.shown("undeclared") + " · project " + project.shown("undeclared") + " · registered " + reg.shown("not registered")
	}
	msg := "Claude ignores the vloop marketplace: the user settings say " + pin.named() + ", it is registered as " + reg.named() + " — "
	if pin.source == "github" {
		return name, resProblem, msg + "run claude plugin marketplace add " + pin.named()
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
	pin, err := readMarketplaceSource(settings, "extraKnownMarketplaces")
	if err != nil {
		return name, resWarning, "cannot read " + displaySelfUpdatePath(settings) + ": " + pinFileReason(err)
	}
	project, err := readProjectDeclaration(root)
	if err != nil {
		return name, resWarning, "cannot read .claude/settings.json: " + pinFileReason(err)
	}
	return name, resPass, "user " + pin.shown("undeclared") + " · project " + project.shown("undeclared")
}
