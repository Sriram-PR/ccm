//go:build !windows

package profile

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const sessionLockFile = ".ccm-session.lock"

// SessionLockPath returns the path to a profile's session lock file.
func SessionLockPath(p Profile) string {
	return filepath.Join(p.Dir, sessionLockFile)
}

// IsActive checks if a profile has an active claude session by verifying
// the PID in its session lock file is still alive.
func IsActive(p Profile) bool {
	data, err := os.ReadFile(SessionLockPath(p))
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil
}

// CleanStaleLock removes a session lock file if the PID is no longer alive.
// Returns true if a stale lock was cleaned.
func CleanStaleLock(p Profile) bool {
	lockPath := SessionLockPath(p)
	data, err := os.ReadFile(lockPath)
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		os.Remove(lockPath)
		return true
	}
	if syscall.Kill(pid, 0) != nil {
		os.Remove(lockPath)
		return true
	}
	return false
}
