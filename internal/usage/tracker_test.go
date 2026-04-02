package usage

import (
	"testing"
	"time"

	"github.com/Sriram-PR/ccm/internal/config"
)

func TestGetWindowSummary(t *testing.T) {
	cache := &Cache{
		Profiles: map[string]*ProfileUsage{
			"work": {
				Entries: []UsageEntry{
					{Timestamp: time.Now().Add(-1 * time.Hour), InputTokens: 1000, OutputTokens: 500},
					{Timestamp: time.Now().Add(-2 * time.Hour), InputTokens: 2000, OutputTokens: 1000},
					{Timestamp: time.Now().Add(-10 * time.Hour), InputTokens: 9999, OutputTokens: 9999}, // outside window
				},
			},
		},
	}

	summary := GetWindowSummary(cache, "work", 5)
	if summary.InputTokens != 3000 {
		t.Errorf("expected input=3000, got %d", summary.InputTokens)
	}
	if summary.OutputTokens != 1500 {
		t.Errorf("expected output=1500, got %d", summary.OutputTokens)
	}
	if summary.EntryCount != 2 {
		t.Errorf("expected 2 entries in window, got %d", summary.EntryCount)
	}

	// Non-existent profile should return zero summary
	empty := GetWindowSummary(cache, "nonexistent", 5)
	if empty.TotalTokens != 0 {
		t.Errorf("expected 0 tokens for missing profile, got %d", empty.TotalTokens)
	}
}

func TestCheckThreshold(t *testing.T) {
	cache := &Cache{
		Profiles: map[string]*ProfileUsage{
			"work": {
				Entries: []UsageEntry{
					{Timestamp: time.Now().Add(-1 * time.Hour), InputTokens: 3_000_000, OutputTokens: 3_000_000},
				},
			},
			"personal": {
				Entries: []UsageEntry{
					{Timestamp: time.Now().Add(-1 * time.Hour), InputTokens: 100, OutputTokens: 100},
				},
			},
		},
	}

	cfg := config.UsageConfig{
		AutoSwitch:           true,
		WindowHours:          5,
		WindowTokenThreshold: 5_000_000,
		RotationOrder:        []string{"work", "personal"},
	}

	// Work is over threshold (6M > 5M), should switch to personal
	profile, switched := CheckThreshold(cache, "work", cfg)
	if !switched {
		t.Error("expected switch")
	}
	if profile != "personal" {
		t.Errorf("expected personal, got %s", profile)
	}

	// Personal is under threshold, should stay
	profile, switched = CheckThreshold(cache, "personal", cfg)
	if switched {
		t.Error("personal should not switch")
	}
	if profile != "personal" {
		t.Errorf("expected personal, got %s", profile)
	}
}

func TestCheckThresholdDisabled(t *testing.T) {
	cache := &Cache{Profiles: make(map[string]*ProfileUsage)}

	cfg := config.UsageConfig{
		AutoSwitch: false,
	}

	profile, switched := CheckThreshold(cache, "work", cfg)
	if switched {
		t.Error("should not switch when disabled")
	}
	if profile != "work" {
		t.Errorf("expected work, got %s", profile)
	}
}
