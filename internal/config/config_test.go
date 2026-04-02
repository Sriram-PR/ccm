package config

import (
	"os"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	// Load should return defaults when no file exists
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if cfg.Usage.WindowHours != 5 {
		t.Errorf("expected default window_hours=5, got %d", cfg.Usage.WindowHours)
	}
	if cfg.Usage.AutoSwitch {
		t.Errorf("expected auto_switch=false by default")
	}

	// Modify and save
	cfg.DefaultProfile = "work"
	cfg.Usage.AutoSwitch = true
	cfg.Usage.RotationOrder = []string{"work", "personal"}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	// Reload and verify
	cfg2, err := Load()
	if err != nil {
		t.Fatalf("Load after save error: %v", err)
	}
	if cfg2.DefaultProfile != "work" {
		t.Errorf("expected default_profile=work, got %s", cfg2.DefaultProfile)
	}
	if !cfg2.Usage.AutoSwitch {
		t.Errorf("expected auto_switch=true")
	}
	if len(cfg2.Usage.RotationOrder) != 2 || cfg2.Usage.RotationOrder[0] != "work" {
		t.Errorf("rotation_order mismatch: %v", cfg2.Usage.RotationOrder)
	}
}

func TestPaths(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	if CCMHome() != dir {
		t.Errorf("CCMHome: expected %s, got %s", dir, CCMHome())
	}

	if err := EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	if _, err := os.Stat(ProfilesDir()); err != nil {
		t.Errorf("ProfilesDir not created: %v", err)
	}
	if _, err := os.Stat(SharedDir()); err != nil {
		t.Errorf("SharedDir not created: %v", err)
	}
}
