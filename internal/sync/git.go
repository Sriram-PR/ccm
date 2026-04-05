package sync

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/flock"
)

const gitignoreContent = `# ccm: only track plans and memory (markdown files)
# Session JSONL files are too large for git
*.jsonl
tool-results/
subagents/
file-history/
sessions/
session-env/
cache/
*.json
!settings.json
`

// Init initializes git in the shared directory.
// If repo is provided, clones it instead.
func Init(repo string) error {
	sharedDir := config.SharedDir()

	if repo != "" {
		// Reject dangerous git transport schemes (e.g. ext:: can execute arbitrary commands)
		if strings.Contains(repo, "::") {
			return fmt.Errorf("unsupported git URL scheme: %s", repo)
		}

		// Clone remote repo
		if _, err := os.Stat(filepath.Join(sharedDir, ".git")); err == nil {
			return fmt.Errorf("shared directory already has a git repo")
		}
		// Clone into a temp dir then move contents
		tmpDir, err := os.MkdirTemp(filepath.Dir(sharedDir), ".shared-clone-*")
		if err != nil {
			return fmt.Errorf("creating temp dir: %w", err)
		}
		defer os.RemoveAll(tmpDir)

		if err := run("git", "clone", "--", repo, tmpDir); err != nil {
			return fmt.Errorf("cloning repo: %w", err)
		}

		// Move .git and any files into shared
		entries, err := os.ReadDir(tmpDir)
		if err != nil {
			return fmt.Errorf("reading cloned repo: %w", err)
		}
		for _, e := range entries {
			src := filepath.Join(tmpDir, e.Name())
			dst := filepath.Join(sharedDir, e.Name())
			if _, err := os.Stat(dst); err == nil {
				continue // don't overwrite existing
			}
			if err := os.Rename(src, dst); err != nil {
				return fmt.Errorf("moving %s to shared: %w", e.Name(), err)
			}
		}
		return nil
	}

	// Local init
	gitDir := filepath.Join(sharedDir, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		return fmt.Errorf("git already initialized in shared directory")
	}

	if err := runIn(sharedDir, "git", "init"); err != nil {
		return fmt.Errorf("git init: %w", err)
	}

	// Write .gitignore
	gitignorePath := filepath.Join(sharedDir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte(gitignoreContent), 0644); err != nil {
		return err
	}

	// Initial commit
	if err := runIn(sharedDir, "git", "add", ".gitignore"); err != nil {
		return err
	}
	return runIn(sharedDir, "git", "commit", "-m", "ccm: initialize shared directory")
}

// IsInitialized checks if git is set up in the shared directory.
func IsInitialized() bool {
	_, err := os.Stat(filepath.Join(config.SharedDir(), ".git"))
	return err == nil
}

// HasRemote checks if the shared git repo has a remote configured.
func HasRemote() bool {
	out, err := outputIn(config.SharedDir(), "git", "remote")
	return err == nil && strings.TrimSpace(out) != ""
}

// withSyncLock acquires an advisory file lock to prevent concurrent git operations.
func withSyncLock(fn func() error) error {
	lockPath := filepath.Join(config.CCMHome(), "sync.lock")
	lf, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("opening sync lock: %w", err)
	}
	defer lf.Close()

	if err := flock.Exclusive(lf.Fd()); err != nil {
		return fmt.Errorf("acquiring sync lock: %w", err)
	}
	defer flock.Unlock(lf.Fd())

	return fn()
}

// Sync does a full sync: commit local changes, pull, push.
func Sync() error {
	return withSyncLock(func() error {
		sharedDir := config.SharedDir()

		if !IsInitialized() {
			return fmt.Errorf("git not initialized — run: ccm sync init")
		}

		// Stage and commit any local changes
		if err := commitLocal(sharedDir); err != nil {
			return err
		}

		// Pull + push only if remote exists
		if HasRemote() {
			if err := runIn(sharedDir, "git", "pull", "--rebase", "--autostash"); err != nil {
				return fmt.Errorf("git pull: %w", err)
			}
			if err := runIn(sharedDir, "git", "push"); err != nil {
				return fmt.Errorf("git push: %w", err)
			}
		}

		return nil
	})
}

// Push commits and pushes to remote.
func Push() error {
	return withSyncLock(func() error {
		sharedDir := config.SharedDir()
		if !IsInitialized() {
			return fmt.Errorf("git not initialized — run: ccm sync init")
		}
		if err := commitLocal(sharedDir); err != nil {
			return err
		}
		if !HasRemote() {
			return fmt.Errorf("no remote configured — run: git -C %s remote add origin <url>", sharedDir)
		}
		return runIn(sharedDir, "git", "push")
	})
}

// Pull pulls from remote.
func Pull() error {
	return withSyncLock(func() error {
		sharedDir := config.SharedDir()
		if !IsInitialized() {
			return fmt.Errorf("git not initialized — run: ccm sync init")
		}
		if !HasRemote() {
			return fmt.Errorf("no remote configured")
		}
		return runIn(sharedDir, "git", "pull", "--rebase", "--autostash")
	})
}

func commitLocal(dir string) error {
	// Check if there are changes to commit
	out, err := outputIn(dir, "git", "status", "--porcelain")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) == "" {
		return nil // nothing to commit
	}

	if err := runIn(dir, "git", "add", "-A"); err != nil {
		return err
	}
	return runIn(dir, "git", "commit", "-m", "ccm: sync plans and memory")
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runIn(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func outputIn(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return string(out), err
}
