//go:build !windows

package flock

import "syscall"

// Exclusive acquires an exclusive advisory lock on the given file descriptor.
func Exclusive(fd uintptr) error {
	return syscall.Flock(int(fd), syscall.LOCK_EX)
}

// Unlock releases an advisory lock on the given file descriptor.
func Unlock(fd uintptr) error {
	return syscall.Flock(int(fd), syscall.LOCK_UN)
}
