package executor

import (
	"os"
	"os/exec"
	"runtime"
)

// Run executes the given shell command string, streaming stdout/stderr
// directly to the terminal, and returns any execution error.
func Run(command string) error {
	shell := "sh"
	shellFlag := "-c"
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		if s := os.Getenv("SHELL"); s != "" {
			shell = s
		}
	}
	cmd := exec.Command(shell, shellFlag, command)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
