package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Sriram-PR/ccm/internal/config"
)

func TestWhichNoFileNoDefault(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	config.EnsureDirs()

	_, err := lastUsedProfile()
	if err == nil {
		t.Error("expected error when no last-profile and no default")
	}
}

func TestWhichFallbackToDefault(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	config.EnsureDirs()

	// Create profile and set as default
	os.MkdirAll(filepath.Join(config.ProfilesDir(), "work"), 0700)
	cfg := config.DefaultConfig()
	cfg.DefaultProfile = "work"
	config.Save(cfg)

	name, err := lastUsedProfile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "work" {
		t.Errorf("got %q, want %q", name, "work")
	}
}

func TestWhichReadsLastProfile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	config.EnsureDirs()

	os.MkdirAll(filepath.Join(config.ProfilesDir(), "personal"), 0700)
	os.WriteFile(config.LastProfilePath(), []byte("personal"), 0600)

	name, err := lastUsedProfile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "personal" {
		t.Errorf("got %q, want %q", name, "personal")
	}
}

func TestWhichStaleLastProfile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	config.EnsureDirs()

	// last-profile points to a deleted profile, but default exists
	os.MkdirAll(filepath.Join(config.ProfilesDir(), "work"), 0700)
	os.WriteFile(config.LastProfilePath(), []byte("deleted"), 0600)
	cfg := config.DefaultConfig()
	cfg.DefaultProfile = "work"
	config.Save(cfg)

	name, err := lastUsedProfile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "work" {
		t.Errorf("got %q, want %q (should fall back to default)", name, "work")
	}
}
