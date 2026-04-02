package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

const Version = "0.1.0"

type UsageConfig struct {
	AutoSwitch           bool     `toml:"auto_switch"`
	WindowHours          int      `toml:"window_hours"`
	WindowTokenThreshold int64    `toml:"window_token_threshold"`
	RotationOrder        []string `toml:"rotation_order"`
}

type SyncConfig struct {
	Repo       string `toml:"repo"`
	AutoSync   bool   `toml:"auto_sync"`
	AutoCommit bool   `toml:"auto_commit"`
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
			AutoSync:   false,
			AutoCommit: true,
		},
	}
}

// CCMHome returns the root ccm directory (~/.ccm or $CCM_HOME).
func CCMHome() string {
	if v := os.Getenv("CCM_HOME"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ccm")
}

func ProfilesDir() string { return filepath.Join(CCMHome(), "profiles") }
func SharedDir() string   { return filepath.Join(CCMHome(), "shared") }
func ConfigPath() string  { return filepath.Join(CCMHome(), "config.toml") }
func UsagePath() string   { return filepath.Join(CCMHome(), "usage.json") }

// EnsureDirs creates the base ccm directory structure.
func EnsureDirs() error {
	for _, d := range []string{ProfilesDir(), SharedDir()} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("creating %s: %w", d, err)
		}
	}
	return nil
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
		return cfg, fmt.Errorf("parsing config: %w", err)
	}
	return cfg, nil
}

// Save writes the config to disk.
func Save(cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(ConfigPath()), 0755); err != nil {
		return err
	}
	f, err := os.Create(ConfigPath())
	if err != nil {
		return err
	}
	defer f.Close()
	return toml.NewEncoder(f).Encode(cfg)
}
