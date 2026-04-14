//go:build windows

package flock

import "golang.org/x/sys/windows"

// Exclusive acquires an exclusive lock on the given file descriptor.
func Exclusive(fd uintptr) error {
	ol := new(windows.Overlapped)
	return windows.LockFileEx(
		windows.Handle(fd),
		windows.LOCKFILE_EXCLUSIVE_LOCK,
		0,   // reserved
		1,   // lock 1 byte
		0,   // high
		ol,
	)
}

// Unlock releases a lock on the given file descriptor.
func Unlock(fd uintptr) error {
	ol := new(windows.Overlapped)
	return windows.UnlockFileEx(
		windows.Handle(fd),
		0, // reserved
		1, // unlock 1 byte
		0, // high
		ol,
	)
}
