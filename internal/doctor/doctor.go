package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Sriram-PR/ccm/internal/config"
	"github.com/Sriram-PR/ccm/internal/profile"
)

// Severity indicates the importance of an issue.
type Severity int

const (
	Info Severity = iota
	Warn
	Error
)

func (s Severity) String() string {
	switch s {
	case Info:
		return "INFO"
	case Warn:
		return "WARN"
	case Error:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Issue represents a single problem found by the doctor.
type Issue struct {
	Severity    Severity
	Category    string
	Profile     string
	Description string
	Fix         string
	AutoFixable bool
	fixTarget   string // path to operate on during auto-fix (avoids parsing Description)
}

// RunAll executes all checks and returns discovered issues.
func RunAll() []Issue {
	var issues []Issue

	profiles, err := profile.List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warn: could not list profiles: %v\n", err)
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warn: could not load config: %v\n", err)
	}

	issues = append(issues, checkConfigCorruption()...)
	issues = append(issues, checkOrphanedConfigRefs(cfg, profiles)...)
	issues = append(issues, checkBrokenSymlinks(profiles)...)
	issues = append(issues, checkUnauthenticated(profiles)...)
	issues = append(issues, checkCredentialPerms(profiles)...)
	issues = append(issues, checkStaleTempFiles(profiles)...)
	issues = append(issues, checkStaleLocks(profiles)...)
	issues = append(issues, checkSharedDir()...)
	issues = append(issues, checkSymlinkCapability()...)

	return issues
}

// FixIssue attempts to auto-fix an issue. Returns nil on success.
func FixIssue(issue Issue) error {
	if !issue.AutoFixable {
		return fmt.Errorf("issue is not auto-fixable")
	}
	switch issue.Category {
	case "credentials":
		path := filepath.Join(config.ProfilesDir(), issue.Profile, ".credentials.json")
		return os.Chmod(path, 0600)
	case "tempfile":
		path := issue.fixTarget
		// If this is a .unlink-tmp and the base item is missing, the temp
		// is a crash-recovery artifact — rename it into place instead of deleting.
		if base, ok := strings.CutSuffix(path, ".unlink-tmp"); ok {
			if _, err := os.Lstat(base); os.IsNotExist(err) {
				return os.Rename(path, base)
			}
		}
		return os.RemoveAll(path)
	case "session-lock":
		p, err := profile.Get(issue.Profile)
		if err != nil {
			return err
		}
		profile.CleanStaleLock(p)
		return nil
	default:
		return fmt.Errorf("no auto-fix for category %q", issue.Category)
	}
}

func checkConfigCorruption() []Issue {
	if config.IsCorrupted() {
		return []Issue{{
			Severity:    Error,
			Category:    "config",
			Description: "config.toml is corrupted (falling back to defaults)",
			Fix:         "ccm config reset",
		}}
	}
	return nil
}

func checkBrokenSymlinks(profiles []profile.Profile) []Issue {
	var issues []Issue
	for _, p := range profiles {
		for _, item := range profile.SharedItems {
			path := filepath.Join(p.Dir, item)
			fi, err := os.Lstat(path)
			if err != nil {
				continue // doesn't exist, not a problem
			}
			if fi.Mode()&os.ModeSymlink == 0 {
				continue // not a symlink
			}
			// Symlink exists — check if target is valid
			if _, err := os.Stat(path); err != nil {
				target, _ := os.Readlink(path)
				issues = append(issues, Issue{
					Severity:    Error,
					Category:    "symlink",
					Profile:     p.Name,
					Description: fmt.Sprintf("broken symlink %s -> %s", item, target),
					Fix:         "ccm link",
				})
			}
		}
	}
	return issues
}

func checkOrphanedConfigRefs(cfg config.Config, profiles []profile.Profile) []Issue {
	var issues []Issue
	names := make(map[string]bool)
	for _, p := range profiles {
		names[p.Name] = true
	}

	if cfg.DefaultProfile != "" && !names[cfg.DefaultProfile] {
		issues = append(issues, Issue{
			Severity:    Error,
			Category:    "config",
			Description: fmt.Sprintf("default_profile '%s' does not exist", cfg.DefaultProfile),
			Fix:         "ccm config set default_profile <existing-profile>",
		})
	}

	for _, name := range cfg.Usage.RotationOrder {
		if !names[name] {
			issues = append(issues, Issue{
				Severity:    Warn,
				Category:    "config",
				Description: fmt.Sprintf("rotation_order references non-existent profile '%s'", name),
				Fix:         fmt.Sprintf("ccm config set usage.rotation_order %s", strings.Join(filterExisting(cfg.Usage.RotationOrder, names), ",")),
			})
		}
	}

	return issues
}

func filterExisting(order []string, exists map[string]bool) []string {
	var result []string
	for _, name := range order {
		if exists[name] {
			result = append(result, name)
		}
	}
	return result
}

func checkUnauthenticated(profiles []profile.Profile) []Issue {
	var issues []Issue
	for _, p := range profiles {
		if !p.IsAuthenticated() {
			issues = append(issues, Issue{
				Severity:    Info,
				Category:    "auth",
				Profile:     p.Name,
				Description: "not authenticated",
				Fix:         fmt.Sprintf("ccm use %s", p.Name),
			})
		}
	}
	return issues
}

func checkCredentialPerms(profiles []profile.Profile) []Issue {
	if runtime.GOOS == "windows" {
		return nil // Windows uses ACLs, not Unix permission bits
	}
	var issues []Issue
	for _, p := range profiles {
		credsPath := filepath.Join(p.Dir, ".credentials.json")
		fi, err := os.Stat(credsPath)
		if err != nil {
			continue
		}
		perm := fi.Mode().Perm()
		if perm != 0600 {
			issues = append(issues, Issue{
				Severity:    Warn,
				Category:    "credentials",
				Profile:     p.Name,
				Description: fmt.Sprintf(".credentials.json has permissions %04o (expected 0600)", perm),
				Fix:         "ccm doctor --fix",
				AutoFixable: true,
			})
		}
	}
	return issues
}

func checkStaleTempFiles(profiles []profile.Profile) []Issue {
	var issues []Issue
	for _, p := range profiles {
		for _, suffix := range []string{".link-tmp", ".unlink-tmp"} {
			for _, item := range profile.SharedItems {
				path := filepath.Join(p.Dir, item+suffix)
				if _, err := os.Lstat(path); err == nil {
					issues = append(issues, Issue{
						Severity:    Warn,
						Category:    "tempfile",
						Profile:     p.Name,
						Description: "stale temp file: " + path,
						Fix:         "ccm doctor --fix",
						AutoFixable: true,
						fixTarget:   path,
					})
				}
			}
		}
	}
	return issues
}

func checkSharedDir() []Issue {
	var issues []Issue
	sharedDir := config.SharedDir()
	fi, err := os.Stat(sharedDir)
	if err != nil {
		if os.IsNotExist(err) {
			issues = append(issues, Issue{
				Severity:    Info,
				Category:    "shared",
				Description: "shared directory does not exist (created on first link)",
				Fix:         "ccm link",
			})
		}
		return issues
	}
	if !fi.IsDir() {
		issues = append(issues, Issue{
			Severity:    Error,
			Category:    "shared",
			Description: "shared path exists but is not a directory",
		})
	}
	return issues
}

func checkSymlinkCapability() []Issue {
	if runtime.GOOS != "windows" {
		return nil
	}
	// Test whether symlinks are available (requires Developer Mode on Windows)
	dir, err := os.MkdirTemp("", "ccm-symlink-test-*")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)

	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("test"), 0600); err != nil {
		return nil
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		return []Issue{{
			Severity:    Error,
			Category:    "symlink",
			Description: "symlinks not available (required for ccm link)",
			Fix:         "Enable Developer Mode: Settings > System > For Developers > Developer Mode",
		}}
	}
	return nil
}

func checkStaleLocks(profiles []profile.Profile) []Issue {
	var issues []Issue
	for _, p := range profiles {
		lockPath := profile.SessionLockPath(p)
		if lockPath == "" {
			continue
		}
		if _, err := os.Stat(lockPath); err != nil {
			continue
		}
		if !profile.IsActive(p) {
			issues = append(issues, Issue{
				Severity:    Warn,
				Category:    "session-lock",
				Profile:     p.Name,
				Description: "stale session lock file (process no longer running)",
				Fix:         "ccm doctor --fix",
				AutoFixable: true,
			})
		}
	}
	return issues
}
