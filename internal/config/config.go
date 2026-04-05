package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/Sriram-PR/ccm/internal/flock"
)

// Version and Commit are set at build time via -ldflags.
// Falls back to "dev"/"unknown" for uninjected builds (go run, go install).
var (
	Version = "dev"
	Commit  = "unknown"
)

type UsageConfig struct {
	AutoSwitch           bool     `toml:"auto_switch"`
	WindowHours          int      `toml:"window_hours"`
	WindowTokenThreshold int64    `toml:"window_token_threshold"`
	RotationOrder        []string `toml:"rotation_order"`
}

type SyncConfig struct {
	Repo     string `toml:"repo"`
	AutoSync bool   `toml:"auto_sync"`
}

type Config struct {
	DefaultProfile string      `toml:"default_profile"`
	Usage          UsageConfig `toml:"usage"`
	Sync           SyncConfig  `toml:"sync"`
}

func DefaultConfig() Config {
	return Config{
		Usage: UsageConfig{
			AutoSwitch:           false,
			WindowHours:          5,
			WindowTokenThreshold: 5_000_000,
		},
		Sync: SyncConfig{
			AutoSync: false,
		},
	}
}

// CheckHome validates that a home directory can be determined.
// Call this early (e.g. in Execute) so errors surface gracefully
// before any path function needs to call CCMHome.
func CheckHome() error {
	if os.Getenv("CCM_HOME") != "" {
		return nil
	}
	if _, err := os.UserHomeDir(); err != nil {
		return fmt.Errorf("cannot determine home directory: %w\nSet $HOME or $CCM_HOME to fix this", err)
	}
	return nil
}

// CCMHome returns the root ccm directory (~/.ccm or $CCM_HOME).
func CCMHome() string {
	if v := os.Getenv("CCM_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		// CheckHome should catch this earlier; panic as safety net.
		panic(fmt.Sprintf("ccm: cannot determine home directory: %v", err))
	}
	return filepath.Join(home, ".ccm")
}

func ProfilesDir() string   { return filepath.Join(CCMHome(), "profiles") }
func SharedDir() string     { return filepath.Join(CCMHome(), "shared") }
func ConfigPath() string    { return filepath.Join(CCMHome(), "config.toml") }
func UsagePath() string     { return filepath.Join(CCMHome(), "usage.json") }
func LastProfilePath() string { return filepath.Join(CCMHome(), "last-profile") }

// EnsureDirs creates the base ccm directory structure.
func EnsureDirs() error {
	for _, d := range []string{ProfilesDir(), SharedDir()} {
		if err := os.MkdirAll(d, 0700); err != nil {
			return fmt.Errorf("creating %s: %w", d, err)
		}
	}
	return nil
}

// IsCorrupted checks whether config.toml exists but fails to parse.
func IsCorrupted() bool {
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return false // missing file is not corruption
	}
	var cfg Config
	return toml.Unmarshal(data, &cfg) != nil
}

// Load reads the config file, returning defaults if it doesn't exist.
func Load() (Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "warn: config.toml corrupted, using defaults: %v\n", err)
		return DefaultConfig(), nil
	}
	return cfg, nil
}

// WithLocked loads the config, calls fn to mutate it, and atomically saves it
// back — all under an advisory file lock to prevent concurrent load-modify-save races.
func WithLocked(fn func(*Config) error) error {
	lockPath := ConfigPath() + ".lock"
	lf, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("opening config lock: %w", err)
	}
	defer lf.Close()

	if err := flock.Exclusive(lf.Fd()); err != nil {
		return fmt.Errorf("acquiring config lock: %w", err)
	}
	defer flock.Unlock(lf.Fd())

	cfg, err := Load()
	if err != nil {
		return err
	}
	if err := fn(&cfg); err != nil {
		return err
	}
	return Save(cfg)
}

// Save writes the config to disk atomically (write to temp, then rename).
func Save(cfg Config) error {
	dir := filepath.Dir(ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.toml.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := toml.NewEncoder(tmp).Encode(cfg); err != nil {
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
	return os.Rename(tmpName, ConfigPath())
}
