package doctor

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Sriram-PR/ccm/internal/config"
)

func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	config.EnsureDirs()
	return dir
}

func createProfile(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(config.ProfilesDir(), name)
	os.MkdirAll(dir, 0700)
	return dir
}

func TestNoIssuesCleanState(t *testing.T) {
	setup(t)
	createProfile(t, "work")
	// Write credentials so it's authenticated
	os.WriteFile(filepath.Join(config.ProfilesDir(), "work", ".credentials.json"), []byte(`{}`), 0600)

	issues := RunAll()
	// Filter out info-level items (shared dir not existing is expected)
	var serious []Issue
	for _, i := range issues {
		if i.Severity > Info {
			serious = append(serious, i)
		}
	}
	if len(serious) > 0 {
		for _, i := range serious {
			t.Errorf("unexpected issue: [%s] %s: %s", i.Severity, i.Category, i.Description)
		}
	}
}

func TestOrphanedDefaultProfile(t *testing.T) {
	setup(t)
	createProfile(t, "work")
	cfg := config.DefaultConfig()
	cfg.DefaultProfile = "deleted"
	config.Save(cfg)

	issues := RunAll()
	found := false
	for _, i := range issues {
		if i.Category == "config" && i.Severity == Error {
			found = true
		}
	}
	if !found {
		t.Error("expected error for orphaned default_profile")
	}
}

func TestOrphanedRotationOrder(t *testing.T) {
	setup(t)
	createProfile(t, "work")
	cfg := config.DefaultConfig()
	cfg.Usage.RotationOrder = []string{"work", "ghost"}
	config.Save(cfg)

	issues := RunAll()
	found := false
	for _, i := range issues {
		if i.Category == "config" && i.Severity == Warn {
			found = true
		}
	}
	if !found {
		t.Error("expected warning for non-existent profile in rotation_order")
	}
}

func TestBrokenSymlink(t *testing.T) {
	setup(t)
	dir := createProfile(t, "work")
	// Create a symlink to a non-existent target
	os.Symlink("/nonexistent/target", filepath.Join(dir, "projects"))

	issues := RunAll()
	found := false
	for _, i := range issues {
		if i.Category == "symlink" && i.Severity == Error && i.Profile == "work" {
			found = true
		}
	}
	if !found {
		t.Error("expected error for broken symlink")
	}
}

func TestCredentialPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission checks not applicable on Windows")
	}
	setup(t)
	dir := createProfile(t, "work")
	os.WriteFile(filepath.Join(dir, ".credentials.json"), []byte(`{}`), 0644)

	issues := RunAll()
	found := false
	for _, i := range issues {
		if i.Category == "credentials" && i.AutoFixable {
			found = true
		}
	}
	if !found {
		t.Error("expected warning for wrong credential permissions")
	}
}

func TestStaleTempFiles(t *testing.T) {
	setup(t)
	dir := createProfile(t, "work")
	// Create a stale .link-tmp
	os.MkdirAll(filepath.Join(dir, "projects.link-tmp"), 0700)

	issues := RunAll()
	found := false
	for _, i := range issues {
		if i.Category == "tempfile" && i.AutoFixable {
			found = true
		}
	}
	if !found {
		t.Error("expected warning for stale temp file")
	}
}

func TestFixCredentialPerms(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission checks not applicable on Windows")
	}
	setup(t)
	dir := createProfile(t, "work")
	credsPath := filepath.Join(dir, ".credentials.json")
	os.WriteFile(credsPath, []byte(`{}`), 0644)

	issues := RunAll()
	for _, i := range issues {
		if i.Category == "credentials" && i.AutoFixable {
			if err := FixIssue(i); err != nil {
				t.Fatalf("FixIssue: %v", err)
			}
		}
	}

	fi, _ := os.Stat(credsPath)
	if fi.Mode().Perm() != 0600 {
		t.Errorf("permissions after fix: %04o, want 0600", fi.Mode().Perm())
	}
}

func TestFixStaleTempFile(t *testing.T) {
	setup(t)
	dir := createProfile(t, "work")
	tmpPath := filepath.Join(dir, "projects.link-tmp")
	os.MkdirAll(tmpPath, 0700)

	issues := RunAll()
	for _, i := range issues {
		if i.Category == "tempfile" && i.AutoFixable {
			if err := FixIssue(i); err != nil {
				t.Fatalf("FixIssue: %v", err)
			}
		}
	}

	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Error("stale temp file still exists after fix")
	}
}

func TestFixUnlinkTmpRestoresWhenBaseMissing(t *testing.T) {
	setup(t)
	dir := createProfile(t, "work")
	// Simulate crash during unlink: .unlink-tmp exists but base item does not
	tmpPath := filepath.Join(dir, "projects.unlink-tmp")
	os.MkdirAll(tmpPath, 0700)
	os.WriteFile(filepath.Join(tmpPath, "data.txt"), []byte("important"), 0600)

	issues := RunAll()
	for _, i := range issues {
		if i.Category == "tempfile" && i.AutoFixable {
			if err := FixIssue(i); err != nil {
				t.Fatalf("FixIssue: %v", err)
			}
		}
	}

	// .unlink-tmp should be gone
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Error("unlink-tmp still exists after fix")
	}
	// Base item should now exist with the recovered data
	basePath := filepath.Join(dir, "projects")
	data, err := os.ReadFile(filepath.Join(basePath, "data.txt"))
	if err != nil {
		t.Fatalf("recovered file not found: %v", err)
	}
	if string(data) != "important" {
		t.Errorf("recovered data = %q, want %q", string(data), "important")
	}
}

func TestFixUnlinkTmpDeletesWhenBaseExists(t *testing.T) {
	setup(t)
	dir := createProfile(t, "work")
	// Both base and .unlink-tmp exist — safe to delete the temp
	basePath := filepath.Join(dir, "projects")
	os.MkdirAll(basePath, 0700)
	tmpPath := filepath.Join(dir, "projects.unlink-tmp")
	os.MkdirAll(tmpPath, 0700)

	issues := RunAll()
	for _, i := range issues {
		if i.Category == "tempfile" && i.AutoFixable {
			if err := FixIssue(i); err != nil {
				t.Fatalf("FixIssue: %v", err)
			}
		}
	}

	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Error("unlink-tmp should be deleted when base exists")
	}
	if _, err := os.Stat(basePath); err != nil {
		t.Error("base item should still exist")
	}
}
