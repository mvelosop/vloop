package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/mvelosop/vloop/internal/marketplace"
)

type selfUpdateListVersion struct {
	Version string `json:"version"`
	Kind    string `json:"kind"`
}

type selfUpdateListMarketplace struct {
	Agent      string  `json:"agent"`
	Pinned     string  `json:"pinned"`
	Registered *string `json:"registered,omitempty"`
}

type selfUpdateListDocument struct {
	Schema       string                      `json:"schema"`
	Current      string                      `json:"current"`
	Stable       string                      `json:"stable"`
	RC           string                      `json:"rc"`
	Versions     []selfUpdateListVersion     `json:"versions"`
	Marketplaces []selfUpdateListMarketplace `json:"marketplaces"`
}

// listVloopVersions runs go list -m -json -versions once and returns the
// releases and candidates, newest first.
func listVloopVersions(goPath string) ([]selfUpdateListVersion, error) {
	raw, err := goListVloop(goPath, "-versions", selfUpdateModule)
	if err != nil {
		return nil, err
	}
	var module struct {
		Versions []string `json:"Versions"`
	}
	if err := json.Unmarshal(raw, &module); err != nil {
		return nil, fmt.Errorf("invalid go list -m -json output: %s", firstSelfUpdateLine(raw))
	}
	var versions []selfUpdateListVersion
	for _, v := range module.Versions {
		switch classifyVersion(v) {
		case kindRelease:
			versions = append(versions, selfUpdateListVersion{v, "release"})
		case kindCandidate:
			versions = append(versions, selfUpdateListVersion{v, "candidate"})
		}
	}
	if len(versions) == 0 {
		return nil, errors.New("go list returned no versions")
	}
	sort.SliceStable(versions, func(i, j int) bool {
		return semver.Compare(versions[i].Version, versions[j].Version) > 0
	})
	return versions, nil
}

// listPinShown is the user settings' pin as --list shows it.
func listPinShown(path string, err error) string {
	if err != nil {
		return "unreadable (" + pinFileReason(err) + ")"
	}
	pin, err := marketplace.Read(path, "extraKnownMarketplaces")
	if err != nil {
		return "unreadable (" + pinFileReason(err) + ")"
	}
	return pin.Shown("undeclared")
}

func listRegistrationShown() string {
	file, err := claudeRegistrationPath()
	if err != nil {
		return "unreadable (" + pinFileReason(err) + ")"
	}
	reg, err := marketplace.Read(file, "")
	if err != nil {
		return "unreadable (" + pinFileReason(err) + ")"
	}
	return reg.Shown("not registered")
}

func runSelfUpdateList(b Build, g *Globals, out interface{ Write([]byte) (int, error) }) error {
	goPath, err := exec.LookPath("go")
	if err != nil {
		return Problem(errors.New("self-update needs go on PATH — install the release by hand: go install github.com/mvelosop/vloop/cmd/vloop@latest"))
	}
	versions, err := listVloopVersions(goPath)
	if err != nil {
		return Problem(fmt.Errorf("cannot list the versions: %s", err))
	}
	doc := selfUpdateListDocument{
		Schema:       "self-update-list/v1",
		Current:      b.Module,
		Versions:     versions,
		Marketplaces: []selfUpdateListMarketplace{},
	}
	for _, v := range versions {
		if doc.RC == "" {
			doc.RC = v.Version
		}
		if doc.Stable == "" && v.Kind == "release" {
			doc.Stable = v.Version
		}
	}
	if _, err := exec.LookPath("claude"); err == nil {
		path, perr := claudeSettingsPath()
		reg := listRegistrationShown()
		doc.Marketplaces = append(doc.Marketplaces, selfUpdateListMarketplace{Agent: "claude", Pinned: listPinShown(path, perr), Registered: &reg})
	}
	if _, err := exec.LookPath("copilot"); err == nil {
		path, perr := copilotSettingsPath()
		doc.Marketplaces = append(doc.Marketplaces, selfUpdateListMarketplace{Agent: "copilot", Pinned: listPinShown(path, perr)})
	}
	if g.JSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		return enc.Encode(doc)
	}
	width := 0
	for _, v := range versions {
		if len(v.Version) > width {
			width = len(v.Version)
		}
	}
	var sb strings.Builder
	for _, v := range versions {
		var notes []string
		if v.Version == b.Module {
			notes = append(notes, "running")
		}
		if v.Version == doc.Stable {
			notes = append(notes, "channel stable")
		}
		if v.Version == doc.RC {
			notes = append(notes, "channel rc")
		}
		line := fmt.Sprintf("%-*s%-11s%s", width+2, v.Version, v.Kind, strings.Join(notes, " · "))
		sb.WriteString(strings.TrimRight(line, " ") + "\n")
	}
	for _, m := range doc.Marketplaces {
		line := m.Agent + " marketplace: pinned " + m.Pinned
		if m.Registered != nil {
			line += " · registered " + *m.Registered
		}
		sb.WriteString(line + "\n")
	}
	_, err = out.Write([]byte(sb.String()))
	return err
}
