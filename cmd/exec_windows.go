//go:build windows

package cmd

import (
	"os"
	"os/exec"
)

// execClaude launches the claude binary as a child process and exits
// with its exit code. Windows does not support syscall.Exec (process
// replacement), so we run claude as a subprocess with inherited stdio.
func execClaude(binary string, argv []string, env []string) error {
	cmd := exec.Command(binary, argv[1:]...)
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return err
	}
	os.Exit(0)
	return nil // unreachable
}
