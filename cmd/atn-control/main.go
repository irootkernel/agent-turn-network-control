package main

import (
	"os"

	"github.com/irootkernel/agent-turn-network-control/internal/command"
)

func main() {
	os.Exit(command.NewCLI().Run(os.Args[1:], os.Stdout, os.Stderr))
}
