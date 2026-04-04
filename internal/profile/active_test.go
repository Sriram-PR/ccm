package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestIsActiveNoLockFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	os.MkdirAll(filepath.Join(dir, "profiles", "work"), 0700)

	p := Profile{Name: "work", Dir: filepath.Join(dir, "profiles", "work")}
	if IsActive(p) {
		t.Error("expected false when no lock file exists")
	}
}

func TestIsActiveCurrentPID(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	profDir := filepath.Join(dir, "profiles", "work")
	os.MkdirAll(profDir, 0700)

	p := Profile{Name: "work", Dir: profDir}
	// Write current process PID — it's alive
	os.WriteFile(SessionLockPath(p), []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600)

	if !IsActive(p) {
		t.Error("expected true for current PID")
	}
}

func TestIsActiveDeadPID(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	profDir := filepath.Join(dir, "profiles", "work")
	os.MkdirAll(profDir, 0700)

	p := Profile{Name: "work", Dir: profDir}
	// Use a very high PID that almost certainly doesn't exist
	os.WriteFile(SessionLockPath(p), []byte("2147483647\n"), 0600)

	if IsActive(p) {
		t.Error("expected false for dead PID")
	}
}

func TestCleanStaleLock(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	profDir := filepath.Join(dir, "profiles", "work")
	os.MkdirAll(profDir, 0700)

	p := Profile{Name: "work", Dir: profDir}
	lockPath := SessionLockPath(p)
	os.WriteFile(lockPath, []byte("2147483647\n"), 0600)

	if !CleanStaleLock(p) {
		t.Error("expected CleanStaleLock to return true for dead PID")
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Error("lock file still exists after clean")
	}
}

func TestCleanStaleLockAlive(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	profDir := filepath.Join(dir, "profiles", "work")
	os.MkdirAll(profDir, 0700)

	p := Profile{Name: "work", Dir: profDir}
	lockPath := SessionLockPath(p)
	os.WriteFile(lockPath, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600)

	if CleanStaleLock(p) {
		t.Error("expected CleanStaleLock to return false for live PID")
	}
	if _, err := os.Stat(lockPath); err != nil {
		t.Error("lock file should still exist for live PID")
	}
}
