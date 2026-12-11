package cli

import (
	"runtime"
	"strings"
)

// trustKeyMatch reports whether a ~/.claude.json project key names the
// repository path: both are compared with "/" separators, and
// case-insensitively on Windows and macOS (goos is runtime.GOOS's value).
func trustKeyMatch(goos, key, path string) bool {
	key = strings.ReplaceAll(key, `\`, "/")
	path = strings.ReplaceAll(path, `\`, "/")
	if goos == "windows" || goos == "darwin" {
		return strings.EqualFold(key, path)
	}
	return key == path
}

// trustFolder spells a folder or project key for comparison: "/" separators,
// and no trailing one unless the folder is a filesystem root ("/", "C:/").
func trustFolder(path string) string {
	path = strings.ReplaceAll(path, `\`, "/")
	if t := strings.TrimSuffix(path, "/"); t != "" && !strings.HasSuffix(t, ":") {
		return t
	}
	return path
}

// hookCounts reports whether a pre-commit hook file is active: on Windows by
// its presence, elsewhere by its executable bit.
func hookCounts(goos string, mode uint32) bool {
	if goos == "windows" {
		return true
	}
	return mode&0o111 != 0
}

var hostOS = runtime.GOOS
