package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	pinRepo = "mvelosop/vloop"
)

// vloopMarketplace is what an agent's user settings say about the vloop
// marketplace: whether an entry exists, whether its source is github
// mvelosop/vloop, and its ref (empty when unpinned).
type vloopMarketplace struct {
	raw     []byte
	exists  bool
	foreign bool
	ref     string
	pinned  bool
}

// claudeSettingsPath is Claude's user settings file: $CLAUDE_CONFIG_DIR/settings.json,
// else ~/.claude/settings.json.
func claudeSettingsPath() (string, error) {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "settings.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "settings.json"), nil
}

// copilotSettingsPath is Copilot's user settings file: ~/.copilot/settings.json
// (COPILOT_HOME does not move it).
func copilotSettingsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".copilot", "settings.json"), nil
}

// readVloopMarketplace reads a settings file. A missing file has no entry.
func readVloopMarketplace(path string) (vloopMarketplace, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return vloopMarketplace{}, nil
		}
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return vloopMarketplace{}, err
	}
	var doc struct {
		Known map[string]struct {
			Source map[string]any `json:"source"`
		} `json:"extraKnownMarketplaces"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return vloopMarketplace{}, err
	}
	state := vloopMarketplace{raw: raw}
	entry, ok := doc.Known["vloop"]
	if !ok {
		return state, nil
	}
	state.exists = true
	if entry.Source["source"] != "github" || entry.Source["repo"] != pinRepo {
		state.foreign = true
		return state, nil
	}
	if v, has := entry.Source["ref"]; has {
		ref, isString := v.(string)
		if !isString {
			state.foreign = true
			return state, nil
		}
		state.ref, state.pinned = ref, true
	}
	return state, nil
}

// withVloopRef returns the settings bytes with the vloop entry's ref set to
// tag: in place when a ref exists, added last in the source object otherwise.
// Every other byte is kept.
func withVloopRef(raw []byte, tag string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	refStart, refEnd, insertAt := -1, -1, -1
	err := pinWalkObject(dec, func(key string) error {
		if key != "extraKnownMarketplaces" {
			return pinSkip(dec)
		}
		return pinWalkObject(dec, func(key string) error {
			if key != "vloop" {
				return pinSkip(dec)
			}
			return pinWalkObject(dec, func(key string) error {
				if key != "source" {
					return pinSkip(dec)
				}
				last := -1
				err := pinWalkObject(dec, func(key string) error {
					if key == "ref" {
						if _, err := dec.Token(); err != nil {
							return err
						}
						refEnd = int(dec.InputOffset())
						refStart = bytes.LastIndexByte(raw[:refEnd-1], '"')
						for refStart > 0 && pinEscaped(raw, refStart) {
							refStart = bytes.LastIndexByte(raw[:refStart], '"')
						}
						return nil
					}
					if err := pinSkip(dec); err != nil {
						return err
					}
					last = int(dec.InputOffset())
					return nil
				})
				insertAt = last
				return err
			})
		})
	})
	if err != nil {
		return nil, err
	}
	quoted, _ := json.Marshal(tag)
	switch {
	case refStart >= 0:
		return append(append(append([]byte{}, raw[:refStart]...), quoted...), raw[refEnd:]...), nil
	case insertAt >= 0:
		insert := append([]byte(`, "ref": `), quoted...)
		return append(append(append([]byte{}, raw[:insertAt]...), insert...), raw[insertAt:]...), nil
	}
	return nil, errors.New("cannot find the vloop marketplace source")
}

func pinEscaped(raw []byte, quote int) bool {
	n := 0
	for i := quote - 1; i >= 0 && raw[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

// pinWalkObject consumes an object, calling fn after each key; fn consumes
// the value. A value that is not an object is skipped.
func pinWalkObject(dec *json.Decoder, fn func(key string) error) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		if ok && d == '[' {
			return pinSkipRest(dec)
		}
		return nil
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := tok.(string)
		if err := fn(key); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

func pinSkip(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); ok && (d == '{' || d == '[') {
		return pinSkipRest(dec)
	}
	return nil
}

// pinSkipRest consumes the rest of a container whose opening delimiter has
// been read.
func pinSkipRest(dec *json.Decoder) error {
	for dec.More() {
		if err := pinSkip(dec); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

// writeFileAtomic writes data whole: to a temporary file in the same
// directory, then renamed over path. A symbolic link is followed, so a
// settings file kept elsewhere stays linked.
func writeFileAtomic(path string, data []byte) error {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".vloop-settings-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

func pinOld(state vloopMarketplace) string {
	switch {
	case !state.exists:
		return "undeclared"
	case !state.pinned:
		return "unpinned"
	}
	return state.ref
}

// pinFileReason is a file error's reason without the paths the operating
// system's error carries: the message already names the file (C-2).
func pinFileReason(err error) string {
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

func pinFailureMessage(raw []byte, err error) string {
	if line := lastSelfUpdateLine(raw); line != "" {
		return line
	}
	return fmt.Sprint(err)
}
