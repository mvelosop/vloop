package cli

import (
	"runtime/debug"

	"golang.org/x/mod/semver"
)

// readBuildInfo is the seam for Go's build info; tests inject a module
// version, a revision and a modified flag.
var readBuildInfo = debug.ReadBuildInfo

// Resolve completes a Build from what the toolchain recorded when no stamp
// named the commit: the VCS revision (with -dirty when the tree was modified),
// else unknown. Module is the build's module version, empty for (devel).
func Resolve(version, commit string) Build {
	b := Build{Version: version, Commit: commit}
	info, ok := readBuildInfo()
	if !ok || info == nil {
		return b
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		b.Module = v
	}
	if commit != "" && commit != "unknown" {
		return b
	}
	var rev string
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if rev != "" {
		b.Commit = rev
		if modified {
			b.Commit += "-dirty"
		}
	}
	return b
}

// versionKind is what a module version says about where a binary came from.
type versionKind int

const (
	// kindNeither is a build that no tag names: no module version, (devel), a
	// pseudo-version, a + suffix or anything that is not a full semver version.
	kindNeither versionKind = iota
	// kindRelease is a tagged vX.Y.Z.
	kindRelease
	// kindCandidate is a tagged version with a pre-release suffix.
	kindCandidate
)

// classifyVersion is the one place that tells a release from a candidate from
// neither.
func classifyVersion(v string) versionKind {
	// Canonical drops build metadata and completes vX and vX.Y, so only a full
	// version without a + suffix equals its canonical form.
	if checkoutBuild(v) || semver.Canonical(v) != v {
		return kindNeither
	}
	if semver.Prerelease(v) != "" {
		return kindCandidate
	}
	return kindRelease
}

// isRelease reports a module version that was installed from a tag: a release
// or a candidate.
func isRelease(module string) bool { return classifyVersion(module) != kindNeither }

// pluginRef is the marketplace ref the printed plugin commands name: a
// candidate's own tag, else stable.
func pluginRef(module string) string {
	if classifyVersion(module) == kindCandidate {
		return module
	}
	return channelStable
}
