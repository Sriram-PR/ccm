//go:build windows

package profile

// SessionLockPath returns the path to a profile's session lock file.
func SessionLockPath(p Profile) string { return "" }

// IsActive is not supported on Windows.
func IsActive(p Profile) bool { return false }

// CleanStaleLock is not supported on Windows.
func CleanStaleLock(p Profile) bool { return false }
