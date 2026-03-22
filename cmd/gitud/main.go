package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/RainyNoodle/gitud/internal/flagparser"
	"github.com/RainyNoodle/gitud/internal/formatting"
	"github.com/RainyNoodle/gitud/internal/gitud"
)

func main() {
	for _, arg := range os.Args {
		if arg == "-h" || arg == "--help" {
			_, _ = flagparser.ParseInput()
			return
		}
	}

	flags, err := flagparser.ParseInput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		os.Exit(1)
	}

	result, err := gitud.GitUtil(flags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting dependencies: %v\n", err)
		os.Exit(1)
	}

	clearConsole()

	formatting.Format(result, flags.Format)
}

func clearConsole() {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	cmd.Run()
}
