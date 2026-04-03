package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateName(t *testing.T) {
	valid := []string{"work", "personal", "my-profile", "test_1", "A1"}
	for _, n := range valid {
		if err := ValidateName(n); err != nil {
			t.Errorf("ValidateName(%q) should be valid, got: %v", n, err)
		}
	}

	invalid := []string{"", "shared", ".", "..", "-start", "_start", "has space", "has/slash", "a@b"}
	for _, n := range invalid {
		if err := ValidateName(n); err == nil {
			t.Errorf("ValidateName(%q) should be invalid", n)
		}
	}
}

func TestCreateAndGet(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	p, err := Create("test")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.Name != "test" {
		t.Errorf("expected name=test, got %s", p.Name)
	}
	if !p.IsAuthenticated() == true {
		// Not authenticated since no credentials
	}

	// Duplicate should fail
	_, err = Create("test")
	if err == nil {
		t.Error("Create duplicate should fail")
	}

	// Get should work
	p2, err := Get("test")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if p2.Dir != p.Dir {
		t.Errorf("Dir mismatch: %s vs %s", p2.Dir, p.Dir)
	}

	// Get non-existent should fail
	_, err = Get("nonexistent")
	if err == nil {
		t.Error("Get nonexistent should fail")
	}
}

func TestGetRejectsPathTraversal(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	traversals := []string{"../etc", "../../passwd", "../shared", "a/b", "..", "."}
	for _, name := range traversals {
		_, err := Get(name)
		if err == nil {
			t.Errorf("Get(%q) should be rejected", name)
		}
	}
}

func TestImportSkipsEphemeral(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	// Create a fake source directory
	src := filepath.Join(dir, "source")
	for _, d := range []string{"projects/proj1", "plans", "sessions", "session-env", "file-history"} {
		os.MkdirAll(filepath.Join(src, d), 0755)
	}
	os.WriteFile(filepath.Join(src, ".credentials.json"), []byte(`{}`), 0600)
	os.WriteFile(filepath.Join(src, "projects/proj1/session.jsonl"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(src, "sessions/123.json"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(src, "session-env/abc"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(src, "file-history/backup"), []byte(`{}`), 0644)

	p, err := Import("imported", src)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	// Should have projects and credentials
	if _, err := os.Stat(filepath.Join(p.Dir, ".credentials.json")); err != nil {
		t.Error("credentials should be copied")
	}
	if _, err := os.Stat(filepath.Join(p.Dir, "projects/proj1/session.jsonl")); err != nil {
		t.Error("projects should be copied")
	}

	// Should NOT have ephemeral dirs
	for _, d := range []string{"sessions", "session-env", "file-history"} {
		if _, err := os.Stat(filepath.Join(p.Dir, d)); err == nil {
			t.Errorf("ephemeral dir %s should not be copied", d)
		}
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	Create("alpha")
	Create("beta")

	profiles, err := List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(profiles) != 2 {
		t.Errorf("expected 2 profiles, got %d", len(profiles))
	}
}
