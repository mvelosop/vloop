// The stub tools on a gate case's PATH, one program named after what it plays.
//
// git passes everything through to the real git (FAKE_REAL_GIT), so the real
// git's own folder, which may hold the real agents, is never on PATH.
//
// claude and copilot answer --version and "plugin list --json", the latter
// with FAKE_<AGENT>_LIST, or failing with FAKE_<AGENT>_LIST_FAIL on stderr.
// They log each call to FAKE_AGENT_LOG, one line per call, and refuse any
// other arguments.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	tool := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	args := os.Args[1:]
	if tool == "git" {
		cmd := exec.Command(os.Getenv("FAKE_REAL_GIT"), args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		err := cmd.Run()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			os.Exit(ee.ExitCode())
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(127)
		}
		return
	}
	call := strings.Join(args, " ")
	if f, err := os.OpenFile(os.Getenv("FAKE_AGENT_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666); err == nil {
		fmt.Fprintln(f, tool+" "+call)
		_ = f.Close()
	}
	key := "FAKE_" + strings.ToUpper(tool) + "_LIST"
	switch call {
	case "--version":
		fmt.Println("0.0.0-fake")
	case "plugin list --json":
		if msg := os.Getenv(key + "_FAIL"); msg != "" {
			fmt.Fprintln(os.Stderr, msg)
			os.Exit(3)
		}
		fmt.Println(os.Getenv(key))
	default:
		fmt.Fprintln(os.Stderr, "unexpected fake "+tool+" arguments: "+call)
		os.Exit(3)
	}
}
