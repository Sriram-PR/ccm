package sync

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setupGitTest(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("CCM_HOME", dir)
	// Create the shared directory
	sharedDir := filepath.Join(dir, "shared")
	if err := os.MkdirAll(sharedDir, 0700); err != nil {
		t.Fatal(err)
	}
	// Set git identity for commits in tests
	t.Setenv("GIT_AUTHOR_NAME", "test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@test.com")
	t.Setenv("GIT_COMMITTER_NAME", "test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@test.com")
	return dir
}

func TestIsInitializedFalseBeforeInit(t *testing.T) {
	setupGitTest(t)
	if IsInitialized() {
		t.Error("expected IsInitialized=false before init")
	}
}

func TestInitLocal(t *testing.T) {
	dir := setupGitTest(t)
	sharedDir := filepath.Join(dir, "shared")

	if err := Init(""); err != nil {
		t.Fatalf("Init: %v", err)
	}

	// .git directory should exist
	if _, err := os.Stat(filepath.Join(sharedDir, ".git")); err != nil {
		t.Error(".git directory not created")
	}

	// .gitignore should exist with correct content
	data, err := os.ReadFile(filepath.Join(sharedDir, ".gitignore"))
	if err != nil {
		t.Fatal("missing .gitignore")
	}
	if !strings.Contains(string(data), "*.jsonl") {
		t.Error(".gitignore missing *.jsonl exclusion")
	}

	// Should have an initial commit
	cmd := exec.Command("git", "log", "--oneline")
	cmd.Dir = sharedDir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git log: %v", err)
	}
	if !strings.Contains(string(out), "ccm: initialize shared directory") {
		t.Errorf("initial commit not found, got: %s", out)
	}

	if !IsInitialized() {
		t.Error("expected IsInitialized=true after init")
	}
}

func TestInitAlreadyInitialized(t *testing.T) {
	setupGitTest(t)
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	err := Init("")
	if err == nil {
		t.Error("expected error for double init")
	}
	if !strings.Contains(err.Error(), "already initialized") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestHasRemoteFalseForLocal(t *testing.T) {
	setupGitTest(t)
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	if HasRemote() {
		t.Error("expected HasRemote=false for local init")
	}
}

func TestCommitLocalNoChanges(t *testing.T) {
	dir := setupGitTest(t)
	sharedDir := filepath.Join(dir, "shared")

	if err := Init(""); err != nil {
		t.Fatal(err)
	}

	// commitLocal with no changes should be a no-op
	if err := commitLocal(sharedDir); err != nil {
		t.Errorf("commitLocal with no changes: %v", err)
	}
}

func TestCommitLocalWithChanges(t *testing.T) {
	dir := setupGitTest(t)
	sharedDir := filepath.Join(dir, "shared")

	if err := Init(""); err != nil {
		t.Fatal(err)
	}

	// Create a new file
	os.WriteFile(filepath.Join(sharedDir, "test.md"), []byte("hello"), 0644)

	if err := commitLocal(sharedDir); err != nil {
		t.Fatalf("commitLocal: %v", err)
	}

	// Verify the commit was created
	cmd := exec.Command("git", "log", "--oneline")
	cmd.Dir = sharedDir
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "ccm: sync plans and memory") {
		t.Errorf("sync commit not found, got: %s", out)
	}
}

func TestSyncWithoutRemote(t *testing.T) {
	dir := setupGitTest(t)
	sharedDir := filepath.Join(dir, "shared")

	if err := Init(""); err != nil {
		t.Fatal(err)
	}

	// Add a file and sync — should commit locally without push/pull errors
	os.WriteFile(filepath.Join(sharedDir, "plans.md"), []byte("plan"), 0644)
	if err := Sync(); err != nil {
		t.Errorf("Sync without remote: %v", err)
	}
}

func TestSyncNotInitialized(t *testing.T) {
	setupGitTest(t)
	err := Sync()
	if err == nil || !strings.Contains(err.Error(), "not initialized") {
		t.Errorf("expected not-initialized error, got: %v", err)
	}
}

func TestPushNoRemote(t *testing.T) {
	setupGitTest(t)
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	err := Push()
	if err == nil || !strings.Contains(err.Error(), "no remote") {
		t.Errorf("expected no-remote error, got: %v", err)
	}
}

func TestPullNoRemote(t *testing.T) {
	setupGitTest(t)
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	err := Pull()
	if err == nil || !strings.Contains(err.Error(), "no remote") {
		t.Errorf("expected no-remote error, got: %v", err)
	}
}

func TestInitWithClone(t *testing.T) {
	dir := setupGitTest(t)

	// Create a bare repo to clone from
	bareDir := filepath.Join(dir, "bare.git")
	if err := exec.Command("git", "init", "--bare", bareDir).Run(); err != nil {
		t.Fatalf("creating bare repo: %v", err)
	}

	// Create a temp working copy, add a file, push to bare
	workDir := filepath.Join(dir, "work")
	os.MkdirAll(workDir, 0700)
	for _, args := range [][]string{
		{"git", "init", workDir},
		{"git", "-C", workDir, "remote", "add", "origin", bareDir},
	} {
		if err := exec.Command(args[0], args[1:]...).Run(); err != nil {
			t.Fatalf("setup %v: %v", args, err)
		}
	}
	os.WriteFile(filepath.Join(workDir, "README.md"), []byte("test"), 0644)
	for _, args := range [][]string{
		{"git", "-C", workDir, "add", "README.md"},
		{"git", "-C", workDir, "commit", "-m", "initial"},
		{"git", "-C", workDir, "push", "origin", "HEAD"},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test.com",
		)
		if err := cmd.Run(); err != nil {
			t.Fatalf("setup %v: %v", args, err)
		}
	}

	// Now clone into the shared dir
	if err := Init(bareDir); err != nil {
		t.Fatalf("Init with clone: %v", err)
	}

	sharedDir := filepath.Join(dir, "shared")
	if !IsInitialized() {
		t.Error("expected IsInitialized=true after clone")
	}
	if !HasRemote() {
		t.Error("expected HasRemote=true after clone")
	}

	// The cloned README should exist
	if _, err := os.Stat(filepath.Join(sharedDir, "README.md")); err != nil {
		t.Error("cloned README.md not found in shared dir")
	}
}
