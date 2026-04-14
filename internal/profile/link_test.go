package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinkOne(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	p, err := Create("alpha")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	plansDir := filepath.Join(p.Dir, "plans")
	if err := os.MkdirAll(plansDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plansDir, "plan.md"), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := Create("beta"); err != nil {
		t.Fatalf("Create beta: %v", err)
	}

	if err := LinkOne("alpha"); err != nil {
		t.Fatalf("LinkOne: %v", err)
	}

	alpha, _ := Get("alpha")
	if !alpha.IsLinked() {
		t.Error("alpha should be linked")
	}

	beta, _ := Get("beta")
	if beta.IsLinked() {
		t.Error("beta should not be linked")
	}

	sharedFile := filepath.Join(dir, "shared", "plans", "plan.md")
	data, err := os.ReadFile(sharedFile)
	if err != nil {
		t.Fatalf("shared file should exist: %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("expected 'hello', got %q", string(data))
	}
}

func TestLinkOneNonexistent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	if err := LinkOne("ghost"); err == nil {
		t.Fatal("LinkOne should fail for nonexistent profile")
	}
}

func TestLinkOneIdempotent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	if _, err := Create("alpha"); err != nil {
		t.Fatal(err)
	}
	if err := LinkOne("alpha"); err != nil {
		t.Fatalf("first LinkOne: %v", err)
	}
	if err := LinkOne("alpha"); err != nil {
		t.Fatalf("second LinkOne: %v", err)
	}

	alpha, _ := Get("alpha")
	if !alpha.IsLinked() {
		t.Error("alpha should be linked")
	}
}

func TestUnlinkOne(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	if _, err := Create("alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := Create("beta"); err != nil {
		t.Fatal(err)
	}
	if _, err := LinkAll(); err != nil {
		t.Fatalf("LinkAll: %v", err)
	}

	alpha, _ := Get("alpha")
	beta, _ := Get("beta")
	if !alpha.IsLinked() || !beta.IsLinked() {
		t.Fatal("both should be linked")
	}

	if err := UnlinkOne("alpha"); err != nil {
		t.Fatalf("UnlinkOne: %v", err)
	}

	alpha, _ = Get("alpha")
	beta, _ = Get("beta")
	if alpha.IsLinked() {
		t.Error("alpha should be unlinked")
	}
	if !beta.IsLinked() {
		t.Error("beta should still be linked")
	}
}

func TestUnlinkOneNotLinked(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	if _, err := Create("alpha"); err != nil {
		t.Fatal(err)
	}
	if err := UnlinkOne("alpha"); err == nil {
		t.Fatal("UnlinkOne should fail when profile is not linked")
	}
}

func TestUnlinkOneNonexistent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	if err := UnlinkOne("ghost"); err == nil {
		t.Fatal("UnlinkOne should fail for nonexistent profile")
	}
}

func TestSyncProjects(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	alpha, _ := Create("alpha")
	beta, _ := Create("beta")

	// Create session data in alpha's projects
	projA := filepath.Join(alpha.Dir, "projects", "-proj-a")
	os.MkdirAll(projA, 0700)
	os.WriteFile(filepath.Join(projA, "session.jsonl"), []byte("alpha-data"), 0600)

	// Link both (triggers initial sync)
	if _, err := LinkAll(); err != nil {
		t.Fatalf("LinkAll: %v", err)
	}

	// Beta should now have the session via hard links
	betaSession := filepath.Join(beta.Dir, "projects", "-proj-a", "session.jsonl")
	data, err := os.ReadFile(betaSession)
	if err != nil {
		t.Fatalf("beta should see alpha's session: %v", err)
	}
	if string(data) != "alpha-data" {
		t.Errorf("expected 'alpha-data', got %q", data)
	}

	// projects/ in beta should NOT be a symlink
	fi, err := os.Lstat(filepath.Join(beta.Dir, "projects"))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t.Error("projects/ should be a real directory, not a symlink")
	}

	// Create new session in beta, sync back to shared
	projB := filepath.Join(beta.Dir, "projects", "-proj-b")
	os.MkdirAll(projB, 0700)
	os.WriteFile(filepath.Join(projB, "new.jsonl"), []byte("beta-data"), 0600)

	if err := SyncProjects(beta); err != nil {
		t.Fatalf("SyncProjects: %v", err)
	}

	// Shared should now have beta's new session
	sharedNew := filepath.Join(dir, "shared", "projects", "-proj-b", "new.jsonl")
	data, err = os.ReadFile(sharedNew)
	if err != nil {
		t.Fatalf("shared should have beta's new session: %v", err)
	}
	if string(data) != "beta-data" {
		t.Errorf("expected 'beta-data', got %q", data)
	}
}

func TestSyncProjectsMigratesLegacySymlink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)

	p, _ := Create("alpha")

	// Simulate a legacy top-level projects/ symlink
	sharedProjects := filepath.Join(dir, "shared", "projects", "-proj")
	os.MkdirAll(sharedProjects, 0700)
	os.WriteFile(filepath.Join(sharedProjects, "old.jsonl"), []byte("old"), 0600)

	profileProjects := filepath.Join(p.Dir, "projects")
	os.RemoveAll(profileProjects)
	os.Symlink(filepath.Join(dir, "shared", "projects"), profileProjects)

	// SyncProjects should replace the symlink with a real directory
	if err := SyncProjects(p); err != nil {
		t.Fatalf("SyncProjects: %v", err)
	}

	fi, err := os.Lstat(profileProjects)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t.Error("projects/ should be a real directory after migration")
	}

	// Old data should be synced in
	data, err := os.ReadFile(filepath.Join(profileProjects, "-proj", "old.jsonl"))
	if err != nil {
		t.Fatalf("old session should be accessible: %v", err)
	}
	if string(data) != "old" {
		t.Errorf("expected 'old', got %q", data)
	}
}
