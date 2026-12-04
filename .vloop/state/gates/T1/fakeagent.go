// A fake claude or copilot for the B49 gates. It follows the agents'
// marketplace behaviour as the brief measured it (B48, "What the agents do"):
// the user settings file, the add that writes the user entry when there is
// none and is refused when an entry with another source exists, a tag that
// does not exist failing the add (claude) or the marketplace update
// (copilot). It logs every call, one line per call: "<agent> <args>".
//
// Knobs, all environment variables, <K> being CLAUDE or COPILOT:
//
//	FAKE_<K>_LIST              plugin list --json output
//	FAKE_<K>_LIST_FAIL         plugin list --json fails with this message
//	FAKE_<K>_ADD_FAIL          every marketplace add fails with this message
//	FAKE_<K>_BAD_REFS          comma-separated tags that do not exist
//	FAKE_<K>_MARKETPLACE_FAIL  every marketplace update fails with this message
//	FAKE_<K>_UPDATE_FAIL       every plugin update fails with this message
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var agent string

func main() {
	agent = strings.TrimSuffix(filepath.Base(os.Args[0]), filepath.Ext(os.Args[0]))
	args := os.Args[1:]
	if log := os.Getenv("FAKE_AGENT_LOG"); log != "" {
		f, _ := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
		if f != nil {
			fmt.Fprintln(f, agent+" "+strings.Join(args, " "))
			_ = f.Close()
		}
	}
	key := strings.ToUpper(agent)
	switch {
	case len(args) == 1 && args[0] == "--version":
		fmt.Println(agent + " 0.0.0-fake")
	case len(args) >= 3 && args[0] == "plugin" && args[1] == "list" && args[2] == "--json":
		if msg := os.Getenv("FAKE_" + key + "_LIST_FAIL"); msg != "" {
			fail("list detail", msg)
		}
		raw := os.Getenv("FAKE_" + key + "_LIST")
		if raw == "" {
			raw = "[]"
		}
		fmt.Println(raw)
	case len(args) == 4 && args[0] == "plugin" && args[1] == "marketplace" && args[2] == "add":
		add(key, args[3])
	case len(args) == 4 && args[0] == "plugin" && args[1] == "marketplace" && args[2] == "update" && args[3] == "vloop":
		if msg := os.Getenv("FAKE_" + key + "_MARKETPLACE_FAIL"); msg != "" {
			fail("marketplace detail", msg)
		}
		if agent == "copilot" {
			_, source, ok := readEntry()
			if ok {
				if ref, _ := source["ref"].(string); badRef(key, ref) {
					fail("marketplace detail", "Remote branch "+ref+" not found")
				}
			}
		}
	case len(args) >= 2 && args[0] == "plugin" && args[1] == "update":
		if msg := os.Getenv("FAKE_" + key + "_UPDATE_FAIL"); msg != "" {
			fail("update detail", msg)
		}
	default:
		fmt.Fprintln(os.Stderr, "unexpected fake "+agent+" arguments:", strings.Join(args, " "))
		os.Exit(1)
	}
}

func fail(detail, msg string) {
	fmt.Fprintln(os.Stderr, detail)
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

func badRef(key, ref string) bool {
	if ref == "" {
		return false
	}
	for _, bad := range strings.Split(os.Getenv("FAKE_"+key+"_BAD_REFS"), ",") {
		if strings.TrimSpace(bad) == ref {
			return true
		}
	}
	return false
}

func settingsPath() string {
	if agent == "claude" {
		if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
			return filepath.Join(dir, "settings.json")
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fail("settings detail", err.Error())
	}
	if agent == "claude" {
		return filepath.Join(home, ".claude", "settings.json")
	}
	return filepath.Join(home, ".copilot", "settings.json")
}

// readEntry returns the parsed settings document, the vloop entry's source
// and whether that entry exists. A missing file is an empty document.
func readEntry() (map[string]any, map[string]any, bool) {
	doc := map[string]any{}
	raw, err := os.ReadFile(settingsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return doc, nil, false
		}
		fail("settings detail", err.Error())
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		fail("settings detail", "settings are not JSON: "+err.Error())
	}
	known, _ := doc["extraKnownMarketplaces"].(map[string]any)
	entry, _ := known["vloop"].(map[string]any)
	if entry == nil {
		return doc, nil, false
	}
	source, _ := entry["source"].(map[string]any)
	if source == nil {
		source = map[string]any{}
	}
	return doc, source, true
}

func add(key, arg string) {
	if msg := os.Getenv("FAKE_" + key + "_ADD_FAIL"); msg != "" {
		fail("add detail", msg)
	}
	sep := "@"
	if agent == "copilot" {
		sep = "#"
		if strings.Contains(arg, "@") {
			fail("add detail", "invalid marketplace source: "+arg)
		}
	}
	repo, ref, _ := strings.Cut(arg, sep)
	if repo != "mvelosop/vloop" {
		fail("add detail", "unexpected marketplace source: "+arg)
	}
	if badRef(key, ref) {
		fail("add detail", "Remote branch "+ref+" not found")
	}
	doc, source, ok := readEntry()
	if ok {
		if agent == "copilot" {
			fail("add detail", "Marketplace 'vloop' is already registered")
		}
		have, _ := source["ref"].(string)
		if source["source"] != "github" || source["repo"] != "mvelosop/vloop" || have != ref {
			fail("add detail", "Marketplace 'vloop' source does not match the declaration in settings")
		}
		return
	}
	// No entry: the agent's add writes it, as the real one does, with a
	// marker so a gate can tell that the entry was not vloop's.
	entrySource := map[string]any{"source": "github", "repo": "mvelosop/vloop"}
	if ref != "" {
		entrySource["ref"] = ref
	}
	known, _ := doc["extraKnownMarketplaces"].(map[string]any)
	if known == nil {
		known = map[string]any{}
	}
	known["vloop"] = map[string]any{"source": entrySource}
	doc["extraKnownMarketplaces"] = known
	doc["fakeAgentAdded"] = true
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fail("add detail", err.Error())
	}
	path := settingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fail("add detail", err.Error())
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		fail("add detail", err.Error())
	}
}
