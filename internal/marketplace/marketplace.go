// Package marketplace reads the vloop entry of the JSON files Claude keeps its
// marketplaces in: its registration file and the user settings' declaration.
// It is the one reader doctor, vloop self-update and the driver share.
package marketplace

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// Repo is the vloop marketplace's github repository.
const Repo = "mvelosop/vloop"

// Source is a marketplace source object: what Claude compares between its
// registration and the user settings' declaration.
type Source struct {
	Exists                       bool
	Source, Repo, URL, Path, Ref string
}

// ConfigDir is Claude's config folder under env (KEY=value entries):
// $CLAUDE_CONFIG_DIR when set and not empty, else <home>/.claude, <home> being
// HOME, or USERPROFILE on Windows. ok is false when env names none of them.
func ConfigDir(env []string) (dir string, ok bool) {
	get := func(key string) string {
		v := ""
		for _, kv := range env {
			if len(kv) > len(key) && kv[len(key)] == '=' && kv[:len(key)] == key {
				v = kv[len(key)+1:]
			}
		}
		return v
	}
	if d := get("CLAUDE_CONFIG_DIR"); d != "" {
		return d, true
	}
	homeKey := "HOME"
	if runtime.GOOS == "windows" {
		homeKey = "USERPROFILE"
	}
	if h := get(homeKey); h != "" {
		return filepath.Join(h, ".claude"), true
	}
	return "", false
}

// RegistrationPath is Claude's registration file under env:
// <config dir>/plugins/known_marketplaces.json. ok is false when env names no
// config folder and no home.
func RegistrationPath(env []string) (path string, ok bool) {
	dir, ok := ConfigDir(env)
	if !ok {
		return "", false
	}
	return filepath.Join(dir, "plugins", "known_marketplaces.json"), true
}

func member(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

// FileReason is an error as a message names it: the operating system's
// reason for a failed file operation, without the path.
func FileReason(err error) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err.Error()
	}
	var linkErr *os.LinkError
	if errors.As(err, &linkErr) {
		return linkErr.Err.Error()
	}
	return err.Error()
}

// Read reads the source object of the vloop member of the JSON object at path,
// under key when key is not empty (the user settings' extraKnownMarketplaces).
// A missing file or member has no source.
func Read(path, key string) (Source, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Source{}, nil
		}
		return Source{}, errors.New(FileReason(err))
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return Source{}, err
	}
	members := doc
	if key != "" {
		inner, ok := doc[key]
		if !ok {
			return Source{}, nil
		}
		members = nil
		if err := json.Unmarshal(inner, &members); err != nil {
			return Source{}, err
		}
	}
	entry, ok := members["vloop"]
	if !ok {
		return Source{}, nil
	}
	var e struct {
		Source map[string]any `json:"source"`
	}
	if err := json.Unmarshal(entry, &e); err != nil {
		return Source{}, err
	}
	if e.Source == nil {
		return Source{}, nil
	}
	return Source{
		Exists: true,
		Source: member(e.Source, "source"),
		Repo:   member(e.Source, "repo"),
		URL:    member(e.Source, "url"),
		Path:   member(e.Source, "path"),
		Ref:    member(e.Source, "ref"),
	}, nil
}

// IsVloopGithub reports whether the source is github mvelosop/vloop.
func (s Source) IsVloopGithub() bool {
	return s.Source == "github" && s.Repo == Repo
}

// Shown is the source as doctor and --list show it; none is what a missing
// source shows ("undeclared" for the pin, "not registered" for the registration).
func (s Source) Shown(none string) string {
	switch {
	case !s.Exists:
		return none
	case !s.IsVloopGithub():
		return "not github " + Repo
	case s.Ref == "":
		return "unpinned"
	}
	return s.Ref
}

// Named is the source as a message names it: <repo>@<ref> (<repo> without a
// ref) for github, else <source> <url or path>.
func (s Source) Named() string {
	if s.Source == "github" {
		if s.Ref == "" {
			return s.Repo
		}
		return s.Repo + "@" + s.Ref
	}
	where := s.URL
	if where == "" {
		where = s.Path
	}
	return s.Source + " " + where
}

// Matches reports whether two sources are equal in source, repo, url, path
// and ref, a missing member equal to an empty one.
func (s Source) Matches(o Source) bool {
	return s.Source == o.Source && s.Repo == o.Repo && s.URL == o.URL && s.Path == o.Path && s.Ref == o.Ref
}
