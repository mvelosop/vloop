// The vloop command tree with the build each gate case names: the module
// version, the version and the commit come from the environment.
package main

import (
	"os"

	"github.com/mvelosop/vloop/internal/cli"
)

func main() {
	b := cli.Build{
		Version: os.Getenv("VLOOP_GATE_VERSION"),
		Commit:  os.Getenv("VLOOP_GATE_COMMIT"),
		Module:  os.Getenv("VLOOP_GATE_MODULE"),
	}
	os.Exit(cli.Execute(b, os.Args[1:], os.Stdout, os.Stderr))
}
