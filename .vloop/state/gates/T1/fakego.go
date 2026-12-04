package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) >= 2 && args[0] == "list" && args[1] == "-m" {
		// The lookups run outside any module.
		if _, err := os.Stat("go.mod"); err == nil {
			fmt.Fprintln(os.Stderr, "fake go: list ran inside a module")
			os.Exit(1)
		}
		if has(args, "-versions") {
			listVersions(args)
			return
		}
		if os.Getenv("FAKE_GO_LIST_FAIL") != "" {
			fmt.Fprintln(os.Stderr, "first line")
			fmt.Fprintln(os.Stderr, os.Getenv("FAKE_GO_LIST_FAIL"))
			os.Exit(1)
		}
		if len(args) > 2 && args[2] == "-json" {
			fmt.Printf("{\"Path\":\"github.com/mvelosop/vloop\",\"Version\":%q}\n", os.Getenv("FAKE_GO_LATEST"))
		} else {
			fmt.Printf("github.com/mvelosop/vloop %s\n", os.Getenv("FAKE_GO_LATEST"))
		}
		return
	}
	if len(args) >= 2 && args[0] == "env" {
		if os.Getenv("FAKE_GO_ENV_FAIL") != "" {
			fmt.Fprintln(os.Stderr, "env detail")
			fmt.Fprintln(os.Stderr, os.Getenv("FAKE_GO_ENV_FAIL"))
			os.Exit(1)
		}
		switch args[1] {
		case "GOBIN":
			fmt.Println(os.Getenv("FAKE_GOBIN"))
		case "GOPATH":
			fmt.Println(os.Getenv("FAKE_GOPATH"))
		default:
			os.Exit(1)
		}
		return
	}
	if len(args) >= 2 && args[0] == "install" {
		if log := os.Getenv("FAKE_GO_LOG"); log != "" {
			_ = os.WriteFile(log, []byte(strings.Join(args, " ")+"\n"), 0o666)
		}
		if os.Getenv("FAKE_GO_INSTALL_FAIL") != "" {
			fmt.Fprintln(os.Stderr, "install detail")
			fmt.Fprintln(os.Stderr, os.Getenv("FAKE_GO_INSTALL_FAIL"))
			os.Exit(1)
		}
		name := "vloop"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		dir := os.Getenv("FAKE_GOBIN")
		if dir == "" {
			dir = os.Getenv("GOBIN")
		}
		exe := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(exe), 0o755)
		// A new file, never the running binary's bytes rewritten in place.
		_ = os.Remove(exe)
		if src := os.Getenv("FAKE_GO_INSTALL_EXE"); src != "" {
			in, err := os.Open(src)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			out, err := os.OpenFile(exe, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
			if err == nil {
				_, err = io.Copy(out, in)
				_ = out.Close()
			}
			_ = in.Close()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else if err := os.WriteFile(exe, []byte("installed by fake go\n"), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "unexpected fake go arguments:", strings.Join(args, " "))
	os.Exit(1)
}

func has(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

// listVersions answers go list -m -json -versions <module> as the real one
// does: every tagged version, and no Version. An empty list has no Versions.
func listVersions(args []string) {
	if args[len(args)-1] != "github.com/mvelosop/vloop" || !has(args, "-json") {
		fmt.Fprintln(os.Stderr, "unexpected fake go arguments:", strings.Join(args, " "))
		os.Exit(1)
	}
	if msg := os.Getenv("FAKE_GO_VERSIONS_FAIL"); msg != "" {
		fmt.Fprintln(os.Stderr, msg)
		fmt.Fprintln(os.Stderr, "second line")
		os.Exit(1)
	}
	fmt.Print("{\n\t\"Path\": \"github.com/mvelosop/vloop\"")
	if v := os.Getenv("FAKE_GO_VERSIONS"); v != "" {
		fmt.Print(",\n\t\"Versions\": [\n\t\t\"" + strings.Join(strings.Split(v, ","), "\",\n\t\t\"") + "\"\n\t]")
	}
	fmt.Print("\n}\n")
}
