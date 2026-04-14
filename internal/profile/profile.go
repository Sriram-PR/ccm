package profile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Sriram-PR/ccm/internal/config"
)

// Profile represents a Claude Code account profile.
type Profile struct {
	Name string
	Dir  string // absolute path to the profile directory (= CLAUDE_CONFIG_DIR)
}

// Credentials is the minimal structure of .credentials.json.
type Credentials struct {
	ClaudeAiOauth *OAuthInfo `json:"claudeAiOauth"`
}

type OAuthInfo struct {
	AccessToken      string   `json:"accessToken"`
	RefreshToken     string   `json:"refreshToken"`
	ExpiresAt        int64    `json:"expiresAt"`
	Scopes           []string `json:"scopes"`
	SubscriptionType string   `json:"subscriptionType"`
	RateLimitTier    string   `json:"rateLimitTier"`
}

// List returns all profiles.
func List() ([]Profile, error) {
	entries, err := os.ReadDir(config.ProfilesDir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var profiles []Profile
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		profiles = append(profiles, Profile{
			Name: e.Name(),
			Dir:  filepath.Join(config.ProfilesDir(), e.Name()),
		})
	}
	return profiles, nil
}

// Get returns a profile by name, or an error if it doesn't exist.
func Get(name string) (Profile, error) {
	if err := ValidateName(name); err != nil {
		return Profile{}, err
	}
	dir := filepath.Join(config.ProfilesDir(), name)
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return Profile{}, fmt.Errorf("profile '%s' does not exist — run: ccm profile add %s", name, name)
		}
		return Profile{}, err
	}
	if !info.IsDir() {
		return Profile{}, fmt.Errorf("profile '%s' is not a directory", name)
	}
	return Profile{Name: name, Dir: dir}, nil
}

// Create creates a new empty profile directory.
func Create(name string) (Profile, error) {
	if err := ValidateName(name); err != nil {
		return Profile{}, err
	}
	if err := os.MkdirAll(config.ProfilesDir(), 0700); err != nil {
		return Profile{}, fmt.Errorf("creating profiles directory: %w", err)
	}
	dir := filepath.Join(config.ProfilesDir(), name)
	// Mkdir fails atomically if dir already exists, avoiding TOCTOU race.
	if err := os.Mkdir(dir, 0700); err != nil {
		if os.IsExist(err) {
			return Profile{}, fmt.Errorf("profile '%s' already exists", name)
		}
		return Profile{}, fmt.Errorf("creating profile directory: %w", err)
	}
	return Profile{Name: name, Dir: dir}, nil
}

// Import copies an existing Claude config directory as a new profile.
func Import(name, sourceDir string) (Profile, error) {
	if err := ValidateName(name); err != nil {
		return Profile{}, err
	}
	if err := os.MkdirAll(config.ProfilesDir(), 0700); err != nil {
		return Profile{}, fmt.Errorf("creating profiles directory: %w", err)
	}
	dir := filepath.Join(config.ProfilesDir(), name)
	// Mkdir fails atomically if dir already exists, avoiding TOCTOU race.
	if err := os.Mkdir(dir, 0700); err != nil {
		if os.IsExist(err) {
			return Profile{}, fmt.Errorf("profile '%s' already exists", name)
		}
		return Profile{}, fmt.Errorf("creating profile directory: %w", err)
	}

	// Clean up the profile directory if import fails partway through
	success := false
	defer func() {
		if !success {
			os.RemoveAll(dir)
		}
	}()

	src, err := os.Stat(sourceDir)
	if err != nil {
		return Profile{}, fmt.Errorf("source directory '%s' not found", sourceDir)
	}
	if !src.IsDir() {
		return Profile{}, fmt.Errorf("source '%s' is not a directory", sourceDir)
	}

	// Use cp -r to copy the directory
	if err := copyDir(sourceDir, dir); err != nil {
		return Profile{}, fmt.Errorf("copying %s to %s: %w", sourceDir, dir, err)
	}

	// Enforce restrictive permissions on credentials regardless of source
	credsPath := filepath.Join(dir, ".credentials.json")
	if _, err := os.Stat(credsPath); err == nil {
		if err := os.Chmod(credsPath, 0600); err != nil {
			fmt.Fprintf(os.Stderr, "warn: could not set credentials permissions to 0600: %v\n", err)
		}
	}

	// If .claude.json is missing but a backup exists, restore the latest one
	if err := restoreBackupIfNeeded(dir); err != nil {
		fmt.Fprintf(os.Stderr, "warn: could not restore backup .claude.json: %v\n", err)
	}

	success = true
	return Profile{Name: name, Dir: dir}, nil
}

func restoreBackupIfNeeded(profileDir string) error {
	target := filepath.Join(profileDir, ".claude.json")
	if _, err := os.Stat(target); err == nil {
		return nil // already exists
	}

	backupDir := filepath.Join(profileDir, "backups")
	entries, err := os.ReadDir(backupDir)
	if err != nil || len(entries) == 0 {
		return nil
	}

	// Find the latest .claude.json backup that has full config data.
	// Claude Code sometimes writes tiny stub backups (<1KB) with only
	// metadata. We want the latest backup with actual settings/projects.
	// ReadDir returns entries sorted lexically; timestamps in filenames
	// mean later entries = more recent.
	var best string
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), ".claude.json.backup.") {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() < 1024 {
			continue // skip stubs
		}
		best = filepath.Join(backupDir, e.Name())
	}
	// Fall back to any backup if no large one found
	if best == "" {
		for _, e := range entries {
			if !e.IsDir() && strings.HasPrefix(e.Name(), ".claude.json.backup.") {
				best = filepath.Join(backupDir, e.Name())
			}
		}
	}
	if best == "" {
		return nil
	}

	data, err := os.ReadFile(best)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(profileDir, ".claude-restore-*.json.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, target)
}

// Rename moves a profile directory from oldName to newName.
func Rename(oldName, newName string) error {
	if err := ValidateName(oldName); err != nil {
		return err
	}
	if err := ValidateName(newName); err != nil {
		return err
	}
	oldDir := filepath.Join(config.ProfilesDir(), oldName)
	if _, err := os.Stat(oldDir); os.IsNotExist(err) {
		return fmt.Errorf("profile '%s' does not exist", oldName)
	}
	newDir := filepath.Join(config.ProfilesDir(), newName)
	if _, err := os.Stat(newDir); err == nil {
		return fmt.Errorf("profile '%s' already exists", newName)
	}
	return os.Rename(oldDir, newDir)
}

// Remove deletes a profile directory.
// Acquires the link lock to avoid racing with concurrent link/unlink operations.
func Remove(name string) error {
	p, err := Get(name)
	if err != nil {
		return err
	}
	return withLinkLock(func() error {
		return os.RemoveAll(p.Dir)
	})
}

// IsAuthenticated checks if the profile has valid credentials.
func (p Profile) IsAuthenticated() bool {
	creds, err := p.LoadCredentials()
	if err != nil {
		return false
	}
	return creds.ClaudeAiOauth != nil
}

// CredentialExpiry returns when the OAuth token expires, or zero if unknown.
func (p Profile) CredentialExpiry() time.Time {
	creds, err := p.LoadCredentials()
	if err != nil || creds.ClaudeAiOauth == nil || creds.ClaudeAiOauth.ExpiresAt == 0 {
		return time.Time{}
	}
	// ExpiresAt is millisecond Unix timestamp (set by Claude's OAuth flow)
	return time.UnixMilli(creds.ClaudeAiOauth.ExpiresAt)
}

// IsExpired returns true if the OAuth token has expired.
func (p Profile) IsExpired() bool {
	exp := p.CredentialExpiry()
	if exp.IsZero() {
		return false
	}
	return time.Now().After(exp)
}

// IsLinked checks if the profile's projects directory is a working symlink.
func (p Profile) IsLinked() bool {
	path := filepath.Join(p.Dir, "projects")
	fi, err := os.Lstat(path)
	if err != nil {
		return false
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		return false
	}
	// Verify the symlink target actually exists
	_, err = os.Stat(path)
	return err == nil
}

// LoadCredentials reads and parses the credentials file.
func (p Profile) LoadCredentials() (*Credentials, error) {
	data, err := os.ReadFile(filepath.Join(p.Dir, ".credentials.json"))
	if err != nil {
		return nil, err
	}
	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, err
	}
	return &creds, nil
}

// SubscriptionType returns the account tier (e.g., "pro", "max").
func (p Profile) SubscriptionType() string {
	creds, err := p.LoadCredentials()
	if err != nil || creds.ClaudeAiOauth == nil {
		return ""
	}
	return creds.ClaudeAiOauth.SubscriptionType
}

// ValidateName checks that a profile name is valid (alphanumeric + hyphens).
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("profile name cannot be empty")
	}
	if len(name) > 64 {
		return fmt.Errorf("profile name too long (max 64 characters)")
	}
	if name == "shared" || name == "." || name == ".." {
		return fmt.Errorf("'%s' is a reserved name", name)
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return fmt.Errorf("profile name can only contain alphanumeric characters, hyphens, and underscores")
		}
	}
	if strings.HasPrefix(name, "-") || strings.HasPrefix(name, "_") {
		return fmt.Errorf("profile name cannot start with a hyphen or underscore")
	}
	return nil
}

// writeFileAtomic writes data to path via a temp file + fsync + rename.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".copy-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

// ephemeralDirs are directories that should be skipped during profile import.
var ephemeralDirs = map[string]bool{
	"sessions":    true,
	"session-env": true,
	"file-history": true,
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, _ := filepath.Rel(src, path)
		targetPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			if ephemeralDirs[filepath.Base(path)] && path != src {
				return filepath.SkipDir
			}
			return os.MkdirAll(targetPath, info.Mode())
		}

		// Dereference symlinks: copy target content instead of reproducing the link
		if info.Mode()&os.ModeSymlink != 0 {
			realPath, err := filepath.EvalSymlinks(path)
			if err != nil {
				return fmt.Errorf("resolving symlink %s: %w", path, err)
			}
			realInfo, err := os.Stat(realPath)
			if err != nil {
				return fmt.Errorf("stat symlink target %s: %w", realPath, err)
			}
			if realInfo.IsDir() {
				return os.MkdirAll(targetPath, realInfo.Mode())
			}
			data, err := os.ReadFile(realPath)
			if err != nil {
				return err
			}
			if err := writeFileAtomic(targetPath, data, realInfo.Mode()); err != nil {
				return err
			}
			return os.Chtimes(targetPath, realInfo.ModTime(), realInfo.ModTime())
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := writeFileAtomic(targetPath, data, info.Mode()); err != nil {
			return err
		}
		return os.Chtimes(targetPath, info.ModTime(), info.ModTime())
	})
}
