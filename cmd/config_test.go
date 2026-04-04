package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Sriram-PR/ccm/internal/config"
)

// setupConfigTest creates an isolated CCM_HOME with a profile for testing.
func setupConfigTest(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	if err := config.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	// Create a profile so default_profile existence checks pass
	if err := os.MkdirAll(filepath.Join(config.ProfilesDir(), "testprofile"), 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func execCmd(t *testing.T, args ...string) error {
	t.Helper()
	rootCmd.SetArgs(args)
	return rootCmd.Execute()
}

func TestConfigSetGetRoundTrip(t *testing.T) {
	setupConfigTest(t)

	tests := []struct {
		key, setValue, wantGet string
	}{
		{"default_profile", "testprofile", "testprofile"},
		{"usage.auto_switch", "true", "true"},
		{"usage.window_hours", "3", "3"},
		{"usage.window_token_threshold", "10000000", "10000000"},
		{"sync.repo", "git@github.com:test/repo.git", "git@github.com:test/repo.git"},
		{"sync.auto_sync", "true", "true"},
	}

	for _, tt := range tests {
		if err := execCmd(t, "config", "set", tt.key, tt.setValue); err != nil {
			t.Errorf("config set %s %s: %v", tt.key, tt.setValue, err)
			continue
		}
		// Verify by loading config directly
		cfg, err := config.Load()
		if err != nil {
			t.Errorf("config load after set %s: %v", tt.key, err)
		}
		_ = cfg // verification via get below

		// Capture get output
		r, w, _ := os.Pipe()
		oldStdout := os.Stdout
		os.Stdout = w
		err = execCmd(t, "config", "get", tt.key)
		w.Close()
		os.Stdout = oldStdout
		buf := make([]byte, 4096)
		n, _ := r.Read(buf)
		r.Close()

		if err != nil {
			t.Errorf("config get %s: %v", tt.key, err)
			continue
		}
		// Trim trailing newline from fmt.Println output
		got := string(buf[:n])
		if len(got) > 0 && got[len(got)-1] == '\n' {
			got = got[:len(got)-1]
		}
		if got != tt.wantGet {
			t.Errorf("config get %s = %q, want %q", tt.key, got, tt.wantGet)
		}
	}
}

func TestConfigSetRotationOrder(t *testing.T) {
	setupConfigTest(t)
	// Create additional profile for rotation
	os.MkdirAll(filepath.Join(config.ProfilesDir(), "second"), 0700)

	if err := execCmd(t, "config", "set", "usage.rotation_order", "testprofile,second"); err != nil {
		t.Fatalf("config set rotation_order: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Usage.RotationOrder) != 2 || cfg.Usage.RotationOrder[0] != "testprofile" || cfg.Usage.RotationOrder[1] != "second" {
		t.Errorf("rotation_order = %v, want [testprofile second]", cfg.Usage.RotationOrder)
	}
}

func TestConfigSetValidation(t *testing.T) {
	setupConfigTest(t)

	tests := []struct {
		name string
		args []string
	}{
		{"invalid bool", []string{"config", "set", "usage.auto_switch", "notabool"}},
		{"negative hours", []string{"config", "set", "usage.window_hours", "-1"}},
		{"zero hours", []string{"config", "set", "usage.window_hours", "0"}},
		{"negative threshold", []string{"config", "set", "usage.window_token_threshold", "-100"}},
		{"nonexistent default", []string{"config", "set", "default_profile", "nope"}},
		{"invalid name in rotation", []string{"config", "set", "usage.rotation_order", "../bad"}},
		{"unknown key", []string{"config", "set", "nonexistent.key", "value"}},
	}
	for _, tt := range tests {
		if err := execCmd(t, tt.args...); err == nil {
			t.Errorf("%s: expected error, got nil", tt.name)
		}
	}
}

func TestConfigGetUnknownKey(t *testing.T) {
	setupConfigTest(t)
	if err := execCmd(t, "config", "get", "bad.key"); err == nil {
		t.Error("expected error for unknown key, got nil")
	}
}

func TestConfigReset(t *testing.T) {
	setupConfigTest(t)

	// Set non-default values
	execCmd(t, "config", "set", "default_profile", "testprofile")
	execCmd(t, "config", "set", "usage.auto_switch", "true")
	execCmd(t, "config", "set", "usage.window_hours", "10")

	// Pipe "y" to stdin for confirmation
	r, w, _ := os.Pipe()
	w.WriteString("y\n")
	w.Close()
	oldStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = oldStdin }()

	if err := execCmd(t, "config", "reset"); err != nil {
		t.Fatalf("config reset: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	defaults := config.DefaultConfig()
	if cfg.DefaultProfile != defaults.DefaultProfile {
		t.Errorf("DefaultProfile = %q, want %q", cfg.DefaultProfile, defaults.DefaultProfile)
	}
	if cfg.Usage.AutoSwitch != defaults.Usage.AutoSwitch {
		t.Errorf("AutoSwitch = %v, want %v", cfg.Usage.AutoSwitch, defaults.Usage.AutoSwitch)
	}
	if cfg.Usage.WindowHours != defaults.Usage.WindowHours {
		t.Errorf("WindowHours = %d, want %d", cfg.Usage.WindowHours, defaults.Usage.WindowHours)
	}
}
