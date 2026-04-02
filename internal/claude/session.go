package claude

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TokenUsage represents token counts from a single assistant message.
type TokenUsage struct {
	Timestamp                time.Time
	InputTokens              int64
	OutputTokens             int64
	CacheCreationInputTokens int64
	CacheReadInputTokens     int64
}

// Total returns the sum of all token fields.
func (u TokenUsage) Total() int64 {
	return u.InputTokens + u.OutputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
}

// sessionLine is a minimal struct for parsing session JSONL lines.
type sessionLine struct {
	Type      string          `json:"type"`
	Timestamp string          `json:"timestamp"`
	Message   json.RawMessage `json:"message"`
}

type assistantMessage struct {
	Usage *usageBlock `json:"usage"`
}

type usageBlock struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
}

// ParseSessionFile reads a session JSONL file starting from byteOffset
// and returns token usage entries and the new byte offset.
func ParseSessionFile(path string, byteOffset int64) ([]TokenUsage, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, byteOffset, err
	}
	defer f.Close()

	// Seek to offset
	if byteOffset > 0 {
		if _, err := f.Seek(byteOffset, 0); err != nil {
			return nil, byteOffset, err
		}
	}

	var usages []TokenUsage
	scanner := bufio.NewScanner(f)
	// Session JSONL lines can be very large (tool results, etc.)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	currentOffset := byteOffset
	for scanner.Scan() {
		line := scanner.Bytes()
		currentOffset += int64(len(line)) + 1 // +1 for newline

		var sl sessionLine
		if err := json.Unmarshal(line, &sl); err != nil {
			continue
		}
		if sl.Type != "assistant" || sl.Message == nil {
			continue
		}

		var msg assistantMessage
		if err := json.Unmarshal(sl.Message, &msg); err != nil || msg.Usage == nil {
			continue
		}

		ts, err := time.Parse(time.RFC3339Nano, sl.Timestamp)
		if err != nil {
			ts = time.Now()
		}

		usages = append(usages, TokenUsage{
			Timestamp:                ts,
			InputTokens:              msg.Usage.InputTokens,
			OutputTokens:             msg.Usage.OutputTokens,
			CacheCreationInputTokens: msg.Usage.CacheCreationInputTokens,
			CacheReadInputTokens:     msg.Usage.CacheReadInputTokens,
		})
	}

	if err := scanner.Err(); err != nil {
		if err == bufio.ErrTooLong {
			// Skip past the oversized line to avoid permanently stalling.
			if _, seekErr := f.Seek(currentOffset, 0); seekErr == nil {
				buf := make([]byte, 32*1024)
				for {
					n, readErr := f.Read(buf)
					for i := 0; i < n; i++ {
						currentOffset++
						if buf[i] == '\n' {
							return usages, currentOffset, nil
						}
					}
					if readErr != nil {
						break
					}
				}
			}
			// Could not find newline — advance to end of file
			if fi, statErr := f.Stat(); statErr == nil {
				return usages, fi.Size(), nil
			}
		}
		return usages, currentOffset, err
	}

	return usages, currentOffset, nil
}

// FindSessionFiles returns all .jsonl files under a profile's projects directory.
func FindSessionFiles(profileDir string) ([]string, error) {
	projectsDir := filepath.Join(profileDir, "projects")
	var files []string

	err := filepath.WalkDir(projectsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip errors (broken symlinks, etc.)
		}
		// Only top-level .jsonl files in project dirs (not subagents)
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".jsonl" && !containsSubagent(path) {
			// Only include top-level session files: <project>/<uuid>.jsonl
			rel, _ := filepath.Rel(projectsDir, path)
			parts := strings.Split(rel, string(filepath.Separator))
			if len(parts) == 2 {
				files = append(files, path)
			}
		}
		return nil
	})
	return files, err
}

func containsSubagent(path string) bool {
	dir := filepath.Dir(path)
	return filepath.Base(dir) == "subagents"
}
