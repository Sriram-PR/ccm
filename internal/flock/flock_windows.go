//go:build windows

package flock

import "fmt"

// Exclusive is not supported on Windows.
func Exclusive(fd uintptr) error {
	return fmt.Errorf("file locking not supported on Windows")
}

// Unlock is a no-op on Windows.
func Unlock(fd uintptr) error {
	return nil
}
