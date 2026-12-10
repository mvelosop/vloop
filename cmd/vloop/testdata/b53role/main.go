// Command b53role is the test program of cmd/vloop/b53_e2e_test.go: one
// binary, shared with b54_e2e_test.go, that plays vloop (this checkout's command tree, the running module
// version taken from B53_MODULE and B53_VERSION) or, by the name it runs
// under, a fake go, claude, copilot or gh that logs every call to FAKE_LOG_DIR and
// answers as the environment says. It never reaches the network.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mvelosop/vloop/internal/cli"
)

func main() {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
	switch name {
	case "go":
		os.Exit(fakeGo(os.Args[1:]))
	case "claude":
		os.Exit(fakeClaude(os.Args[1:]))
	case "copilot":
		os.Exit(fakeCopilot(os.Args[1:]))
	case "gh":
		// no login: the real gh is never asked for a token
		logCall("gh", os.Args[1:])
		os.Exit(1)
	}
	version := os.Getenv("B53_VERSION")
	if version == "" {
		version = "0.0.0"
	}
	os.Exit(cli.Execute(cli.Build{Version: version, Commit: "e2e", Module: os.Getenv("B53_MODULE")}, os.Args[1:], os.Stdout, os.Stderr))
}

// ---------------------------------------------------------------- the fakes

func logCall(tool string, args []string) {
	dir := os.Getenv("FAKE_LOG_DIR")
	if dir == "" {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, tool+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
	if err != nil {
		return
	}
	fmt.Fprintln(f, strings.Join(args, " "))
	_ = f.Close()
}

func fakeGo(args []string) int {
	logCall("go", args)
	joined := strings.Join(args, " ")
	switch {
	case joined == "list -m -json -versions github.com/mvelosop/vloop":
		if msg := os.Getenv("FAKE_GO_FAIL"); msg != "" {
			fmt.Fprintln(os.Stderr, msg)
			return 1
		}
		versions := strings.Fields(os.Getenv("FAKE_GO_VERSIONS"))
		doc := map[string]any{"Path": "github.com/mvelosop/vloop"}
		if len(versions) > 0 {
			doc["Versions"] = versions
		}
		raw, _ := json.MarshalIndent(doc, "", "\t")
		fmt.Println(string(raw))
		return 0
	case joined == "list -m -json github.com/mvelosop/vloop@latest":
		if msg := os.Getenv("FAKE_GO_FAIL"); msg != "" {
			fmt.Fprintln(os.Stderr, msg)
			return 1
		}
		latest := ""
		for _, v := range strings.Fields(os.Getenv("FAKE_GO_VERSIONS")) {
			if !strings.Contains(v, "-") {
				latest = v
			}
		}
		fmt.Printf("{\"Path\":\"github.com/mvelosop/vloop\",\"Version\":%q}\n", latest)
		return 0
	case joined == "env GOBIN":
		fmt.Println(os.Getenv("FAKE_GOBIN"))
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected fake go arguments:", joined)
	return 1
}

func fakeClaude(args []string) int {
	logCall("claude", args)
	joined := strings.Join(args, " ")
	switch {
	case joined == "--version":
		fmt.Println("2.1.337 (Claude Code)")
		return 0
	case joined == "plugin list --json":
		list := os.Getenv("FAKE_CLAUDE_PLUGINS")
		if list == "" {
			list = "[]"
		}
		fmt.Println(list)
		return 0
	case len(args) == 4 && args[0] == "plugin" && args[1] == "marketplace" && args[2] == "add":
		mode := os.Getenv("FAKE_CLAUDE_ADD")
		switch {
		case strings.HasPrefix(mode, "fail:"):
			fmt.Fprintln(os.Stderr, strings.TrimPrefix(mode, "fail:"))
			return 1
		case mode == "register":
			repo, ref, _ := strings.Cut(args[3], "@")
			dir := os.Getenv("CLAUDE_CONFIG_DIR")
			file := filepath.Join(dir, "plugins", "known_marketplaces.json")
			known := map[string]any{}
			if raw, err := os.ReadFile(file); err == nil {
				_ = json.Unmarshal(raw, &known)
			}
			source := map[string]any{"source": "github", "repo": repo}
			if ref != "" {
				source["ref"] = ref
			}
			known["vloop"] = map[string]any{"source": source, "installLocation": filepath.Join(dir, "plugins", "marketplaces", "vloop"), "lastUpdated": "2026-12-07T10:00:00.000Z"}
			raw, _ := json.MarshalIndent(known, "", "  ")
			_ = os.MkdirAll(filepath.Dir(file), 0o755)
			if err := os.WriteFile(file, raw, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
		return 0
	case joined == "plugin marketplace update vloop":
		return 0
	case len(args) == 5 && args[0] == "plugin" && args[1] == "update" && args[2] == "vloop@vloop" && args[3] == "--scope":
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected fake claude arguments:", joined)
	return 1
}

func fakeCopilot(args []string) int {
	logCall("copilot", args)
	if strings.Join(args, " ") == "plugin list --json" {
		list := os.Getenv("FAKE_COPILOT_PLUGINS")
		if list == "" {
			list = "[]"
		}
		fmt.Println(list)
		return 0
	}
	if strings.Join(args, " ") == "--version" {
		fmt.Println("GitHub Copilot CLI 1.0.114")
		return 0
	}
	fmt.Fprintln(os.Stderr, "unexpected fake copilot arguments:", strings.Join(args, " "))
	return 1
}
