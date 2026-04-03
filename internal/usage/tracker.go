package usage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Sriram-PR/ccm/internal/claude"
	"github.com/Sriram-PR/ccm/internal/config"
)

// Cache stores incremental usage data persisted to disk.
type Cache struct {
	Profiles map[string]*ProfileUsage `json:"profiles"`
}

// ProfileUsage tracks usage for a single profile.
type ProfileUsage struct {
	// FileOffsets maps session file paths to last-read byte offset.
	FileOffsets map[string]int64 `json:"file_offsets"`
	// Entries stores timestamped token usage records.
	Entries []UsageEntry `json:"entries"`
}

// UsageEntry is a single timestamped token record.
type UsageEntry struct {
	Timestamp    time.Time `json:"timestamp"`
	InputTokens  int64     `json:"input_tokens"`
	OutputTokens int64     `json:"output_tokens"`
	CacheCreate  int64     `json:"cache_create"`
	CacheRead    int64     `json:"cache_read"`
}

func (e UsageEntry) Total() int64 {
	return e.InputTokens + e.OutputTokens + e.CacheCreate + e.CacheRead
}

// WindowSummary summarizes token usage within a time window.
type WindowSummary struct {
	ProfileName  string
	WindowStart  time.Time
	WindowEnd    time.Time
	InputTokens  int64
	OutputTokens int64
	CacheCreate  int64
	CacheRead    int64
	TotalTokens  int64
	EntryCount   int
}

// LoadCache reads the usage cache from disk.
func LoadCache() (*Cache, error) {
	data, err := os.ReadFile(config.UsagePath())
	if err != nil {
		if os.IsNotExist(err) {
			return &Cache{Profiles: make(map[string]*ProfileUsage)}, nil
		}
		return nil, err
	}
	var c Cache
	if err := json.Unmarshal(data, &c); err != nil {
		fmt.Fprintf(os.Stderr, "warn: usage cache corrupted, resetting: %v\n", err)
		return &Cache{Profiles: make(map[string]*ProfileUsage)}, nil
	}
	if c.Profiles == nil {
		c.Profiles = make(map[string]*ProfileUsage)
	}
	return &c, nil
}

// SaveCache writes the usage cache to disk atomically.
func SaveCache(c *Cache) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(config.UsagePath())
	tmp, err := os.CreateTemp(dir, ".usage-*.json.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, config.UsagePath())
}

// WithLockedCache acquires an exclusive advisory lock on usage.json,
// loads the cache, calls fn to mutate it, and atomically saves it back.
func WithLockedCache(fn func(*Cache) error) error {
	lockPath := config.UsagePath() + ".lock"
	lf, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("opening lock file: %w", err)
	}
	defer lf.Close()

	if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("acquiring lock: %w", err)
	}
	defer syscall.Flock(int(lf.Fd()), syscall.LOCK_UN)

	cache, err := LoadCache()
	if err != nil {
		return err
	}
	if err := fn(cache); err != nil {
		return err
	}
	return SaveCache(cache)
}

// UpdateProfile scans session files for new token usage and updates the cache.
func UpdateProfile(cache *Cache, profileName, profileDir string) error {
	pu := cache.Profiles[profileName]
	if pu == nil {
		pu = &ProfileUsage{
			FileOffsets: make(map[string]int64),
		}
		cache.Profiles[profileName] = pu
	}

	files, err := claude.FindSessionFiles(profileDir)
	if err != nil {
		return fmt.Errorf("finding session files: %w", err)
	}

	for _, f := range files {
		offset := pu.FileOffsets[f]
		usages, newOffset, err := claude.ParseSessionFile(f, offset)
		// Always advance the offset so we don't re-scan the same data
		pu.FileOffsets[f] = newOffset
		if err != nil {
			continue // skip remaining processing for this file
		}

		for _, u := range usages {
			pu.Entries = append(pu.Entries, UsageEntry{
				Timestamp:    u.Timestamp,
				InputTokens:  u.InputTokens,
				OutputTokens: u.OutputTokens,
				CacheCreate:  u.CacheCreationInputTokens,
				CacheRead:    u.CacheReadInputTokens,
			})
		}
	}

	// Prune entries older than 48 hours to keep cache lean
	cutoff := time.Now().Add(-48 * time.Hour)
	pruned := make([]UsageEntry, 0, len(pu.Entries))
	for _, e := range pu.Entries {
		if e.Timestamp.After(cutoff) {
			pruned = append(pruned, e)
		}
	}
	pu.Entries = pruned

	return nil
}

// GetWindowSummary returns token usage within a sliding window for a profile.
func GetWindowSummary(cache *Cache, profileName string, windowHours int) WindowSummary {
	now := time.Now()
	windowStart := now.Add(-time.Duration(windowHours) * time.Hour)

	summary := WindowSummary{
		ProfileName: profileName,
		WindowStart: windowStart,
		WindowEnd:   now,
	}

	pu := cache.Profiles[profileName]
	if pu == nil {
		return summary
	}

	for _, e := range pu.Entries {
		if e.Timestamp.After(windowStart) && e.Timestamp.Before(now) {
			summary.InputTokens += e.InputTokens
			summary.OutputTokens += e.OutputTokens
			summary.CacheCreate += e.CacheCreate
			summary.CacheRead += e.CacheRead
			summary.EntryCount++
		}
	}
	summary.TotalTokens = summary.InputTokens + summary.OutputTokens + summary.CacheCreate + summary.CacheRead

	return summary
}

// CheckThreshold returns the profile to use based on auto-switch logic.
// Returns the original profile name if under threshold, or the next available profile.
func CheckThreshold(cache *Cache, requestedProfile string, cfg config.UsageConfig) (string, bool) {
	if !cfg.AutoSwitch || cfg.WindowTokenThreshold <= 0 {
		return requestedProfile, false
	}

	summary := GetWindowSummary(cache, requestedProfile, cfg.WindowHours)
	if summary.TotalTokens < cfg.WindowTokenThreshold {
		return requestedProfile, false
	}

	// Over threshold — find next available profile from rotation order
	order := cfg.RotationOrder
	if len(order) == 0 {
		return requestedProfile, false
	}

	// Find position of requested profile in rotation
	startIdx := -1
	for i, name := range order {
		if name == requestedProfile {
			startIdx = i
			break
		}
	}
	if startIdx == -1 {
		return requestedProfile, false
	}

	// Try each subsequent profile in rotation
	var leastUsedProfile string
	var leastUsedTokens int64 = -1

	for i := 1; i < len(order); i++ {
		candidate := order[(startIdx+i)%len(order)]
		candidateSummary := GetWindowSummary(cache, candidate, cfg.WindowHours)

		if candidateSummary.TotalTokens < cfg.WindowTokenThreshold {
			return candidate, true
		}

		// Track least used for fallback
		if leastUsedTokens < 0 || candidateSummary.TotalTokens < leastUsedTokens {
			leastUsedProfile = candidate
			leastUsedTokens = candidateSummary.TotalTokens
		}
	}

	// All over threshold — return least used
	if leastUsedProfile != "" {
		return leastUsedProfile, true
	}
	return requestedProfile, false
}
