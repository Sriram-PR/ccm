//go:build windows

package usage

import "fmt"

func flockExclusive(fd uintptr) error {
	return fmt.Errorf("file locking not supported on Windows")
}

func flockUnlock(fd uintptr) error {
	return nil
}
