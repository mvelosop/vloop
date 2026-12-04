// The release gate's fake gh, go and installed vloop, one program told apart
// by its file name. No network, no GitHub.
//
//	gh release view    fails until release create ran for that version
//	gh release create  records the version in FAKE_DIR, prints its URL
//	go list -m m@v     succeeds
//	go install m/cmd/vloop@v   copies this program to $GOBIN/vloop, with v beside
//	                   it; fails when FAKE_INSTALL_FAIL is set
//	vloop version --json       reports the v beside it
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	exe, err := os.Executable()
	check(err)
	// The file that runs, not os.Args[0]: exec.Command("go") passes the bare
	// name, with no .exe on Windows.
	name, ext := strings.ToLower(filepath.Base(exe)), ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	args := os.Args[1:]
	line := strings.Join(args, " ")
	switch strings.TrimSuffix(name, ext) {
	case "gh":
		if len(args) < 3 || args[0] != "release" {
			refuse(line)
		}
		mark := filepath.Join(os.Getenv("FAKE_DIR"), "released-"+args[2])
		switch args[1] {
		case "view":
			if _, err := os.Stat(mark); err != nil {
				fmt.Fprintln(os.Stderr, "release not found")
				os.Exit(1)
			}
		case "create":
			check(os.WriteFile(mark, nil, 0o644))
		default:
			refuse(line)
		}
		fmt.Println("https://github.example/releases/tag/" + args[2])
	case "go":
		if len(args) < 2 {
			refuse(line)
		}
		_, version, ok := strings.Cut(args[len(args)-1], "@")
		switch {
		case ok && args[0] == "list":
			fmt.Println(args[len(args)-1])
		case ok && args[0] == "install":
			if msg := os.Getenv("FAKE_INSTALL_FAIL"); msg != "" {
				fmt.Fprintln(os.Stderr, msg)
				os.Exit(1)
			}
			dir := os.Getenv("GOBIN")
			check(os.MkdirAll(dir, 0o755))
			raw, err := os.ReadFile(exe)
			check(err)
			check(os.WriteFile(filepath.Join(dir, "vloop"+ext), raw, 0o755))
			check(os.WriteFile(filepath.Join(dir, "version.txt"), []byte(version), 0o644))
		default:
			refuse(line)
		}
	case "vloop":
		raw, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "version.txt"))
		check(err)
		fmt.Printf("{\"version\":%q,\"module\":%q}\n", strings.TrimPrefix(string(raw), "v"), string(raw))
	default:
		refuse(line)
	}
}

func refuse(line string) {
	fmt.Fprintln(os.Stderr, "unexpected fake arguments:", os.Args[0], line)
	os.Exit(1)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake:", err)
		os.Exit(1)
	}
}
