package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseSessionFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")

	ts := time.Now().UTC().Format(time.RFC3339Nano)

	lines := []map[string]any{
		{"type": "user", "timestamp": ts, "message": map[string]any{"role": "user", "content": "hello"}},
		{"type": "assistant", "timestamp": ts, "message": map[string]any{
			"role": "assistant",
			"usage": map[string]any{
				"input_tokens": 100, "output_tokens": 50,
				"cache_creation_input_tokens": 200, "cache_read_input_tokens": 300,
			},
		}},
		{"type": "user", "timestamp": ts, "message": map[string]any{"role": "user", "content": "more"}},
		{"type": "assistant", "timestamp": ts, "message": map[string]any{
			"role": "assistant",
			"usage": map[string]any{
				"input_tokens": 10, "output_tokens": 20,
				"cache_creation_input_tokens": 0, "cache_read_input_tokens": 0,
			},
		}},
	}

	f, _ := os.Create(path)
	for _, l := range lines {
		data, _ := json.Marshal(l)
		f.Write(data)
		f.WriteString("\n")
	}
	f.Close()

	usages, offset, err := ParseSessionFile(path, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(usages) != 2 {
		t.Fatalf("expected 2 usage entries, got %d", len(usages))
	}
	if usages[0].InputTokens != 100 || usages[0].OutputTokens != 50 {
		t.Errorf("first entry: got input=%d output=%d", usages[0].InputTokens, usages[0].OutputTokens)
	}
	if usages[0].Total() != 650 {
		t.Errorf("first entry total: expected 650, got %d", usages[0].Total())
	}
	if usages[1].InputTokens != 10 {
		t.Errorf("second entry: got input=%d", usages[1].InputTokens)
	}

	// Incremental: re-parse from offset should yield nothing new
	usages2, _, err := ParseSessionFile(path, offset)
	if err != nil {
		t.Fatalf("incremental parse error: %v", err)
	}
	if len(usages2) != 0 {
		t.Errorf("expected 0 new entries on re-parse, got %d", len(usages2))
	}
}

func TestFindSessionFiles(t *testing.T) {
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")

	// Create structure:
	// projects/proj1/uuid1.jsonl       <- should find
	// projects/proj1/uuid1/subagents/agent.jsonl <- should NOT find
	// projects/proj2/uuid2.jsonl       <- should find

	os.MkdirAll(filepath.Join(projects, "proj1", "uuid1", "subagents"), 0755)
	os.MkdirAll(filepath.Join(projects, "proj2"), 0755)

	os.WriteFile(filepath.Join(projects, "proj1", "uuid1.jsonl"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(projects, "proj1", "uuid1", "subagents", "agent.jsonl"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(projects, "proj2", "uuid2.jsonl"), []byte("{}"), 0644)

	files, err := FindSessionFiles(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 session files, got %d: %v", len(files), files)
	}

	for _, f := range files {
		base := filepath.Base(f)
		if base != "uuid1.jsonl" && base != "uuid2.jsonl" {
			t.Errorf("unexpected file: %s", f)
		}
	}
}

func TestFindSessionFilesExcludesDeepFiles(t *testing.T) {
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")

	// Create a file at depth 3 (not a subagent, but too deep)
	os.MkdirAll(filepath.Join(projects, "proj1", "somedir"), 0755)
	os.WriteFile(filepath.Join(projects, "proj1", "somedir", "file.jsonl"), []byte("{}"), 0644)

	files, err := FindSessionFiles(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected 0 files, got %d: %v", len(files), files)
	}
}
