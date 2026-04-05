package claude

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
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

	const maxLineSize = 10 * 1024 * 1024

	var usages []TokenUsage
	reader := bufio.NewReaderSize(f, maxLineSize)

	currentOffset := byteOffset
	for {
		line, readErr := reader.ReadSlice('\n')
		if readErr == bufio.ErrBufferFull {
			// Line exceeds maxLineSize — skip without unbounded allocation.
			// Drain remaining bytes of this line until we find the next newline.
			currentOffset += int64(len(line))
			for readErr == bufio.ErrBufferFull {
				line, readErr = reader.ReadSlice('\n')
				currentOffset += int64(len(line))
			}
			if readErr != nil {
				break
			}
			continue
		}

		// For partial trailing lines at EOF (no terminating \n), defer
		// the offset advance until we confirm the line parses as valid
		// JSON. This prevents permanently skipping lines that are still
		// being written by an active Claude session.
		partialEOF := readErr != nil && len(line) > 0
		if !partialEOF {
			currentOffset += int64(len(line))
		}

		trimmed := bytes.TrimRight(line, "\r\n")
		if len(trimmed) == 0 {
			if readErr != nil {
				break
			}
			continue
		}

		var sl sessionLine
		if err := json.Unmarshal(trimmed, &sl); err != nil {
			if readErr != nil {
				break
			}
			continue
		}
		if sl.Type != "assistant" || sl.Message == nil {
			if partialEOF {
				currentOffset += int64(len(line))
			}
			if readErr != nil {
				break
			}
			continue
		}

		var msg assistantMessage
		if err := json.Unmarshal(sl.Message, &msg); err != nil || msg.Usage == nil {
			if partialEOF {
				currentOffset += int64(len(line))
			}
			if readErr != nil {
				break
			}
			continue
		}

		ts, err := time.Parse(time.RFC3339Nano, sl.Timestamp)
		if err != nil {
			// Skip entries with unparseable timestamps rather than
			// mapping them to now, which would inflate the usage window.
			if partialEOF {
				currentOffset += int64(len(line))
			}
			if readErr != nil {
				break
			}
			continue
		}

		// Line parsed successfully — advance offset for partial EOF lines
		if partialEOF {
			currentOffset += int64(len(line))
		}

		usages = append(usages, TokenUsage{
			Timestamp:                ts,
			InputTokens:              msg.Usage.InputTokens,
			OutputTokens:             msg.Usage.OutputTokens,
			CacheCreationInputTokens: msg.Usage.CacheCreationInputTokens,
			CacheReadInputTokens:     msg.Usage.CacheReadInputTokens,
		})

		if readErr != nil {
			break
		}
	}

	return usages, currentOffset, nil
}

// FindSessionFiles returns all .jsonl files under a profile's projects directory.
func FindSessionFiles(profileDir string) ([]string, error) {
	projectsDir := filepath.Join(profileDir, "projects")
	var files []string

	err := filepath.WalkDir(projectsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if !os.IsNotExist(err) {
				fmt.Fprintf(os.Stderr, "warn: skipping %s: %v\n", path, err)
			}
			return nil // skip errors (broken symlinks, permission issues, etc.)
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
