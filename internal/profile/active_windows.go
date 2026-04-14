//go:build windows

package profile

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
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
	return isProcessAlive(pid)
}

// CleanStaleLock removes a session lock file if the PID is no longer alive.
// Returns true if the stale lock was successfully removed.
func CleanStaleLock(p Profile) bool {
	lockPath := SessionLockPath(p)
	data, err := os.ReadFile(lockPath)
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return os.Remove(lockPath) == nil
	}
	if !isProcessAlive(pid) {
		return os.Remove(lockPath) == nil
	}
	return false
}

// isProcessAlive checks whether a process with the given PID exists on Windows.
func isProcessAlive(pid int) bool {
	h, err := windows.OpenProcess(
		windows.PROCESS_QUERY_LIMITED_INFORMATION,
		false,
		uint32(pid),
	)
	if err != nil {
		return false
	}
	windows.CloseHandle(h)
	return true
}
