//go:build !windows

package cmd

import "syscall"

// execClaude replaces the current process with the claude binary.
func execClaude(binary string, argv []string, env []string) error {
	return syscall.Exec(binary, argv, env)
}
